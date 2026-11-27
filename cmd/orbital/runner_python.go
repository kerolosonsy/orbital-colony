package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"orbital/colony/levels"
)

// Python missions run main.py with python3 beside the simulation in
// colony-host; colony.py (colony/clients/python) speaks the wire protocol.

var (
	wireHostOnce sync.Once
	wireHost     string
	wireHostErr  error
)

// wireHostPath is the colony-host binary for languages that always run beside
// the simulation. It is the runner's host when ORBITAL_HOST=1, otherwise one
// built on first use.
func (r *runner) wireHostPath() (string, error) {
	if r.host != "" {
		return r.host, nil
	}
	wireHostOnce.Do(func() { wireHost, wireHostErr = buildHost(r.goBin, r.colonyDir) })
	return wireHost, wireHostErr
}

func pythonBin() (string, error) {
	names := []string{"python3"}
	if runtime.GOOS == "windows" {
		names = []string{"python", "py"}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("python3 is not on PATH")
}

var pythonFileLine = regexp.MustCompile(`File "(?:[^"]*/)?main\.py", line (\d+)`)

// pythonCompileError finds a SyntaxError or IndentationError in main.py,
// which Python reports before running anything, and its line.
func pythonCompileError(stderr string) (compileError, bool) {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	last := lines[len(lines)-1]
	if !strings.HasPrefix(last, "SyntaxError") && !strings.HasPrefix(last, "IndentationError") && !strings.HasPrefix(last, "TabError") {
		return compileError{}, false
	}
	ce := compileError{File: "main.py", Msg: last}
	if m := pythonFileLine.FindAllStringSubmatch(stderr, -1); len(m) > 0 {
		ce.Line, _ = strconv.Atoi(m[len(m)-1][1])
	}
	return ce, true
}

// RunPython plays a mission with a Python program.
func (r *runner) RunPython(ctx context.Context, lvl *levels.Level, code string) (*runResponse, error) {
	lang := contextLang(ctx)
	host, err := r.wireHostPath()
	if err != nil {
		return nil, err
	}
	python, err := pythonBin()
	if err != nil {
		return nil, err
	}
	dir, err := runDir("orbital-py-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	client := filepath.Join(r.colonyDir, "clients", "python")
	for _, name := range []string{"colony.py", "colony_enums.py"} {
		b, err := os.ReadFile(filepath.Join(client, name))
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.py"), []byte(code), 0o644); err != nil {
		return nil, err
	}
	// colony.py records each line main.py runs here, for the step replay.
	frames, traced := createSingleRunTrace(dir)
	var env []string
	if traced {
		env = []string{"ORBITAL_USER_TRACE=" + frames}
	}
	if err := sandboxOwn(dir); err != nil {
		return nil, err
	}
	// -B: no __pycache__ in the run folder; -u: output as it happens.
	resp, err := r.play(ctx, lvl, dir, &runResponse{Events: []json.RawMessage{}}, "", host, env, python, "-B", "-u", "main.py")
	if err != nil || resp == nil {
		return resp, err
	}
	if traced && resp.Phase == "run" {
		events, _ := os.ReadFile(filepath.Join(dir, "trace.jsonl"))
		resp.Trace = singleRunTrace(frames, events, resp.Stdout, resp.Failure != "runtime", lang)
	}
	if ce, ok := pythonCompileError(resp.Stderr); ok {
		resp.Phase, resp.Failure = "compile", "compile"
		resp.CompileErrors = []compileError{ce}
		resp.CompileOutput = resp.Stderr
		resp.Result.Message = tr(lang, "البرنامج فيه خطأ في الكتابة (syntax). صلّحه وجرّب تاني.", "The program has a syntax error. Fix it and try again.")
	}
	return resp, nil
}
