package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

// Trace session API (docs/DEBUGGER_TRACE.md). Every call names a session
// the caller owns; anything else answers 410 "expired" so the browser shows
// one clear message whatever happened to it.

func (s *server) registerTraceSessions(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/trace/s/{id}", s.traceSessionMeta)
	mux.HandleFunc("GET /api/trace/s/{id}/c/{n}", s.traceSessionChunk)
	mux.HandleFunc("POST /api/trace/s/{id}/seek", s.traceSessionSeek)
	mux.HandleFunc("POST /api/trace/s/{id}/ticks", s.traceSessionTicks)
	mux.HandleFunc("POST /api/trace/s/{id}/history", s.traceSessionHistory)
	mux.HandleFunc("POST /api/trace/s/{id}/beat", s.traceSessionBeat)
	mux.HandleFunc("DELETE /api/trace/s/{id}", s.traceSessionDelete)
}

// requestTraceOwner is the account (or this computer) and profile.
func requestTraceOwner(r *http.Request) string {
	account := "local"
	if acc := requestAccount(r); acc != nil {
		account = acc.ID
	}
	return account + "|" + requestProfile(r)
}

func (s *server) traceSession(w http.ResponseWriter, r *http.Request, limited bool) *traceSession {
	sess := s.run.traces.get(r.PathValue("id"), requestTraceOwner(r))
	if sess == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusGone)
		w.Write([]byte(`{"state":"expired"}` + "\n"))
		return nil
	}
	if limited && !sess.allow() {
		w.Header().Set("Retry-After", "1")
		requestError(w, r, "too many debugger requests", http.StatusTooManyRequests)
		return nil
	}
	return sess
}

type traceMetaResponse struct {
	traceSessionView
	Index []traceChunkMeta `json:"index"` // chunks from ?from on
	From  int              `json:"from"`
	Depth [][2]int64       `json:"depth"` // [step, max depth] across the whole trace
}

// traceSessionMeta: GET ?from=N[&wait=1] — the session and its chunks from
// N on. With wait=1 a session still recording, or still being checked
// against the scored run, answers when something changes (or after 15s).
func (s *server) traceSessionMeta(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, true)
	if sess == nil {
		return
	}
	from, _ := strconv.Atoi(r.URL.Query().Get("from"))
	from = max(0, from)
	if r.URL.Query().Get("wait") == "1" {
		sess.mu.Lock()
		waiting := len(sess.chunks) <= from && (sess.state == traceRecording || sess.sync == "pending")
		changed := sess.changed
		sess.mu.Unlock()
		if waiting {
			select {
			case <-changed:
				// gather what the next half second records into one answer
				select {
				case <-time.After(500 * time.Millisecond):
				case <-r.Context().Done():
					return
				}
			case <-time.After(15 * time.Second):
			case <-r.Context().Done():
				return
			}
		}
	}
	view := sess.view()
	sess.mu.Lock()
	resp := traceMetaResponse{traceSessionView: view, From: from, Depth: traceDepthProfile(sess.chunks, 1000)}
	if from < len(sess.chunks) {
		resp.Index = append([]traceChunkMeta(nil), sess.chunks[from:]...)
	}
	sess.mu.Unlock()
	if resp.Index == nil {
		resp.Index = []traceChunkMeta{}
	}
	writeJSON(w, resp)
}

// traceDepthProfile folds every chunk's depth samples into at most n points.
func traceDepthProfile(chunks []traceChunkMeta, n int) [][2]int64 {
	var points [][2]int64
	for _, c := range chunks {
		for j, d := range c.depths {
			step := c.Start + int64(j)*int64(c.Count)/int64(max(1, len(c.depths)))
			points = append(points, [2]int64{step, int64(d)})
		}
	}
	if len(points) <= n {
		return points
	}
	out := make([][2]int64, 0, n)
	for b := 0; b < n; b++ {
		lo, hi := b*len(points)/n, (b+1)*len(points)/n
		if lo >= hi {
			continue
		}
		p := points[lo]
		for _, q := range points[lo+1 : hi] {
			p[1] = max(p[1], q[1])
		}
		out = append(out, p)
	}
	return out
}

func (sess *traceSession) chunkMeta(n int) (traceChunkMeta, bool) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if n < 0 || n >= len(sess.chunks) {
		return traceChunkMeta{}, false
	}
	return sess.chunks[n], true
}

func (sess *traceSession) chunkPath(n int) string {
	return filepath.Join(sess.dir, fmt.Sprintf("c%06d.gz", n))
}

