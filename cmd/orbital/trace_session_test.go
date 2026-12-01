package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"orbital/colony/levels"
)

func testTraceStore(t *testing.T, change func(*traceLimits)) *traceStore {
	t.Helper()
	limits := defaultTraceLimits()
	limits.InlineFrames, limits.InlineBytes = 20, 4<<10
	limits.ChunkFrames = 50
	if change != nil {
		change(&limits)
	}
	st, err := newTraceStore(limits)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.close)
	return st
}

// syntheticTrace is n recorder lines: main loops over a helper call.
func syntheticTrace(n int) string {
	var b strings.Builder
	b.WriteString(`{"file":"main.go","line":3,"func":"main","depth":0,"event":"call","goroutine":1,"variables":[]}` + "\n")
	for i := 0; len(strings.Split(b.String(), "\n"))-1 < n; i++ {
		fmt.Fprintf(&b, `{"file":"main.go","line":4,"func":"main","depth":0,"event":"line","goroutine":1,"variables":[{"name":"i","value":"%d"},{"name":"total","value":"%d"}]}`+"\n", i, i*2)
		fmt.Fprintf(&b, `{"file":"main.go","line":9,"func":"add","depth":1,"event":"call","goroutine":1,"variables":[{"name":"n","value":"%d"}]}`+"\n", i)
		fmt.Fprintf(&b, `{"file":"main.go","line":10,"func":"add","depth":1,"event":"line","goroutine":1,"variables":[{"name":"n","value":"%d"}]}`+"\n", i)
		fmt.Fprintf(&b, `{"file":"main.go","line":10,"func":"add","depth":1,"event":"return","goroutine":1,"variables":[{"name":"n","value":"%d"}],"returns":[{"name":"","value":"%d"}]}`+"\n", i, i+1)
	}
	lines := strings.SplitAfter(b.String(), "\n")
	return strings.Join(lines[:n], "")
}

func recordSynthetic(t *testing.T, st *traceStore, owner, trace string) (*traceSession, *traceWriter, error) {
	t.Helper()
	sess, err := st.begin(owner)
	if err != nil {
		t.Fatal(err)
	}
	w := newTraceWriter(st.limits, sess, nil)
	werr := w.consume(strings.NewReader(trace))
	sess.end(w, true, false, werr)
	return sess, w, werr
}

func allChunkFrames(t *testing.T, sess *traceSession) []traceFrame {
	t.Helper()
	chunks, _, _ := sess.snapshotChunks()
	var all []traceFrame
	for _, c := range chunks {
		frames, start, err := sess.readTraceChunk(c.Number)
		if err != nil {
			t.Fatal(err)
		}
		if start != int64(len(all)) {
			t.Fatalf("chunk %d starts at %d, want %d", c.Number, start, len(all))
		}
		all = append(all, frames...)
	}
	return all
}

func TestTraceChunksKeepEveryStepAndRebuildState(t *testing.T) {
	st := testTraceStore(t, nil)
	trace := syntheticTrace(1003)
	sess, w, err := recordSynthetic(t, st, "a|default", trace)
	if err != nil || !w.spilled {
		t.Fatalf("err=%v spilled=%v", err, w.spilled)
	}
	view := sess.view()
	if view.State != traceCompleted || view.Total != 1003 || view.Chunks != 21 {
		t.Fatalf("view = %+v", view)
	}
	frames := allChunkFrames(t, sess)
	var want []traceFrame
	for _, line := range strings.Split(strings.TrimSpace(trace), "\n") {
		f, _ := decodeTraceFrame([]byte(line))
		f.Sim = 0
		want = append(want, f)
	}
	if !reflect.DeepEqual(frames, want) {
		t.Fatalf("decoded frames differ from the recording (first %+v vs %+v)", frames[1], want[1])
	}
	// every checkpoint equals the state replayed from the first step
	state := newTraceDebugState()
	chunks, _, _ := sess.snapshotChunks()
	for _, c := range chunks {
		cp := readCheckpoint(t, sess, c.Number)
		replayed, _ := json.Marshal(cloneState(t, state).checkpoint())
		if string(replayed) != string(cp) {
			t.Fatalf("chunk %d checkpoint\n got %s\nwant %s", c.Number, cp, replayed)
		}
		for i := c.Start; i < c.Start+int64(c.Count); i++ {
			state.apply(&frames[i], i)
		}
	}
}

