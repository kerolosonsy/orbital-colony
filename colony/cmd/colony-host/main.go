// Command colony-host runs a mission's simulation and the player program
// beside it, answering the program's commands over the wire protocol
// (internal/wire/PROTOCOL.md). The program can be written in any language.
//
//	colony-host <program> [args...]
//
// It reads the same environment as an in-process run (ORBITAL_LEVEL,
// ORBITAL_TRACE, ORBITAL_SEED, ORBITAL_LANG), writes the same trace, and
// exits with the program's exit code, or the mission's when the mission ends
// first.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"sync"
	"time"

	"orbital/colony/internal/sim"
	"orbital/colony/internal/wire"
	"orbital/colony/levels"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: colony-host <program> [args...]")
		os.Exit(2)
	}
	matchRace(os.Args[1])
	id := os.Getenv("ORBITAL_LEVEL")
	var out io.Writer = io.Discard
	trace := os.Getenv("ORBITAL_TRACE")
	if trace != "" {
		if f, err := os.Create(trace); err == nil {
			out = f
		}
	}
	seed := time.Now().UnixNano()
	if s, err := strconv.ParseInt(os.Getenv("ORBITAL_SEED"), 10, 64); err == nil {
		seed = s
	}
	h := &host{cancels: map[int64]context.CancelFunc{}, subs: map[uintptr]int64{}}
	// The game's own fds stay with the host; any other fd it passes (the
	// colony debugger's) belongs to the program.
	keep := map[int]bool{}
	if id == "colony" {
		terminal := trace == "" && os.Getenv("ORBITAL_EVENTS_FD") == ""
		if os.Getenv("ORBITAL_EVENTS_FD") != "" {
			out, keep[3] = os.NewFile(3, "events"), true
		}
		h.world = levels.NewColony(out, os.Getenv("ORBITAL_COLONY"), seed)
		if terminal {
			h.world.Console = os.Stderr
		}
		h.world.Start()
		h.colony = true
		if os.Getenv("ORBITAL_CMD_FD") != "" {
			h.commands, keep[4] = os.NewFile(4, "commands"), true
		}
	} else {
		h.world = levels.Start(id, out, seed)
		if trace == "" {
			h.world.Console = os.Stderr
			levels.Narrate(h.world)
		}
	}
	world := h.world

	reqR, reqW, err := os.Pipe()
	check(err)
	repR, repW, err := os.Pipe()
	check(err)
	h.out = repW
	prog := exec.Command(os.Args[1], os.Args[2:]...)
	prog.Stdin, prog.Stdout, prog.Stderr = os.Stdin, os.Stdout, os.Stderr
	passed := passThrough(prog, keep)
	prog.Env = append(os.Environ(), attachWire(prog, reqW, repR)...)
	check(prog.Start())
	reqW.Close()
	repR.Close()
	for _, f := range passed {
		f.Close()
	}

	// The mission can end inside any command: stop the program first so it
	// prints nothing after the final event, as an in-process run would.
	world.SetExit(func(code int) {
		prog.Process.Kill()
		os.Exit(code)
	})
	go h.serve(reqR)
	prog.Wait()
	code := prog.ProcessState.ExitCode()
	if code < 0 {
		code = 2 // killed by a signal
	}
	os.Exit(code)
}

type host struct {
	world    *sim.World
	colony   bool      // the open colony: it runs until shut down
	commands io.Reader // the game's purchase channel in the open colony

	mu      sync.Mutex // guards out, cancels, subs, nextSub
	out     io.Writer
	cancels map[int64]context.CancelFunc
	subs    map[uintptr]int64 // channel → subscription id
	nextSub int64
}

func (h *host) serve(in io.Reader) {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), 64<<20)
	for sc.Scan() {
		var req wire.Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			fmt.Fprintf(os.Stderr, "colony-host: bad request: %v\n", err)
			continue
		}
		switch req.Op {
		case "$hello":
			h.hello(req.ID)
		case "$cancel":
			h.mu.Lock()
			if cancel := h.cancels[req.ID]; cancel != nil {
				cancel()
			}
			h.mu.Unlock()
		default:
			// Each command runs on its own goroutine, like the program's
			// goroutines did in-process; the world's lock orders them.
			go h.handle(req)
		}
	}
}