// traceSessionChunk: the gzip bytes of chunk n as stored (the browser's
// worker decompresses and checks the sha256); ?plain=1 decompresses here
// for browsers without DecompressionStream.
func (s *server) traceSessionChunk(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, true)
	if sess == nil {
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	meta, ok := sess.chunkMeta(n)
	if err != nil || !ok {
		requestError(w, r, "no such chunk", http.StatusNotFound)
		return
	}
	if !s.run.traces.acquireRead(r) {
		return
	}
	defer s.run.traces.releaseRead()
	file, err := os.Open(sess.chunkPath(n))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusGone)
		w.Write([]byte(`{"state":"expired"}` + "\n"))
		return
	}
	defer file.Close()
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Trace-Sha256", meta.Sha256)
	h.Set("X-Trace-Raw", strconv.Itoa(meta.Raw))
	if r.URL.Query().Get("plain") == "1" {
		zr, err := gzip.NewReader(file)
		if err != nil {
			requestError(w, r, "broken chunk", http.StatusInternalServerError)
			return
		}
		h.Set("Content-Type", "application/json")
		io.Copy(w, zr)
		return
	}
	h.Set("Content-Type", "application/gzip")
	h.Set("Content-Length", strconv.Itoa(meta.Bytes))
	io.Copy(w, file)
}

// acquireRead bounds chunk reads server-wide; requests wait their turn
// (backpressure) until the client gives up.
func (st *traceStore) acquireRead(r *http.Request) bool {
	select {
	case st.readSem <- struct{}{}:
		return true
	case <-r.Context().Done():
		return false
	}
}

func (st *traceStore) releaseRead() { <-st.readSem }

// ---- decoding (server side searches) ----

type traceChunkFile struct {
	Start   int64             `json:"start"`
	Count   int               `json:"count"`
	Strings []string          `json:"s"`
	Frames  []json.RawMessage `json:"f"`
}

// readTraceChunk decodes a stored chunk back into frames.
func (sess *traceSession) readTraceChunk(n int) ([]traceFrame, int64, error) {
	file, err := os.Open(sess.chunkPath(n))
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	zr, err := gzip.NewReader(file)
	if err != nil {
		return nil, 0, err
	}
	var chunk traceChunkFile
	if err := json.NewDecoder(zr).Decode(&chunk); err != nil {
		return nil, 0, err
	}
	return decodeTraceChunkFrames(&chunk)
}

var traceEventNames = []string{"line", "call", "return"}

func decodeTraceChunkFrames(chunk *traceChunkFile) ([]traceFrame, int64, error) {
	str := func(i int) string {
		if i >= 0 && i < len(chunk.Strings) {
			return chunk.Strings[i]
		}
		return ""
	}
	last := map[[2]int][]traceVariable{}
	frames := make([]traceFrame, 0, len(chunk.Frames))
	for _, raw := range chunk.Frames {
		var parts []json.RawMessage
		if err := json.Unmarshal(raw, &parts); err != nil || len(parts) < 10 {
			return nil, 0, fmt.Errorf("bad frame")
		}
		var nums [9]int64
		for i := range nums {
			json.Unmarshal(parts[i], &nums[i])
		}
		f := traceFrame{Line: int(nums[0]), File: str(int(nums[1])), Func: str(int(nums[2])), Depth: int(nums[3]),
			Goroutine: int(nums[5]), Stdout: nums[6], Events: int(nums[7]), Truncated: nums[8]&1 != 0}
		if int(nums[4]) < len(traceEventNames) {
			f.Event = traceEventNames[nums[4]]
		}
		key := [2]int{int(nums[5]), f.Depth}
		f.Variables = decodeTraceVars(parts[9], last[key], str)
		last[key] = f.Variables
		if len(parts) > 10 {
			f.Returns = decodeTraceVars(parts[10], nil, str)
		}
		frames = append(frames, f)
	}
	return frames, chunk.Start, nil
}

func decodeTraceVars(raw json.RawMessage, prev []traceVariable, str func(int) string) []traceVariable {
	var full []int
	if json.Unmarshal(raw, &full) == nil {
		vars := make([]traceVariable, 0, len(full)/2)
		for i := 0; i+1 < len(full); i += 2 {
			vars = append(vars, traceVariable{Name: str(full[i]), Formatted: str(full[i+1])})
		}
		return vars
	}
	var delta struct {
		K int   `json:"k"`
		C []int `json:"c"`
	}
	if json.Unmarshal(raw, &delta) != nil {
		return nil
	}
	vars := make([]traceVariable, delta.K)
	copy(vars, prev)
	for i := 0; i+2 < len(delta.C); i += 3 {
		if pos := delta.C[i]; pos >= 0 && pos < len(vars) {
			vars[pos] = traceVariable{Name: str(delta.C[i+1]), Formatted: str(delta.C[i+2])}
		}
	}
	return vars
}