func cloneState(t *testing.T, s *traceDebugState) *traceDebugState {
	t.Helper()
	data, _ := json.Marshal(s.checkpoint())
	out := newTraceDebugState()
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatal(err)
	}
	for file, lines := range out.Visited {
		out.visited[file] = map[int]bool{}
		for _, l := range lines {
			out.visited[file][l] = true
		}
	}
	return out
}

func readCheckpoint(t *testing.T, sess *traceSession, n int) json.RawMessage {
	t.Helper()
	data := readChunkJSON(t, sess, n)
	var chunk struct {
		CP json.RawMessage `json:"cp"`
	}
	if err := json.Unmarshal(data, &chunk); err != nil {
		t.Fatal(err)
	}
	return chunk.CP
}

func readChunkJSON(t *testing.T, sess *traceSession, n int) []byte {
	t.Helper()
	file, err := os.Open(sess.chunkPath(n))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zr, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTraceSmallRecordingStaysInlineAndLeavesNothing(t *testing.T) {
	st := testTraceStore(t, nil)
	sess, w, _ := recordSynthetic(t, st, "a|default", syntheticTrace(10))
	if w.spilled || len(w.inline) != 10 {
		t.Fatalf("spilled=%v inline=%d", w.spilled, len(w.inline))
	}
	st.discard(sess)
	if st.get(sess.id, "a|default") != nil || st.used != 0 {
		t.Fatalf("discarded session still there (used %d)", st.used)
	}
}

func TestTraceStepLimitKeepsRecordedSteps(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.MaxSteps = 120 })
	sess, _, err := recordSynthetic(t, st, "a|default", syntheticTrace(500))
	view := sess.view()
	if err != errTraceStop || view.State != traceTruncated || view.Reason != "steps" || view.Total != 120 {
		t.Fatalf("err=%v view=%+v", err, view)
	}
	if got := len(allChunkFrames(t, sess)); got != 120 {
		t.Fatalf("kept %d steps, want 120", got)
	}
}

func TestTraceSizeLimitStopsWithReason(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.MaxSessionBytes = 1500 })
	sess, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(2000))
	view := sess.view()
	if view.State != traceTruncated || view.Reason != "size" || view.Total == 0 || view.Total >= 2000 {
		t.Fatalf("view = %+v", view)
	}
}

func TestTraceChunkByteLimitAndOversizedFrame(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.ChunkRawBytes = 2 << 10; l.ChunkFrames = 1000 })
	huge := strings.Repeat("x", 4000)
	trace := syntheticTrace(60) + `{"file":"main.go","line":5,"func":"main","depth":0,"event":"line","goroutine":1,"variables":[{"name":"s","value":"` + huge + `"}]}` + "\n" + syntheticTrace(30)
	sess, _, _ := recordSynthetic(t, st, "a|default", trace)
	chunks, _, _ := sess.snapshotChunks()
	oversized := false
	for _, c := range chunks {
		if c.Raw > 2<<10 {
			if c.Count != 1 {
				t.Fatalf("chunk %d is %d bytes with %d frames", c.Number, c.Raw, c.Count)
			}
			oversized = true
		}
	}
	if !oversized || len(allChunkFrames(t, sess)) != 91 {
		t.Fatalf("oversized frame lost or not alone (chunks %d)", len(chunks))
	}
}

func TestTraceSeekUsesIndexAndReportsPending(t *testing.T) {
	st := testTraceStore(t, nil)
	sess, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(400))
	got, err := sess.seek(traceSeekRequest{From: 100, Kind: "break", Breaks: []string{"main.go:9"}})
	if err != nil || got.Status != "found" || got.Index <= 100 {
		t.Fatalf("seek break = %+v %v", got, err)
	}
	frames := allChunkFrames(t, sess)
	if f := frames[got.Index]; f.Line != 9 {
		t.Fatalf("break landed on %+v", f)
	}
	over, _ := sess.seek(traceSeekRequest{From: 1, Kind: "over", Goroutine: 1, Depth: 0})
	if frames[over.Index].Depth != 0 || frames[over.Index].Line != 4 {
		t.Fatalf("over landed on %+v", frames[over.Index])
	}
	none, _ := sess.seek(traceSeekRequest{From: 0, Kind: "break", Breaks: []string{"main.go:99"}})
	if none.Status != "end" || none.Index != 399 {
		t.Fatalf("missing break = %+v", none)
	}
	sess.mu.Lock()
	sess.state = traceRecording
	sess.mu.Unlock()
	if pending, _ := sess.seek(traceSeekRequest{From: 0, Kind: "break", Breaks: []string{"main.go:99"}}); pending.Status != "pending" {
		t.Fatalf("while recording = %+v", pending)
	}
}

