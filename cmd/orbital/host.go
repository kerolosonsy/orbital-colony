package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// buildHost builds colony-host once per server start, for runs with
// ORBITAL_HOST=1. Missions then talk to the simulation over the wire
// protocol, the way programs in other languages will.
func buildHost(goBin, colonyDir string) (string, error) {
	dir, err := os.MkdirTemp("", "orbital-host-*")
	if err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "colony-host")
	r := &runner{goBin: goBin}
	out, err := r.goCmd(context.Background(), colonyDir, "build", "-o", bin, "./cmd/colony-host").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("build colony-host: %v\n%s", err, out)
	}
	// The host switches to this twin for -race programs. Without it (no cgo
	// for the race detector) they still run, on the faster plain host.
	r.goCmd(context.Background(), colonyDir, "build", "-race", "-o", bin+"-race", "./cmd/colony-host").Run()
	return bin, nil
}

// buildTags are the go build flags for a player program: with a host, the
// program talks to the simulation instead of embedding it.
func (r *runner) buildTags() []string {
	if r.host == "" {
		return nil
	}
	return []string{"-tags", "orbital_remote"}
}

// progCmd runs a built player program, beside the simulation when the
// runner has a host.
func (r *runner) progCmd(ctx context.Context, prog string) *exec.Cmd {
	return hostCmd(ctx, r.host, prog)
}

func hostCmd(ctx context.Context, host, prog string, args ...string) *exec.Cmd {
	if host == "" {
		return exec.CommandContext(ctx, prog, args...)
	}
	return exec.CommandContext(ctx, host, append([]string{prog}, args...)...)
}
