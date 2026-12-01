package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"orbital/colony/internal/wire"
)

// passThrough has nothing to pass: Windows children only inherit handles
// named explicitly, and the game passes none there.
func passThrough(*exec.Cmd, map[int]bool) []*os.File { return nil }

// attachWire lets the program inherit the two wire pipes and names their
// handles. os.NewFile in Go, or msvcrt.open_osfhandle in Python, opens them.
func attachWire(prog *exec.Cmd, w, r *os.File) []string {
	if prog.SysProcAttr == nil {
		prog.SysProcAttr = &syscall.SysProcAttr{}
	}
	for _, f := range []*os.File{w, r} {
		// the list only shares handles already marked inheritable
		if err := syscall.SetHandleInformation(syscall.Handle(f.Fd()), syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
			check(err)
		}
	}
	prog.SysProcAttr.AdditionalInheritedHandles = append(prog.SysProcAttr.AdditionalInheritedHandles, syscall.Handle(w.Fd()), syscall.Handle(r.Fd()))
	return []string{wire.EnvWrite + "=" + strconv.FormatUint(uint64(w.Fd()), 10), wire.EnvRead + "=" + strconv.FormatUint(uint64(r.Fd()), 10)}
}

// matchRace keeps one host on Windows, which cannot replace a running process.
func matchRace(string) {}
