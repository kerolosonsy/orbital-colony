//go:build !orbital_remote

package colony

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"orbital/colony/internal/sim"
	"orbital/colony/levels"
)

// The simulation runs inside the program. Builds with -tags orbital_remote
// talk to colony-host instead (remote.go).
var world *sim.World

func init() {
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
	id := levelID()
	if id == "colony" {
		startColony(out, seed, trace == "" && os.Getenv("ORBITAL_EVENTS_FD") == "")
		return
	}
	world = levels.Start(id, out, seed)
	if trace == "" {
		// Run from a terminal or VS Code: narrate the mission on stderr.
		world.Console = os.Stderr
		levels.Narrate(world)
	}
	world.Launch()
}

// levelID picks the mission: ORBITAL_LEVEL when the game runs the program,
// otherwise the folder name (workspace/<level>/), which is also the binary
// name go run uses.
func levelID() string {
	if id := os.Getenv("ORBITAL_LEVEL"); id != "" {
		return id
	}
	candidates := []string{filepath.Base(os.Args[0])}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Base(wd))
	}
	for _, c := range candidates {
		if levels.Get(c) != nil {
			return c
		}
	}
	return ""
}

// startColony loads the open colony from the save the game passes in (or a
// fresh one) and wires the live event stream and the purchase channel.
func startColony(out io.Writer, seed int64, terminal bool) {
	if os.Getenv("ORBITAL_EVENTS_FD") != "" {
		out = os.NewFile(3, "events")
	}
	world = levels.NewColony(out, os.Getenv("ORBITAL_COLONY"), seed)
	if terminal {
		world.Console = os.Stderr
	}
	world.Start()
	world.Launch()
	var cmds io.Reader
	if os.Getenv("ORBITAL_CMD_FD") != "" {
		cmds = os.NewFile(4, "commands")
	}
	world.RunColony(cmds)
}
