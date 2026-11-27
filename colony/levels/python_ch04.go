package levels

// Python chapter 4, Decisions: if, match/case, and if/elif/else in order.

var pyCh04If = map[string]any{
	"labels": map[string]any{
		"condition": ch04Locale("الشرط", "Condition"),
		"body":      ch04Locale("الجسم", "Body"),
		"choose":    ch04Locale("اختار حالة", "Choose a state"),
		"notReady":  ch04Locale("False", "False"),
		"ready":     ch04Locale("True", "True"),
		"reset":     ch04Locale("من الأول", "Reset"),
	},
	"choices": []any{
		map[string]any{"ready": false, "label": ch04Locale("لسه", "Not yet"), "bodyState": ch04Locale("اتخطّى", "skipped"), "caption": ch04Locale("False: الجسم بيتخطّى.", "False skips the body.")},
		map[string]any{"ready": true, "label": ch04Locale("ناضجة", "Ripe"), "bodyState": ch04Locale("اشتغل", "runs"), "caption": ch04Locale("True: الجسم بيشتغل.", "True runs the body.")},
	},
}

var pyCh04Match = map[string]any{
	"labels": map[string]any{
		"signal": ch04Locale("الأرض", "Ground"),
		"case":   ch04Locale("الـ case المطابقة", "Matching case"),
		"result": ch04Locale("الناتج", "Result"),
		"choose": ch04Locale("اختار قيمة", "Choose a value"),
	},
	"choices": []any{
		map[string]any{"label": ch04Locale("تربة", "Soil"), "value": ch04Locale("soil", "soil"), "case": ch04Locale("case \"soil\"", "case \"soil\""), "result": ch04Locale("moss", "moss"), "caption": ch04Locale("القيمة طابقت case واحدة.", "The value matches one case.")},
		map[string]any{"label": ch04Locale("جليد", "Ice"), "value": ch04Locale("ice", "ice"), "case": ch04Locale("case \"ice\"", "case \"ice\""), "result": ch04Locale("lichen", "lichen"), "caption": ch04Locale("case واحدة بس بتشتغل.", "Only one case runs.")},
		map[string]any{"label": ch04Locale("حاجة تانية", "Other"), "value": ch04Locale("rock", "rock"), "case": ch04Locale("case _", "case _"), "result": ch04Locale("till first", "till first"), "caption": ch04Locale("case _ بتمسك الباقي.", "case _ catches the rest.")},
	},
}

var pyCh04Ordered = map[string]any{
	"labels": map[string]any{
		"hours":       ch04Locale("الساعات", "Hours"),
		"firstCheck":  ch04Locale("if hours < 3", "if hours < 3"),
		"secondCheck": ch04Locale("elif hours < 8", "elif hours < 8"),
		"true":        ch04Locale("True", "True"),
		"false":       ch04Locale("False", "False"),
		"skipped":     ch04Locale("اتخطّى", "skipped"),
		"result":      ch04Locale("التصنيف", "Label"),
		"next":        ch04Locale("العينة الجاية", "Next sample"),
		"reset":       ch04Locale("من الأول", "Reset"),
	},
	"frames": []any{
		map[string]any{"hours": 2, "first": true, "second": nil, "result": ch04Locale("short", "short"), "caption": ch04Locale("الأول True؛ الـ elif اتخطّت.", "The first is True; the elif is skipped.")},
		map[string]any{"hours": 5, "first": false, "second": true, "result": ch04Locale("medium", "medium"), "caption": ch04Locale("الأول False، والـ elif True.", "The first is False; the elif is True.")},
		map[string]any{"hours": 9, "first": false, "second": false, "result": ch04Locale("long", "long"), "caption": ch04Locale("الاتنين False؛ الـ else اشتغلت.", "Both are False; the else runs.")},
	},
}

