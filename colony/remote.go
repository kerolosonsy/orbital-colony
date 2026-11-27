//go:build orbital_remote

package colony

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"orbital/colony/internal/wire"
)

// remoteWorld sends every command to colony-host, which owns the simulation.
// Its methods (remote_gen.go) mirror the *sim.World methods the package
// calls, so the rest of the package reads the same in both builds.
type remoteWorld struct {
	Unit   time.Duration
	Recall *remoteRecall
	Data   wire.HelloSet

	recallCancel context.CancelFunc

	mu      sync.Mutex // guards everything below
	out     io.Writer
	nextID  int64
	pending map[int64]chan wire.Reply
	subs    map[int64]chan struct{}
	gone    bool // the host closed the connection: the mission is over
}

type remoteRecall struct{ Ctx context.Context }

var world *remoteWorld

func init() {
	wfd, werr := strconv.Atoi(os.Getenv(wire.EnvWrite))
	rfd, rerr := strconv.Atoi(os.Getenv(wire.EnvRead))
	if werr != nil || rerr != nil {
		fmt.Fprintln(os.Stderr, "colony: this program was built with -tags orbital_remote; run it through colony-host")
		os.Exit(2)
	}
	if os.Getenv("ORBITAL_LEVEL") == "colony" {
		// The game stops the open colony with SIGTERM to the host, which
		// closes Shutdown so the program can bring its drones home; a signal
		// reaching the program directly must not cut that short.
		signal.Ignore(syscall.SIGTERM, os.Interrupt)
	}
	recall, cancel := context.WithCancel(context.Background())
	world = &remoteWorld{
		recallCancel: cancel,
		out:          os.NewFile(uintptr(wfd), "wire-out"),
		pending:      map[int64]chan wire.Reply{},
		subs:         map[int64]chan struct{}{},
	}
	go world.read(os.NewFile(uintptr(rfd), "wire-in"))
	var h wire.Hello
	world.call(nil, "$hello", nil, &h)
	world.Unit = time.Duration(h.UnitNanos)
	world.Data = h.Data
	if h.Recall {
		world.Recall = &remoteRecall{Ctx: recall}
	}
}

// call sends op and blocks until the host answers, decoding the results
// into res. A cancelled ctx tells the host to cancel the command's context.
func (r *remoteWorld) call(ctx context.Context, op string, args []any, res ...any) {
	raw := make([]json.RawMessage, len(args))
	for i, a := range args {
		b, err := json.Marshal(a)
		if err != nil {
			panic(fmt.Sprintf("colony: cannot send %T to the simulation: %v", a, err))
		}
		raw[i] = b
	}
	reply := make(chan wire.Reply, 1)
	r.mu.Lock()
	r.nextID++
	id := r.nextID
	r.pending[id] = reply
	r.send(wire.Request{ID: id, Op: op, Args: raw})
	if r.gone {
		r.mu.Unlock()
		os.Exit(0)
	}
	r.mu.Unlock()
	if ctx != nil {
		stop := context.AfterFunc(ctx, func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.send(wire.Request{ID: id, Op: "$cancel"})
		})
		defer stop()
	}
	rep, ok := <-reply
	if !ok {
		os.Exit(0) // the mission ended while this command was waiting
	}
	if rep.Panic != "" {
		panic(rep.Panic)
	}
	for i, p := range res {
		if i < len(rep.Res) {
			if err := json.Unmarshal(rep.Res[i], p); err != nil {
				panic(fmt.Sprintf("colony: bad %s reply: %v", op, err))
			}
		}
	}
}

// send writes one request line. Caller holds r.mu.
func (r *remoteWorld) send(req wire.Request) {
	if r.gone {
		return
	}
	b, _ := json.Marshal(req)
	if _, err := r.out.Write(append(b, '\n')); err != nil {
		r.gone = true
	}
}

// read delivers replies to their callers and events to their channels.
func (r *remoteWorld) read(in io.Reader) {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64<<10), 64<<20)
	for sc.Scan() {
		var rep wire.Reply
		if err := json.Unmarshal(sc.Bytes(), &rep); err != nil {
			continue
		}
		switch rep.Ev {
		case "recall":
			r.recallCancel()
		case "sub":
			r.mu.Lock()
			ch := r.subLocked(rep.Sub)
			if rep.Closed {
				close(ch)
			} else {
				select {
				case ch <- struct{}{}:
				default:
				}
			}
			r.mu.Unlock()
		case "":
			r.mu.Lock()
			if ch, ok := r.pending[rep.ID]; ok {
				delete(r.pending, rep.ID)
				ch <- rep
			}
			r.mu.Unlock()
		}
	}
	r.mu.Lock()
	r.gone = true
	for id, ch := range r.pending {
		delete(r.pending, id)
		close(ch)
	}
	r.mu.Unlock()
}

// sub is the local end of a channel the host forwards (Shutdown, storms).
func (r *remoteWorld) sub(_ string, id int64) <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.subLocked(id)
}

func (r *remoteWorld) subLocked(id int64) chan struct{} {
	ch, ok := r.subs[id]
	if !ok {
		ch = make(chan struct{}, 1)
		r.subs[id] = ch
	}
	return ch
}
