package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
)

// traceWriter turns the recorder's JSON lines into the debugger's trace as
// they arrive: the first steps stay in memory for the inline answer, and,
// with a session, every step also goes into chunk files on disk. Nothing
// holds the whole trace in memory.
type traceWriter struct {
	limits    traceLimits
	sess      *traceSession    // nil: inline only (the limited debugger)
	events    *traceEventCount // links steps to the map's events (synced runs)
	inline    []traceFrame
	inlineLen int
	spilled   bool
	spilledCh chan struct{}
	truncated bool   // some step or value was cut (recorder notice or limit)
	reason    string // why recording stopped early: steps, size, storage, frame
	steps     int64
	state     *traceDebugState
	chunk     *traceChunkBuilder
}

var errTraceStop = errors.New("trace limit reached")

func newTraceWriter(limits traceLimits, sess *traceSession, events *traceEventCount) *traceWriter {
	return &traceWriter{limits: limits, sess: sess, events: events, spilledCh: make(chan struct{}), state: newTraceDebugState()}
}

// consume reads frames until EOF or a limit; it returns errTraceStop when a
// limit ended recording (the caller then stops the program).
func (w *traceWriter) consume(r io.Reader) error {
	reader := bufio.NewReaderSize(r, 64<<10)
	for {
		line, err := readTraceLine(reader, w.limits.MaxFrameBytes)
		if len(line) > 0 {
			if stop := w.add(line); stop != nil {
				w.finish()
				return stop
			}
		}
		if err != nil {
			w.finish()
			if errors.Is(err, errTraceFrameTooLarge) {
				w.truncated, w.reason = true, "frame"
				return errTraceStop
			}
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

var errTraceFrameTooLarge = errors.New("trace frame too large")

func readTraceLine(r *bufio.Reader, max int) ([]byte, error) {
	var long []byte
	for {
		part, err := r.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, part...)
			if len(long) > max {
				return nil, errTraceFrameTooLarge
			}
			continue
		}
		if long != nil {
			part = append(long, part...)
		}
		return bytes.TrimSpace(part), err
	}
}

func (w *traceWriter) add(line []byte) error {
	if isTraceTruncation(line) {
		w.truncated = true
		return nil
	}
	frame, ok := decodeTraceFrame(line)
	if !ok {
		return nil
	}
	if w.events != nil {
		frame.Events = w.events.upTo(frame.Sim)
	}
	frame.Sim = 0
	w.truncated = w.truncated || frame.Truncated
	if w.steps >= w.limits.MaxSteps {
		w.truncated, w.reason = true, "steps"
		return errTraceStop
	}
	if !w.spilled {
		if len(w.inline) >= w.limits.InlineFrames || w.inlineLen+len(line)+1 > w.limits.InlineBytes-32 {
			if w.sess == nil {
				w.truncated = true // the old inline cap: the limited debugger ends here
				return errTraceStop
			}
			w.spilled, w.inline = true, nil
			close(w.spilledCh)
		} else {
			w.inline = append(w.inline, frame)
			w.inlineLen += len(line) + 1
		}
	}
	if w.sess != nil {
		if err := w.chunkFrame(&frame); err != nil {
			return err
		}
	}
	w.steps++
	return nil
}

func (w *traceWriter) chunkFrame(f *traceFrame) error {
	if w.chunk == nil {
		w.chunk = newTraceChunkBuilder(w.sess.nextChunk(), w.steps, w.state)
	}
	mark := w.chunk.mark()
	encoded := w.chunk.encode(f)
	if w.chunk.count > 0 && (w.chunk.count >= w.limits.ChunkFrames || w.chunk.size()+len(encoded) > w.limits.ChunkRawBytes) {
		w.chunk.rollback(mark) // the frame's new strings belong to the next chunk
		if err := w.flushChunk(); err != nil {
			return err
		}
		w.chunk = newTraceChunkBuilder(w.sess.nextChunk(), w.steps, w.state)
		encoded = w.chunk.encode(f)
	}
	w.chunk.add(f, encoded, w.steps)
	w.state.apply(f, w.steps)
	return nil
}

func (w *traceWriter) flushChunk() error {
	if w.chunk == nil || w.chunk.count == 0 {
		return nil
	}
	chunk := w.chunk
	w.chunk = nil
	if reason, err := w.sess.publish(chunk); err != nil {
		w.truncated, w.reason = true, reason
		return errTraceStop
	}
	return nil
}

// finish writes the last partial chunk: every completed step is kept.
func (w *traceWriter) finish() {
	if w.sess == nil {
		return
	}
	if err := w.flushChunk(); err != nil && w.reason == "" {
		w.reason = "storage"
	}
}

// traceEventCount follows the map's event file while the program writes it
// and turns a byte offset into the number of complete events before it.
type traceEventCount struct {
	path    string
	file    *os.File
	reader  *bufio.Reader
	offset  int64
	count   int
	content bool // the current line has text
}

// newTraceEventCount follows path, which the program creates when it
// starts; it is opened on first use.
func newTraceEventCount(path string) *traceEventCount {
	return &traceEventCount{path: path}
}

func (c *traceEventCount) upTo(offset int64) int {
	if c == nil {
		return 0
	}
	if c.file == nil {
		file, err := os.Open(c.path)
		if err != nil {
			return c.count
		}
		c.file, c.reader = file, bufio.NewReader(file)
	}
	for c.offset < offset {
		b, err := c.reader.ReadByte()
		if err != nil {
			// not visible yet: start again from here on the next step
			c.reader.Reset(c.file)
			c.file.Seek(c.offset, io.SeekStart)
			break
		}
		c.offset++
		if b == '\n' {
			if c.content {
				c.count++
			}
			c.content = false
		} else if b != ' ' && b != '\t' && b != '\r' {
			c.content = true
		}
	}
	return c.count
}

func (c *traceEventCount) close() {
	if c != nil && c.file != nil {
		c.file.Close()
	}
}

// ---- chunk encoding ----

// traceChunkBuilder collects one chunk: frames as compact arrays over a
// string table, locals as deltas against the previous step of the same
// goroutine and depth, and the checkpoint the chunk starts from.
type traceChunkBuilder struct {
	number     int
	start      int64
	count      int
	frames     bytes.Buffer
	strings    []string
	stringIDs  map[string]int
	stringLen  int
	checkpoint []byte
	last       map[[2]int][]traceVariable
	lines      map[string]int64
	minDepth   map[int]int
	depths     []int
	goroutines map[int]bool
}

func newTraceChunkBuilder(number int, start int64, state *traceDebugState) *traceChunkBuilder {
	cp, _ := json.Marshal(state.checkpoint())
	return &traceChunkBuilder{
		number: number, start: start, checkpoint: cp, stringIDs: map[string]int{},
		last: map[[2]int][]traceVariable{}, lines: map[string]int64{}, minDepth: map[int]int{}, goroutines: map[int]bool{},
	}
}

func (b *traceChunkBuilder) size() int {
	return b.frames.Len() + b.stringLen + len(b.checkpoint) + 96
}

func (b *traceChunkBuilder) id(s string) int {
	if id, ok := b.stringIDs[s]; ok {
		return id
	}
	id := len(b.strings)
	b.strings = append(b.strings, s)
	b.stringIDs[s] = id
	quoted, _ := json.Marshal(s)
	b.stringLen += len(quoted) + 1
	return id
}

type traceChunkMark struct{ strings, stringLen int }

func (b *traceChunkBuilder) mark() traceChunkMark {
	return traceChunkMark{len(b.strings), b.stringLen}
}

// rollback forgets the strings interned since m.
func (b *traceChunkBuilder) rollback(m traceChunkMark) {
	for _, s := range b.strings[m.strings:] {
		delete(b.stringIDs, s)
	}
	b.strings = b.strings[:m.strings]
	b.stringLen = m.stringLen
}

var traceEventCodes = map[string]int{"line": 0, "call": 1, "return": 2}

// encode renders f as it would be stored next (new strings are interned
// right away; if the frame moves to the next chunk they are simply unused).
func (b *traceChunkBuilder) encode(f *traceFrame) []byte {
	g := traceGoroutine(f)
	var out []byte
	out = append(out, '[')
	out = strconv.AppendInt(out, int64(f.Line), 10)
	for _, n := range []int{b.id(traceFile(f)), b.id(f.Func), f.Depth, traceEventCodes[f.Event], g} {
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(n), 10)
	}
	out = append(out, ',')
	out = strconv.AppendInt(out, f.Stdout, 10)
	out = append(out, ',')
	out = strconv.AppendInt(out, int64(f.Events), 10)
	flags := 0
	if f.Truncated {
		flags = 1
	}
	out = append(out, ',')
	out = strconv.AppendInt(out, int64(flags), 10)
	out = append(out, ',')
	out = b.appendVars(out, b.last[[2]int{g, f.Depth}], f.Variables)
	if len(f.Returns) > 0 {
		out = append(out, ',')
		out = b.appendFull(out, f.Returns)
	}
	return append(out, ']')
}

