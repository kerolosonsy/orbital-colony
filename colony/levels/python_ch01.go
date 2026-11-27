package levels

// Python chapter 1: the lessons, hints and quiz of the Landing missions.
// Short and mission-first: the mission, one walkthrough, a quick try with a
// visual stepper, two things to watch, your turn. Each walkthrough's last
// frame is checked against the real python3 output (python_lessons_test.go).

func pyMarkdown(id, text string) LessonBlock {
	return LessonBlock{ID: id, Kind: "markdown", Text: text}
}

func pyQuestion(id, text string, options []string, answer int, feedback []string) LessonBlock {
	return LessonBlock{ID: id, Kind: "question", Text: text, Question: &LessonQuestion{Options: options, Answer: answer, Feedback: feedback}}
}

func pyWalkthrough(id, text, code string, frames []LessonFrame) LessonBlock {
	return LessonBlock{ID: id, Kind: "walkthrough", Text: text, Code: code, ExampleID: id, Walkthrough: &LessonWalkthrough{Frames: frames}}
}

func pySandbox(id, text, kind string, config map[string]any) LessonBlock {
	return LessonBlock{ID: id, Kind: "sandbox", Text: text, Sandbox: &LessonSandbox{Kind: kind, Config: config}}
}

// The steppers are the Go chapter's widgets, with Python names on the commands.
var pyCh01HarvestSandbox = map[string]any{
	"labels": ch01HarvestSandboxConfig["labels"],
	"tiles":  ch01HarvestSandboxConfig["tiles"],
	"frames": []map[string]any{
		{"position": 0, "harvested": []int{}, "action": ch01TextPair("استعداد", "Ready"), "caption": ch01TextPair("الدرون عند البداية.", "The drone is at the start.")},
		{"position": 1, "harvested": []int{}, "action": ch01TextPair("move(EAST)", "move(EAST)"), "caption": ch01TextPair("اتحرّك فوق الطحلب الأول.", "It moves onto the first moss.")},
		{"position": 1, "harvested": []int{1}, "action": ch01TextPair("harvest()", "harvest()"), "caption": ch01TextPair("harvest() بتحصد الخانة اللي هو عليها.", "harvest() collects the tile it is on.")},
	},
}

var pyCh01PlantingSandbox = map[string]any{
	"labels": ch01PlantingSandboxConfig["labels"],
	"frames": []map[string]any{
		{"ground": "unready", "plant": "empty", "action": ch01TextPair("البداية", "Start"), "caption": ch01TextPair("أرض regolith: لسه مينفعش تتزرع.", "Regolith: nothing grows here yet.")},
		{"ground": "ready", "plant": "empty", "action": ch01TextPair("till()", "till()"), "caption": ch01TextPair("till() بتحوّلها لتربة.", "till() turns it into soil.")},
		{"ground": "ready", "plant": "planted", "action": ch01TextPair("plant(MOSS)", "plant(MOSS)"), "caption": ch01TextPair("دلوقتي plant(MOSS) تنفع.", "Now plant(MOSS) works.")},
	},
}

// pyLessonText is one mission's lesson in both languages.
type pyLessonText struct{ Ar, En LevelText }