func (h *host) hello(id int64) {
	w := h.world
	w.Launch() // the mission clock starts when the program does
	if h.colony {
		w.RunColony(h.commands)
	}
	hello := wire.Hello{UnitNanos: int64(w.Unit), Recall: w.Recall != nil,
		Data: wire.HelloSet{Depths: w.Data.Depths, Temps: w.Data.Temps, Weights: w.Data.Weights}}
	h.reply(wire.Reply{ID: id, Res: []json.RawMessage{mustJSON(hello)}})
	if w.Recall != nil {
		go func() {
			<-w.Recall.Ctx.Done()
			h.reply(wire.Reply{Ev: "recall"})
		}()
	}
}

var (
	ctxType    = reflect.TypeFor[context.Context]()
	errType    = reflect.TypeFor[error]()
	signalType = reflect.TypeFor[[]sim.Signal]()
	chanType   = reflect.TypeFor[<-chan struct{}]()
)

func (h *host) handle(req wire.Request) {
	var after []func() // run once the reply is written
	defer func() {
		if p := recover(); p != nil {
			h.reply(wire.Reply{ID: req.ID, Panic: fmt.Sprint(p)})
		}
	}()
	m := reflect.ValueOf(h.world).MethodByName(req.Op)
	if !wire.Ops[req.Op] || !m.IsValid() {
		panic(fmt.Sprintf("colony: unknown command %q", req.Op))
	}
	t := m.Type()
	if len(req.Args) != t.NumIn() {
		panic(fmt.Sprintf("colony: %s takes %d arguments, got %d", req.Op, t.NumIn(), len(req.Args)))
	}
	args := make([]reflect.Value, t.NumIn())
	for i := range args {
		pt := t.In(i)
		if pt == ctxType {
			var c wire.Ctx
			decode(req.Op, req.Args[i], &c)
			ctx, cancel := c.Context()
			h.mu.Lock()
			h.cancels[req.ID] = cancel
			h.mu.Unlock()
			defer func() {
				h.mu.Lock()
				delete(h.cancels, req.ID)
				h.mu.Unlock()
				cancel()
			}()
			args[i] = reflect.ValueOf(ctx)
			continue
		}
		v := reflect.New(pt)
		decode(req.Op, req.Args[i], v.Interface())
		args[i] = v.Elem()
	}
	outs := m.Call(args)
	res := make([]json.RawMessage, len(outs))
	for i, o := range outs {
		switch o.Type() {
		case errType:
			err, _ := o.Interface().(error)
			res[i] = mustJSON(wire.EncodeError(err))
		case signalType:
			res[i] = mustJSON(wire.EncodeSignals(o.Interface().([]sim.Signal)))
		case chanType:
			id, fresh := h.subscribe(o.Pointer())
			res[i] = mustJSON(id)
			if fresh {
				ch := o.Interface().(<-chan struct{})
				after = append(after, func() { go h.forward(id, ch) })
			}
		default:
			res[i] = mustJSON(o.Interface())
		}
	}
	h.reply(wire.Reply{ID: req.ID, Res: res})
	for _, f := range after {
		f()
	}
}

// subscribe gives each channel one subscription id. Asking twice for the
// same channel shares one forwarder; a new channel (StormClear makes one per
// storm) gets a new id.
func (h *host) subscribe(ch uintptr) (id int64, fresh bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if id, ok := h.subs[ch]; ok {
		return id, false
	}
	h.nextSub++
	h.subs[ch] = h.nextSub
	return h.nextSub, true
}

func (h *host) forward(id int64, ch <-chan struct{}) {
	for range ch {
		h.reply(wire.Reply{Ev: "sub", Sub: id})
	}
	h.reply(wire.Reply{Ev: "sub", Sub: id, Closed: true})
}

func (h *host) reply(r wire.Reply) {
	b := mustJSON(r)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.out.Write(append(b, '\n'))
}

func decode(op string, raw json.RawMessage, v any) {
	if err := json.Unmarshal(raw, v); err != nil {
		panic(fmt.Sprintf("colony: bad argument for %s: %v", op, err))
	}
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("colony: cannot encode %T: %v", v, err))
	}
	return b
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "colony-host:", err)
		os.Exit(2)
	}
}