func (b *traceChunkBuilder) appendFull(out []byte, vars []traceVariable) []byte {
	out = append(out, '[')
	for i, v := range vars {
		if i > 0 {
			out = append(out, ',')
		}
		out = strconv.AppendInt(out, int64(b.id(v.Name)), 10)
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(b.id(v.Formatted)), 10)
	}
	return append(out, ']')
}

// appendVars writes a full list, or {"k":len,"c":[pos,name,value,…]} when
// only a few locals changed since prev.
func (b *traceChunkBuilder) appendVars(out []byte, prev, vars []traceVariable) []byte {
	if prev == nil {
		return b.appendFull(out, vars)
	}
	var changes []int
	for i, v := range vars {
		if i >= len(prev) || prev[i] != v {
			changes = append(changes, i)
		}
	}
	if len(changes)*3 >= len(vars)*2 {
		return b.appendFull(out, vars)
	}
	out = append(out, `{"k":`...)
	out = strconv.AppendInt(out, int64(len(vars)), 10)
	out = append(out, `,"c":[`...)
	for n, i := range changes {
		if n > 0 {
			out = append(out, ',')
		}
		out = strconv.AppendInt(out, int64(i), 10)
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(b.id(vars[i].Name)), 10)
		out = append(out, ',')
		out = strconv.AppendInt(out, int64(b.id(vars[i].Formatted)), 10)
	}
	return append(out, "]}"...)
}

