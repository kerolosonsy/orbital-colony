package levels

// Python chapter 6, Errors: try/except for an exception you expect, wrapping
// a fault with its cause, finally for cleanup, and None for "nothing left".

var pyCh06ExceptSandbox = map[string]any{
	"source": ch05Pair("محاولة حصاد", "A harvest attempt"),
	"labels": map[string]any{
		"outcome": ch05Pair("exception", "Exception"), "present": ch05Pair("اترمت", "Raised"), "absent": ch05Pair("مفيش", "None"),
		"value": ch05Pair("القيمة الراجعة", "Returned value"), "error": ch05Pair("الـ exception", "Exception"), "action": ch05Pair("التصرف", "Next step"),
	},
	"success": map[string]any{
		"error": ch05Pair("—", "—"), "action": ch05Pair("ضيف 12 للمجموع.", "Add 12 to the total."), "caption": ch05Pair("الـ try نجحت؛ القيمة صالحة.", "The try worked; the value is usable."),
	},
	"failure": map[string]any{
		"error": ch05Pair("StormError", "StormError"), "action": ch05Pair("except: جرّب تاني.", "except: try again."), "caption": ch05Pair("مفيش قيمة؛ الـ except مسكت العاصفة.", "No value; the except caught the storm."),
	},
	"value": 12,
}

var pyCh06CauseSandbox = map[string]any{
	"source": ch05Pair("عطل في bay 2", "A fault in bay 2"),
	"labels": map[string]any{
		"format": ch05Pair("الربط", "Link"), "wrap": "__cause__ = err", "plain": "بس النص",
		"message": ch05Pair("الرسالة", "Message"), "identity": ch05Pair("fault_code بتلاقي السبب", "fault_code finds the cause"),
	},
	"wrapped": map[string]any{
		"message": "bay 2: valve", "identity": "True", "caption": ch05Pair("السبب لسه متعلّق بالـ exception.", "The cause stays attached to the exception."),
	},
	"plain": map[string]any{
		"message": "bay 2: valve", "identity": "False", "caption": ch05Pair("النص موجود، بس السبب ضاع.", "The text is there, but the cause is lost."),
	},
}

var pyCh06FinallySandbox = map[string]any{
	"source": ch05Pair("محاولة حفر", "A drill attempt"),
	"labels": map[string]any{
		"previous": ch05Pair("السابق", "Previous"), "next": ch05Pair("التالي", "Next"), "reset": ch05Pair("من الأول", "Reset"),
		"output": ch05Pair("اللي حصل", "What happened"),
	},
	"frames": []any{
		map[string]any{"caption": ch05Pair("لسه مبدأناش.", "Not started yet."), "output": "—"},
		map[string]any{"caption": ch05Pair("الدرون ارتبط بالـ bay.", "The drone docks."), "output": "dock"},
		map[string]any{"caption": ch05Pair("الحفر وقع؛ except مسكته.", "The drill failed; except caught it."), "output": "dock → drill 💥 → recovered"},
		map[string]any{"caption": ch05Pair("finally فكّت الارتباط في كل الأحوال.", "finally undocked no matter what."), "output": "dock → drill 💥 → recovered → undock"},
	},
}

var pyCh06NoneSandbox = map[string]any{
	"value": 6,
	"labels": map[string]any{
		"target": ch05Pair("فيه هدف", "A target is left"), "on": ch05Pair("آه", "yes"), "off": ch05Pair("لأ", "no"),
		"pointer": ch05Pair("p", "p"), "result": ch05Pair("الفحص", "The check"),
		"nilPointer": ch05Pair("p = None", "p = None"), "valuePointer": ch05Pair("p = Point(6, 2)", "p = Point(6, 2)"),
		"emptyResult": ch05Pair("الـ loop وقفت", "The loop stops"),
	},
	"captions": map[string]any{
		"empty": ch05Pair("p is None: مفيش أهداف، اخرج.", "p is None: no targets left, stop."),
		"value": ch05Pair("p نقطة حقيقية: روح لها واحصد.", "p is a real point: go there and harvest."),
	},
}

