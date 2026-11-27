// Package wire is the line protocol between colony-host (which owns the
// simulation) and a player program written in any language. PROTOCOL.md
// next to this file is the language-neutral description; this file holds the
// Go encodings both sides share.
package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"orbital/colony/econ"
	"orbital/colony/internal/sim"
)

// Environment variables the host sets for the player program: the file
// descriptor it writes requests to and the one it reads replies from.
const (
	EnvWrite = "ORBITAL_WIRE_W"
	EnvRead  = "ORBITAL_WIRE_R"
)

// Request is one line from the player program.
type Request struct {
	ID   int64             `json:"id"`
	Op   string            `json:"op"`
	Args []json.RawMessage `json:"args,omitempty"`
}

// Reply is one line from the host: the answer to a request (ID > 0) or an
// event (Ev != "").
type Reply struct {
	ID     int64             `json:"id,omitempty"`
	Res    []json.RawMessage `json:"res,omitempty"`
	Ev     string            `json:"ev,omitempty"`
	Sub    int64             `json:"sub,omitempty"`
	Closed bool              `json:"closed,omitempty"`
	Panic  string            `json:"panic,omitempty"` // the command panicked in the simulation
}

// Hello is the host's answer to "$hello", the first request.
type Hello struct {
	UnitNanos int64    `json:"unit"`
	Recall    bool     `json:"recall"`
	Data      HelloSet `json:"data"`
}

// HelloSet is the static mission data the program reads without a command.
type HelloSet struct {
	Depths  []int     `json:"depths"`
	Temps   []float64 `json:"temps"`
	Weights []sim.Kg  `json:"weights"`
}

// Ctx carries a context.Context argument: its deadline and whether it has
// already ended. Cancelling later is a "$cancel" request.
type Ctx struct {
	Deadline int64  `json:"deadline,omitempty"` // unix nanoseconds, 0 = none
	Err      string `json:"err,omitempty"`      // "", "canceled" or "deadline"
}

// EncodeCtx describes ctx for the wire.
func EncodeCtx(ctx context.Context) Ctx {
	var c Ctx
	if d, ok := ctx.Deadline(); ok {
		c.Deadline = d.UnixNano()
	}
	c.Err = ctxErrName(ctx.Err())
	return c
}

// Context rebuilds a context with the same deadline and end state. cancel
// ends it early (a "$cancel" request).
func (c Ctx) Context() (ctx context.Context, cancel context.CancelFunc) {
	ctx, cancel = context.WithCancel(context.Background())
	if c.Deadline != 0 {
		ctx, cancel = context.WithDeadline(ctx, time.Unix(0, c.Deadline))
	}
	if c.Err == "canceled" {
		cancel()
	}
	return ctx, cancel
}

func ctxErrName(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, context.Canceled):
		return "canceled"
	}
	return ""
}

// Error is an error value on the wire. Kind is "sentinel" (Name says which),
// "drone" (Drone and Cause), "diagnostic" (Code, Index, Message), "context"
// (Name is canceled or deadline) or "text".
type Error struct {
	Kind    string `json:"kind"`
	Name    string `json:"name,omitempty"`
	Msg     string `json:"msg"`
	Drone   int    `json:"drone,omitempty"`
	Cause   *Error `json:"cause,omitempty"`
	Code    string `json:"code,omitempty"`
	Index   int    `json:"index,omitempty"`
	Message string `json:"message,omitempty"`
}

// Sentinels are the errors programs compare with errors.Is, by wire name.
var Sentinels = []struct {
	Name string
	Err  error
}{
	{"fault", sim.ErrFault},
	{"not_ripe", sim.ErrNotRipe},
	{"empty", sim.ErrEmpty},
	{"storm", sim.ErrStorm},
	{"locked", sim.ErrLocked},
	{"full", econ.ErrFull},
	{"no_input", econ.ErrNoInput},
	{"no_power", econ.ErrNoPower},
	{"worn", econ.ErrWorn},
	{"bad_recipe", econ.ErrBadRecipe},
	{"not_here", econ.ErrNotHere},
	{"unknown_kind", econ.ErrUnknownKind},
	{"tile_not_free", econ.ErrTileNotFree},
	{"blueprint_not_owned", econ.ErrBlueprintNotOwned},
}

// EncodeError turns err into its wire form; nil stays nil.
func EncodeError(err error) *Error {
	if err == nil {
		return nil
	}
	if de, ok := err.(sim.DroneError); ok {
		return &Error{Kind: "drone", Msg: err.Error(), Drone: de.Drone, Cause: EncodeError(de.Cause)}
	}
	if fe, ok := err.(*sim.FaultError); ok {
		return &Error{Kind: "diagnostic", Msg: err.Error(), Code: fe.Code, Index: fe.Index, Message: fe.Message}
	}
	if name := ctxErrName(err); name != "" && (err == context.Canceled || err == context.DeadlineExceeded) {
		return &Error{Kind: "context", Name: name, Msg: err.Error()}
	}
	for _, s := range Sentinels {
		if err == s.Err {
			return &Error{Kind: "sentinel", Name: s.Name, Msg: err.Error()}
		}
	}
	return &Error{Kind: "text", Msg: err.Error()}
}

// Decode rebuilds an error that errors.Is and errors.As treat like the
// original.
func (e *Error) Decode() error {
	if e == nil {
		return nil
	}
	switch e.Kind {
	case "drone":
		return sim.DroneError{Drone: e.Drone, Cause: e.Cause.Decode()}
	case "diagnostic":
		return &sim.FaultError{Code: e.Code, Index: e.Index, Message: e.Message}
	case "context":
		if e.Name == "deadline" {
			return context.DeadlineExceeded
		}
		return context.Canceled
	case "sentinel":
		for _, s := range Sentinels {
			if s.Name == e.Name {
				return s.Err
			}
		}
	}
	return errors.New(e.Msg)
}

// Signal is one radio signal on the wire.
type Signal struct {
	Kind   string     `json:"kind"` // distress, supply or noise
	At     *sim.Point `json:"at,omitempty"`
	Amount int        `json:"amount,omitempty"`
	Text   string     `json:"text,omitempty"`
}

// EncodeSignals tags each signal with its concrete kind.
func EncodeSignals(list []sim.Signal) []Signal {
	out := make([]Signal, 0, len(list))
	for _, s := range list {
		switch v := s.(type) {
		case sim.Distress:
			at := v.At
			out = append(out, Signal{Kind: "distress", At: &at})
		case sim.Supply:
			out = append(out, Signal{Kind: "supply", Amount: v.Amount})
		case sim.Noise:
			out = append(out, Signal{Kind: "noise", Text: v.Text})
		default:
			panic(fmt.Sprintf("wire: unknown signal %T", s))
		}
	}
	return out
}

// DecodeSignals rebuilds the concrete signal types for type switches.
func DecodeSignals(list []Signal) []sim.Signal {
	out := make([]sim.Signal, 0, len(list))
	for _, s := range list {
		switch s.Kind {
		case "distress":
			out = append(out, sim.Distress{At: *s.At})
		case "supply":
			out = append(out, sim.Supply{Amount: s.Amount})
		default:
			out = append(out, sim.Noise{Text: s.Text})
		}
	}
	return out
}
