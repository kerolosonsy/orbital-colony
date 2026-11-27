package levels

// Python chapter 3, Loops: for with range, the indentation that marks a
// loop's body, loops inside loops, and while.

// range counts from 0 and stops before its argument.
var pyCh03Repeat = map[string]any{
	"labels": map[string]any{
		"counter": ch03Locale("العداد i", "Counter i"),
		"prints":  ch03Locale("الناتج", "Output"),
		"next":    ch03Locale("الخطوة الجاية", "Next step"),
		"reset":   ch03Locale("من الأول", "Reset"),
	},
	"frames": []any{
		map[string]any{"i": 0, "prints": []int{}, "caption": ch03Locale("range(3) بتبدأ من 0.", "range(3) starts at 0.")},
		map[string]any{"i": 0, "prints": []int{0}, "caption": ch03Locale("الجسم يطبع 0.", "The body prints 0.")},
		map[string]any{"i": 1, "prints": []int{0}, "caption": ch03Locale("اللفة الجاية: i = 1.", "Next lap: i = 1.")},
		map[string]any{"i": 1, "prints": []int{0, 1}, "caption": ch03Locale("الجسم يطبع 1.", "The body prints 1.")},
		map[string]any{"i": 2, "prints": []int{0, 1}, "caption": ch03Locale("آخر لفة: i = 2.", "Last lap: i = 2.")},
		map[string]any{"i": 2, "prints": []int{0, 1, 2}, "caption": ch03Locale("3 لفات: 0 و1 و2. الـ3 نفسها مش بتيجي.", "3 laps: 0, 1 and 2. 3 itself never comes.")},
	},
}

var pyCh03Condition = map[string]any{
	"limit": ch03ConditionConfig["limit"],
	"labels": map[string]any{
		"count":     ch03Locale("العدد", "Count"),
		"condition": ch03Locale("الشرط", "Condition"),
		"running":   ch03Locale("True · شغّال", "True · running"),
		"stopped":   ch03Locale("False · وقف", "False · stopped"),
		"next":      ch03Locale("الخطوة الجاية", "Next step"),
		"reset":     ch03Locale("من الأول", "Reset"),
	},
	"frames": ch03ConditionConfig["frames"],
}