func TestTraceHistoryListsChangesInCurrentCall(t *testing.T) {
	st := testTraceStore(t, nil)
	sess, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(400))
	frames := allChunkFrames(t, sess)
	at := int64(len(frames) - 1)
	for frames[at].Func != "main" || frames[at].Event != "line" {
		at--
	}
	entries, _, err := sess.history(at, "i", 200, 300)
	if err != nil || len(entries) < 50 || entries[0].Value != "0" || entries[len(entries)-1].Index > at {
		t.Fatalf("history = %d entries %v, err %v", len(entries), entries[:min(3, len(entries))], err)
	}
}

func TestTraceNewRunReplacesOwnersSessionAndExpires(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.Inactivity = 50 * time.Millisecond })
	first, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(100))
	second, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(100))
	if st.get(first.id, "a|default") != nil {
		t.Fatal("a new run did not delete the previous recording")
	}
	if st.get(second.id, "b|default") != nil {
		t.Fatal("another player could read the session")
	}
	time.Sleep(120 * time.Millisecond)
	st.sweep()
	if st.get(second.id, "a|default") != nil || second.view().State != traceExpired {
		t.Fatalf("idle session not expired: %+v", second.view())
	}
}

func TestTraceStorageEvictsIdleNeverActive(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.EvictIdle = 0; l.MinFreeBytes = 0 })
	idle, _, _ := recordSynthetic(t, st, "a|default", syntheticTrace(400))
	st.mu.Lock()
	st.limits.MaxGlobalBytes = st.used + 200
	st.mu.Unlock()
	idle.mu.Lock()
	idle.lastSeen = time.Now().Add(-time.Hour)
	idle.mu.Unlock()
	// a second player's recording needs room: the idle one goes
	active, _, _ := recordSynthetic(t, st, "b|default", syntheticTrace(400))
	if st.get(idle.id, "a|default") != nil {
		t.Fatal("idle finished session was not evicted")
	}
	if v := active.view(); v.Total == 0 {
		t.Fatalf("new recording got no room: %+v", v)
	}
	// now nothing is idle: a third recording is cut for storage instead
	st.mu.Lock()
	st.limits.EvictIdle = time.Hour
	st.limits.MaxGlobalBytes = st.used + 200
	st.mu.Unlock()
	third, _, _ := recordSynthetic(t, st, "c|default", syntheticTrace(400))
	if st.get(active.id, "b|default") == nil {
		t.Fatal("an active session was evicted")
	}
	if v := third.view(); v.State != traceTruncated || v.Reason != "storage" {
		t.Fatalf("third = %+v", v)
	}
}

func TestTraceBusyFallsBackToLimitedDebugger(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.MaxRecordings = 1 })
	hold, err := st.begin("a|default")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.begin("b|default"); err != errTraceBusy {
		t.Fatalf("second recording err = %v, want busy", err)
	}
	hold.end(newTraceWriter(st.limits, nil, nil), true, false, nil)
	next, err := st.begin("b|default")
	if err != nil {
		t.Fatalf("slot not released: %v", err)
	}
	next.end(newTraceWriter(st.limits, nil, nil), true, false, nil)
}

