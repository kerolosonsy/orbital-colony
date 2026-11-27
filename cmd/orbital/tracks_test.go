package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"orbital/colony/levels"
)

// /api/levels serves one track at a time: Go by default, others on request,
// and the tracks never mix.
func TestLevelsAPIServesOneTrack(t *testing.T) {
	get := func(query string) (int, []levels.Chapter, []levels.Level) {
		rec := httptest.NewRecorder()
		(&server{}).levels(rec, httptest.NewRequest(http.MethodGet, "/api/levels"+query, nil))
		var body struct {
			Chapters []levels.Chapter
			Levels   []levels.Level
		}
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, body.Chapters, body.Levels
	}
	code, _, goLevels := get("")
	if code != 200 || len(goLevels) != len(levels.All) {
		t.Fatalf("go track: %d, %d levels", code, len(goLevels))
	}
	for _, l := range goLevels {
		if l.Language != "" {
			t.Fatalf("python mission %s in the Go track", l.ID)
		}
	}
	code, chapters, pyLevels := get("?track=python")
	if code != 200 || len(chapters) != len(levels.Python.Chapters) || len(pyLevels) != len(levels.Python.Levels) {
		t.Fatalf("python track: %d, %d chapters, %d levels", code, len(chapters), len(pyLevels))
	}
	for _, l := range pyLevels {
		if l.Language != "python" || !strings.HasSuffix(l.ID, "-py") || !strings.HasPrefix(l.Starter, "import colony") && !strings.HasPrefix(l.Starter, "import ") && !strings.HasPrefix(l.Starter, "from ") {
			t.Fatalf("bad python mission %+v", l.ID)
		}
		if levels.Get(l.ID) == nil {
			t.Fatalf("%s: not found by id (preview and run need it)", l.ID)
		}
	}
	if code, _, _ := get("?track=cobol"); code != http.StatusNotFound {
		t.Fatalf("unknown track: %d", code)
	}
}

// A Python mission opens in VS Code as main.py, with the colony client beside
// it for completion, and a main.go an older version wrote becomes main.py.
func TestWorkspaceOpensPythonMissionAsPython(t *testing.T) {
	colonyDir, _ := filepath.Abs("../../colony")
	root := t.TempDir()
	rel, _ := filepath.Rel(root, colonyDir) // as the server keeps it: relative to workspace/
	ws := &workspace{root: root, colonyRel: rel}
	l := levels.Get("1-1-first-signal-py")
	code := "import colony\n\ncolony.move(colony.EAST)\n"
	path, err := ws.open(l, map[string]string{"main.py": code})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "main.py" {
		t.Fatalf("opened %s", path)
	}
	dir := filepath.Dir(path)
	if b, _ := os.ReadFile(path); string(b) != code {
		t.Fatalf("main.py = %q", b)
	}
	for _, name := range []string{"colony.py", "colony_enums.py"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "main.go")); !os.IsNotExist(err) {
		t.Fatal("a Python mission must not get main.go")
	}
	files, _, err := ws.read(l)
	if err != nil || files["main.py"] != code {
		t.Fatalf("read back: %v %q", err, files)
	}

	l2 := levels.Get("1-2-first-harvest-py")
	old := filepath.Join(ws.root, l2.ID, "main.go")
	os.MkdirAll(filepath.Dir(old), 0o755)
	saved := "import colony\n\ncolony.harvest()\n"
	os.WriteFile(old, []byte(saved), 0o644)
	path, err = ws.open(l2, map[string]string{"main.py": "browser copy"})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != saved {
		t.Fatalf("the player's saved code must move to main.py, got %q", b)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old main.go is still there")
	}
}