// ---- seek ----

type traceSeekRequest struct {
	From      int64    `json:"from"`
	Kind      string   `json:"kind"` // into, over, out, break
	Breaks    []string `json:"breaks"`
	Goroutine int      `json:"goroutine"`
	Depth     int      `json:"depth"`
}

type traceSeekResponse struct {
	Index  int64  `json:"index"`
	Status string `json:"status"` // found, end (no further match: last step), pending (may not be recorded yet)
	State  string `json:"state"`
	Total  int64  `json:"total"`
}

func (s *server) traceSessionSeek(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, true)
	if sess == nil {
		return
	}
	var req traceSeekRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil || len(req.Breaks) > 512 {
		requestError(w, r, "bad request", http.StatusBadRequest)
		return
	}
	if !s.run.traces.acquireRead(r) {
		return
	}
	defer s.run.traces.releaseRead()
	resp, err := sess.seek(req)
	if err != nil {
		requestError(w, r, "debugger read failed", http.StatusInternalServerError)
		return
	}
	writeJSON(w, resp)
}

func (sess *traceSession) snapshotChunks() ([]traceChunkMeta, string, int64) {
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return append([]traceChunkMeta(nil), sess.chunks...), sess.state, sess.total
}

// seek finds the next step of the requested kind after req.From, using the
// index to skip chunks that cannot match.
func (sess *traceSession) seek(req traceSeekRequest) (traceSeekResponse, error) {
	chunks, state, total := sess.snapshotChunks()
	notFound := func() traceSeekResponse {
		if state == traceRecording {
			return traceSeekResponse{Index: -1, Status: "pending", State: state, Total: total}
		}
		return traceSeekResponse{Index: max(0, total-1), Status: "end", State: state, Total: total}
	}
	keys := map[string]bool{}
	for _, k := range req.Breaks {
		keys[k] = true
	}
	if req.Goroutine == 0 {
		req.Goroutine = 1
	}
	match := func(f *traceFrame) bool {
		switch req.Kind {
		case "into":
			return true
		case "break":
			return keys[traceFile(f)+":"+strconv.Itoa(f.Line)]
		case "over":
			return traceGoroutine(f) == req.Goroutine && f.Depth <= req.Depth
		case "out":
			return traceGoroutine(f) == req.Goroutine && f.Depth < req.Depth
		}
		return false
	}
	start := sort.Search(len(chunks), func(i int) bool { return chunks[i].Start+int64(chunks[i].Count) > req.From+1 })
	for i := start; i < len(chunks); i++ {
		c := chunks[i]
		inside := c.Start <= req.From+1
		if !inside {
			switch req.Kind {
			case "into":
				return traceSeekResponse{Index: c.Start, Status: "found", State: state, Total: total}, nil
			case "break":
				best := int64(-1)
				for k := range keys {
					if at, ok := c.Lines[k]; ok && (best < 0 || at < best) {
						best = at
					}
				}
				if best >= 0 {
					return traceSeekResponse{Index: best, Status: "found", State: state, Total: total}, nil
				}
				continue
			case "over", "out":
				d, ok := c.MinDepth[req.Goroutine]
				if !ok || (req.Kind == "over" && d > req.Depth) || (req.Kind == "out" && d >= req.Depth) {
					continue
				}
			}
		}
		frames, first, err := sess.readTraceChunk(c.Number)
		if err != nil {
			return traceSeekResponse{}, err
		}
		for j := range frames {
			if idx := first + int64(j); idx > req.From && match(&frames[j]) {
				return traceSeekResponse{Index: idx, Status: "found", State: state, Total: total}, nil
			}
		}
	}
	return notFound(), nil
}

// ---- ticks: where breakpoints hit, for the timeline ----

