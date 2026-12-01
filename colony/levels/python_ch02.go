package levels

// Python chapter 2, Telemetry: variables, arithmetic, two values from one
// call, and characters versus bytes in a str.

var pyCh02CallsignsSandbox = map[string]any{
	"labels": map[string]any{
		"select":   ch02TextPair("اختار", "Select"),
		"selected": ch02TextPair("المختار", "Selected"),
		"bytes":    ch02TextPair("Bytes", "Bytes"),
		"runes":    ch02TextPair("حروف", "Characters"),
		"first":    ch02TextPair("أول حرف", "First character"),
		"last":     ch02TextPair("آخر حرف", "Last character"),
		"caption":  ch02TextPair("كل حرف بياخد bytes متجاورة لما يتحفظ بـ UTF-8.", "Each character takes adjacent bytes when stored as UTF-8."),
	},
	"runes": ch02CallsignsSandboxConfig["runes"],
}

var _ = registerPythonChapter(2, map[string]pyLessonText{
	"2-1-inventory": {
		Ar: LevelText{
			Hints: []string{
				"~colony.count(colony.CRYSTAL)~ بترجّع عدد الكريستال زي ما ~count(MOSS)~ بترجّع الطحالب.",
				"خزّن كل عدد في متغير، واجمعهم بـ ~+~ في متغير تالت.",
				"~print~ للـConsole بس؛ القاعدة محتاجة ~colony.report(total)~.",
			},
			Steps: []LessonStep{
				{ID: "py21.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py21.mission", "1. اعرف عدد الطحالب والكريستال اللي في المخزن.\n2. اجمعهم.\n3. ابعت المجموع للقاعدة بـ ~colony.report~.")}},
				{ID: "py21.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py21.vars", "المتغير اسم بيشيل قيمة: الاسم على شمال ~=~ والقيمة على يمينها. وf-string (~f\"...\"~) بتحط قيمة المتغير جوه النص.",
					"moss = 4\ncrystals = 5\ntotal = moss + crystals\nprint(f\"total: {total}\")",
					[]LessonFrame{{Line: 0, Caption: "تابع القيم وهي بتتحط في المتغيرات."}, {Line: 1, Caption: "~moss~ شايل 4.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}}, {Line: 2, Caption: "~crystals~ شايل 5.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}}}, {Line: 3, Caption: "الجمع بيعمل قيمة جديدة.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}, {Name: "total", Value: "9"}}}, {Line: 4, Caption: "f-string حطت 9 جوه النص.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}, {Name: "total", Value: "9"}}, Output: "total: 9"}})}},
				{ID: "py21.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py21.predict", "أنهي سطر بيوصّل المجموع للقاعدة؟", []string{"~print(total)~", "~colony.report(total)~", "الاتنين"}, 1,
						[]string{"print بيكتب في الـConsole بس، والقاعدة مش بتشوفه.", "صح: report هي اللي بتبعت للقاعدة.", "print مش بيوصل للقاعدة."}),
					pySandbox("py21.inventory", "تابع القيم والجمع.", "ch02-inventory-flow", ch02InventorySandboxConfig),
				}},
				{ID: "py21.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py21.watch", "- ~print~ للـConsole؛ ~colony.report~ للقاعدة.\n- ~=~ معناها \"خزّن\"، مش \"يساوي\" زي الرياضة.")}},
				{ID: "py21.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py21.turn", "اقرا العددين، اجمعهم، وابعت المجموع.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~colony.count(colony.CRYSTAL)~ returns the crystal count, as ~count(MOSS)~ returns the moss count.",
				"Store each count in a variable and add them with ~+~ into a third one.",
				"~print~ only reaches the Console; the base needs ~colony.report(total)~.",
			},
			Steps: []LessonStep{
				{ID: "py21.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py21.mission", "1. Find how much moss and crystal is in storage.\n2. Add them up.\n3. Send the total to base with ~colony.report~.")}},
				{ID: "py21.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py21.vars", "A variable is a name holding a value: the name left of ~=~, the value on its right. An f-string (~f\"...\"~) puts a variable's value inside text.",
					"moss = 4\ncrystals = 5\ntotal = moss + crystals\nprint(f\"total: {total}\")",
					[]LessonFrame{{Line: 0, Caption: "Watch the values go into the variables."}, {Line: 1, Caption: "~moss~ holds 4.", Variables: []LessonVariable{{Name: "moss", Value: "4"}}}, {Line: 2, Caption: "~crystals~ holds 5.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}}}, {Line: 3, Caption: "Addition makes a new value.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}, {Name: "total", Value: "9"}}}, {Line: 4, Caption: "The f-string puts 9 into the text.", Variables: []LessonVariable{{Name: "moss", Value: "4"}, {Name: "crystals", Value: "5"}, {Name: "total", Value: "9"}}, Output: "total: 9"}})}},
				{ID: "py21.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py21.predict", "Which line delivers the total to base?", []string{"~print(total)~", "~colony.report(total)~", "Both"}, 1,
						[]string{"print only writes to the Console; the base never sees it.", "Right: report is what sends to base.", "print does not reach the base."}),
					pySandbox("py21.inventory", "Follow the values and the addition.", "ch02-inventory-flow", ch02InventorySandboxConfig),
				}},
				{ID: "py21.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py21.watch", "- ~print~ is for the Console; ~colony.report~ is for the base.\n- ~=~ means \"store\", not \"equals\" as in math.")}},
				{ID: "py21.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py21.turn", "Read both counts, add them, and report the total.")}},
			},
		},
	},
	"2-2-survey": {
		Ar: LevelText{
			Hints: []string{
				"~w, h = colony.world_size()~ بتحط العرض في ~w~ والطول في ~h~.",
				"المساحة ~w * h~، والمحيط ~2 * (w + h)~.",
				"ابعت تقريرين بالترتيب: المساحة الأول، وبعدها المحيط.",
			},
			Steps: []LessonStep{
				{ID: "py22.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py22.mission", "1. اعرف عرض الخريطة وطولها.\n2. ابعت المساحة (العرض × الطول).\n3. وبعدها المحيط (2 × (العرض + الطول)).")}},
				{ID: "py22.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py22.unpack", "الدالة ممكن ترجّع قيمتين مرة واحدة (tuple). ~w, h = ...~ بتفكّهم: الأولى في ~w~ والتانية في ~h~.",
					"def size():\n    return 5, 3\n\nw, h = size()\nprint(w * h)\nprint(2 * (w + h))",
					[]LessonFrame{{Line: 0, Caption: "الدالة هترجّع قيمتين؛ تابع كل واحدة رايحة فين."}, {Line: 4, Caption: "نداء ~size()~."}, {Line: 2, Caption: "بترجّع (5, 3)."}, {Line: 4, Caption: "5 راحت ~w~ و3 راحت ~h~.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}}, {Line: 5, Caption: "المساحة.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}, Output: "15"}, {Line: 6, Caption: "الأقواس الأول، وبعدين الضرب.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}, Output: "15\n16"}})}},
				{ID: "py22.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py22.predict", "لو ~w = 5~ و~h = 3~، ~2 * w + h~ بكام؟", []string{"16", "13", "30"}, 1,
						[]string{"16 هو ~2 * (w + h)~ بالأقواس.", "صح: الضرب الأول (10) وبعدين الجمع.", "مفيش ضرب في h هنا."}),
					pySandbox("py22.survey", "غيّر أبعاد الخريطة وتابع كل قيمة رايحة فين.", "ch02-return-pair", ch02SurveySandboxConfig),
				}},
				{ID: "py22.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py22.watch", "- الترتيب مهم: ~world_size()~ بترجّع العرض الأول.\n- الضرب قبل الجمع؛ استخدم الأقواس في المحيط.")}},
				{ID: "py22.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py22.turn", "فك القيمتين، وابعت المساحة وبعدها المحيط.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~w, h = colony.world_size()~ puts the width in ~w~ and the height in ~h~.",
				"The area is ~w * h~ and the perimeter is ~2 * (w + h)~.",
				"Send two reports in order: the area first, then the perimeter.",
			},
			Steps: []LessonStep{
				{ID: "py22.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py22.mission", "1. Find the map's width and height.\n2. Report the area (width × height).\n3. Then the perimeter (2 × (width + height)).")}},
				{ID: "py22.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py22.unpack", "A function can return two values at once (a tuple). ~w, h = ...~ unpacks them: the first into ~w~, the second into ~h~.",
					"def size():\n    return 5, 3\n\nw, h = size()\nprint(w * h)\nprint(2 * (w + h))",
					[]LessonFrame{{Line: 0, Caption: "The function returns two values; follow where each goes."}, {Line: 4, Caption: "Calling ~size()~."}, {Line: 2, Caption: "It returns (5, 3)."}, {Line: 4, Caption: "5 goes to ~w~ and 3 to ~h~.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}}, {Line: 5, Caption: "The area.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}, Output: "15"}, {Line: 6, Caption: "Parentheses first, then multiply.", Variables: []LessonVariable{{Name: "w", Value: "5"}, {Name: "h", Value: "3"}}, Output: "15\n16"}})}},
				{ID: "py22.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py22.predict", "With ~w = 5~ and ~h = 3~, what is ~2 * w + h~?", []string{"16", "13", "30"}, 1,
						[]string{"16 is ~2 * (w + h)~, with parentheses.", "Right: multiply first (10), then add.", "Nothing multiplies h here."}),
					pySandbox("py22.survey", "Resize the map and follow where each value goes.", "ch02-return-pair", ch02SurveySandboxConfig),
				}},
				{ID: "py22.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py22.watch", "- Order matters: ~world_size()~ returns the width first.\n- Multiplication comes before addition; use parentheses for the perimeter.")}},
				{ID: "py22.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py22.turn", "Unpack both values, then report the area and the perimeter.")}},
			},
		},
	},
	"2-3-callsigns": {
		Ar: LevelText{
			Goal: "قارن عدد الـ bytes بعدد الحروف، وابعت أول وآخر حرف لاسمين",
			Hints: []string{
				"~colony.callsign(0)~ و~colony.callsign(1)~ بيرجّعوا الاسمين.",
				"~len(name)~ عدد الحروف، و~len(name.encode())~ عدد الـ bytes.",
				"لكل اسم 4 تقارير بالترتيب: bytes، وحروف، و~name[0]~، و~name[-1]~.",
			},
			Steps: []LessonStep{
				{ID: "py23.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py23.mission", "1. عندك اسمين نداء فيهم عربي و🚀.\n2. لكل اسم ابعت: عدد الـ bytes، وعدد الحروف، وأول حرف، وآخر حرف.\n3. بالترتيب ده بالظبط.")}},
				{ID: "py23.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py23.text", "~str~ في Python بتتعامل بالحروف: ~len~ بيعد حروف، و~name[0]~ أول حرف، و~name[-1]~ آخر حرف. لكن لما النص يتحفظ (~encode~)، الحرف العربي بياخد 2 bytes والـ 🚀 بياخد 4.",
					"name = \"نور🚀\"\nprint(len(name))\nprint(len(name.encode()))\nprint(name[0], name[-1])",
					[]LessonFrame{{Line: 0, Caption: "اسم بـ 4 حروف؛ هل هو 4 bytes؟"}, {Line: 1, Caption: "النص اتخزن.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}}, {Line: 2, Caption: "4 حروف.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4"}, {Line: 3, Caption: "3 حروف عربي × 2 + 🚀 = 4 → 10 bytes.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4\n10"}, {Line: 4, Caption: "أول حرف وآخر حرف.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4\n10\nن 🚀"}})}},
				{ID: "py23.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py23.predict", "~name[-1]~ بيرجّع إيه؟", []string{"أول حرف", "آخر حرف", "error"}, 1,
						[]string{"أول حرف هو ~name[0]~.", "صح: الأرقام السالبة بتعد من الآخر.", "مفيش error: -1 يعني آخر عنصر."}),
					pySandbox("py23.bytes", "اختار حرف وشوف الـ bytes بتاعته.", "ch02-utf8-span", pyCh02CallsignsSandbox),
				}},
				{ID: "py23.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py23.watch", "- ~len(name)~ = حروف؛ ~len(name.encode())~ = bytes.\n- 4 تقارير لكل اسم، والاسم الأول قبل التاني.")}},
				{ID: "py23.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py23.turn", "اقرا الاسمين وابعت الـ 8 تقارير بالترتيب.")}},
			},
		},
		En: LevelText{
			Goal: "Report byte length, character count, and first and last characters for two callsigns",
			Hints: []string{
				"~colony.callsign(0)~ and ~colony.callsign(1)~ return the two names.",
				"~len(name)~ counts characters; ~len(name.encode())~ counts bytes.",
				"Four reports per name, in order: bytes, characters, ~name[0]~, ~name[-1]~.",
			},
			Steps: []LessonStep{
				{ID: "py23.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py23.mission", "1. You have two callsigns with Arabic and 🚀 in them.\n2. For each, report: the byte count, the character count, the first character, the last character.\n3. In exactly that order.")}},
				{ID: "py23.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py23.text", "A Python ~str~ works in characters: ~len~ counts characters, ~name[0]~ is the first, ~name[-1]~ the last. But when text is stored (~encode~), an Arabic letter takes 2 bytes and 🚀 takes 4.",
					"name = \"نور🚀\"\nprint(len(name))\nprint(len(name.encode()))\nprint(name[0], name[-1])",
					[]LessonFrame{{Line: 0, Caption: "A 4-character name; is it 4 bytes?"}, {Line: 1, Caption: "The text is stored.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}}, {Line: 2, Caption: "4 characters.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4"}, {Line: 3, Caption: "3 Arabic letters × 2 + 🚀 = 4 → 10 bytes.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4\n10"}, {Line: 4, Caption: "The first and last characters.", Variables: []LessonVariable{{Name: "name", Value: "'نور🚀'"}}, Output: "4\n10\nن 🚀"}})}},
				{ID: "py23.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py23.predict", "What does ~name[-1]~ return?", []string{"The first character", "The last character", "An error"}, 1,
						[]string{"The first character is ~name[0]~.", "Right: negative indexes count from the end.", "No error: -1 means the last item."}),
					pySandbox("py23.bytes", "Pick a character and see its bytes.", "ch02-utf8-span", pyCh02CallsignsSandbox),
				}},
				{ID: "py23.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py23.watch", "- ~len(name)~ = characters; ~len(name.encode())~ = bytes.\n- Four reports per name, the first name before the second.")}},
				{ID: "py23.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py23.turn", "Read both names and send the 8 reports in order.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "بعد ~x = 4~ وبعدين ~x = x + 1~، قيمة ~x~ كام؟", Options: []string{"4", "5", "error"}, Explanation: "اليمين بيتحسب الأول (4 + 1)، وبعدين بيتخزن في x."}, Answer: 1,
		En: QuizText{Question: "After ~x = 4~ and then ~x = x + 1~, what is ~x~?", Options: []string{"4", "5", "An error"}, Explanation: "The right side is computed first (4 + 1), then stored in x."}},
	{QuizText: QuizText{Question: "إيه الفرق بين ~print(total)~ و~colony.report(total)~؟", Options: []string{"مفيش فرق", "print للـConsole، وreport بتبعت للقاعدة", "report بتطبع بس"}, Explanation: "القاعدة بتحكم على التقارير بس؛ print للمتابعة."}, Answer: 1,
		En: QuizText{Question: "What is the difference between ~print(total)~ and ~colony.report(total)~?", Options: []string{"None", "print is for the Console; report sends to base", "report only prints"}, Explanation: "The base judges reports only; print is for following along."}},
	{QuizText: QuizText{Question: "~w, h = colony.world_size()~ بتعمل إيه؟", Options: []string{"بتحط العرض في w والطول في h", "بتحط القيمتين في w", "error"}, Explanation: "القيمتين بيتفكّوا بالترتيب على المتغيرين."}, Answer: 0,
		En: QuizText{Question: "What does ~w, h = colony.world_size()~ do?", Options: []string{"Puts the width in w and the height in h", "Puts both values in w", "An error"}, Explanation: "The two values unpack in order into the two variables."}},
	{QuizText: QuizText{Question: "~2 * (3 + 4)~ بكام؟", Options: []string{"10", "14", "24"}, Explanation: "الأقواس الأول: 7، وبعدين × 2."}, Answer: 1,
		En: QuizText{Question: "What is ~2 * (3 + 4)~?", Options: []string{"10", "14", "24"}, Explanation: "Parentheses first: 7, then × 2."}},
	{QuizText: QuizText{Question: "~len(\"🚀\")~ و~len(\"🚀\".encode())~ بكام؟", Options: []string{"1 و 4", "4 و 1", "1 و 1"}, Explanation: "حرف واحد، بس بيتحفظ في 4 bytes."}, Answer: 0,
		En: QuizText{Question: "What are ~len(\"🚀\")~ and ~len(\"🚀\".encode())~?", Options: []string{"1 and 4", "4 and 1", "1 and 1"}, Explanation: "One character, stored in 4 bytes."}},
})
