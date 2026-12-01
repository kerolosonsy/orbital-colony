package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"
)

// traceOwnerKey carries the player a recording belongs to (account and
// profile); without one the debugger stays in its limited inline mode.
type traceOwnerKey struct{}

func withTraceOwner(ctx context.Context, owner string) context.Context {
	return context.WithValue(ctx, traceOwnerKey{}, owner)
}

func traceOwner(ctx context.Context) string {
	owner, _ := ctx.Value(traceOwnerKey{}).(string)
	return owner
}

func (r *runner) traceLimits() traceLimits {
	if r.traces != nil {
		return r.traces.limits
	}
	return defaultTraceLimits()
}

// traceRun is one instrumented program streaming its steps into a writer.
type traceRun struct {
	sess     *traceSession // nil: limited inline mode
	writer   *traceWriter
	cmd      *exec.Cmd
	ctx      context.Context
	cancel   context.CancelFunc
	stdout   *traceStdoutBuffer
	done     chan struct{}
	runErr   error
	werr     error
	timedOut bool
}

type traceRunOptions struct {
	dir        string
	prog       string
	env        []string
	eventsPath string        // link steps to this map event file (synced runs)
	limited    time.Duration // limited mode: the program's time limit
	background bool          // a session outlives the request, with program limits (debugger request)
	detach     bool          // a session outlives the request (debugger twin)
	stderr     io.Writer
	after      func() // runs once everything ended (folder cleanup)
}

// startTraceRun starts prog with a pipe for its steps. With a session the
// run is bounded by the trace limits; otherwise by opts.limited and the old
// inline caps.
func (r *runner) startTraceRun(ctx context.Context, opts traceRunOptions) (*traceRun, error) {
	limits := r.traceLimits()
	var sess *traceSession
	if owner := traceOwner(ctx); owner != "" {
		sess, _ = r.traces.begin(owner) // nil: busy or full, use the limited debugger
	}
	run := &traceRun{sess: sess, stdout: &traceStdoutBuffer{}, done: make(chan struct{})}
	parent := ctx
	timeout := opts.limited
	if sess != nil {
		timeout = limits.MaxRecordTime
		if opts.background || opts.detach {
			parent = context.WithoutCancel(ctx)
		}
	}
	run.ctx, run.cancel = context.WithTimeout(parent, timeout)
	reader, writer, err := os.Pipe()
	if err != nil {
		run.abort()
		return nil, err
	}
	cmd := r.progCmd(run.ctx, opts.prog)
	configureProcess(cmd)
	cmd.Dir = opts.dir
	cmd.Env = append(append([]string(nil), opts.env...), "ORBITAL_USER_TRACE_FD=3")
	if sess != nil && opts.background {
		cmd.Env = append(cmd.Env, "GOMAXPROCS="+limits.ProgramMaxProcs, "GOMEMLIMIT="+limits.ProgramMemoryLimit)
	}
	cmd.ExtraFiles = []*os.File{writer}
	cmd.Stdout = run.stdout
	cmd.Stderr = io.Discard
	if opts.stderr != nil {
		cmd.Stderr = opts.stderr
	}
	run.cmd = cmd
	var events *traceEventCount
	if opts.eventsPath != "" {
		events = newTraceEventCount(opts.eventsPath)
	}
	run.writer = newTraceWriter(limits, sess, events)
	if sess != nil {
		sess.mu.Lock()
		sess.cancel = run.cancel
		sess.stdout = run.stdout.snapshot
		sess.mu.Unlock()
	}
	if err := cmd.Start(); err != nil {
		reader.Close()
		writer.Close()
		run.abort()
		return nil, err
	}
	writer.Close()
	go func() {
		defer close(run.done)
		defer events.close()
		run.werr = run.writer.consume(reader)
		if run.werr != nil && sess != nil {
			run.cancel() // a trace limit or failure: no reason to keep the program running
		}
		// Limited mode keeps the old behaviour: recording stops, the program
		// finishes untraced (its writes now fail and the recorder stops).
		reader.Close()
		run.runErr = cmd.Wait()
		killProcessTree(cmd)
		run.timedOut = errors.Is(run.ctx.Err(), context.DeadlineExceeded)
		run.cancel()
		if sess != nil {
			sess.end(run.writer, run.runErr == nil, run.timedOut, run.werr)
		}
		if opts.after != nil {
			opts.after()
		}
	}()
	return run, nil
}

// abort releases a run that never started.
func (run *traceRun) abort() {
	run.cancel()
	if run.sess != nil {
		run.sess.end(newTraceWriter(run.sess.store.limits, nil, nil), false, false, errors.New("start failed"))
		run.sess.store.discard(run.sess)
	}
}

// inlineResponse is the legacy answer: every step in one response.
func (run *traceRun) inlineResponse(lang string) *traceResponse {
	resp := &traceResponse{Available: true, Frames: run.writer.inline}
	if resp.Frames == nil {
		resp.Frames = []traceFrame{}
	}
	resp.Truncated = run.writer.truncated
	resp.Completed = run.runErr == nil
	resp.Stdout, resp.StdoutTruncated = run.stdout.snapshot()
	if len(resp.Frames) == 0 {
		resp.Message = tr(lang, "مفيش سطور اتنفذت نقدر نعرضها.", "No executed lines were available to show.")
	}
	return resp
}

// sessionResponse points the browser at the recording on disk.
func (run *traceRun) sessionResponse() *traceResponse {
	view := run.sess.view()
	resp := &traceResponse{Available: true, Frames: []traceFrame{}, Session: &view}
	resp.Truncated = view.Truncated
	resp.Completed = view.ProgramCompleted
	resp.Stdout, resp.StdoutTruncated = view.Stdout, view.StdoutTruncated
	return resp
}

// result waits for the run when its steps fit inline, or answers with the
// session as soon as they no longer do (the recording goes on).
func (run *traceRun) result(ctx context.Context, lang string) (*traceResponse, error) {
	select {
	case <-run.writer.spilledCh:
		return run.sessionResponse(), nil
	case <-run.done:
	case <-ctx.Done():
		if run.sess != nil {
			run.sess.store.remove(run.sess, traceCancelled)
		} else {
			run.cancel()
		}
		<-run.done
		return nil, ctx.Err()
	}
	return run.finished(lang), nil
}

// finished is the answer of a run that ended: inline (and the session
// discarded) when everything fit, otherwise the session.
func (run *traceRun) finished(lang string) *traceResponse {
	if run.writer.spilled {
		return run.sessionResponse()
	}
	if run.sess != nil {
		run.sess.store.discard(run.sess)
	}
	return run.inlineResponse(lang)
}
