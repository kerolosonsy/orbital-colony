package main

import (
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// traceLimits bound one recording and all of them together. See
// docs/DEBUGGER_TRACE.md.
type traceLimits struct {
	MaxSteps           int64
	MaxSessionBytes    int64
	MaxRecordTime      time.Duration
	MaxGlobalBytes     int64
	MinFreeBytes       int64 // a new recording needs at least this much room
	MaxRecordings      int   // recordings running at once (server-wide)
	MaxChunkReads      int   // chunk/search reads at once (server-wide)
	ChunkFrames        int
	ChunkRawBytes      int
	MaxFrameBytes      int
	InlineFrames       int
	InlineBytes        int
	Inactivity         time.Duration
	MaxLifetime        time.Duration
	EvictIdle          time.Duration // finished sessions quiet this long may be evicted for space
	RatePerSecond      float64
	RateBurst          float64
	ProgramMemoryLimit string
	ProgramMaxProcs    string
}

func defaultTraceLimits() traceLimits {
	return traceLimits{
		MaxSteps: 50_000_000, MaxSessionBytes: 200 << 20, MaxRecordTime: 30 * time.Second,
		MaxGlobalBytes: 1 << 30, MinFreeBytes: 16 << 20,
		MaxRecordings: max(1, runtime.NumCPU()/2), MaxChunkReads: 8,
		ChunkFrames: 1000, ChunkRawBytes: 256 << 10, MaxFrameBytes: 4 << 20,
		InlineFrames: traceFrameLimit, InlineBytes: traceByteLimit,
		Inactivity: 5 * time.Minute, MaxLifetime: 2 * time.Hour, EvictIdle: 90 * time.Second,
		RatePerSecond: 30, RateBurst: 60,
		ProgramMemoryLimit: "512MiB", ProgramMaxProcs: "2",
	}
}

// Session states.
const (
	traceRecording = "recording"
	traceCompleted = "completed"
	traceTruncated = "truncated"
	traceCancelled = "cancelled"
	traceFailed    = "failed"
	traceExpired   = "expired"
)

var errTraceBusy = errors.New("no recording slot or storage free")

type traceStore struct {
	root    string
	limits  traceLimits
	recSem  chan struct{}
	readSem chan struct{}

	mu       sync.Mutex
	sessions map[string]*traceSession
	byOwner  map[string]*traceSession
	used     int64
	closed   bool
	stop     chan struct{}
}

// newTraceStore makes this process's trace folder and removes folders left
// by server processes that are gone.
func newTraceStore(limits traceLimits) (*traceStore, error) {
	base := filepath.Join(os.TempDir(), "orbital-trace-sessions")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, err
	}
	if entries, err := os.ReadDir(base); err == nil {
		for _, entry := range entries {
			pid, _, ok := strings.Cut(entry.Name(), "-")
			if n, err := strconv.Atoi(pid); ok && err == nil && !processAlive(n) {
				os.RemoveAll(filepath.Join(base, entry.Name()))
			}
		}
	}
	root := filepath.Join(base, fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano()))
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	st := &traceStore{
		root: root, limits: limits, sessions: map[string]*traceSession{}, byOwner: map[string]*traceSession{},
		recSem: make(chan struct{}, limits.MaxRecordings), readSem: make(chan struct{}, limits.MaxChunkReads),
		stop: make(chan struct{}),
	}
	go st.janitor()
	return st, nil
}

type traceChunkMeta struct {
	Number int    `json:"i"`
	Start  int64  `json:"start"`
	Count  int    `json:"n"`
	Raw    int    `json:"raw"`
	Bytes  int    `json:"bytes"`
	Sha256 string `json:"sha"`
	// the browser repeats the index skipping when it debugs from its own copy
	Lines    map[string]int64 `json:"lines"` // "file:line" -> first step on it
	MinDepth map[int]int      `json:"md"`    // goroutine -> lowest call depth
	depths   []int
}

type traceSession struct {
	id, owner, dir string
	store          *traceStore
	created        time.Time
	cancel         context.CancelFunc // stops the recording program
	done           chan struct{}      // closed when recording ended
	slot           bool               // holds a recording slot

	mu         sync.Mutex
	lastSeen   time.Time
	state      string
	reason     string
	chunks     []traceChunkMeta
	total      int64
	bytes      int64
	goroutines map[int]bool
	completed  bool // the program itself ran to the end
	truncated  bool
	stdout     func() (string, bool)
	stdoutText string
	stdoutCut  bool
	changed    chan struct{} // closed and replaced whenever the session changes
	tokens     float64
	tokensAt   time.Time
	numbered   int
	sync       string // debugger twin: pending, ok or failed (the map follows the steps)
}

// setSync records whether the twin matched the scored run.
func (s *traceSession) setSync(state string) {
	s.mu.Lock()
	s.sync = state
	s.notifyLocked()
	s.mu.Unlock()
}

