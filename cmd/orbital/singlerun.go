package main

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"time"

	"orbital/colony/levels"
)

// Debugger twin: for ordinary missions an instrumented copy of the learner's
// code builds and runs next to the plain program, with the same seed. The
// plain program is always the one scored; the twin only supplies debugger
// frames, and they are attached only when the twin produced exactly the same
// world events and output, so the map can follow the debugger frame by frame
// without ever affecting the result.
//
// Race-detector levels are excluded (the recorder's lock would add
// happens-before edges and could hide the race the level is about), and so
// are labs and service levels, which keep the separate trace request.

const singleRunTraceFile = "learner-trace.jsonl"

func singleRunEligible(lvl *levels.Level, code string) bool {
	if lvl == nil || lvl.Kind != "" || lvl.Race || lvl.Service != "" {
		return false
	}
	// Chapters 10–13 run realtime worlds (ticks follow the wall clock), so
	// two runs of the same code can differ; they keep the separate trace.
	if lvl.Chapter >= 10 && lvl.Chapter <= 13 {
		return false
	}
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", code, 0)
	if err != nil || file.Name.Name != "main" {
		return false
	}
	// Goroutine order varies from run to run and the recorder's lock would
	// shift it further, so concurrent programs keep the separate trace.
	concurrent := false
	ast.Inspect(file, func(n ast.Node) bool {
		if _, ok := n.(*ast.GoStmt); ok {
			concurrent = true
		}
		return !concurrent
	})
	return !concurrent && traceMainPresent(map[string]string{"main.go": code})
}

// singleRunBuild is the instrumented build running next to the plain one.
type singleRunBuild struct {
	dir    string
	done   chan string // instrumented binary path, or "" if it failed
	stop   context.CancelFunc
	active bool
}

func (b *singleRunBuild) wait() string {
	if !b.active {
		return ""
	}
	return <-b.done
}

func (b *singleRunBuild) cancel() {
	if b.active {
		b.stop()
		<-b.done
		b.active = false
	}
}

func (b *singleRunBuild) cleanup() {
	if b.dir != "" {
		os.RemoveAll(b.dir)
	}
}

// startSingleRunBuild instruments code into its own module directory and
// builds it in the background. Any failure just means "no single run".
func (r *runner) startSingleRunBuild(ctx context.Context, lvl *levels.Level, code string, args []string) *singleRunBuild {
	b := &singleRunBuild{}
	if r.plainOnly || !singleRunEligible(lvl, code) {
		return b
	}
	rewritten, recorder, err := rewriteTraceFiles(map[string]string{"main.go": code})
	if err != nil {
		return b
	}
	dir, err := runDir("orbital-single-*")
	if err != nil {
		return b
	}
	b.dir = dir
	if err := r.writeTraceProject(dir, lvl, rewritten, recorder); err != nil {
		return b
	}
	bctx, stop := context.WithCancel(ctx)
	b.stop, b.done, b.active = stop, make(chan string, 1), true
	go func() {
		defer stop()
		build := r.goCmd(bctx, dir, append(args, ".")...)
		out := &limitedBuffer{max: 16 << 10}
		build.Stdout, build.Stderr = out, out
		if runCommand(build) != nil {
			b.done <- ""
			return
		}
		b.done <- filepath.Join(dir, "prog")
	}()
	return b
}

// createSingleRunTrace makes the file the recorder appends to.
func createSingleRunTrace(dir string) (string, bool) {
	path := filepath.Join(dir, singleRunTraceFile)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", false
	}
	f.Close()
	return path, true
}

// singleRunTrace streams the recorder output of a finished run (Python
// records inside the scored run, with its own caps) and links every frame to
// the number of world events emitted before it.
func singleRunTrace(path, eventsPath, stdout string, completed bool, lang string) *traceResponse {
	f, err := os.Open(path)
	if err != nil {
		return traceUnavailable(lang)
	}
	defer f.Close()
	events := newTraceEventCount(eventsPath)
	defer events.close()
	w := newTraceWriter(defaultTraceLimits(), nil, events)
	if err := w.consume(f); err != nil && !errors.Is(err, errTraceStop) {
		return traceUnavailable(lang)
	}
	resp := &traceResponse{Available: true, Frames: w.inline, Truncated: w.truncated, Completed: completed, Stdout: stdout, Synced: true}
	if resp.Frames == nil {
		resp.Frames = []traceFrame{}
	}
	if len(resp.Frames) == 0 {
		resp.Message = tr(lang, "مفيش سطور اتنفذت نقدر نعرضها.", "No executed lines were available to show.")
	}
	return resp
}

