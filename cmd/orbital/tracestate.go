package main

import (
	"sort"
	"strconv"
)

// traceDebugState is what the debugger derives from every step before a
// given one: call stacks, executed lines, the previous line, the last values
// each function had and the inline effects of the open calls. A chunk stores
// it as its checkpoint, so the browser rebuilds the state at any step from
// that chunk alone. web/trace-decode.js replays the same rules
// (traceStateApply); keep the two in step.
type traceDebugState struct {
	Stacks  map[string][]traceStackEntry `json:"stacks"`  // goroutine -> open calls
	Own     map[string]*traceOwnState    `json:"own"`     // g|file|func|depth -> current call
	Visited map[string][]int             `json:"visited"` // file -> executed lines (sorted)
	Prev    map[string][2]int            `json:"prev"`    // g|file -> [last line, last different line]
	Seen    map[string]map[string]string `json:"seen"`    // g|func -> newest value per name
	Known   map[string][]traceVariable   `json:"known"`   // g|func -> newest non-empty locals
	visited map[string]map[int]bool      // live form of Visited
	drop    []func(*traceDebugState)     // cleanups applied before the next step
}

type traceStackEntry struct {
	Func  string `json:"func"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Depth int    `json:"depth"`
	Index int64  `json:"index"`
}

type traceOwnState struct {
	Prev   *traceOwnFrame             `json:"prev"`
	Inline map[string][]traceVariable `json:"inline"` // line -> values that line changed
}

type traceOwnFrame struct {
	Event string          `json:"event"`
	Line  int             `json:"line"`
	Vars  []traceVariable `json:"vars"`
}

func newTraceDebugState() *traceDebugState {
	return &traceDebugState{
		Stacks: map[string][]traceStackEntry{}, Own: map[string]*traceOwnState{},
		Prev: map[string][2]int{}, Seen: map[string]map[string]string{}, Known: map[string][]traceVariable{},
		visited: map[string]map[int]bool{},
	}
}

func traceOwnKey(f *traceFrame) string {
	return strconv.Itoa(traceGoroutine(f)) + "|" + traceFile(f) + "|" + f.Func + "|" + strconv.Itoa(f.Depth)
}

func traceGoroutine(f *traceFrame) int {
	if f.Goroutine == 0 {
		return 1
	}
	return f.Goroutine
}

func traceFile(f *traceFrame) string {
	if f.File == "" {
		return "main.go"
	}
	return f.File
}

func (s *traceDebugState) flush() {
	for _, fn := range s.drop {
		fn(s)
	}
	s.drop = s.drop[:0]
}

// apply folds step index (frame f) into the state.
func (s *traceDebugState) apply(f *traceFrame, index int64) {
	s.flush()
	g := strconv.Itoa(traceGoroutine(f))
	file := traceFile(f)
	fn := g + "|" + f.Func
	switch f.Event {
	case "call":
		s.Stacks[g] = append(s.Stacks[g], traceStackEntry{Func: f.Func, File: file, Line: f.Line, Depth: f.Depth, Index: index})
		s.Own[traceOwnKey(f)] = &traceOwnState{Inline: map[string][]traceVariable{}}
	case "line", "return":
		key := traceOwnKey(f)
		own := s.Own[key]
		if own == nil {
			own = &traceOwnState{Inline: map[string][]traceVariable{}}
			s.Own[key] = own
		}
		if own.Prev != nil && own.Prev.Event == "line" {
			effect := traceEffect(own.Prev.Vars, f.Variables)
			line := strconv.Itoa(own.Prev.Line)
			if len(effect) > 0 {
				own.Inline[line] = effect
			} else {
				delete(own.Inline, line)
			}
		}
		own.Prev = &traceOwnFrame{Event: f.Event, Line: f.Line, Vars: f.Variables}
		if f.Event == "return" {
			stack := s.Stacks[g]
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i].Func == f.Func {
					s.Stacks[g] = append(stack[:i:i], stack[i+1:]...)
					break
				}
			}
			s.drop = append(s.drop, func(s *traceDebugState) { delete(s.Own, key) })
			if f.Depth == 0 {
				s.drop = append(s.drop, func(s *traceDebugState) { s.dropGoroutine(g) })
			}
		}
	}
	if f.Event == "line" {
		lines := s.visited[file]
		if lines == nil {
			lines = map[int]bool{}
			s.visited[file] = lines
		}
		lines[f.Line] = true
		prev := s.Prev[g+"|"+file]
		if f.Line != prev[0] {
			prev[1], prev[0] = prev[0], f.Line
			s.Prev[g+"|"+file] = prev
		}
	}
	if len(f.Variables) > 0 {
		seen := s.Seen[fn]
		if seen == nil {
			seen = map[string]string{}
			s.Seen[fn] = seen
		}
		for _, v := range f.Variables {
			seen[v.Name] = v.Formatted
		}
		s.Known[fn] = f.Variables
	}
}

func (s *traceDebugState) dropGoroutine(g string) {
	if g == "1" {
		return // main's state stays readable to the end of the trace
	}
	delete(s.Stacks, g)
	prefix := g + "|"
	for _, m := range []map[string][2]int{s.Prev} {
		for k := range m {
			if len(k) > len(prefix) && k[:len(prefix)] == prefix {
				delete(m, k)
			}
		}
	}
	for k := range s.Seen {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			delete(s.Seen, k)
		}
	}
	for k := range s.Known {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			delete(s.Known, k)
		}
	}
}

// traceEffect lists the locals in after whose value differs from before.
func traceEffect(before, after []traceVariable) []traceVariable {
	old := make(map[string]string, len(before))
	for _, v := range before {
		old[v.Name] = v.Formatted
	}
	var out []traceVariable
	for _, v := range after {
		if was, ok := old[v.Name]; !ok || was != v.Formatted {
			out = append(out, v)
		}
	}
	return out
}

// checkpoint returns the state in its stored form (pending cleanups done).
func (s *traceDebugState) checkpoint() *traceDebugState {
	s.flush()
	s.Visited = make(map[string][]int, len(s.visited))
	for file, set := range s.visited {
		lines := make([]int, 0, len(set))
		for line := range set {
			lines = append(lines, line)
		}
		sort.Ints(lines)
		s.Visited[file] = lines
	}
	return s
}