func (b *traceChunkBuilder) add(f *traceFrame, encoded []byte, index int64) {
	if b.count > 0 {
		b.frames.WriteByte(',')
	}
	b.frames.Write(encoded)
	b.count++
	g := traceGoroutine(f)
	b.last[[2]int{g, f.Depth}] = f.Variables
	if f.Event == "line" {
		key := traceFile(f) + ":" + strconv.Itoa(f.Line)
		if _, ok := b.lines[key]; !ok {
			b.lines[key] = index
		}
	}
	if d, ok := b.minDepth[g]; !ok || f.Depth < d {
		b.minDepth[g] = f.Depth
	}
	b.depths = append(b.depths, f.Depth)
	b.goroutines[g] = true
}

// bytes is the chunk's uncompressed JSON.
func (b *traceChunkBuilder) bytes() []byte {
	var out bytes.Buffer
	out.Grow(b.size())
	out.WriteString(`{"v":1,"chunk":`)
	out.WriteString(strconv.Itoa(b.number))
	out.WriteString(`,"start":`)
	out.WriteString(strconv.FormatInt(b.start, 10))
	out.WriteString(`,"count":`)
	out.WriteString(strconv.Itoa(b.count))
	out.WriteString(`,"cp":`)
	out.Write(b.checkpoint)
	out.WriteString(`,"s":`)
	names, _ := json.Marshal(b.strings)
	out.Write(names)
	out.WriteString(`,"f":[`)
	out.Write(b.frames.Bytes())
	out.WriteString("]}")
	return out.Bytes()
}

// depthSamples folds the chunk's depths into at most n maxima.
func (b *traceChunkBuilder) depthSamples(n int) []int {
	if len(b.depths) <= n {
		return append([]int(nil), b.depths...)
	}
	out := make([]int, n)
	for i, d := range b.depths {
		bucket := i * n / len(b.depths)
		out[bucket] = max(out[bucket], d)
	}
	return out
}