// tracedTwin is the instrumented program running alongside the plain one.
type tracedTwin struct {
	run      *traceRun
	simPath  string
	detached bool // recording on after the answer; it cleans up itself
}

// twinCleanupKey carries the twin build folder's cleanup, which a detached
// twin takes over.
type twinCleanupKey struct{}

func (r *runner) startTracedTwin(ctx context.Context, progPath string, env []string) *tracedTwin {
	t := &tracedTwin{}
	if progPath == "" {
		return t
	}
	dir := filepath.Dir(progPath)
	t.simPath = filepath.Join(dir, "twin-events.jsonl")
	twinEnv := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, "ORBITAL_TRACE=") && !strings.HasPrefix(kv, "ORBITAL_USER_TRACE=") {
			twinEnv = append(twinEnv, kv)
		}
	}
	run, err := r.startTraceRun(ctx, traceRunOptions{
		dir: dir, prog: progPath, env: append(twinEnv, "ORBITAL_TRACE="+t.simPath), eventsPath: t.simPath, limited: 10 * time.Second,
		detach: true,
	})
	if err == nil {
		t.run = run
	}
	return t
}

func (t *tracedTwin) stop() {
	if t.run != nil && !t.detached {
		t.run.cancel()
		<-t.run.done
	}
}

// drop stops the twin and deletes its recording.
func (t *tracedTwin) drop() {
	if t.run == nil {
		return
	}
	if t.run.sess != nil {
		t.run.sess.store.remove(t.run.sess, traceCancelled)
	}
	t.stop()
}

// matches reports whether the finished twin produced exactly the scored
// run's world events and output (so the map can follow its steps).
func (t *tracedTwin) matches(events []byte, stdout string) bool {
	sim, err := os.ReadFile(t.simPath)
	return err == nil && bytes.Equal(sim, events) && !t.run.stdout.wasTruncated() && t.run.stdout.String() == stdout
}

func (t *tracedTwin) spilled() bool {
	select {
	case <-t.run.writer.spilledCh:
		return true
	default:
		return false
	}
}

// trace waits briefly for the twin (it must not make the learner wait). A
// finished twin answers when it matched the scored run exactly. A twin still
// recording a large trace answers with its session at once and records on;
// whether it matched is checked when it ends (the session's "sync"). A nil
// result means "no synced trace": the client falls back to the separate
// debugger request.
func (t *tracedTwin) trace(ctx context.Context, plainTook time.Duration, events []byte, stdout string, completed bool, lang string) *traceResponse {
	if t.run == nil {
		return nil
	}
	grace := max(2*time.Second, 2*plainTook)
	select {
	case <-t.run.done:
	case <-time.After(grace):
		if t.run.sess == nil || !t.spilled() {
			t.drop()
			return nil
		}
		return t.detach(ctx, events, stdout, completed)
	}
	if !t.matches(events, stdout) {
		t.drop()
		return nil
	}
	resp := t.run.finished(lang)
	if resp.Session != nil {
		t.run.sess.setSync("ok")
		resp.Session.Sync = "ok"
	}
	resp.Completed, resp.Stdout, resp.Synced = completed, stdout, true
	return resp
}

func (t *tracedTwin) detach(ctx context.Context, events []byte, stdout string, completed bool) *traceResponse {
	t.detached = true
	cleanup := func() {}
	if p, ok := ctx.Value(twinCleanupKey{}).(*func()); ok && *p != nil {
		cleanup, *p = *p, nil
	}
	sess := t.run.sess
	sess.setSync("pending")
	events = append([]byte(nil), events...)
	go func() {
		<-t.run.done
		if t.matches(events, stdout) {
			sess.setSync("ok")
		} else {
			sess.setSync("failed")
		}
		cleanup()
	}()
	resp := t.run.sessionResponse()
	resp.Completed, resp.Stdout, resp.Synced = completed, stdout, true
	return resp
}