func TestTraceSessionAPIOwnershipAndRateLimit(t *testing.T) {
	st := testTraceStore(t, func(l *traceLimits) { l.RateBurst = 3; l.RatePerSecond = 0.001 })
	sess, _, _ := recordSynthetic(t, st, "local|default", syntheticTrace(200))
	s := &server{run: &runner{traces: st}}
	mux := http.NewServeMux()
	s.registerTraceSessions(mux)
	call := func(method, path, profile string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("X-Orbital-Profile", profile)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if got := call("GET", "/api/trace/s/"+sess.id, "other"); got.Code != http.StatusGone {
		t.Fatalf("foreign profile got %d", got.Code)
	}
	if got := call("GET", "/api/trace/s/"+sess.id+"?from=0", "default"); got.Code != 200 || !strings.Contains(got.Body.String(), `"state":"completed"`) {
		t.Fatalf("meta = %d %s", got.Code, got.Body)
	}
	if got := call("GET", "/api/trace/s/"+sess.id+"/c/0", "default"); got.Code != 200 || got.Header().Get("X-Trace-Sha256") == "" {
		t.Fatalf("chunk = %d", got.Code)
	}
	call("GET", "/api/trace/s/"+sess.id, "default")
	if got := call("GET", "/api/trace/s/"+sess.id, "default"); got.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit not applied: %d", got.Code)
	}
	if got := call("POST", "/api/trace/s/"+sess.id+"/beat", "default"); got.Code != 200 {
		t.Fatalf("heartbeat must not be rate limited: %d", got.Code)
	}
	call("DELETE", "/api/trace/s/"+sess.id, "default")
	if got := call("POST", "/api/trace/s/"+sess.id+"/beat", "default"); got.Code != http.StatusGone {
		t.Fatalf("deleted session answered %d", got.Code)
	}
}

// The case that started this: 7! routes are planned before the drone moves,
// so the breakpoint on the harvest loop is far past the old 2000-step cap.
func TestTraceRecordsWholeShortestRouteProgram(t *testing.T) {
	if testing.Short() {
		t.Skip("records a large program")
	}
	r := testRunner(t)
	r.traces = testTraceStore(t, func(l *traceLimits) {
		l.InlineFrames, l.InlineBytes, l.ChunkFrames = traceFrameLimit, traceByteLimit, 1000
	})
	code := `package main

import (
	"math"
	"orbital/colony"
	"slices"
)

type Spot struct{ X, Y int }

func (s Spot) dist(o Spot) int { return abs(s.X-o.X) + abs(s.Y-o.Y) }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func main() {
	x, y := colony.Position()
	nav := Spot{x, y}
	best := math.MaxInt
	var bestPath []colony.Point
	permutations(nav, nil, colony.Targets(), &best, &bestPath)
	for _, target := range bestPath {
		colony.Harvest()
		_ = target
	}
}

func permutations(start Spot, path, remaining []colony.Point, best *int, bestPath *[]colony.Point) {
	if len(remaining) == 0 {
		cost, cur := 0, start
		for _, p := range path {
			cost += cur.dist(Spot(p))
			cur = Spot(p)
		}
		if cost < *best {
			*best = cost
			*bestPath = append([]colony.Point(nil), path...)
		}
		return
	}
	for i := range remaining {
		permutations(start, append(path, remaining[i]), slices.Concat(remaining[:i], remaining[i+1:]), best, bestPath)
	}
}
`
	loop := sourceLine(code, "for _, target := range bestPath")
	ctx := withTraceOwner(context.Background(), "local|default")
	resp, err := r.Trace(ctx, levels.Get("7-3-shortest-route"), code, nil)
	if err != nil || resp.Session == nil {
		t.Fatalf("expected a session, got %+v err %v", resp, err)
	}
	sess := r.traces.get(resp.Session.ID, "local|default")
	select {
	case <-sess.done:
	case <-time.After(60 * time.Second):
		t.Fatal("recording did not finish")
	}
	view := sess.view()
	if view.State != traceCompleted || view.Total < 100_000 {
		t.Fatalf("view = %+v", view)
	}
	hit, err := sess.seek(traceSeekRequest{From: 0, Kind: "break", Breaks: []string{fmt.Sprintf("main.go:%d", loop)}})
	if err != nil || hit.Status != "found" {
		t.Fatalf("breakpoint on the harvest loop: %+v %v", hit, err)
	}
	t.Logf("steps=%d chunks=%d disk=%dKB first hit=%d", view.Total, view.Chunks, sess.bytes>>10, hit.Index)
}