var _ = registerPythonChapter(6, map[string]pyLessonText{
	"5-2-storm": {
		Ar: LevelText{
			Hints: []string{
				"~try: n = colony.try_harvest()~ و~except colony.StormError: continue~.",
				"حط المحاولة جوه ~while True~، واخرج بـ ~break~ أول ما تنجح.",
				"اجمع ~n~ في ~total~ على الـ 8 خانات، وفي الآخر ~colony.report(total)~.",
			},
			Steps: []LessonStep{
				{ID: "py61.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py61.mission", "1. اجمع الكريستال من 8 خانات وسط عاصفة.\n2. ~try_harvest()~ ساعات بترمي ~StormError~: جرّب تاني.\n3. ابعت مجموع اللي جمعته.")}},
				{ID: "py61.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py61.except", "الدالة اللي بتفشل بترمي exception. ~try~ بتجرّب، ولو اترمى exception من النوع اللي في ~except~ بتنفّذ الـ except بدل ما البرنامج يقع.",
					"def scan(n):\n    if n == 2:\n        raise ValueError(\"storm\")\n    return n\n\nfor n in range(1, 3):\n    try:\n        print(scan(n))\n    except ValueError as err:\n        print(\"retry:\", err)",
					[]LessonFrame{{Line: 0, Caption: "~scan(2)~ هترمي؛ تابع البرنامج هيكمّل ولا لأ."}, {Line: 8, Caption: "~scan(1)~ رجّعت 1.", Variables: []LessonVariable{{Name: "n", Value: "1"}}, Output: "1"}, {Line: 3, Caption: "~scan(2)~ رمت ValueError.", Variables: []LessonVariable{{Name: "n", Value: "2"}}, Output: "1"}, {Line: 9, Caption: "الـ except مسكتها.", Variables: []LessonVariable{{Name: "n", Value: "2"}}, Output: "1"}, {Line: 10, Caption: "والبرنامج كمّل عادي.", Variables: []LessonVariable{{Name: "n", Value: "2"}, {Name: "err", Value: "ValueError('storm')"}}, Output: "1\nretry: storm"}})}},
				{ID: "py61.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py61.predict", "~try_harvest()~ وقت العاصفة بترمي ~StormError~. لو مفيش ~try~، إيه اللي يحصل؟", []string{"بترجّع 0", "البرنامج بيقع بـ traceback", "الدرون بيستنى لوحده"}, 1,
						[]string{"مفيش قيمة بترجع لما تترمي exception.", "صح: exception محدش مسكها بتوقّف البرنامج.", "الدرون مش بيستنى؛ إنت اللي بتقرر تجرّب تاني."}),
					pySandbox("py61.except", "بدّل نتيجة المحاولة وشوف إمتى القيمة تنفع.", "ch05-error-value", pyCh06ExceptSandbox),
				}},
				{ID: "py61.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py61.watch", "- امسك الـ exception اللي تعرفها بالاسم (~except colony.StormError~)، مش أي حاجة.\n- ~continue~ بتجرّب تاني، و~break~ بتخرج من الـ ~while~ لما تنجح.")}},
				{ID: "py61.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py61.turn", "لكل خانة: جرّب لحد ما تنجح، اجمع، واتحرّك. وفي الآخر ابعت المجموع.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~try: n = colony.try_harvest()~ and ~except colony.StormError: continue~.",
				"Put the attempt inside a ~while True~ and leave with ~break~ once it works.",
				"Add ~n~ to ~total~ across the 8 tiles, then ~colony.report(total)~.",
			},
			Steps: []LessonStep{
				{ID: "py61.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py61.mission", "1. Collect crystal from 8 tiles during a storm.\n2. ~try_harvest()~ sometimes raises ~StormError~: try again.\n3. Report the total you collected.")}},
				{ID: "py61.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py61.except", "A function that fails raises an exception. ~try~ attempts something, and if it raises an exception of the type in ~except~, the except runs instead of the program crashing.",
					"def scan(n):\n    if n == 2:\n        raise ValueError(\"storm\")\n    return n\n\nfor n in range(1, 3):\n    try:\n        print(scan(n))\n    except ValueError as err:\n        print(\"retry:\", err)",
					[]LessonFrame{{Line: 0, Caption: "~scan(2)~ will raise; watch whether the program goes on."}, {Line: 8, Caption: "~scan(1)~ returned 1.", Variables: []LessonVariable{{Name: "n", Value: "1"}}, Output: "1"}, {Line: 3, Caption: "~scan(2)~ raised ValueError.", Variables: []LessonVariable{{Name: "n", Value: "2"}}, Output: "1"}, {Line: 9, Caption: "The except caught it.", Variables: []LessonVariable{{Name: "n", Value: "2"}}, Output: "1"}, {Line: 10, Caption: "And the program carried on.", Variables: []LessonVariable{{Name: "n", Value: "2"}, {Name: "err", Value: "ValueError('storm')"}}, Output: "1\nretry: storm"}})}},
				{ID: "py61.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py61.predict", "During a storm ~try_harvest()~ raises ~StormError~. Without a ~try~, what happens?", []string{"It returns 0", "The program crashes with a traceback", "The drone waits by itself"}, 1,
						[]string{"No value comes back when an exception is raised.", "Right: an exception nobody catches stops the program.", "The drone does not wait; you decide to try again."}),
					pySandbox("py61.except", "Toggle the attempt's outcome and see when the value is usable.", "ch05-error-value", pyCh06ExceptSandbox),
				}},
				{ID: "py61.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py61.watch", "- Catch the exception you know by name (~except colony.StormError~), not everything.\n- ~continue~ tries again; ~break~ leaves the ~while~ once it works.")}},
				{ID: "py61.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py61.turn", "For each tile: try until it works, add it up, and move on. Report the total at the end.")}},
			},
		},
	},
	"5-3-fault-log": {
		Ar: LevelText{
			Goal: "لفّ كل عطل في exception جديد بسببه، وابعت كوده، وبعدها السجل كله",
			Hints: []string{
				"لف على ~range(colony.diagnostic_count())~ و~err = colony.diagnose(i)~.",
				"لو ~err~ مش ~None~: ~wrapped = colony.ColonyError(f\"bay {i}: {err}\")~ و~wrapped.__cause__ = err~، وابعت ~colony.fault_code(wrapped)~.",
				"خزّن ~str(wrapped)~ في list، وفي الآخر ابعت ~\"\\n\".join(log)~.",
			},
			Steps: []LessonStep{
				{ID: "py62.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py62.mission", "1. لكل bay فيها عطل: اعمل exception جديد \"bay i: ...\" وسببه العطل الأصلي.\n2. ابعت كود العطل بـ ~colony.fault_code(wrapped)~.\n3. في الآخر ابعت السجل كله، سطر لكل عطل.")}},
				{ID: "py62.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py62.cause", "الـ exception ممكن يشيل سببه في ~__cause__~. الرسالة بتقول إيه اللي حصل وفين، والسبب بيفضل متعلّق بيها للي عايز يعرف الأصل.",
					"cause = ValueError(\"valve\")\nwrapped = RuntimeError(f\"bay 2: {cause}\")\nwrapped.__cause__ = cause\nprint(wrapped)\nprint(wrapped.__cause__ is cause)",
					[]LessonFrame{{Line: 0, Caption: "exception جوه exception: تابع السبب."}, {Line: 1, Caption: "العطل الأصلي.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}}}, {Line: 2, Caption: "exception جديد برسالة فيها المكان.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}}, {Line: 3, Caption: "ربطنا السبب.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}}, {Line: 4, Caption: "الرسالة.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}, Output: "bay 2: valve"}, {Line: 5, Caption: "والسبب الأصلي لسه موجود.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}, Output: "bay 2: valve\nTrue"}})}},
				{ID: "py62.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py62.predict", "~colony.fault_code(wrapped)~ بتلاقي كود العطل إزاي؟", []string{"من نص الرسالة", "بتمشي على ~__cause__~ لحد ما تلاقي الـ DiagnosticError", "مش بتقدر، لازم تبعت العطل الأصلي"}, 1,
						[]string{"النص ممكن يتغيّر؛ السبب هو المرجع.", "صح: عشان كده لازم تربط ~__cause__~.", "تقدر، طول ما السبب مربوط."}),
					pySandbox("py62.cause", "بدّل الربط وشوف السبب بيفضل ولا بيضيع.", "ch05-wrap", pyCh06CauseSandbox),
				}},
				{ID: "py62.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py62.watch", "- ~colony.diagnose(i)~ بترجّع العطل (مش بترميه)، أو ~None~ لو الـ bay سليمة.\n- لما ترمي بنفسك، ~raise ColonyError(...) from err~ بتعمل نفس الربط.")}},
				{ID: "py62.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py62.turn", "لف على الـ bays: لفّ كل عطل بسببه، وابعت كوده، وخزّن رسالته. وفي الآخر ابعت السجل.")}},
			},
		},
		En: LevelText{
			Goal: "Wrap each fault in a new exception with its cause, report each code, then the whole log",
			Hints: []string{
				"Loop over ~range(colony.diagnostic_count())~ with ~err = colony.diagnose(i)~.",
				"If ~err~ is not ~None~: ~wrapped = colony.ColonyError(f\"bay {i}: {err}\")~, ~wrapped.__cause__ = err~, and report ~colony.fault_code(wrapped)~.",
				"Keep ~str(wrapped)~ in a list, and report ~\"\\n\".join(log)~ at the end.",
			},
			Steps: []LessonStep{
				{ID: "py62.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py62.mission", "1. For each faulty bay: make a new exception \"bay i: ...\" whose cause is the original fault.\n2. Report the fault's code with ~colony.fault_code(wrapped)~.\n3. At the end, report the whole log, one line per fault.")}},
				{ID: "py62.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py62.cause", "An exception can carry its cause in ~__cause__~. The message says what happened and where; the cause stays attached for whoever needs the original.",
					"cause = ValueError(\"valve\")\nwrapped = RuntimeError(f\"bay 2: {cause}\")\nwrapped.__cause__ = cause\nprint(wrapped)\nprint(wrapped.__cause__ is cause)",
					[]LessonFrame{{Line: 0, Caption: "An exception inside an exception: follow the cause."}, {Line: 1, Caption: "The original fault.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}}}, {Line: 2, Caption: "A new exception whose message says where.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}}, {Line: 3, Caption: "We attach the cause.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}}, {Line: 4, Caption: "The message.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}, Output: "bay 2: valve"}, {Line: 5, Caption: "And the original cause is still there.", Variables: []LessonVariable{{Name: "cause", Value: "ValueError('valve')"}, {Name: "wrapped", Value: "RuntimeError('bay 2: valve')"}}, Output: "bay 2: valve\nTrue"}})}},
				{ID: "py62.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py62.predict", "How does ~colony.fault_code(wrapped)~ find the fault's code?", []string{"From the message text", "It follows ~__cause__~ until it finds the DiagnosticError", "It cannot; you must report the original fault"}, 1,
						[]string{"Text can change; the cause is the reference.", "Right: that is why you attach ~__cause__~.", "It can, as long as the cause is attached."}),
					pySandbox("py62.cause", "Toggle the link and see whether the cause survives.", "ch05-wrap", pyCh06CauseSandbox),
				}},
				{ID: "py62.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py62.watch", "- ~colony.diagnose(i)~ returns the fault (it does not raise it), or ~None~ when the bay is fine.\n- When you raise one yourself, ~raise ColonyError(...) from err~ makes the same link.")}},
				{ID: "py62.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py62.turn", "Loop over the bays: wrap each fault with its cause, report its code, and keep its message. Report the log at the end.")}},
			},
		},
	},
	"5-4-undock": {
		Ar: LevelText{
			Goal: "افصل الدرون بعد كل محاولة حفر حتى لو الحفر وقع، وكمّل",
			Hints: []string{
				"~colony.dock()~ وبعدها ~try: colony.drill()~.",
				"~except RuntimeError:~ عشان تكمّل بعد العطل، و~finally: colony.undock()~.",
				"بعد كل المحاولات: ~colony.move(colony.EAST)~ وابعت ~f\"ready:{attempts}\"~.",
			},
			Steps: []LessonStep{
				{ID: "py63.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py63.mission", "1. كرّر الحفر عدد ~colony.drill_attempts()~ مرات.\n2. كل مرة: ~dock~، احفر (ممكن يقع)، و~undock~ لازم تحصل.\n3. في الآخر اتحرّك خطوة وابعت ~ready:<العدد>~.")}},
				{ID: "py63.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py63.finally", "~finally~ بتتنفّذ في آخر الـ ~try~ في كل الأحوال: سواء نجحت، أو اترمى exception واتمسك. ده مكان التنضيف اللي لازم يحصل.",
					"def drill():\n    print(\"dock\")\n    try:\n        raise RuntimeError(\"jam\")\n    except RuntimeError:\n        print(\"recovered\")\n    finally:\n        print(\"undock\")\n\ndrill()\nprint(\"next\")",
					[]LessonFrame{{Line: 0, Caption: "الحفر هيقع؛ تابع ~undock~ هتحصل ولا لأ."}, {Line: 2, Caption: "ارتبط.", Output: "dock"}, {Line: 4, Caption: "الحفر رمى exception.", Output: "dock"}, {Line: 6, Caption: "except مسكته.", Output: "dock\nrecovered"}, {Line: 8, Caption: "finally اشتغلت.", Output: "dock\nrecovered\nundock"}, {Line: 11, Caption: "والبرنامج كمّل.", Output: "dock\nrecovered\nundock\nnext"}})}},
				{ID: "py63.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py63.predict", "~finally~ بتتنفّذ إمتى؟", []string{"بس لو حصل exception", "بس لو محصلش", "في الحالتين"}, 2,
						[]string{"بتتنفّذ برضه لما كل حاجة تنجح.", "بتتنفّذ برضه لما يحصل exception.", "صح: عشان كده التنضيف بيتحط فيها."}),
					pySandbox("py63.finally", "امشي خطوة خطوة وشوف ~undock~ بتحصل إمتى.", "ch05-defer", pyCh06FinallySandbox),
				}},
				{ID: "py63.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py63.watch", "- ~undock()~ مكانها ~finally~، مش آخر الـ ~try~: لو الحفر وقع، اللي بعده في الـ try مش هيتنفّذ.\n- من غير ~except~، الـ exception بتكمّل لبرّه بعد ~finally~ والبرنامج يقع.")}},
				{ID: "py63.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py63.turn", "اكتب دالة للحفر فيها dock وtry/except/finally، وناديها لكل محاولة.")}},
			},
		},
		En: LevelText{
			Goal: "Undock after every drill attempt, even when drilling fails, and carry on",
			Hints: []string{
				"~colony.dock()~, then ~try: colony.drill()~.",
				"~except RuntimeError:~ to carry on after a failure, and ~finally: colony.undock()~.",
				"After all attempts: ~colony.move(colony.EAST)~ and report ~f\"ready:{attempts}\"~.",
			},
			Steps: []LessonStep{
				{ID: "py63.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py63.mission", "1. Drill ~colony.drill_attempts()~ times.\n2. Each time: ~dock~, drill (it may fail), and ~undock~ must happen.\n3. At the end, move one step and report ~ready:<count>~.")}},
				{ID: "py63.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py63.finally", "~finally~ runs at the end of the ~try~ no matter what: whether it worked or an exception was raised and caught. It is the place for cleanup that must happen.",
					"def drill():\n    print(\"dock\")\n    try:\n        raise RuntimeError(\"jam\")\n    except RuntimeError:\n        print(\"recovered\")\n    finally:\n        print(\"undock\")\n\ndrill()\nprint(\"next\")",
					[]LessonFrame{{Line: 0, Caption: "The drill will fail; watch whether ~undock~ happens."}, {Line: 2, Caption: "Docked.", Output: "dock"}, {Line: 4, Caption: "The drill raised an exception.", Output: "dock"}, {Line: 6, Caption: "except caught it.", Output: "dock\nrecovered"}, {Line: 8, Caption: "finally runs.", Output: "dock\nrecovered\nundock"}, {Line: 11, Caption: "And the program carries on.", Output: "dock\nrecovered\nundock\nnext"}})}},
				{ID: "py63.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py63.predict", "When does ~finally~ run?", []string{"Only when an exception happened", "Only when none happened", "In both cases"}, 2,
						[]string{"It also runs when everything works.", "It also runs when an exception happens.", "Right: that is why cleanup goes there."}),
					pySandbox("py63.finally", "Step through and see when ~undock~ happens.", "ch05-defer", pyCh06FinallySandbox),
				}},
				{ID: "py63.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py63.watch", "- ~undock()~ belongs in ~finally~, not at the end of the ~try~: if the drill fails, the rest of the try never runs.\n- Without ~except~, the exception carries on outward after ~finally~ and the program crashes.")}},
				{ID: "py63.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py63.turn", "Write a drilling function with a dock and try/except/finally, and call it for every attempt.")}},
			},
		},
	},
	"8-3-nil-radar": {
		Ar: LevelText{
			Goal: "استخدم ~colony.nearest()~ عشان تلاقي الأهداف وتحصدها كلها",
			Hints: []string{
				"~p = colony.nearest()~ بترجّع ~Point~ أو ~None~ لما الأهداف تخلص.",
				"~while p is not None:~ روح لـ ~p~، احصد، واسأل الرادار تاني.",
				"اكتب ~go_to(p)~: حرّك x لحد ~p.x~ وy لحد ~p.y~ من مكانك (~colony.position()~).",
			},
			Steps: []LessonStep{
				{ID: "py64.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py64.mission", "1. الرادار (~colony.nearest()~) بيقولك أقرب هدف.\n2. روح له واحصده، واسأل تاني.\n3. لما الأهداف تخلص بيرجّع ~None~: وقف.")}},
				{ID: "py64.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py64.none", "~None~ معناها \"مفيش قيمة\". دالة بتدوّر على حاجة بترجّع ~None~ لما متلاقيش، وإنت بتفحص بـ ~is None~ قبل ما تستخدم النتيجة.",
					"targets = [3, 1]\n\ndef nearest():\n    return targets.pop() if targets else None\n\np = nearest()\nwhile p is not None:\n    print(\"go\", p)\n    p = nearest()\nprint(\"done\")",
					[]LessonFrame{{Line: 0, Caption: "الرادار هيرجّع هدفين وبعدين ~None~."}, {Line: 6, Caption: "أول هدف.", Variables: []LessonVariable{{Name: "p", Value: "1"}}}, {Line: 8, Caption: "مش ~None~: روح.", Variables: []LessonVariable{{Name: "p", Value: "1"}}, Output: "go 1"}, {Line: 8, Caption: "الهدف التاني.", Variables: []LessonVariable{{Name: "p", Value: "3"}}, Output: "go 1\ngo 3"}, {Line: 9, Caption: "الأهداف خلصت.", Variables: []LessonVariable{{Name: "p", Value: "None"}}, Output: "go 1\ngo 3"}, {Line: 10, Caption: "~p is not None~ بقت False: خرجنا.", Variables: []LessonVariable{{Name: "p", Value: "None"}}, Output: "go 1\ngo 3\ndone"}})}},
				{ID: "py64.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py64.predict", "لو دالة ممكن ترجّع 0 أو ~None~، أنهي فحص بيفرّق بينهم صح؟", []string{"~if p:~", "~if p is not None:~", "الاتنين"}, 1,
						[]string{"0 بيتحسب False، فـ ~if p:~ هتعامله زي None.", "صح: ~is not None~ بتسأل عن None بس.", "~if p:~ بتخلط 0 بـ None."}),
					pySandbox("py64.none", "بدّل وجود هدف وشوف الفحص.", "ch08-nil-guard", pyCh06NoneSandbox),
				}},
				{ID: "py64.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py64.watch", "- ~nearest()~ بتاخد tick كل مرة: متسألهاش مرتين لنفس الهدف.\n- قارن بـ ~is None~، مش ~== None~.")}},
				{ID: "py64.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py64.turn", "اسأل الرادار، وطول ما فيه هدف: روح، احصد، واسأل تاني.")}},
			},
		},
		En: LevelText{
			Goal: "Use ~colony.nearest()~ to find every target and harvest them all",
			Hints: []string{
				"~p = colony.nearest()~ returns a ~Point~, or ~None~ once the targets run out.",
				"~while p is not None:~ go to ~p~, harvest, and ask the radar again.",
				"Write ~go_to(p)~: move x to ~p.x~ and y to ~p.y~ from where you are (~colony.position()~).",
			},
			Steps: []LessonStep{
				{ID: "py64.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py64.mission", "1. The radar (~colony.nearest()~) tells you the nearest target.\n2. Go there, harvest it, and ask again.\n3. When the targets run out it returns ~None~: stop.")}},
				{ID: "py64.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py64.none", "~None~ means \"no value\". A function that searches returns ~None~ when it finds nothing, and you check with ~is None~ before using the result.",
					"targets = [3, 1]\n\ndef nearest():\n    return targets.pop() if targets else None\n\np = nearest()\nwhile p is not None:\n    print(\"go\", p)\n    p = nearest()\nprint(\"done\")",
					[]LessonFrame{{Line: 0, Caption: "The radar returns two targets, then ~None~."}, {Line: 6, Caption: "The first target.", Variables: []LessonVariable{{Name: "p", Value: "1"}}}, {Line: 8, Caption: "Not ~None~: go.", Variables: []LessonVariable{{Name: "p", Value: "1"}}, Output: "go 1"}, {Line: 8, Caption: "The second target.", Variables: []LessonVariable{{Name: "p", Value: "3"}}, Output: "go 1\ngo 3"}, {Line: 9, Caption: "No targets left.", Variables: []LessonVariable{{Name: "p", Value: "None"}}, Output: "go 1\ngo 3"}, {Line: 10, Caption: "~p is not None~ is now False: we left.", Variables: []LessonVariable{{Name: "p", Value: "None"}}, Output: "go 1\ngo 3\ndone"}})}},
				{ID: "py64.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py64.predict", "If a function can return 0 or ~None~, which check tells them apart?", []string{"~if p:~", "~if p is not None:~", "Both"}, 1,
						[]string{"0 counts as False, so ~if p:~ treats it like None.", "Right: ~is not None~ asks about None only.", "~if p:~ mixes up 0 and None."}),
					pySandbox("py64.none", "Toggle whether a target is left and watch the check.", "ch08-nil-guard", pyCh06NoneSandbox),
				}},
				{ID: "py64.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py64.watch", "- ~nearest()~ costs a tick every time: do not ask twice for the same target.\n- Compare with ~is None~, not ~== None~.")}},
				{ID: "py64.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py64.turn", "Ask the radar, and while there is a target: go, harvest, and ask again.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "~except~ بتتنفّذ إمتى؟", Options: []string{"دايماً", "لما الـ try ترمي exception من نفس النوع", "لما الـ try تخلص من غير مشاكل"}, Explanation: "except بتمسك بس الـ exceptions من النوع اللي مكتوب."}, Answer: 1,
		En: QuizText{Question: "When does ~except~ run?", Options: []string{"Always", "When the try raises an exception of that type", "When the try finishes without trouble"}, Explanation: "except only catches exceptions of the type it names."}},
	{QuizText: QuizText{Question: "~finally~ بتتنفّذ إمتى؟", Options: []string{"لو حصل exception بس", "في الحالتين", "لو محصلش exception بس"}, Explanation: "finally بتتنفّذ في الآخر في كل الأحوال."}, Answer: 1,
		En: QuizText{Question: "When does ~finally~ run?", Options: []string{"Only after an exception", "In both cases", "Only when there was none"}, Explanation: "finally runs at the end no matter what."}},
	{QuizText: QuizText{Question: "~raise B(\"...\") from err~ بتعمل إيه؟", Options: []string{"بتمسح err", "بترمي B وبتربط err كسببها (~__cause__~)", "بترمي err تاني"}, Explanation: "from بتحفظ السبب الأصلي في __cause__."}, Answer: 1,
		En: QuizText{Question: "What does ~raise B(\"...\") from err~ do?", Options: []string{"Deletes err", "Raises B with err attached as its cause (~__cause__~)", "Raises err again"}, Explanation: "from keeps the original cause in __cause__."}},
	{QuizText: QuizText{Question: "ليه ~is None~ أحسن من ~if p:~ لو ~p~ ممكن تبقى 0؟", Options: []string{"لأن 0 بيتحسب False", "لأن is أسرع بس", "مفيش فرق"}, Explanation: "if p: بتعامل 0 و\"\" والـ list الفاضية زي None."}, Answer: 0,
		En: QuizText{Question: "Why is ~is None~ better than ~if p:~ when ~p~ can be 0?", Options: []string{"Because 0 counts as False", "Only because is is faster", "There is no difference"}, Explanation: "if p: treats 0, \"\" and an empty list like None."}},
	{QuizText: QuizText{Question: "~except Exception:~ بتمسك كل الأخطاء تقريباً. ليه نتجنبها هنا؟", Options: []string{"بتخبّي أخطاء مكناش متوقعينها", "ممنوعة في Python", "بتبطّأ البرنامج"}, Explanation: "امسك اللي تعرفه بالاسم؛ الباقي لازم يبان."}, Answer: 0,
		En: QuizText{Question: "~except Exception:~ catches almost every error. Why avoid it here?", Options: []string{"It hides errors we did not expect", "It is forbidden in Python", "It slows the program"}, Explanation: "Catch what you know by name; the rest should show."}},
})
