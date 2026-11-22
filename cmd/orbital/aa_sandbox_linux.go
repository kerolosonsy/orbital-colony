//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// The hosted sandbox. A public server runs strangers' Go code, so every
// program it starts (the go tool, missions, labs, colony programs) runs as an
// unprivileged player user with resource limits, never as the server's own
// user. Account data stays in a root-only folder the player user cannot read.

const sandboxLimitsArg = "__orbital_limits"

// sandboxUser is the identity player code runs as; nil means the sandbox is off.
var sandboxUser *syscall.Credential

// player processes: threads count against NPROC on Linux, so the cap is loose
// enough for go build and a busy colony, tight enough to stop a fork bomb.
var sandboxLimits = []struct {
	resource int
	value    uint64
}{
	{syscall.RLIMIT_NOFILE, 1024},
	{syscall.RLIMIT_FSIZE, 256 << 20},
	{syscall.RLIMIT_CORE, 0},
	{6 /* RLIMIT_NPROC */, 2048},
}

// init runs first (the file name sorts first): a wrapped child sets its
// limits, then becomes the real program.
func init() {
	if len(os.Args) < 3 || os.Args[1] != sandboxLimitsArg {
		return
	}
	for _, l := range sandboxLimits {
		lim := &syscall.Rlimit{Cur: l.value, Max: l.value}
		if err := syscall.Setrlimit(l.resource, lim); err != nil {
			fmt.Fprintln(os.Stderr, "sandbox limits:", err)
			os.Exit(126)
		}
	}
	path := os.Args[2]
	err := syscall.Exec(path, os.Args[3:], os.Environ())
	fmt.Fprintln(os.Stderr, "sandbox exec:", err)
	os.Exit(126)
}

// enableSandbox turns the sandbox on for uid/gid; the server must run as root
// so it can start programs as another user.
func enableSandbox(uid, gid uint32) error {
	if os.Geteuid() != 0 {
		return errors.New("the sandbox needs the server to run as root (inside its container)")
	}
	if uid == 0 {
		return errors.New("the player user must not be root")
	}
	sandboxUser = &syscall.Credential{Uid: uid, Gid: gid, NoSetGroups: true}
	return nil
}

func sandboxOn() bool { return sandboxUser != nil }

// sandboxProcess makes cmd start as the player user, through the limits wrapper.
func sandboxProcess(cmd *exec.Cmd) {
	if sandboxUser == nil {
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	cmd.SysProcAttr.Credential = sandboxUser
	cmd.Args = append([]string{self, sandboxLimitsArg, cmd.Path}, cmd.Args...)
	cmd.Path = self
}

// sandboxOwn hands files the server prepared for a player program to the
// player user, so the program can read and write them.
func sandboxOwn(paths ...string) error {
	if sandboxUser == nil {
		return nil
	}
	for _, root := range paths {
		err := filepath.Walk(root, func(path string, _ os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			return os.Lchown(path, int(sandboxUser.Uid), int(sandboxUser.Gid))
		})
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
