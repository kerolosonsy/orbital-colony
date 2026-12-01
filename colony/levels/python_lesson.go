package levels

// A compact way to write a Python lesson once for both languages: every text
// is an {Arabic, English} pair, and build() makes the usual five steps
// (mission, idea with a walkthrough, try it, watch out, your turn).

type pyT [2]string // {Arabic, English}

type pyFrame struct {
	Line int
	Cap  pyT
	Vars []LessonVariable
	Out  string
}

type pyLesson struct {
	ID      string // step id prefix, e.g. "py91"
	Goal    pyT    // optional: replaces the world's goal
	Hints   [3]pyT
	Mission pyT
	Idea    pyT
	Code    string
	Frames  []pyFrame
	Q       pyT
	Opts    []pyT
	Answer  int
	FB      []pyT
	Box     *LessonSandbox // optional widget; its Config holds {ar, en} pairs
	BoxText pyT
	Watch   pyT
	Turn    pyT
}

func (p pyLesson) text(lang int) LevelText {
	steps := []string{"المهمة", "الفكرة", "جرّب", "خد بالك", "دورك"}
	if lang == 1 {
		steps = []string{"Mission", "Idea", "Try it", "Watch out", "Your turn"}
	}
	frames := make([]LessonFrame, len(p.Frames))
	for i, f := range p.Frames {
		frames[i] = LessonFrame{Line: f.Line, Caption: f.Cap[lang], Variables: f.Vars, Output: f.Out}
	}
	opts, fb := make([]string, len(p.Opts)), make([]string, len(p.FB))
	for i := range p.Opts {
		opts[i] = p.Opts[i][lang]
	}
	for i := range p.FB {
		fb[i] = p.FB[i][lang]
	}
	try := []LessonBlock{pyQuestion(p.ID+".predict", p.Q[lang], opts, p.Answer, fb)}
	if p.Box != nil {
		try = append(try, LessonBlock{ID: p.ID + ".box", Kind: "sandbox", Text: p.BoxText[lang], Sandbox: p.Box})
	}
	hints := make([]string, 3)
	for i, h := range p.Hints {
		hints[i] = h[lang]
	}
	return LevelText{
		Goal:  p.Goal[lang],
		Hints: hints,
		Steps: []LessonStep{
			{ID: p.ID + ".mission-step", Title: steps[0], Blocks: []LessonBlock{pyMarkdown(p.ID+".mission", p.Mission[lang])}},
			{ID: p.ID + ".idea-step", Title: steps[1], Blocks: []LessonBlock{pyWalkthrough(p.ID+".walk", p.Idea[lang], p.Code, frames)}},
			{ID: p.ID + ".try-step", Title: steps[2], Blocks: try},
			{ID: p.ID + ".watch-step", Title: steps[3], Blocks: []LessonBlock{pyMarkdown(p.ID+".watch", p.Watch[lang])}},
			{ID: p.ID + ".turn-step", Title: steps[4], Blocks: []LessonBlock{pyMarkdown(p.ID+".turn", p.Turn[lang])}},
		},
	}
}

func (p pyLesson) build() pyLessonText { return pyLessonText{Ar: p.text(0), En: p.text(1)} }

// pyQuiz builds one quiz question from {Arabic, English} pairs.
func pyQuiz(q pyT, opts []pyT, answer int, why pyT) QuizQuestion {
	ar, en := make([]string, len(opts)), make([]string, len(opts))
	for i, o := range opts {
		ar[i], en[i] = o[0], o[1]
	}
	return QuizQuestion{QuizText: QuizText{Question: q[0], Options: ar, Explanation: why[0]}, Answer: answer,
		En: QuizText{Question: q[1], Options: en, Explanation: why[1]}}
}

// v is a walkthrough variable.
func v(name, value string) LessonVariable { return LessonVariable{Name: name, Value: value} }

// pyLessons builds a chapter's lessons, keyed by world.
func pyLessons(byWorld map[string]pyLesson) map[string]pyLessonText {
	out := make(map[string]pyLessonText, len(byWorld))
	for world, l := range byWorld {
		out[world] = l.build()
	}
	return out
}