// begin opens a recording for owner. The owner's previous session is
// stopped and deleted first. errTraceBusy means: use the limited debugger.
func (st *traceStore) begin(owner string) (*traceSession, error) {
	if st == nil {
		return nil, errTraceBusy
	}
	if old := st.ownerSession(owner); old != nil {
		st.remove(old, traceCancelled)
	}
	select {
	case st.recSem <- struct{}{}:
	default:
		return nil, errTraceBusy
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.closed || !st.makeRoomLocked(st.limits.MinFreeBytes, nil) {
		<-st.recSem
		return nil, errTraceBusy
	}
	id := randomTraceID()
	dir := filepath.Join(st.root, id)
	if err := os.Mkdir(dir, 0o700); err != nil {
		<-st.recSem
		return nil, errTraceBusy
	}
	now := time.Now()
	s := &traceSession{
		id: id, owner: owner, dir: dir, store: st, created: now, done: make(chan struct{}), slot: true,
		lastSeen: now, state: traceRecording, goroutines: map[int]bool{}, changed: make(chan struct{}),
		tokens: st.limits.RateBurst, tokensAt: now, cancel: func() {},
	}
	st.sessions[id] = s
	st.byOwner[owner] = s
	return s, nil
}

func randomTraceID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (st *traceStore) ownerSession(owner string) *traceSession {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.byOwner[owner]
}

// get returns owner's session id, touching it (any request counts as a
// heartbeat). nil: unknown, expired or someone else's.
func (st *traceStore) get(id, owner string) *traceSession {
	if st == nil {
		return nil
	}
	st.mu.Lock()
	s := st.sessions[id]
	st.mu.Unlock()
	if s == nil || s.owner != owner {
		return nil
	}
	s.mu.Lock()
	s.lastSeen = time.Now()
	s.mu.Unlock()
	return s
}

// makeRoomLocked frees space for need bytes by evicting finished sessions
// nobody has touched for EvictIdle, oldest first. Active sessions and keep
// are never evicted. st.mu is held.
func (st *traceStore) makeRoomLocked(need int64, keep *traceSession) bool {
	if st.used+need <= st.limits.MaxGlobalBytes {
		return true
	}
	var idle []*traceSession
	now := time.Now()
	for _, s := range st.sessions {
		s.mu.Lock()
		quiet := s.state != traceRecording && now.Sub(s.lastSeen) > st.limits.EvictIdle
		s.mu.Unlock()
		if s != keep && quiet {
			idle = append(idle, s)
		}
	}
	sort.Slice(idle, func(i, j int) bool { return idle[i].seen().Before(idle[j].seen()) })
	for _, s := range idle {
		if st.used+need <= st.limits.MaxGlobalBytes {
			break
		}
		st.dropLocked(s, traceExpired)
	}
	return st.used+need <= st.limits.MaxGlobalBytes
}

func (s *traceSession) seen() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSeen
}

// dropLocked forgets a session that is not recording and deletes its files.
func (st *traceStore) dropLocked(s *traceSession, state string) {
	if st.sessions[s.id] != s {
		return
	}
	delete(st.sessions, s.id)
	if st.byOwner[s.owner] == s {
		delete(st.byOwner, s.owner)
	}
	s.mu.Lock()
	st.used -= s.bytes
	s.bytes = 0
	if s.state == traceRecording || s.state == traceCompleted || s.state == traceTruncated {
		s.state = state
	}
	s.notifyLocked()
	s.mu.Unlock()
	os.RemoveAll(s.dir)
}

// remove stops a session's recording (if any), waits for it and deletes it.
func (st *traceStore) remove(s *traceSession, state string) {
	s.mu.Lock()
	if s.state == traceRecording {
		s.state, s.reason = state, state
	}
	s.mu.Unlock()
	s.cancel()
	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
	}
	st.mu.Lock()
	st.dropLocked(s, state)
	st.mu.Unlock()
}

// nextChunk numbers the session's chunks.
func (s *traceSession) nextChunk() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.numbered
	s.numbered++
	return n
}

// publish writes a finished chunk (temp file, then rename) and only then
// adds it to the index. It returns the limit that stopped recording.
func (s *traceSession) publish(b *traceChunkBuilder) (string, error) {
	raw := b.bytes()
	sum := sha256.Sum256(raw)
	path := filepath.Join(s.dir, fmt.Sprintf("c%06d.gz", b.number))
	tmp := path + ".tmp"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "storage", err
	}
	zw, _ := gzip.NewWriterLevel(file, gzip.DefaultCompression)
	_, werr := zw.Write(raw)
	cerr := zw.Close()
	info, serr := file.Stat()
	ferr := file.Close()
	if err := errors.Join(werr, cerr, serr, ferr); err != nil {
		os.Remove(tmp)
		return "storage", err
	}
	size := info.Size()
	st := s.store
	st.mu.Lock()
	if s.bytes+size > st.limits.MaxSessionBytes {
		st.mu.Unlock()
		os.Remove(tmp)
		return "size", errTraceStop
	}
	if !st.makeRoomLocked(size, s) {
		st.mu.Unlock()
		os.Remove(tmp)
		return "storage", errTraceStop
	}
	if st.sessions[s.id] != s {
		st.mu.Unlock()
		os.Remove(tmp)
		return "cancelled", errTraceStop
	}
	if err := os.Rename(tmp, path); err != nil {
		st.mu.Unlock()
		os.Remove(tmp)
		return "storage", err
	}
	st.used += size
	s.mu.Lock()
	st.mu.Unlock()
	s.bytes += size
	s.chunks = append(s.chunks, traceChunkMeta{
		Number: b.number, Start: b.start, Count: b.count, Raw: len(raw), Bytes: int(size), Sha256: hex.EncodeToString(sum[:]),
		Lines: b.lines, MinDepth: b.minDepth, depths: b.depthSamples(32),
	})
	s.total = b.start + int64(b.count)
	for g := range b.goroutines {
		s.goroutines[g] = true
	}
	s.notifyLocked()
	s.mu.Unlock()
	return "", nil
}