var _ = registerPythonChapter(4, map[string]pyLessonText{
	"4-1-ripe-only": {
		Ar: LevelText{
			Hints: []string{
				"اسأل ~colony.can_harvest()~ قبل كل ~harvest~.",
				"لو ناضجة: احصد وازرع ~MOSS~ تاني مكانها.",
				"لف في دايرة حوالين الحقل جوه ~while True~: يمين على الصف التحتاني، وشمال على اللي فوقه.",
			},
			Steps: []LessonStep{
				{ID: "py41.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py41.mission", "1. اجمع 10 طحالب.\n2. حصاد نبتة مش ناضجة بيدمّرها: ممنوع.\n3. اسأل الأول، احصد بعدين.")}},
				{ID: "py41.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py41.if", "~if~ بتشغّل الجسم المزقوق تحتها بس لما الشرط ~True~. لو ~False~ بتتخطّاه وتكمّل بعده.",
					"ripe = False\nif ripe:\n    print(\"harvest\")\nripe = True\nif ripe:\n    print(\"harvest\")",
					[]LessonFrame{{Line: 0, Caption: "نفس الـ if مرتين بقيمتين مختلفتين."}, {Line: 2, Caption: "~ripe~ = ~False~.", Variables: []LessonVariable{{Name: "ripe", Value: "False"}}}, {Line: 4, Caption: "الجسم اتخطّى؛ مفيش حصاد.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}}, {Line: 5, Caption: "دلوقتي ~True~: ادخل.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}}, {Line: 6, Caption: "الجسم اشتغل.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}, Output: "harvest"}})}},
				{ID: "py41.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py41.predict", "~colony.harvest()~ على نبتة لسه مش ناضجة بتعمل إيه؟", []string{"مش بتعمل حاجة", "بتدمّرها", "بتستنى لحد ما تنضج"}, 1,
						[]string{"لا: النبتة بتضيع.", "صح: عشان كده اسأل ~can_harvest()~ الأول.", "الحصاد مش بيستنى."}),
					pySandbox("py41.if", "اختار حالة النبتة وشوف الجسم بيشتغل ولا لأ.", "ch04-if-branch", pyCh04If),
				}},
				{ID: "py41.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py41.watch", "- آخر سطر الـ ~if~ فيه ~:~، والجسم مزقوق تحته.\n- ~can_harvest()~ بتاخد tick، بس أرخص بكتير من إنك تدمّر نبتة.")}},
				{ID: "py41.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py41.turn", "جوه الـ loop: لو ناضجة احصد وازرع، وبعدين اتحرّك للخانة الجاية.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Ask ~colony.can_harvest()~ before every ~harvest~.",
				"If it is ripe: harvest and plant ~MOSS~ again in its place.",
				"Circle the field inside a ~while True~: right along the bottom row, left along the one above.",
			},
			Steps: []LessonStep{
				{ID: "py41.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py41.mission", "1. Collect 10 moss.\n2. Harvesting an unripe plant destroys it: not allowed.\n3. Ask first, harvest after.")}},
				{ID: "py41.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py41.if", "~if~ runs the body indented under it only when the condition is ~True~. When it is ~False~, it skips the body and carries on after it.",
					"ripe = False\nif ripe:\n    print(\"harvest\")\nripe = True\nif ripe:\n    print(\"harvest\")",
					[]LessonFrame{{Line: 0, Caption: "The same if twice, with two different values."}, {Line: 2, Caption: "~ripe~ = ~False~.", Variables: []LessonVariable{{Name: "ripe", Value: "False"}}}, {Line: 4, Caption: "The body was skipped; no harvest.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}}, {Line: 5, Caption: "Now ~True~: go in.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}}, {Line: 6, Caption: "The body runs.", Variables: []LessonVariable{{Name: "ripe", Value: "True"}}, Output: "harvest"}})}},
				{ID: "py41.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py41.predict", "What does ~colony.harvest()~ do to a plant that is not ripe yet?", []string{"Nothing", "Destroys it", "Waits until it ripens"}, 1,
						[]string{"No: the plant is lost.", "Right: that is why you ask ~can_harvest()~ first.", "Harvesting does not wait."}),
					pySandbox("py41.if", "Pick the plant's state and see whether the body runs.", "ch04-if-branch", pyCh04If),
				}},
				{ID: "py41.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py41.watch", "- The ~if~ line ends with ~:~, and the body is indented under it.\n- ~can_harvest()~ costs a tick, but far less than destroying a plant.")}},
				{ID: "py41.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py41.turn", "Inside the loop: if it is ripe, harvest and replant, then move to the next tile.")}},
			},
		},
	},
	"4-2-terrain": {
		Ar: LevelText{
			Hints: []string{
				"~match colony.get_ground():~ وجواها ~case~ لكل نوع أرض.",
				"~case colony.SOIL:~ ازرع ~MOSS~، و~case colony.ICE:~ ازرع ~LICHEN~.",
				"الـ ~REGOLITH~ محتاج ~till()~ الأول وبعدين ~MOSS~. ولف على الحقل كله زي فصل 3.",
			},
			Steps: []LessonStep{
				{ID: "py42.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py42.mission", "1. ازرع كل خانة في الحقل (6 × 3).\n2. تربة ← طحالب، جليد ← أشنة، regolith ← جهّز وازرع طحالب.\n3. اسأل عن الأرض في كل خانة.")}},
				{ID: "py42.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py42.match", "~match~ بتقارن قيمة بكذا ~case~ بالترتيب، وأول واحدة تطابق هي اللي بتشتغل. ~case _~ بتمسك أي حاجة تانية.",
					"ground = \"ice\"\nmatch ground:\n    case \"soil\":\n        print(\"moss\")\n    case \"ice\":\n        print(\"lichen\")\n    case _:\n        print(\"till first\")",
					[]LessonFrame{{Line: 0, Caption: "تابع أنهي case هتطابق \"ice\"."}, {Line: 2, Caption: "قارن ~ground~ بالـ cases.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 3, Caption: "\"soil\": لأ.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 5, Caption: "\"ice\": أيوه.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 6, Caption: "الجسم اشتغل، والباقي اتخطّى.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}, Output: "lichen"}})}},
				{ID: "py42.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py42.predict", "في الكود اللي فوق، لو ~ground = \"rock\"~، أنهي case هتشتغل؟", []string{"~case \"soil\"~", "~case _~", "ولا واحدة، وPython تطلع error"}, 1,
						[]string{"\"rock\" مش \"soil\".", "صح: ~case _~ بتمسك أي حاجة متطابقتش.", "مفيش error: ~case _~ موجودة للباقي."}),
					pySandbox("py42.match", "اختار قيمة وشوف الـ case المطابقة.", "ch04-switch-case", pyCh04Match),
				}},
				{ID: "py42.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py42.watch", "- اكتب ~case colony.SOIL:~ بالنقطة. اسم لوحده زي ~case SOIL:~ بيتعامل كمتغير جديد وبيطابق أي حاجة.\n- case واحدة بس بتشتغل: مفيش داعي لـ ~break~.")}},
				{ID: "py42.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py42.turn", "لف على الحقل، وفي كل خانة ~match~ على نوع الأرض وازرع اللي يناسبها.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~match colony.get_ground():~ with a ~case~ for each ground type.",
				"~case colony.SOIL:~ plant ~MOSS~; ~case colony.ICE:~ plant ~LICHEN~.",
				"~REGOLITH~ needs ~till()~ first, then ~MOSS~. Sweep the whole field as in chapter 3.",
			},
			Steps: []LessonStep{
				{ID: "py42.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py42.mission", "1. Plant every tile of the field (6 × 3).\n2. Soil → moss, ice → lichen, regolith → till, then moss.\n3. Ask about the ground on each tile.")}},
				{ID: "py42.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py42.match", "~match~ compares a value with several ~case~ lines in order, and the first one that matches runs. ~case _~ catches anything else.",
					"ground = \"ice\"\nmatch ground:\n    case \"soil\":\n        print(\"moss\")\n    case \"ice\":\n        print(\"lichen\")\n    case _:\n        print(\"till first\")",
					[]LessonFrame{{Line: 0, Caption: "Watch which case matches \"ice\"."}, {Line: 2, Caption: "Compare ~ground~ with the cases.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 3, Caption: "\"soil\": no.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 5, Caption: "\"ice\": yes.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}}, {Line: 6, Caption: "Its body runs; the rest is skipped.", Variables: []LessonVariable{{Name: "ground", Value: "'ice'"}}, Output: "lichen"}})}},
				{ID: "py42.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py42.predict", "In the code above, if ~ground = \"rock\"~, which case runs?", []string{"~case \"soil\"~", "~case _~", "None, and Python raises an error"}, 1,
						[]string{"\"rock\" is not \"soil\".", "Right: ~case _~ catches anything that did not match.", "No error: ~case _~ is there for the rest."}),
					pySandbox("py42.match", "Pick a value and see the matching case.", "ch04-switch-case", pyCh04Match),
				}},
				{ID: "py42.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py42.watch", "- Write ~case colony.SOIL:~ with the dot. A bare name like ~case SOIL:~ becomes a new variable and matches anything.\n- Only one case runs: no ~break~ needed.")}},
				{ID: "py42.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py42.turn", "Sweep the field, and on each tile ~match~ on the ground type and plant what fits.")}},
			},
		},
	},
	"4-3-checkpoint": {
		Ar: LevelText{
			Hints: []string{
				"لف على القراءات: ~for i in range(colony.reading_count()):~ و~colony.reading(i)~.",
				"افحص ~invalid~ الأول: أقل من 0 أو أكبر من 100.",
				"بعدها بالترتيب: ~< 20~ low، ~< 50~ ready، ~< 80~ high، وغير كده alert.",
			},
			Steps: []LessonStep{
				{ID: "py43.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py43.mission", "1. لكل قراءة ابعت تصنيفها.\n2. برا 0..100 ← invalid. تحت 20 ← low. تحت 50 ← ready. تحت 80 ← high. غير كده ← alert.\n3. خد بالك من الحدود: 20 و50 و80.")}},
				{ID: "py43.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py43.elif", "~if/elif/else~ بتفحص الشروط بالترتيب، وأول شرط ~True~ بيكسب والباقي بيتخطّى. ~else~ لو مفيش ولا واحد.",
					"n = 50\nif n < 0 or n > 100:\n    print(\"invalid\")\nelif n < 20:\n    print(\"low\")\nelif n < 50:\n    print(\"ready\")\nelse:\n    print(\"high\")",
					[]LessonFrame{{Line: 0, Caption: "50 بالظبط على الحد: تابع."}, {Line: 2, Caption: "مش برا المدى.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 4, Caption: "50 < 20؟ لأ.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 6, Caption: "50 < 50؟ لأ: 50 مش أقل من نفسها.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 9, Caption: "مفيش شرط True: else.", Variables: []LessonVariable{{Name: "n", Value: "50"}}, Output: "high"}})}},
				{ID: "py43.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py43.predict", "بنفس القواعد، ~n = 20~ تصنيفها إيه؟", []string{"low", "ready", "high"}, 1,
						[]string{"~20 < 20~ بـ False: 20 مش low.", "صح: أول شرط True هو ~n < 50~.", "~n < 50~ اتحقق قبلها."}),
					pySandbox("py43.ordered", "اضغط وتابع أول شرط بيطابق.", "ch04-ordered-branches", pyCh04Ordered),
				}},
				{ID: "py43.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py43.watch", "- الترتيب مهم: لو حطيت ~n < 50~ قبل ~n < 20~، عمرك ما هتطلع low.\n- ~or~ بتبقى True لو أي جزء فيها True.")}},
				{ID: "py43.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py43.turn", "لف على كل القراءات، وصنّف كل واحدة بـ if/elif/else، وابعت التصنيف.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Loop over the readings: ~for i in range(colony.reading_count()):~ and ~colony.reading(i)~.",
				"Check ~invalid~ first: below 0 or above 100.",
				"Then in order: ~< 20~ low, ~< 50~ ready, ~< 80~ high, otherwise alert.",
			},
			Steps: []LessonStep{
				{ID: "py43.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py43.mission", "1. Report a label for each reading.\n2. Outside 0..100 → invalid. Below 20 → low. Below 50 → ready. Below 80 → high. Otherwise → alert.\n3. Mind the boundaries: 20, 50 and 80.")}},
				{ID: "py43.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py43.elif", "~if/elif/else~ checks the conditions in order; the first ~True~ one wins and the rest are skipped. ~else~ runs when none is.",
					"n = 50\nif n < 0 or n > 100:\n    print(\"invalid\")\nelif n < 20:\n    print(\"low\")\nelif n < 50:\n    print(\"ready\")\nelse:\n    print(\"high\")",
					[]LessonFrame{{Line: 0, Caption: "50 sits exactly on a boundary: follow along."}, {Line: 2, Caption: "Not out of range.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 4, Caption: "50 < 20? No.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 6, Caption: "50 < 50? No: 50 is not less than itself.", Variables: []LessonVariable{{Name: "n", Value: "50"}}}, {Line: 9, Caption: "No condition was True: else.", Variables: []LessonVariable{{Name: "n", Value: "50"}}, Output: "high"}})}},
				{ID: "py43.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py43.predict", "With the same rules, what label does ~n = 20~ get?", []string{"low", "ready", "high"}, 1,
						[]string{"~20 < 20~ is False: 20 is not low.", "Right: the first True condition is ~n < 50~.", "~n < 50~ matched before it."}),
					pySandbox("py43.ordered", "Step through and watch the first matching condition.", "ch04-ordered-branches", pyCh04Ordered),
				}},
				{ID: "py43.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py43.watch", "- Order matters: put ~n < 50~ before ~n < 20~ and you will never get low.\n- ~or~ is True when any part of it is True.")}},
				{ID: "py43.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py43.turn", "Loop over every reading, label each one with if/elif/else, and report the label.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "جسم الـ ~if~ بيتنفّذ إمتى؟", Options: []string{"دايماً", "لما الشرط True", "لما الشرط False"}, Explanation: "لو False بيتخطّى الجسم ويكمّل بعده."}, Answer: 1,
		En: QuizText{Question: "When does an ~if~ body run?", Options: []string{"Always", "When the condition is True", "When the condition is False"}, Explanation: "When it is False, the body is skipped."}},
	{QuizText: QuizText{Question: "في ~if/elif/else~، كام فرع ممكن يشتغل؟", Options: []string{"واحد بس: أول شرط True", "كل الشروط اللي True", "آخر فرع دايماً"}, Explanation: "أول شرط True بيكسب، والباقي بيتخطّى."}, Answer: 0,
		En: QuizText{Question: "In ~if/elif/else~, how many branches can run?", Options: []string{"Only one: the first True condition", "Every True condition", "Always the last branch"}, Explanation: "The first True condition wins; the rest are skipped."}},
	{QuizText: QuizText{Question: "~case _:~ في ~match~ معناها إيه؟", Options: []string{"قيمة فاضية", "أي قيمة متطابقتش مع اللي قبلها", "error"}, Explanation: "_ بتطابق أي حاجة، فبتستقبل الباقي."}, Answer: 1,
		En: QuizText{Question: "What does ~case _:~ mean in a ~match~?", Options: []string{"An empty value", "Any value that did not match the cases before it", "An error"}, Explanation: "_ matches anything, so it takes the rest."}},
	{QuizText: QuizText{Question: "~5 < 5~ قيمتها إيه؟", Options: []string{"True", "False", "5"}, Explanation: "الرقم مش أقل من نفسه؛ ~5 <= 5~ هي اللي True."}, Answer: 1,
		En: QuizText{Question: "What is ~5 < 5~?", Options: []string{"True", "False", "5"}, Explanation: "A number is not less than itself; ~5 <= 5~ is the True one."}},
	{QuizText: QuizText{Question: "~not colony.can_harvest()~ بتبقى True إمتى؟", Options: []string{"لما النبتة ناضجة", "لما النبتة مش ناضجة", "دايماً"}, Explanation: "not بتقلب الإجابة."}, Answer: 1,
		En: QuizText{Question: "When is ~not colony.can_harvest()~ True?", Options: []string{"When the plant is ripe", "When the plant is not ripe", "Always"}, Explanation: "not flips the answer."}},
})