// pythonLessons and pythonQuizzes hold every written Python chapter, by the
// Go world a mission plays on and by chapter. Later chapters add to them
// with registerPythonChapter.
var pythonLessons = map[string]pyLessonText{
	"1-1-first-signal": {
		Ar: LevelText{
			Hints: []string{
				"كل ~colony.move(colony.EAST)~ بتحرّك الدرون خطوة واحدة يمين.",
				"المنارة عند x = 3 والدرون بيبدأ عند x = 0.",
				"الـstarter عامل خطوة واحدة؛ فاضل خطوتين.",
			},
			Steps: []LessonStep{
				{ID: "py11.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py11.mission", "1. وصّل الدرون للمنارة 📡، 3 خانات شرقه.\n2. كل ~colony.move(colony.EAST)~ = خطوة واحدة.\n3. الـstarter عامل خطوة؛ كمّل الباقي.")}},
				{ID: "py11.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py11.order", "Python بتنفّذ البرنامج من فوق لتحت، سطر سطر. مفيش ~main~ إجباري: البرنامج بيبدأ من أول سطر.",
					"print(\"drone ready\")\nprint(\"beacon ahead\")",
					[]LessonFrame{{Line: 0, Caption: "تابع: أنهي رسالة هتظهر الأول؟"}, {Line: 1, Caption: "أول سطر بيطبع.", Output: "drone ready"}, {Line: 2, Caption: "التاني بييجي بعده.", Output: "drone ready\nbeacon ahead"}})}},
				{ID: "py11.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py11.predict", "الدرون بدأ عند (0, 0). هيبقى فين بعد الكود ده؟\n\n~~~python\nimport colony\n\ncolony.move(colony.EAST)\ncolony.move(colony.NORTH)\n~~~",
						[]string{"(1, 1)", "(1, 0)", "(0, 1)"}, 0, []string{"صح: خطوة يمين وبعدها خطوة لفوق.", "فيه سطر تاني بعد EAST: NORTH بيطلّعه لفوق.", "EAST بتتنفّذ الأول وبتغيّر x."}),
					pySandbox("py11.route", "تابع مكان الدرون مع كل أمر.", "ch01-route-stepper", ch01SignalSandboxConfig),
				}},
				{ID: "py11.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py11.watch", "- ~import colony~ أول سطر: من غيره Python متعرفش يعني إيه ~colony~.\n- ~EAST~ اتجاه، مش عدد خانات: كل ~move~ خطوة واحدة.")}},
				{ID: "py11.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py11.turn", "كمّل البرنامج وشغّله (Ctrl/⌘ + Enter)، وراقب الدرون خطوة خطوة.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Each ~colony.move(colony.EAST)~ moves the drone one step right.",
				"The beacon is at x = 3 and the drone starts at x = 0.",
				"The starter already takes one step; two are left.",
			},
			Steps: []LessonStep{
				{ID: "py11.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py11.mission", "1. Guide the drone to the beacon 📡, 3 tiles east.\n2. Each ~colony.move(colony.EAST)~ is one step.\n3. The starter takes one step; finish the rest.")}},
				{ID: "py11.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py11.order", "Python runs a program from top to bottom, line by line. There is no required ~main~: the program starts at its first line.",
					"print(\"drone ready\")\nprint(\"beacon ahead\")",
					[]LessonFrame{{Line: 0, Caption: "Watch: which message appears first?"}, {Line: 1, Caption: "The first line prints.", Output: "drone ready"}, {Line: 2, Caption: "The second comes next.", Output: "drone ready\nbeacon ahead"}})}},
				{ID: "py11.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py11.predict", "The drone starts at (0, 0). Where is it after this code?\n\n~~~python\nimport colony\n\ncolony.move(colony.EAST)\ncolony.move(colony.NORTH)\n~~~",
						[]string{"(1, 1)", "(1, 0)", "(0, 1)"}, 0, []string{"Right: one step east, then one step up.", "There is another line after EAST: NORTH moves it up.", "EAST runs first and changes x."}),
					pySandbox("py11.route", "Follow the drone's position after each command.", "ch01-route-stepper", ch01SignalSandboxConfig),
				}},
				{ID: "py11.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py11.watch", "- ~import colony~ comes first: without it Python does not know what ~colony~ is.\n- ~EAST~ is a direction, not a distance: each ~move~ is one step.")}},
				{ID: "py11.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py11.turn", "Finish the program, run it (Ctrl/⌘ + Enter), and watch the drone step by step.")}},
			},
		},
	},
	"1-2-first-harvest": {
		Ar: LevelText{
			Hints: []string{
				"~colony.harvest()~ بتحصد الخانة اللي الدرون واقف عليها دلوقتي.",
				"كل طحلب محتاج خطوة يمين وبعدها حصاد.",
				"الـstarter عمل خطوة وحصاد مرة؛ كرّرهم للطحلبين الباقيين.",
			},
			Steps: []LessonStep{
				{ID: "py12.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py12.mission", "1. احصد التلات طحالب 🌿 اللي يمينك.\n2. ~colony.harvest()~ بتحصد الخانة اللي الدرون عليها.\n3. اتحرّك الأول، احصد بعدين.")}},
				{ID: "py12.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py12.call", "الدالة بتتنفّذ بس لما تناديها بالأقواس ~()~. اسمها لوحده من غير أقواس مش بيعمل حاجة.",
					"def harvest():\n    print(\"harvest\")\n\nharvest\nharvest()",
					[]LessonFrame{{Line: 0, Caption: "خد بالك من آخر سطرين: واحد بأقواس وواحد من غيرها."}, {Line: 1, Caption: "~def~ بتعرّف الدالة… لسه متنفّذتش."}, {Line: 4, Caption: "اسمها من غير أقواس: مفيش نداء، مفيش ناتج."}, {Line: 5, Caption: "بالأقواس: نداء."}, {Line: 2, Caption: "جسم الدالة اشتغل.", Output: "harvest"}})}},
				{ID: "py12.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py12.predict", "الكود ده هيحصد كام مرة؟\n\n~~~python\ncolony.move(colony.EAST)\ncolony.harvest\ncolony.harvest()\n~~~",
						[]string{"مرتين", "مرة واحدة", "ولا مرة"}, 1, []string{"السطر التاني من غير أقواس: مش نداء.", "صح: النداء الوحيد هو اللي بالأقواس.", "السطر الأخير فيه أقواس: ده نداء حقيقي."}),
					pySandbox("py12.harvest", "حرّك الدرون وبعدين تابع أثر ~harvest()~.", "ch01-harvest-call", pyCh01HarvestSandbox),
				}},
				{ID: "py12.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py12.watch", "- ~harvest()~ مالهاش arguments، بس الأقواس لازم.\n- الحصاد بيحصل مكان الدرون وقت النداء.")}},
				{ID: "py12.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py12.turn", "كمّل الحركة والحصاد للطحالب كلها، وشغّل.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~colony.harvest()~ collects the tile the drone stands on now.",
				"Each moss needs one step right, then a harvest.",
				"The starter moves and harvests once; repeat for the other two.",
			},
			Steps: []LessonStep{
				{ID: "py12.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py12.mission", "1. Harvest the 3 moss plants 🌿 to your right.\n2. ~colony.harvest()~ collects the tile the drone is on.\n3. Move first, then harvest.")}},
				{ID: "py12.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py12.call", "A function runs only when you call it with parentheses ~()~. Its name alone, without them, does nothing.",
					"def harvest():\n    print(\"harvest\")\n\nharvest\nharvest()",
					[]LessonFrame{{Line: 0, Caption: "Watch the last two lines: one with parentheses, one without."}, {Line: 1, Caption: "~def~ defines the function… it has not run."}, {Line: 4, Caption: "Its name without parentheses: no call, no output."}, {Line: 5, Caption: "With parentheses: a call."}, {Line: 2, Caption: "The function body runs.", Output: "harvest"}})}},
				{ID: "py12.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py12.predict", "How many times does this code harvest?\n\n~~~python\ncolony.move(colony.EAST)\ncolony.harvest\ncolony.harvest()\n~~~",
						[]string{"Twice", "Once", "Never"}, 1, []string{"The second line has no parentheses: not a call.", "Right: only the line with parentheses is a call.", "The last line has parentheses: that is a real call."}),
					pySandbox("py12.harvest", "Move the drone, then follow what ~harvest()~ does.", "ch01-harvest-call", pyCh01HarvestSandbox),
				}},
				{ID: "py12.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py12.watch", "- ~harvest()~ takes no arguments, but the parentheses are required.\n- The harvest happens where the drone is at the time of the call.")}},
				{ID: "py12.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py12.turn", "Finish the moves and harvests for every moss, and run it.")}},
			},
		},
	},
	"1-3-planting": {
		Ar: LevelText{
			Hints: []string{
				"~colony.till()~ بتحوّل الـregolith لتربة.",
				"~colony.plant(colony.MOSS)~ محتاجة تربة متجهّزة.",
				"لكل خانة من التلاتة: move، وtill، وplant.",
			},
			Steps: []LessonStep{
				{ID: "py13.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py13.mission", "1. ازرع طحالب 🌱 في التلات خانات يمينك.\n2. جهّز الأرض الأول: ~colony.till()~.\n3. بعدها ازرع: ~colony.plant(colony.MOSS)~.")}},
				{ID: "py13.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py13.argument", "اللي جوه الأقواس اسمه argument: بتقول للدالة تشتغل على إيه. نفس الدالة، argument مختلف، نتيجة مختلفة.",
					"def plant(kind):\n    print(\"plant\", kind)\n\nplant(\"moss\")\nplant(\"lichen\")",
					[]LessonFrame{{Line: 0, Caption: "الدالة هتتنادى مرتين، بقيمتين مختلفتين."}, {Line: 4, Caption: "نداء بـ \"moss\"."}, {Line: 2, Caption: "~kind~ جوه الدالة = \"moss\".", Variables: []LessonVariable{{Name: "kind", Value: "'moss'"}}, Output: "plant moss"}, {Line: 5, Caption: "نداء تاني بـ \"lichen\".", Output: "plant moss"}, {Line: 2, Caption: "نفس الدالة، قيمة تانية.", Variables: []LessonVariable{{Name: "kind", Value: "'lichen'"}}, Output: "plant moss\nplant lichen"}})}},
				{ID: "py13.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py13.predict", "أنهي ترتيب صح عشان تزرع في أرض لسه متجهّزتش؟", []string{"~plant~ وبعدين ~till~", "~till~ وبعدين ~plant~", "~plant~ بس"}, 1,
						[]string{"الزرع قبل التجهيز مش هيمسك.", "صح: جهّز الأرض، وبعدين ازرع.", "الـregolith محتاج till الأول."}),
					pySandbox("py13.planting", "تابع حالة الأرض مع كل أمر.", "ch01-planting-state", pyCh01PlantingSandbox),
				}},
				{ID: "py13.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py13.watch", "- ~MOSS~ مكتوبة capital: ده اسم ثابت جاي من ~colony~.\n- ~plant~ من غير ~till~ قبلها مش هتزرع حاجة.")}},
				{ID: "py13.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py13.turn", "لكل خانة: اتحرّك، جهّز، ازرع. وبعدين شغّل.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~colony.till()~ turns regolith into soil.",
				"~colony.plant(colony.MOSS)~ needs prepared soil.",
				"For each of the three tiles: move, till, plant.",
			},
			Steps: []LessonStep{
				{ID: "py13.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py13.mission", "1. Plant moss 🌱 on the 3 tiles to your right.\n2. Prepare the ground first: ~colony.till()~.\n3. Then plant: ~colony.plant(colony.MOSS)~.")}},
				{ID: "py13.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py13.argument", "What goes inside the parentheses is an argument: it tells the function what to work on. Same function, different argument, different result.",
					"def plant(kind):\n    print(\"plant\", kind)\n\nplant(\"moss\")\nplant(\"lichen\")",
					[]LessonFrame{{Line: 0, Caption: "The function is called twice, with two different values."}, {Line: 4, Caption: "A call with \"moss\"."}, {Line: 2, Caption: "Inside the function, ~kind~ = \"moss\".", Variables: []LessonVariable{{Name: "kind", Value: "'moss'"}}, Output: "plant moss"}, {Line: 5, Caption: "Another call, with \"lichen\".", Output: "plant moss"}, {Line: 2, Caption: "Same function, another value.", Variables: []LessonVariable{{Name: "kind", Value: "'lichen'"}}, Output: "plant moss\nplant lichen"}})}},
				{ID: "py13.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py13.predict", "Which order plants on ground that is not prepared yet?", []string{"~plant~ then ~till~", "~till~ then ~plant~", "Only ~plant~"}, 1,
						[]string{"Planting before preparing does not take.", "Right: prepare the ground, then plant.", "Regolith needs till first."}),
					pySandbox("py13.planting", "Follow the ground's state after each command.", "ch01-planting-state", pyCh01PlantingSandbox),
				}},
				{ID: "py13.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py13.watch", "- ~MOSS~ is in capitals: it is a constant name from ~colony~.\n- ~plant~ without ~till~ before it plants nothing.")}},
				{ID: "py13.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py13.turn", "For each tile: move, prepare, plant. Then run it.")}},
			},
		},
	},
}

