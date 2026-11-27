package levels

import "strings"

// A track is one language's curriculum: its own chapters, order, lessons and
// starters, played on the shared worlds and judges. The Go track is Chapters
// and All; every other track lives here and stays out of All, so Go-only
// systems (colony rewards, reviews, the VS Code workspace) never see it.
type Track struct {
	Language string
	Chapters []Chapter
	Levels   []*Level
}

// Tracks holds the non-Go tracks by language.
var Tracks = map[string]*Track{}

// TrackFor returns the chapters and missions of language ("" or "go" for Go).
func TrackFor(language string) ([]Chapter, []*Level, bool) {
	if language == "" || language == "go" {
		return Chapters, All, true
	}
	t, ok := Tracks[language]
	if !ok {
		return nil, nil, false
	}
	return t.Chapters, t.Levels, true
}

// trackMission is a mission of a non-Go track on the world of a Go level.
type trackMission struct {
	ID      string // "<chapter>-<n>-<slug>"; the track suffix is added
	World   string // the Go level whose map, judge and star targets it uses
	Starter string
	// Ar and En are the track's own lesson steps and hints, once written;
	// a non-empty Title or Goal replaces the world's.
	Ar, En *LevelText
}

// addTrack registers a track whose missions reuse Go worlds. A mission keeps
// the world's title and goal until its own lesson is written; its ID ends
// with the language ("3-1-long-row-py") so progress never mixes with Go's.
func addTrack(language, suffix string, chapters []Chapter, missions []trackMission) *Track {
	t := &Track{Language: language, Chapters: chapters}
	for _, m := range missions {
		world := trackWorlds[m.World]
		if world == nil {
			world = Get(m.World)
		}
		if world == nil {
			panic(language + " track: unknown world " + m.World)
		}
		chapter := 0
		if n, _, ok := strings.Cut(m.ID, "-"); ok {
			for _, c := range n {
				chapter = chapter*10 + int(c-'0')
			}
		}
		l := &Level{
			ID: m.ID + "-" + suffix, Language: language, Chapter: chapter,
			Title: world.Title, Goal: world.Goal, Starter: m.Starter,
			Lesson: lessonPending(language, false),
			Par:    world.Par, Gold: world.Gold, MaxTicks: world.MaxTicks, Setup: world.Setup,
		}
		if world.En != nil {
			l.En = &LevelText{Title: world.En.Title, Goal: world.En.Goal, Starter: m.Starter, Lesson: lessonPending(language, true)}
		}
		if m.Ar != nil {
			// the client keeps lesson answers per revision; bump it when a lesson changes
			l.LessonRevision = max(1, m.Ar.LessonRevision)
			l.Steps, l.Hints, l.Lesson = m.Ar.Steps, m.Ar.Hints, ""
			l.Title, l.Goal = or(m.Ar.Title, l.Title), or(m.Ar.Goal, l.Goal)
		}
		if m.En != nil && l.En != nil {
			l.En.LessonRevision = l.LessonRevision
			l.En.Steps, l.En.Hints, l.En.Lesson = m.En.Steps, m.En.Hints, ""
			l.En.Title, l.En.Goal = or(m.En.Title, l.En.Title), or(m.En.Goal, l.En.Goal)
		}
		t.Levels = append(t.Levels, l)
	}
	Tracks[language] = t
	return t
}

func or(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

func lessonPending(language string, english bool) string {
	if english {
		return "# Coming soon\n\nThe " + language + " lesson for this mission is being written. The goal above and the starter are ready."
	}
	return "# قريباً\n\nدرس " + language + " للمهمة دي لسه بيتكتب. الهدف اللي فوق والـ starter جاهزين."
}

// trackLevel finds a mission of any non-Go track.
func trackLevel(id string) *Level {
	for _, t := range Tracks {
		for _, l := range t.Levels {
			if l.ID == id {
				return l
			}
		}
	}
	return nil
}
