package levels

// Python chapter 5, Functions: def, parameters with defaults, return, and
// functions as values: a dict of commands and a closure that counts.

var _ = registerPythonChapter(5, map[string]pyLessonText{
	"5-1-functions": {
		Ar: LevelText{
			Hints: []string{
				"اكتب ~def harvest_row(n, d):~ بتحصد ~n~ خانة وهي ماشية في الاتجاه ~d~.",
				"جوه الدالة: loop على ~range(n)~؛ احصد، واتحرّك لو دي مش آخر خانة.",
				"بين الصفوف اطلع خانتين ~NORTH~، والصفوف بالترتيب: ~EAST~ وبعدين ~WEST~ وبعدين ~EAST~.",
			},
			Steps: []LessonStep{
				{ID: "py51.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py51.mission", "1. احصد 3 صفوف، كل صف 8 طحالب، وبين كل صف والتاني خانتين.\n2. اكتب دالة بتحصد صف، وناديها 3 مرات.\n3. نفس الدالة، اتجاه مختلف.")}},
				{ID: "py51.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py51.def", "~def~ بتعرّف دالة بـ parameters. ~return~ بترجّع قيمة للي نادى. والـ parameter ممكن ياخد قيمة افتراضية (~size=1~) لو النداء مبعتهاش.",
					"def steps(n, size=1):\n    return n * size\n\nprint(steps(3))\nprint(steps(3, 2))",
					[]LessonFrame{{Line: 0, Caption: "نداءين: واحد من غير ~size~ وواحد بيها."}, {Line: 4, Caption: "~steps(3)~: مبعتناش ~size~."}, {Line: 2, Caption: "~size~ خدت القيمة الافتراضية 1.", Variables: []LessonVariable{{Name: "n", Value: "3"}, {Name: "size", Value: "1"}}}, {Line: 4, Caption: "رجعت 3 واتطبعت.", Output: "3"}, {Line: 2, Caption: "المرة دي ~size~ = 2.", Variables: []LessonVariable{{Name: "n", Value: "3"}, {Name: "size", Value: "2"}}, Output: "3"}, {Line: 5, Caption: "رجعت 6.", Output: "3\n6"}})}},
				{ID: "py51.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py51.predict", "إيه الفرق بين ~return~ و~print~ جوه الدالة؟", []string{"مفيش فرق", "~return~ بترجّع القيمة للي نادى، و~print~ بتكتبها بس", "~print~ هي اللي بترجّع القيمة"}, 1,
						[]string{"لأ: اللي نادى بياخد قيمة الـ return بس.", "صح: ~x = f()~ بتاخد قيمة الـ return.", "print بتكتب في الـConsole وخلاص."}),
					pySandbox("py51.params", "تابع قيمة وهي داخلة الدالة وراجعة.", "ch05-params", ch05ParamsSandboxConfig()),
				}},
				{ID: "py51.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py51.watch", "- الدالة لازم تتعرّف بـ ~def~ قبل أول نداء ليها.\n- دالة من غير ~return~ بترجّع ~None~.")}},
				{ID: "py51.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py51.turn", "كمّل ~harvest_row~، وناديها لكل صف بالاتجاه الصح، واطلع بين الصفوف.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Write ~def harvest_row(n, d):~ to harvest ~n~ tiles moving in direction ~d~.",
				"Inside the function: loop over ~range(n)~; harvest, and move unless it is the last tile.",
				"Between rows go two tiles ~NORTH~; the rows go ~EAST~, then ~WEST~, then ~EAST~.",
			},
			Steps: []LessonStep{
				{ID: "py51.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py51.mission", "1. Harvest 3 rows of 8 moss, two tiles apart.\n2. Write a function that harvests a row, and call it 3 times.\n3. Same function, a different direction.")}},
				{ID: "py51.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py51.def", "~def~ defines a function with parameters. ~return~ hands a value back to the caller. A parameter can have a default (~size=1~) used when the call leaves it out.",
					"def steps(n, size=1):\n    return n * size\n\nprint(steps(3))\nprint(steps(3, 2))",
					[]LessonFrame{{Line: 0, Caption: "Two calls: one without ~size~, one with it."}, {Line: 4, Caption: "~steps(3)~: no ~size~ passed."}, {Line: 2, Caption: "~size~ took its default, 1.", Variables: []LessonVariable{{Name: "n", Value: "3"}, {Name: "size", Value: "1"}}}, {Line: 4, Caption: "It returned 3, which is printed.", Output: "3"}, {Line: 2, Caption: "This time ~size~ = 2.", Variables: []LessonVariable{{Name: "n", Value: "3"}, {Name: "size", Value: "2"}}, Output: "3"}, {Line: 5, Caption: "It returned 6.", Output: "3\n6"}})}},
				{ID: "py51.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py51.predict", "What is the difference between ~return~ and ~print~ inside a function?", []string{"None", "~return~ hands the value to the caller; ~print~ only writes it", "~print~ is what returns the value"}, 1,
						[]string{"No: the caller only gets the return value.", "Right: ~x = f()~ takes the return value.", "print writes to the Console, nothing more."}),
					pySandbox("py51.params", "Follow a value into the function and back.", "ch05-params", ch05ParamsSandboxConfig()),
				}},
				{ID: "py51.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py51.watch", "- A function must be defined with ~def~ before its first call.\n- A function without ~return~ returns ~None~.")}},
				{ID: "py51.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py51.turn", "Finish ~harvest_row~, call it for each row with the right direction, and move up between rows.")}},
			},
		},
	},
	"5-5-command-table": {
		Ar: LevelText{
			Goal: "نفّذ الأوامر من dict فيه الدوال، وعدّ المعروف منها بـ closure",
			Hints: []string{
				"~COMMANDS = {\"moss\": report_moss, \"crystal\": report_crystal, \"wait\": wait_step}~: اسم الأمر ← الدالة.",
				"~COMMANDS.get(name)~ بترجّع ~None~ للأمر المجهول: ابعت ~f\"unknown:{name}\"~.",
				"العداد: دالة جواها ~count~ ودالة داخلية بتزوّده بـ ~nonlocal~. وفي الآخر ابعت العدد.",
			},
			Steps: []LessonStep{
				{ID: "py52.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py52.mission", "1. لكل أمر (~colony.order(i)~، ونضّفه بـ ~.strip()~): لو معروف نفّذ دالته، لو لأ ابعت ~unknown:<الأمر>~.\n2. الأوامر: moss ← ابعت ~moss=<العدد>~، crystal ← ~crystal=<العدد>~، wait ← ~wait()~ وابعت ~wait~.\n3. في الآخر ابعت عدد الأوامر المعروفة، والعدّ بـ closure.")}},
				{ID: "py52.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py52.closure", "الدالة قيمة زي أي قيمة: ممكن تتخزن في متغير أو dict أو ترجع من دالة. والدالة اللي جوه دالة بتفتكر متغيراتها حتى بعد ما الخارجية تخلص (closure).",
					"def counter():\n    count = 0\n    def add():\n        nonlocal count\n        count += 1\n        return count\n    return add\n\ntick = counter()\ntick()\nprint(tick())",
					[]LessonFrame{{Line: 0, Caption: "~counter~ بترجّع دالة؛ تابع ~count~."}, {Line: 9, Caption: "~tick~ بقت الدالة ~add~، وفاكرة ~count~ = 0.", Variables: []LessonVariable{{Name: "count", Value: "0"}}}, {Line: 5, Caption: "أول نداء: ~count~ بقت 1.", Variables: []LessonVariable{{Name: "count", Value: "1"}}}, {Line: 5, Caption: "تاني نداء: نفس ~count~، بقت 2.", Variables: []LessonVariable{{Name: "count", Value: "2"}}}, {Line: 11, Caption: "~tick()~ رجّعت 2.", Variables: []LessonVariable{{Name: "count", Value: "2"}}, Output: "2"}})}},
				{ID: "py52.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py52.predict", "~commands = {\"wait\": wait_step}~. ~commands.get(\"fly\")~ بترجّع إيه؟", []string{"error", "~None~", "~wait_step~"}, 1,
						[]string{"~.get~ مش بتطلع error؛ ~commands[\"fly\"]~ هي اللي بتطلع KeyError.", "صح: مفتاح مش موجود ← ~None~.", "\"fly\" مش \"wait\"."}),
					pySandbox("py52.closure", "خزّن الدالة، وبعدين ناديها وشوف عدّاد الـ closure.", "ch05-closure", ch05ClosureSandboxConfig()),
				}},
				{ID: "py52.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py52.watch", "- ~COMMANDS[\"moss\"]~ من غير أقواس = الدالة نفسها؛ بالأقواس = نداء.\n- من غير ~nonlocal~، ~count += 1~ بتطلع error لأن Python بتفتكره متغير جديد.")}},
				{ID: "py52.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py52.turn", "اعمل الـ dict والعداد، ولف على الأوامر: نفّذ المعروف وعدّه، وابعت المجهول.")}},
			},
		},
		En: LevelText{
			Goal: "Run commands from a dict of functions, counting the known ones with a closure",
			Hints: []string{
				"~COMMANDS = {\"moss\": report_moss, \"crystal\": report_crystal, \"wait\": wait_step}~: command name → function.",
				"~COMMANDS.get(name)~ returns ~None~ for an unknown command: report ~f\"unknown:{name}\"~.",
				"The counter: a function holding ~count~, with an inner function that raises it using ~nonlocal~. Report the count at the end.",
			},
			Steps: []LessonStep{
				{ID: "py52.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py52.mission", "1. For each order (~colony.order(i)~, cleaned with ~.strip()~): if it is known, run its function; if not, report ~unknown:<order>~.\n2. The commands: moss → report ~moss=<count>~, crystal → ~crystal=<count>~, wait → ~wait()~ and report ~wait~.\n3. At the end, report how many orders were known, counted with a closure.")}},
				{ID: "py52.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py52.closure", "A function is a value like any other: it can go in a variable or a dict, or be returned from a function. A function inside a function remembers its variables even after the outer one returns (a closure).",
					"def counter():\n    count = 0\n    def add():\n        nonlocal count\n        count += 1\n        return count\n    return add\n\ntick = counter()\ntick()\nprint(tick())",
					[]LessonFrame{{Line: 0, Caption: "~counter~ returns a function; follow ~count~."}, {Line: 9, Caption: "~tick~ is now the ~add~ function, remembering ~count~ = 0.", Variables: []LessonVariable{{Name: "count", Value: "0"}}}, {Line: 5, Caption: "First call: ~count~ becomes 1.", Variables: []LessonVariable{{Name: "count", Value: "1"}}}, {Line: 5, Caption: "Second call: the same ~count~, now 2.", Variables: []LessonVariable{{Name: "count", Value: "2"}}}, {Line: 11, Caption: "~tick()~ returned 2.", Variables: []LessonVariable{{Name: "count", Value: "2"}}, Output: "2"}})}},
				{ID: "py52.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py52.predict", "~commands = {\"wait\": wait_step}~. What does ~commands.get(\"fly\")~ return?", []string{"An error", "~None~", "~wait_step~"}, 1,
						[]string{"~.get~ never raises; ~commands[\"fly\"]~ is the one that raises KeyError.", "Right: a missing key → ~None~.", "\"fly\" is not \"wait\"."}),
					pySandbox("py52.closure", "Store the function, then call it and watch the closure's counter.", "ch05-closure", ch05ClosureSandboxConfig()),
				}},
				{ID: "py52.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py52.watch", "- ~COMMANDS[\"moss\"]~ without parentheses is the function itself; with them it is a call.\n- Without ~nonlocal~, ~count += 1~ raises an error because Python takes it for a new variable.")}},
				{ID: "py52.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py52.turn", "Build the dict and the counter, then loop over the orders: run and count the known ones, report the unknown ones.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "دالة مفيهاش ~return~ بترجّع إيه؟", Options: []string{"0", "~None~", "error"}, Explanation: "من غير return، الدالة بترجّع None."}, Answer: 1,
		En: QuizText{Question: "What does a function without ~return~ return?", Options: []string{"0", "~None~", "An error"}, Explanation: "Without a return, a function returns None."}},
	{QuizText: QuizText{Question: "~def f(n, size=1)~. في ~f(4)~، ~size~ قيمتها إيه؟", Options: []string{"4", "1", "~None~"}, Explanation: "4 راحت لـ n، وsize خدت قيمتها الافتراضية."}, Answer: 1,
		En: QuizText{Question: "~def f(n, size=1)~. In ~f(4)~, what is ~size~?", Options: []string{"4", "1", "~None~"}, Explanation: "4 goes to n, and size takes its default."}},
	{QuizText: QuizText{Question: "~action = report_moss~ (من غير أقواس) بتعمل إيه؟", Options: []string{"بتنادي الدالة", "بتخزّن الدالة نفسها في متغير", "error"}, Explanation: "من غير أقواس مفيش نداء: action بقت الدالة، وتقدر تناديها بـ action()."}, Answer: 1,
		En: QuizText{Question: "What does ~action = report_moss~ (no parentheses) do?", Options: []string{"Calls the function", "Stores the function itself in a variable", "An error"}, Explanation: "No parentheses, no call: action is now the function, callable as action()."}},
	{QuizText: QuizText{Question: "ليه بنكتب ~nonlocal count~ جوه الدالة الداخلية؟", Options: []string{"عشان نغيّر ~count~ بتاع الدالة اللي برّه", "عشان نعمل متغير جديد", "عشان نمسح ~count~"}, Explanation: "من غيرها، الإسناد بيعمل متغير محلي جديد."}, Answer: 0,
		En: QuizText{Question: "Why write ~nonlocal count~ in the inner function?", Options: []string{"To change the outer function's ~count~", "To make a new variable", "To delete ~count~"}, Explanation: "Without it, assigning creates a new local variable."}},
	{QuizText: QuizText{Question: "~d.get(\"x\")~ لو المفتاح مش موجود؟", Options: []string{"KeyError", "~None~", "~\"\"~"}, Explanation: "get بترجّع None (أو القيمة اللي تديهالها تاني)."}, Answer: 1,
		En: QuizText{Question: "What does ~d.get(\"x\")~ give when the key is missing?", Options: []string{"KeyError", "~None~", "~\"\"~"}, Explanation: "get returns None (or the default you pass it)."}},
})
