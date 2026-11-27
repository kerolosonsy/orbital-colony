package levels

import (
	"os/exec"
	"strings"
	"testing"
)

// Every written Python lesson must have the same shape in both languages,
// valid questions, walkthrough frames inside their code, and a final frame
// whose output is what python3 really prints.
func TestPythonLessons(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not on PATH")
	}
	checked := map[string]bool{}
	for _, l := range Python.Levels {
		if len(l.Steps) == 0 {
			t.Errorf("%s has no lesson yet", l.ID)
			continue
		}
		t.Run(l.ID, func(t *testing.T) {
			if l.LessonRevision < 1 || l.En == nil || l.En.LessonRevision != l.LessonRevision {
				t.Fatal("a written lesson needs a revision, the same in both languages")
			}
			if len(l.En.Steps) != len(l.Steps) {
				t.Fatal("English lesson missing or a different number of steps")
			}
			if len(l.Hints) != 3 || len(l.En.Hints) != 3 {
				t.Fatalf("want 3 hints in each language, got %d and %d", len(l.Hints), len(l.En.Hints))
			}
			for i, step := range l.Steps {
				en := l.En.Steps[i]
				if step.ID != en.ID || len(step.Blocks) != len(en.Blocks) {
					t.Fatalf("step %s: translations differ in shape", step.ID)
				}
				for j, block := range step.Blocks {
					other := en.Blocks[j]
					if block.ID != other.ID || block.Kind != other.Kind || block.Code != other.Code {
						t.Fatalf("block %s: translations differ", block.ID)
					}
					switch block.Kind {
					case "question":
						for _, b := range []LessonBlock{block, other} {
							q := b.Question
							if q == nil || q.Answer < 0 || q.Answer >= len(q.Options) || len(q.Feedback) != len(q.Options) {
								t.Fatalf("question %s is malformed", b.ID)
							}
						}
					case "walkthrough":
						if len(block.Walkthrough.Frames) != len(other.Walkthrough.Frames) {
							t.Fatalf("walkthrough %s: translations have different frames", block.ID)
						}
						lines := strings.Count(block.Code, "\n") + 1
						shown := ""
						for _, f := range block.Walkthrough.Frames {
							if f.Line < 0 || f.Line > lines {
								t.Fatalf("walkthrough %s: frame line %d outside the code", block.ID, f.Line)
							}
							// each frame shows all the output so far: it only grows
							if !strings.HasPrefix(f.Output, shown) {
								t.Fatalf("walkthrough %s: frame at line %d drops output %q", block.ID, f.Line, shown)
							}
							shown = f.Output
						}
						if checked[block.ID] {
							continue
						}
						checked[block.ID] = true
						out, err := exec.Command(python, "-c", block.Code).CombinedOutput()
						if err != nil {
							t.Fatalf("walkthrough %s does not run: %v\n%s", block.ID, err, out)
						}
						frames := block.Walkthrough.Frames
						if got, want := strings.TrimRight(string(out), "\n"), frames[len(frames)-1].Output; got != want {
							t.Fatalf("walkthrough %s: python prints %q, last frame says %q", block.ID, got, want)
						}
					case "sandbox":
						if block.Sandbox == nil || block.Sandbox.Kind == "" {
							t.Fatalf("sandbox %s has no kind", block.ID)
						}
					}
				}
			}
		})
	}
	for _, c := range Python.Chapters {
		for i, q := range c.Quiz {
			if q.Answer < 0 || q.Answer >= len(q.Options) || len(q.En.Options) != len(q.Options) || q.Question == "" || q.En.Question == "" {
				t.Fatalf("python chapter %d quiz question %d is malformed", c.N, i)
			}
		}
		if len(c.Quiz) != 0 && len(c.Quiz) != 5 {
			t.Fatalf("python chapter %d: a quiz has 5 questions, got %d", c.N, len(c.Quiz))
		}
	}
}