func (s *server) traceSessionTicks(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, true)
	if sess == nil {
		return
	}
	var req struct {
		Breaks []string `json:"breaks"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil || len(req.Breaks) > 512 {
		requestError(w, r, "bad request", http.StatusBadRequest)
		return
	}
	chunks, _, total := sess.snapshotChunks()
	ticks := []int64{}
	for _, c := range chunks {
		for _, k := range req.Breaks {
			if at, ok := c.Lines[k]; ok {
				ticks = append(ticks, at)
			}
		}
	}
	sort.Slice(ticks, func(i, j int) bool { return ticks[i] < ticks[j] })
	if len(ticks) > 2000 { // one per timeline pixel is plenty
		thin := ticks[:0]
		lastBucket := int64(-1)
		for _, t := range ticks {
			if b := t * 2000 / max(1, total); b != lastBucket {
				thin = append(thin, t)
				lastBucket = b
			}
		}
		ticks = thin
	}
	writeJSON(w, map[string]any{"ticks": ticks, "total": total})
}

// ---- variable history ----

type traceHistoryEntry struct {
	Index int64  `json:"index"`
	Value string `json:"value"`
}

// traceSessionHistory: the values one local had in the current call, oldest
// first, each with the step it took that value.
func (s *server) traceSessionHistory(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, true)
	if sess == nil {
		return
	}
	var req struct {
		Index int64  `json:"index"`
		Name  string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		requestError(w, r, "bad request", http.StatusBadRequest)
		return
	}
	if !s.run.traces.acquireRead(r) {
		return
	}
	defer s.run.traces.releaseRead()
	entries, partial, err := sess.history(req.Index, req.Name, 200, 300)
	if err != nil {
		requestError(w, r, "debugger read failed", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"entries": entries, "partial": partial})
}

// history walks back from index to the start of the current call.
func (sess *traceSession) history(index int64, name string, maxEntries, maxChunks int) ([]traceHistoryEntry, bool, error) {
	chunks, _, _ := sess.snapshotChunks()
	at := sort.Search(len(chunks), func(i int) bool { return chunks[i].Start+int64(chunks[i].Count) > index })
	if at >= len(chunks) {
		return []traceHistoryEntry{}, false, nil
	}
	var current *traceFrame
	var newestFirst []traceHistoryEntry
	pending := "" // value seen at the newer step
	pendingAt := int64(-1)
	for i := at; i >= 0 && at-i < maxChunks; i-- {
		frames, first, err := sess.readTraceChunk(chunks[i].Number)
		if err != nil {
			return nil, false, err
		}
		j := len(frames) - 1
		if i == at {
			j = int(index - first)
			if j < 0 || j >= len(frames) {
				return []traceHistoryEntry{}, false, nil
			}
			f := frames[j]
			current = &f
		}
		for ; j >= 0; j-- {
			f := &frames[j]
			if traceGoroutine(f) != traceGoroutine(current) || f.Func != current.Func || f.Depth != current.Depth || traceFile(f) != traceFile(current) {
				continue
			}
			value, has := "", false
			for _, v := range f.Variables {
				if v.Name == name {
					value, has = v.Formatted, true
				}
			}
			if has {
				if pendingAt >= 0 && value != pending {
					newestFirst = append(newestFirst, traceHistoryEntry{Index: pendingAt, Value: pending})
				}
				pending, pendingAt = value, first+int64(j)
			}
			if f.Event == "call" || len(newestFirst) >= maxEntries {
				return traceHistoryOldestFirst(newestFirst, pending, pendingAt), len(newestFirst) >= maxEntries, nil
			}
		}
	}
	return traceHistoryOldestFirst(newestFirst, pending, pendingAt), at >= maxChunks, nil
}

func traceHistoryOldestFirst(newestFirst []traceHistoryEntry, pending string, pendingAt int64) []traceHistoryEntry {
	if pendingAt >= 0 {
		newestFirst = append(newestFirst, traceHistoryEntry{Index: pendingAt, Value: pending})
	}
	out := make([]traceHistoryEntry, len(newestFirst))
	for i, e := range newestFirst {
		out[len(out)-1-i] = e
	}
	return out
}

// ---- lifecycle ----

func (s *server) traceSessionBeat(w http.ResponseWriter, r *http.Request) {
	sess := s.traceSession(w, r, false)
	if sess == nil {
		return
	}
	v := sess.view()
	writeJSON(w, map[string]any{"state": v.State, "reason": v.Reason, "total": v.Total, "chunks": v.Chunks})
}

func (s *server) traceSessionDelete(w http.ResponseWriter, r *http.Request) {
	sess := s.run.traces.get(r.PathValue("id"), requestTraceOwner(r))
	if sess != nil {
		s.run.traces.remove(sess, traceCancelled)
	}
	writeJSON(w, map[string]bool{"ok": true})
}
