//go:build !windows

package main

import (
	"debug/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"orbital/colony/internal/wire"
)

// passThrough hands the program every fd the game named in an ORBITAL_*_FD
// variable, at the same number, except the ones the host keeps. It returns
// the host's copies, to close once the program has started.
func passThrough(prog *exec.Cmd, keep map[int]bool) []*os.File {
	var passed []*os.File
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, "ORBITAL_") || !strings.HasSuffix(name, "_FD") {
			continue
		}
		fd, err := strconv.Atoi(value)
		if err != nil || fd < 3 || keep[fd] {
			continue
		}
		for len(prog.ExtraFiles) <= fd-3 {
			prog.ExtraFiles = append(prog.ExtraFiles, nil)
		}
		if prog.ExtraFiles[fd-3] == nil {
			f := os.NewFile(uintptr(fd), name)
			prog.ExtraFiles[fd-3] = f
			passed = append(passed, f)
		}
	}
	return passed
}

// attachWire gives the program the two wire pipes as the next free fds and
// returns the variables that name them.
func attachWire(prog *exec.Cmd, w, r *os.File) []string {
	n := 3 + len(prog.ExtraFiles)
	prog.ExtraFiles = append(prog.ExtraFiles, w, r)
	return []string{wire.EnvWrite + "=" + strconv.Itoa(n), wire.EnvRead + "=" + strconv.Itoa(n+1)}
}

// matchRace re-runs the host as colony-host-race when the program was built
// with -race. In-process, the race detector slowed the simulation along with
// the program; realtime scores were measured that way, so keep them so.
func matchRace(prog string) {
	if raceHost {
		return
	}
	info, err := buildinfo.ReadFile(prog)
	if err != nil {
		return // not a Go program
	}
	race := false
	for _, s := range info.Settings {
		race = race || s.Key == "-race" && s.Value == "true"
	}
	self, err := os.Executable()
	if !race || err != nil {
		return
	}
	twin := filepath.Join(filepath.Dir(self), "colony-host-race")
	if _, err := os.Stat(twin); err == nil {
		syscall.Exec(twin, append([]string{twin}, os.Args[1:]...), os.Environ())
	}
}