func (s *traceSession) notifyLocked() {
	close(s.changed)
	s.changed = make(chan struct{})
}

// end records how recording finished and frees the recording slot.
func (s *traceSession) end(w *traceWriter, completed, timedOut bool, failed error) {
	s.mu.Lock()
	if s.state == traceRecording {
		switch {
		case failed != nil && !errors.Is(failed, errTraceStop):
			s.state, s.reason = traceFailed, "internal"
		case w.reason != "":
			s.state, s.reason = traceTruncated, w.reason
		case timedOut:
			s.state, s.reason = traceTruncated, "time"
		default:
			s.state = traceCompleted
		}
	}
	s.completed = completed
	s.truncated = w.truncated || s.state == traceTruncated
	if s.stdout != nil {
		s.stdoutText, s.stdoutCut = s.stdout()
	}
	s.stdout = nil
	s.notifyLocked()
	s.mu.Unlock()
	if s.slot {
		s.slot = false
		<-s.store.recSem
	}
	close(s.done)
}

// discard deletes a session whose trace fit inline after all.
func (st *traceStore) discard(s *traceSession) {
	st.mu.Lock()
	st.dropLocked(s, traceCancelled)
	st.mu.Unlock()
}

// allow is the session's request budget (token bucket).
func (s *traceSession) allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	lim := s.store.limits
	s.tokens = min(lim.RateBurst, s.tokens+now.Sub(s.tokensAt).Seconds()*lim.RatePerSecond)
	s.tokensAt = now
	if s.tokens < 1 {
		return false
	}
	s.tokens--
	return true
}

func (st *traceStore) janitor() {
	tick := time.NewTicker(max(time.Second, min(30*time.Second, st.limits.Inactivity/4)))
	defer tick.Stop()
	for {
		select {
		case <-st.stop:
			return
		case <-tick.C:
			st.sweep()
		}
	}
}

// sweep expires quiet and too-old sessions.
func (st *traceStore) sweep() {
	now := time.Now()
	st.mu.Lock()
	var expired []*traceSession
	for _, s := range st.sessions {
		if now.Sub(s.seen()) > st.limits.Inactivity || now.Sub(s.created) > st.limits.MaxLifetime {
			expired = append(expired, s)
		}
	}
	st.mu.Unlock()
	for _, s := range expired {
		st.remove(s, traceExpired)
	}
}

// close stops every recording and deletes this process's trace folder.
func (st *traceStore) close() {
	if st == nil {
		return
	}
	st.mu.Lock()
	if st.closed {
		st.mu.Unlock()
		return
	}
	st.closed = true
	close(st.stop)
	all := make([]*traceSession, 0, len(st.sessions))
	for _, s := range st.sessions {
		all = append(all, s)
	}
	st.mu.Unlock()
	for _, s := range all {
		st.remove(s, traceCancelled)
	}
	os.RemoveAll(st.root)
}

// traceSessionView is what the browser learns about a session.
type traceSessionView struct {
	ID               string `json:"id"`
	State            string `json:"state"`
	Reason           string `json:"reason,omitempty"`
	Total            int64  `json:"total"`
	Chunks           int    `json:"chunks"`
	Goroutines       int    `json:"goroutines"`
	Truncated        bool   `json:"truncated,omitempty"`
	ProgramCompleted bool   `json:"programCompleted"`
	Stdout           string `json:"stdout"`
	StdoutTruncated  bool   `json:"stdoutTruncated,omitempty"`
	HeartbeatSeconds int    `json:"heartbeatSeconds"`
	Sync             string `json:"sync,omitempty"`
}

func (s *traceSession) view() traceSessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := traceSessionView{
		ID: s.id, State: s.state, Reason: s.reason, Total: s.total, Chunks: len(s.chunks), Goroutines: len(s.goroutines),
		Truncated: s.truncated, ProgramCompleted: s.completed, Stdout: s.stdoutText, StdoutTruncated: s.stdoutCut,
		HeartbeatSeconds: 30, Sync: s.sync,
	}
	if s.stdout != nil {
		v.Stdout, v.StdoutTruncated = s.stdout()
	}
	return v
}