var pythonQuizzes = map[int][]QuizQuestion{
	1: {
		{QuizText: QuizText{Question: "Python بتنفّذ البرنامج بأنهي ترتيب؟", Options: []string{"من تحت لفوق", "من فوق لتحت، سطر سطر", "بترتيب عشوائي"}, Explanation: "السطور بتتنفّذ ورا بعض من أول سطر."}, Answer: 1,
			En: QuizText{Question: "In what order does Python run a program?", Options: []string{"Bottom to top", "Top to bottom, line by line", "In random order"}, Explanation: "Lines run one after another from the first line."}},
		{QuizText: QuizText{Question: "ليه بنكتب ~import colony~ في أول البرنامج؟", Options: []string{"عشان Python تعرف مكتبة colony وأوامرها", "عشان البرنامج يشتغل أسرع", "مش لازم خالص"}, Explanation: "من غير import، الاسم colony مش معروف وPython هتطلع NameError."}, Answer: 0,
			En: QuizText{Question: "Why do we write ~import colony~ at the top?", Options: []string{"So Python knows the colony library and its commands", "So the program runs faster", "It is not needed"}, Explanation: "Without the import, the name colony is unknown and Python raises NameError."}},
		{QuizText: QuizText{Question: "إيه اللي بيحصل لما تكتب ~colony.harvest~ من غير أقواس؟", Options: []string{"بيحصد عادي", "ولا حاجة: الدالة متنادتش", "الدرون بيرجع للبداية"}, Explanation: "اسم الدالة لوحده مش نداء؛ الأقواس هي اللي بتشغّلها."}, Answer: 1,
			En: QuizText{Question: "What happens when you write ~colony.harvest~ without parentheses?", Options: []string{"It harvests as usual", "Nothing: the function is not called", "The drone returns to the start"}, Explanation: "A function's name alone is not a call; the parentheses run it."}},
		{QuizText: QuizText{Question: "لو حصدت قبل ما تتحرك، هتحصد فين؟", Options: []string{"أقرب نبات", "مكان الدرون الحالي", "المكان اللي رايح له"}, Explanation: "الأوامر بالترتيب، والحصاد بيستخدم المكان الحالي."}, Answer: 1,
			En: QuizText{Question: "If you harvest before moving, which tile is harvested?", Options: []string{"The nearest plant", "The drone's current tile", "The tile it is heading to"}, Explanation: "Commands run in order, and harvesting uses the current tile."}},
		{QuizText: QuizText{Question: "في ~colony.plant(colony.MOSS)~، ~colony.MOSS~ اسمها إيه؟", Options: []string{"دالة", "argument بنبعته للدالة", "اسم ملف"}, Explanation: "اللي جوه الأقواس argument: بيقول لـ plant تزرع إيه."}, Answer: 1,
			En: QuizText{Question: "In ~colony.plant(colony.MOSS)~, what is ~colony.MOSS~?", Options: []string{"A function", "An argument passed to the function", "A file name"}, Explanation: "What is inside the parentheses is an argument: it tells plant what to plant."}},
	},
}

// registerPythonChapter adds a chapter's lessons and quiz. Package variables
// are initialized before any init function, so python.go's init sees them.
func registerPythonChapter(n int, lessons map[string]pyLessonText, quiz []QuizQuestion) bool {
	for world, lesson := range lessons {
		pythonLessons[world] = lesson
	}
	pythonQuizzes[n] = quiz
	return true
}