var _ = registerPythonChapter(3, map[string]pyLessonText{
	"3-1-long-row": {
		Ar: LevelText{
			Hints: []string{
				"~for _ in range(14):~ بتكرر اللي تحتها 14 مرة.",
				"جوه الـloop سطرين: ~colony.move(colony.EAST)~ وبعدها ~colony.harvest()~.",
				"السطرين لازم يبقوا مزقوقين (indentation) تحت الـ~for~.",
			},
			Steps: []LessonStep{
				{ID: "py31.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py31.mission", "1. احصد 14 طحلب في صف طويل.\n2. بدل 28 سطر: loop واحدة بتكرر حركة + حصاد.\n3. الـstarter بيتحرّك 3 مرات من غير حصاد.")}},
				{ID: "py31.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py31.loop", "~for i in range(3):~ بتكرر الجسم 3 مرات، و~i~ بتاخد 0 و1 و2. الجسم هو السطور المزقوقة تحت الـ~for~؛ أول سطر مش مزقوق بييجي بعد الـloop.",
					"for i in range(3):\n    print(\"step\", i)\nprint(\"done\")",
					[]LessonFrame{{Line: 0, Caption: "تابع ~i~، وخد بالك إن آخر سطر مش مزقوق."}, {Line: 1, Caption: "أول لفة: ~i~ = 0.", Variables: []LessonVariable{{Name: "i", Value: "0"}}}, {Line: 2, Caption: "الجسم.", Variables: []LessonVariable{{Name: "i", Value: "0"}}, Output: "step 0"}, {Line: 1, Caption: "~i~ = 1.", Variables: []LessonVariable{{Name: "i", Value: "1"}}, Output: "step 0"}, {Line: 2, Caption: "الجسم تاني.", Variables: []LessonVariable{{Name: "i", Value: "1"}}, Output: "step 0\nstep 1"}, {Line: 1, Caption: "آخر لفة: ~i~ = 2.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1"}, {Line: 2, Caption: "الجسم للمرة التالتة.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1\nstep 2"}, {Line: 3, Caption: "الـloop خلصت؛ السطر اللي مش مزقوق اتنفّذ مرة واحدة.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1\nstep 2\ndone"}})}},
				{ID: "py31.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py31.predict", "الكود ده هيحصد كام مرة؟\n\n~~~python\nfor _ in range(3):\n    colony.move(colony.EAST)\ncolony.harvest()\n~~~", []string{"3", "1", "ولا مرة"}, 1,
						[]string{"~harvest~ مش مزقوقة: هي برا الـloop.", "صح: الحركة جوه الـloop، والحصاد بعدها مرة واحدة.", "السطر الأخير بيتنفّذ بعد الـloop."}),
					pySandbox("py31.counter", "اضغط وتابع العداد والناتج.", "ch03-repeat-counter", pyCh03Repeat),
				}},
				{ID: "py31.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py31.watch", "- ~range(14)~ بتعد من 0 لـ 13: يعني 14 لفة.\n- المسافة في أول السطر هي اللي بتقول السطر جوه الـloop ولا برّاها.")}},
				{ID: "py31.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py31.turn", "اكتب loop واحدة فيها حركة وحصاد، وخلّيها تلف 14 مرة.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~for _ in range(14):~ repeats what is under it 14 times.",
				"Two lines inside the loop: ~colony.move(colony.EAST)~, then ~colony.harvest()~.",
				"Both lines must be indented under the ~for~.",
			},
			Steps: []LessonStep{
				{ID: "py31.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py31.mission", "1. Harvest 14 moss in a long row.\n2. Instead of 28 lines: one loop repeating a move + a harvest.\n3. The starter moves 3 times without harvesting.")}},
				{ID: "py31.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py31.loop", "~for i in range(3):~ repeats the body 3 times, with ~i~ taking 0, 1 and 2. The body is the lines indented under the ~for~; the first unindented line comes after the loop.",
					"for i in range(3):\n    print(\"step\", i)\nprint(\"done\")",
					[]LessonFrame{{Line: 0, Caption: "Follow ~i~, and notice the last line is not indented."}, {Line: 1, Caption: "First lap: ~i~ = 0.", Variables: []LessonVariable{{Name: "i", Value: "0"}}}, {Line: 2, Caption: "The body.", Variables: []LessonVariable{{Name: "i", Value: "0"}}, Output: "step 0"}, {Line: 1, Caption: "~i~ = 1.", Variables: []LessonVariable{{Name: "i", Value: "1"}}, Output: "step 0"}, {Line: 2, Caption: "The body again.", Variables: []LessonVariable{{Name: "i", Value: "1"}}, Output: "step 0\nstep 1"}, {Line: 1, Caption: "Last lap: ~i~ = 2.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1"}, {Line: 2, Caption: "The body a third time.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1\nstep 2"}, {Line: 3, Caption: "The loop is done; the unindented line runs once.", Variables: []LessonVariable{{Name: "i", Value: "2"}}, Output: "step 0\nstep 1\nstep 2\ndone"}})}},
				{ID: "py31.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py31.predict", "How many times does this code harvest?\n\n~~~python\nfor _ in range(3):\n    colony.move(colony.EAST)\ncolony.harvest()\n~~~", []string{"3", "1", "Never"}, 1,
						[]string{"~harvest~ is not indented: it is outside the loop.", "Right: the move is in the loop; the harvest runs once after it.", "The last line runs after the loop."}),
					pySandbox("py31.counter", "Step through the counter and the output.", "ch03-repeat-counter", pyCh03Repeat),
				}},
				{ID: "py31.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py31.watch", "- ~range(14)~ counts 0 to 13: 14 laps.\n- The space at the start of a line says whether it is inside the loop or not.")}},
				{ID: "py31.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py31.turn", "Write one loop with a move and a harvest, and make it run 14 times.")}},
			},
		},
	},
	"3-2-full-field": {
		Ar: LevelText{
			Hints: []string{
				"6 صفوف × 6 خانات: loop للصفوف، وجواها loop للخانات.",
				"بعد آخر خانة في الصف: اطلع ~NORTH~ واقلب الاتجاه.",
				"~d = colony.WEST if d == colony.EAST else colony.EAST~ بتقلب الاتجاه.",
			},
			Steps: []LessonStep{
				{ID: "py32.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py32.mission", "1. احصد الحقل كله: 6 × 6 = 36 طحلب.\n2. صف يمين، والصف اللي فوقه شمال (زي الثعبان).\n3. loop جوه loop.")}},
				{ID: "py32.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py32.nested", "loop جوه loop: مع كل لفة من الخارجية، الداخلية بتلف من الأول للآخر.",
					"for y in range(2):\n    for x in range(3):\n        print(y, x)",
					[]LessonFrame{{Line: 0, Caption: "تابع ~x~ بترجع لـ 0 مع كل ~y~ جديدة."}, {Line: 3, Caption: "صف 0، خانة 0.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "0"}}, Output: "0 0"}, {Line: 3, Caption: "~x~ بتزيد.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "1"}}, Output: "0 0\n0 1"}, {Line: 3, Caption: "آخر خانة في الصف.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "2"}}, Output: "0 0\n0 1\n0 2"}, {Line: 3, Caption: "صف جديد: ~x~ رجعت 0.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "0"}}, Output: "0 0\n0 1\n0 2\n1 0"}, {Line: 3, Caption: "~x~ = 1.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "1"}}, Output: "0 0\n0 1\n0 2\n1 0\n1 1"}, {Line: 3, Caption: "2 × 3 = 6 مرات.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "2"}}, Output: "0 0\n0 1\n0 2\n1 0\n1 1\n1 2"}})}},
				{ID: "py32.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py32.predict", "الكود ده بيحصد كام مرة؟\n\n~~~python\nfor y in range(2):\n    for x in range(3):\n        colony.harvest()\n~~~", []string{"5", "6", "3"}, 1,
						[]string{"مش جمع: الداخلية بتلف كلها مع كل صف.", "صح: 2 صفوف × 3 خانات.", "دي لفات صف واحد بس."}),
					pySandbox("py32.grid", "اضغط وشوف العداد الداخلي بيرجع.", "ch03-nested-grid", ch03NestedConfig),
				}},
				{ID: "py32.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py32.watch", "- الحركة جوه الصف بعدد الخانات ناقص 1: آخر خانة مش محتاجة خطوة.\n- غيّر الاتجاه في آخر كل صف، مش جوه الـloop الداخلية.")}},
				{ID: "py32.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py32.turn", "loop للصفوف، وجواها loop للخانات، وفي آخر كل صف: NORTH وقلب الاتجاه.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"6 rows × 6 tiles: a loop for the rows, with a loop for the tiles inside it.",
				"After the last tile of a row: go ~NORTH~ and flip the direction.",
				"~d = colony.WEST if d == colony.EAST else colony.EAST~ flips the direction.",
			},
			Steps: []LessonStep{
				{ID: "py32.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py32.mission", "1. Harvest the whole field: 6 × 6 = 36 moss.\n2. One row going right, the row above going left (like a snake).\n3. A loop inside a loop.")}},
				{ID: "py32.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py32.nested", "A loop inside a loop: for every lap of the outer one, the inner one runs from start to end.",
					"for y in range(2):\n    for x in range(3):\n        print(y, x)",
					[]LessonFrame{{Line: 0, Caption: "Watch ~x~ go back to 0 with every new ~y~."}, {Line: 3, Caption: "Row 0, tile 0.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "0"}}, Output: "0 0"}, {Line: 3, Caption: "~x~ goes up.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "1"}}, Output: "0 0\n0 1"}, {Line: 3, Caption: "The last tile of the row.", Variables: []LessonVariable{{Name: "y", Value: "0"}, {Name: "x", Value: "2"}}, Output: "0 0\n0 1\n0 2"}, {Line: 3, Caption: "A new row: ~x~ is back to 0.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "0"}}, Output: "0 0\n0 1\n0 2\n1 0"}, {Line: 3, Caption: "~x~ = 1.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "1"}}, Output: "0 0\n0 1\n0 2\n1 0\n1 1"}, {Line: 3, Caption: "2 × 3 = 6 times.", Variables: []LessonVariable{{Name: "y", Value: "1"}, {Name: "x", Value: "2"}}, Output: "0 0\n0 1\n0 2\n1 0\n1 1\n1 2"}})}},
				{ID: "py32.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py32.predict", "How many times does this code harvest?\n\n~~~python\nfor y in range(2):\n    for x in range(3):\n        colony.harvest()\n~~~", []string{"5", "6", "3"}, 1,
						[]string{"Not a sum: the inner loop runs fully for each row.", "Right: 2 rows × 3 tiles.", "That is one row's laps only."}),
					pySandbox("py32.grid", "Step through and watch the inner counter reset.", "ch03-nested-grid", ch03NestedConfig),
				}},
				{ID: "py32.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py32.watch", "- Moves within a row are one fewer than the tiles: the last tile needs no step.\n- Flip the direction at the end of each row, not inside the inner loop.")}},
				{ID: "py32.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py32.turn", "A loop for the rows, a loop for the tiles inside it, and at the end of each row: NORTH and flip the direction.")}},
			},
		},
	},
	"3-3-endless": {
		Ar: LevelText{
			Hints: []string{
				"~while colony.count(colony.MOSS) < 30:~ بتلف لحد ما يبقى معاك 30.",
				"جوه الـloop: لف على الـ9 خانات؛ احصد وازرع مكان كل نبتة.",
				"لو ~move~ رجّعت ~False~ يبقى خبطت في الحيطة: اقلب الاتجاه.",
			},
			Steps: []LessonStep{
				{ID: "py33.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py33.mission", "1. اجمع 30 طحلب من حقل 3 × 3.\n2. الطحالب بتطلع تاني بعد ما تزرعها: لف على الحقل أكتر من مرة.\n3. عدد اللفات مش معروف: ~while~.")}},
				{ID: "py33.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py33.while", "~while~ بتكرر طول ما الشرط ~True~، وبتفحصه قبل كل لفة. لما مش عارف هتحتاج كام لفة، استخدم ~while~ بدل ~for~.",
					"moss = 0\nwhile moss < 3:\n    moss += 2\n    print(moss)",
					[]LessonFrame{{Line: 0, Caption: "الشرط بيتفحص قبل كل لفة؛ تابع ~moss~."}, {Line: 1, Caption: "~moss~ = 0.", Variables: []LessonVariable{{Name: "moss", Value: "0"}}}, {Line: 2, Caption: "0 < 3: ~True~، ادخل.", Variables: []LessonVariable{{Name: "moss", Value: "0"}}}, {Line: 4, Caption: "زوّدنا 2.", Variables: []LessonVariable{{Name: "moss", Value: "2"}}, Output: "2"}, {Line: 2, Caption: "2 < 3: لسه ~True~.", Variables: []LessonVariable{{Name: "moss", Value: "2"}}, Output: "2"}, {Line: 4, Caption: "بقت 4.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}, Output: "2\n4"}, {Line: 2, Caption: "4 < 3: ~False~، الـloop وقفت.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}, Output: "2\n4"}})}},
				{ID: "py33.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py33.predict", "~while True:~ بتقف إمتى؟", []string{"بعد لفة واحدة", "أبداً، إلا بـ ~break~ أو لما المهمة تخلص", "بعد 10 لفات"}, 1,
						[]string{"~True~ عمرها ما بتبقى ~False~.", "صح: الشرط ثابت، فهي بتلف للأبد.", "مفيش عدد محدد في ~while True~."}),
					pySandbox("py33.condition", "اضغط وتابع الشرط وهو بيتغيّر.", "ch03-condition-loop", pyCh03Condition),
				}},
				{ID: "py33.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py33.watch", "- جسم الـloop لازم يغيّر حاجة في الشرط (هنا: الحصاد بيزوّد العدد)، وإلا هتلف للأبد.\n- ~pass~ في الـstarter مش بتعمل حاجة: بدّلها بالشغل الحقيقي.")}},
				{ID: "py33.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py33.turn", "جوه الـ~while~ لف على الحقل: احصد وازرع، لحد ما العدد يوصل 30.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~while colony.count(colony.MOSS) < 30:~ loops until you have 30.",
				"Inside the loop: sweep the 9 tiles; harvest and replant each plant.",
				"If ~move~ returns ~False~ you hit the wall: flip the direction.",
			},
			Steps: []LessonStep{
				{ID: "py33.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py33.mission", "1. Collect 30 moss from a 3 × 3 field.\n2. Moss grows back after you replant it: sweep the field more than once.\n3. The number of laps is unknown: ~while~.")}},
				{ID: "py33.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py33.while", "~while~ repeats as long as its condition is ~True~, checking it before every lap. When you do not know how many laps you need, use ~while~ instead of ~for~.",
					"moss = 0\nwhile moss < 3:\n    moss += 2\n    print(moss)",
					[]LessonFrame{{Line: 0, Caption: "The condition is checked before each lap; follow ~moss~."}, {Line: 1, Caption: "~moss~ = 0.", Variables: []LessonVariable{{Name: "moss", Value: "0"}}}, {Line: 2, Caption: "0 < 3: ~True~, go in.", Variables: []LessonVariable{{Name: "moss", Value: "0"}}}, {Line: 4, Caption: "We added 2.", Variables: []LessonVariable{{Name: "moss", Value: "2"}}, Output: "2"}, {Line: 2, Caption: "2 < 3: still ~True~.", Variables: []LessonVariable{{Name: "moss", Value: "2"}}, Output: "2"}, {Line: 4, Caption: "Now 4.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}, Output: "2\n4"}, {Line: 2, Caption: "4 < 3: ~False~, the loop stops.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}, Output: "2\n4"}})}},
				{ID: "py33.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py33.predict", "When does ~while True:~ stop?", []string{"After one lap", "Never, unless ~break~ or the mission ends", "After 10 laps"}, 1,
						[]string{"~True~ never becomes ~False~.", "Right: the condition never changes, so it loops forever.", "~while True~ has no count."}),
					pySandbox("py33.condition", "Step through and watch the condition change.", "ch03-condition-loop", pyCh03Condition),
				}},
				{ID: "py33.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py33.watch", "- The loop body must change something in the condition (here: harvesting raises the count), or it loops forever.\n- ~pass~ in the starter does nothing: replace it with the real work.")}},
				{ID: "py33.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py33.turn", "Inside the ~while~, sweep the field: harvest and replant, until the count reaches 30.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "~range(5)~ بتدّي أنهي أرقام؟", Options: []string{"1 لـ 5", "0 لـ 4", "0 لـ 5"}, Explanation: "range بتبدأ من 0 وبتقف قبل الرقم: 5 أرقام."}, Answer: 1,
		En: QuizText{Question: "Which numbers does ~range(5)~ give?", Options: []string{"1 to 5", "0 to 4", "0 to 5"}, Explanation: "range starts at 0 and stops before the number: 5 numbers."}},
	{QuizText: QuizText{Question: "إيه اللي بيحدد إن السطر جوه الـ~for~؟", Options: []string{"الأقواس", "المسافة في أول السطر (indentation)", "السطر الفاضي قبله"}, Explanation: "في Python الجسم هو السطور المزقوقة تحت ~for~."}, Answer: 1,
		En: QuizText{Question: "What makes a line part of the ~for~?", Options: []string{"Parentheses", "The space at the start of the line (indentation)", "A blank line before it"}, Explanation: "In Python the body is the lines indented under the ~for~."}},
	{QuizText: QuizText{Question: "loop خارجية 3 لفات وجواها loop 4 لفات. الجسم الداخلي بيتنفّذ كام مرة؟", Options: []string{"7", "12", "4"}, Explanation: "الداخلية بتلف كلها مع كل لفة من الخارجية: 3 × 4."}, Answer: 1,
		En: QuizText{Question: "An outer loop of 3 laps holds a loop of 4. How many times does the inner body run?", Options: []string{"7", "12", "4"}, Explanation: "The inner loop runs fully for every outer lap: 3 × 4."}},
	{QuizText: QuizText{Question: "~while~ بتفحص الشرط إمتى؟", Options: []string{"قبل كل لفة", "بعد ما الـloop تخلص", "مرة واحدة في الأول"}, Explanation: "قبل كل لفة؛ أول ما يبقى False بتقف."}, Answer: 0,
		En: QuizText{Question: "When does ~while~ check its condition?", Options: []string{"Before every lap", "After the loop ends", "Once at the start"}, Explanation: "Before every lap; it stops as soon as it is False."}},
	{QuizText: QuizText{Question: "إزاي تخرج من ~while True:~؟", Options: []string{"~continue~", "~break~", "~pass~"}, Explanation: "break بتخرج من الـloop؛ continue بتروح للفة الجاية، وpass مش بتعمل حاجة."}, Answer: 1,
		En: QuizText{Question: "How do you leave a ~while True:~?", Options: []string{"~continue~", "~break~", "~pass~"}, Explanation: "break leaves the loop; continue jumps to the next lap, and pass does nothing."}},
})
