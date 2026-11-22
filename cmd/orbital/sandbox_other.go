//go:build !linux

package main

import (
	"errors"
	"os/exec"
)

// The hosted sandbox needs Linux (see aa_sandbox_linux.go); elsewhere the
// game only runs on localhost for the player at the keyboard.

func enableSandbox(uid, gid uint32) error {
	return errors.New("the sandbox needs Linux")
}

func sandboxOn() bool                  { return false }
func sandboxProcess(cmd *exec.Cmd)     {}
func sandboxOwn(paths ...string) error { return nil }
