package main

import "os"

// runDir makes a fresh temporary folder for one player program, owned by the
// sandbox's player user when the sandbox is on.
func runDir(pattern string) (string, error) {
	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		return "", err
	}
	if err := sandboxOwn(dir); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}