// TestTraceWriteBrowserFixture records a small program with recursion and a
// goroutine into small chunks and writes it where web/trace-decode.test.js
// checks that the browser decodes the chunks and rebuilds the same state
// from each checkpoint. Regenerate with ORBITAL_UPDATE_FIXTURES=1.
func TestTraceWriteBrowserFixture(t *testing.T) {
	if os.Getenv("ORBITAL_UPDATE_FIXTURES") != "1" {
		t.Skip("set ORBITAL_UPDATE_FIXTURES=1 to regenerate testdata/trace-fixture.json")
	}
	r := testRunner(t)
	r.traces = testTraceStore(t, func(l *traceLimits) { l.ChunkFrames = 37; l.InlineFrames = 5 })
	code := `package main

import (
	"fmt"
	"sync"
)

type pair struct{ a, b int }

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

func main() {
	var wg sync.WaitGroup
	total := 0
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			total += i
		}
	}()
	wg.Wait()
	p := pair{1, 2}
	for i := 0; i < 4; i++ {
		p.a += fib(i)
		fmt.Println(p, total)
	}
}
`
	resp, err := r.Trace(withTraceOwner(context.Background(), "local|default"), &levels.Level{ID: "trace-fixture"}, code, nil)
	if err != nil || resp.Session == nil {
		t.Fatalf("no session: %+v %v", resp, err)
	}
	sess := r.traces.get(resp.Session.ID, "local|default")
	<-sess.done
	chunks, _, _ := sess.snapshotChunks()
	var raw []json.RawMessage
	for _, c := range chunks {
		raw = append(raw, readChunkJSON(t, sess, c.Number))
	}
	// the server's answers, which the browser's copy must repeat
	frames := allChunkFrames(t, sess)
	var breaks []string
	seenKey := map[string]bool{}
	for i := range frames {
		key := traceFile(&frames[i]) + ":" + strconv.Itoa(frames[i].Line)
		if !seenKey[key] {
			seenKey[key] = true
			if len(seenKey)%3 == 0 {
				breaks = append(breaks, key)
			}
		}
	}
	type seekCase struct {
		Req  traceSeekRequest  `json:"req"`
		Resp traceSeekResponse `json:"resp"`
	}
	type historyCase struct {
		Index   int64               `json:"index"`
		Name    string              `json:"name"`
		Entries []traceHistoryEntry `json:"entries"`
		Partial bool                `json:"partial"`
	}
	var seeks []seekCase
	var histories []historyCase
	for i := range frames {
		f := &frames[i]
		for _, kind := range []string{"into", "over", "out", "break"} {
			req := traceSeekRequest{From: int64(i), Kind: kind, Breaks: breaks, Goroutine: traceGoroutine(f), Depth: f.Depth}
			resp, err := sess.seek(req)
			if err != nil {
				t.Fatal(err)
			}
			seeks = append(seeks, seekCase{req, resp})
		}
		for _, v := range f.Variables {
			entries, partial, err := sess.history(int64(i), v.Name, 200, 300)
			if err != nil {
				t.Fatal(err)
			}
			histories = append(histories, historyCase{int64(i), v.Name, entries, partial})
		}
	}
	data, err := json.MarshalIndent(map[string]any{"frames": frames, "chunks": raw, "index": chunks, "seeks": seeks, "histories": histories}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("testdata/trace-fixture.json", append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A Run of a large program answers with the twin's session right away (the
// debugger opens on the run) and confirms when the twin ends that its steps
// match the scored run, so the map can follow them.
func TestTraceRunDetachesLargeSyncedTwin(t *testing.T) {
	if testing.Short() {
		t.Skip("records a large program")
	}
	r := testRunner(t)
	r.traces = testTraceStore(t, func(l *traceLimits) {
		l.InlineFrames, l.InlineBytes, l.ChunkFrames = traceFrameLimit, traceByteLimit, 1000
	})
	code := `package main

import "orbital/colony"

func spin(n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += i % 7
	}
	return total
}

func main() {
	_ = spin(60000)
	for range colony.Targets() {
		colony.Harvest()
	}
}
`
	ctx := withTraceOwner(context.Background(), "local|default")
	resp, err := r.Run(ctx, levels.Get("7-3-shortest-route"), code)
	if err != nil || resp.Trace == nil || resp.Trace.Session == nil || !resp.Trace.Synced {
		t.Fatalf("expected a synced session, got %+v err %v", resp.Trace, err)
	}
	sess := r.traces.get(resp.Trace.Session.ID, "local|default")
	select {
	case <-sess.done:
	case <-time.After(60 * time.Second):
		t.Fatal("twin did not finish")
	}
	deadline := time.Now().Add(10 * time.Second)
	for sess.view().Sync == "pending" && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if v := sess.view(); v.Sync != "ok" || v.State != traceCompleted {
		t.Fatalf("view = %+v", v)
	}
	frames := allChunkFrames(t, sess)
	if last := frames[len(frames)-1]; last.Events == 0 {
		t.Fatalf("steps are not linked to map events: %+v", last)
	}
}
