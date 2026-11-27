package levels

// Python chapter 14, asyncio: coroutines and gather, timeouts, and stopping
// the others with an Event. The drones' awaitable commands are colony.aio.

var _ = registerPythonChapter(14, pyLessons(map[string]pyLesson{
	"13-1-recall": {
		ID:   "py141",
		Goal: pyT{"شغّل 3 درونات بـ asyncio لحد ما القاعدة تعلن الرجوع، وبعدها رجّعهم (0, 0) قبل ما الوقت يخلص", "Run 3 drones with asyncio until the base calls them home, then bring them to (0, 0) before time runs out"},
		Hints: [3]pyT{
			{"قسّم الصفوف: ~[[0, 1], [2, 3], [4]]~، و~asyncio.gather~ للتلاتة.", "Split the rows: ~[[0, 1], [2, 3], [4]]~, and ~asyncio.gather~ the three."},
			{"قبل كل خطوة: ~if colony.mission().done(): return~، والرجوع في ~finally~.", "Before each step: ~if colony.mission().done(): return~, with the trip home in ~finally~."},
			{"بعد الـ gather: ~await colony.aio.recalled()~ وبعدين ~await asyncio.Event().wait()~ عشان تفضل لحد آخر المهمة.", "After the gather: ~await colony.aio.recalled()~, then ~await asyncio.Event().wait()~ to stay until the mission ends."},
		},
		Mission: pyT{"1. 3 درونات بيحصدوا لحد ما القاعدة تأمر بالرجوع.\n2. أول ما الأمر يوصل: كل درون يرجع (0, 0).\n3. كل درون coroutine، وكلهم مع بعض بـ ~gather~.", "1. 3 drones harvest until the base orders them home.\n2. As soon as the order comes: every drone returns to (0, 0).\n3. Each drone is a coroutine, all together with ~gather~."},
		Idea:    pyT{"~async def~ بتعرّف coroutine، و~await~ بتستنى حاجة من غير ما توقّف الباقيين. ~asyncio.gather~ بتشغّل كذا coroutine مع بعض وتستناهم كلهم.", "~async def~ defines a coroutine, and ~await~ waits for something without blocking the others. ~asyncio.gather~ runs several coroutines together and waits for all of them."},
		Code:    "import asyncio\n\nasync def drone(name, steps):\n    for i in range(steps):\n        await asyncio.sleep(0.01)\n    return name\n\nasync def main():\n    print(await asyncio.gather(drone(\"a\", 2), drone(\"b\", 1)))\n\nasyncio.run(main())",
		Frames:  []pyFrame{{0, pyT{"درونين بيستنوا مع بعض.", "Two drones wait together."}, nil, ""}, {11, pyT{"~asyncio.run~ بتشغّل ~main~.", "~asyncio.run~ starts ~main~."}, nil, ""}, {9, pyT{"gather شغّلت الاتنين، ورجّعت النتايج بترتيبهم.", "gather ran both and returned the results in their order."}, nil, "['a', 'b']"}},
		Q:       pyT{"~await~ بتعمل إيه في coroutine؟", "What does ~await~ do in a coroutine?"},
		Opts:    []pyT{{"بتستنى من غير ما توقّف باقي الـ coroutines", "Waits without blocking the other coroutines"}, {"بتوقّف البرنامج كله", "Stops the whole program"}, {"بتشغّل thread جديد", "Starts a new thread"}}, Answer: 0,
		FB:    []pyT{{"صح: الباقيين بيكمّلوا وهي مستنية.", "Right: the others carry on while it waits."}, {"ده اللي ~time.sleep~ بتعمله.", "That is what ~time.sleep~ does."}, {"asyncio بيشتغل في thread واحد.", "asyncio runs on one thread."}},
		Watch: pyT{"- كل أمر للدرون ~await~: ~await d.move(colony.EAST)~.\n- من غير ~await~، الـ coroutine متشتغلش أصلاً.", "- Every drone command is awaited: ~await d.move(colony.EAST)~.\n- Without ~await~, the coroutine never runs."},
		Turn:  pyT{"قسّم الصفوف، وارجع بعد الأمر، وشغّلهم بـ gather.", "Split the rows, come home after the order, and run them with gather."},
	},
	"13-2-timeouts": {
		ID:   "py142",
		Goal: pyT{"افحص كل كريستال بـ ~deep_scan~ بمهلة، واحصد بس اللي نقاوته 50% أو أكتر؛ فيه فحوصات بتعلّق للأبد!", "Scan every crystal with ~deep_scan~ under a timeout, and harvest only those 50% pure or more; some scans hang forever!"},
		Hints: [3]pyT{
			{"~purity = await d.deep_scan(timeout=colony.ticks(5))~.", "~purity = await d.deep_scan(timeout=colony.ticks(5))~."},
			{"~except TimeoutError: purity = 0~.", "~except TimeoutError: purity = 0~."},
			{"احصد لو ~purity >= 50~، واتحرّك للخانة الجاية.", "Harvest if ~purity >= 50~, and move to the next tile."},
		},
		Mission: pyT{"1. 10 كريستالات، افحص نقاوة كل واحد.\n2. فيه فحوصات بتعلّق للأبد: اديها مهلة 5 ticks.\n3. احصد اللي نقاوته 50% أو أكتر بس.", "1. 10 crystals; scan each one's purity.\n2. Some scans hang forever: give them a 5-tick timeout.\n3. Harvest only those 50% pure or more."},
		Idea:    pyT{"~asyncio.wait_for(coro, timeout)~ بتلغي الـ coroutine لو اتأخرت، وبترمي ~TimeoutError~. ~d.deep_scan(timeout=...)~ بتعمل نفس الحاجة، والمهلة بتتقاس جوه المحاكاة بالظبط.", "~asyncio.wait_for(coro, timeout)~ cancels a coroutine that runs late and raises ~TimeoutError~. ~d.deep_scan(timeout=...)~ does the same, with the time measured exactly inside the simulation."},
		Code:    "import asyncio\n\nasync def scan(seconds):\n    await asyncio.sleep(seconds)\n    return 80\n\nasync def main():\n    for s in (0.01, 1):\n        try:\n            print(await asyncio.wait_for(scan(s), 0.1))\n        except TimeoutError:\n            print(\"timeout\")\n\nasyncio.run(main())",
		Frames:  []pyFrame{{0, pyT{"فحص سريع وفحص بطيء، والمهلة 0.1.", "A quick scan and a slow one, with a 0.1 timeout."}, nil, ""}, {10, pyT{"خلص في الوقت.", "It finished in time."}, nil, "80"}, {12, pyT{"اتلغى بعد 0.1.", "Cancelled after 0.1."}, nil, "80\ntimeout"}},
		Q:       pyT{"لما المهلة تخلص، ~wait_for~ بتعمل إيه؟", "When the timeout passes, what does ~wait_for~ do?"},
		Opts:    []pyT{{"بتلغي الـ coroutine وبترمي TimeoutError", "Cancels the coroutine and raises TimeoutError"}, {"بترجّع None", "Returns None"}, {"بتستنى للأبد", "Waits forever"}}, Answer: 0,
		FB:    []pyT{{"صح.", "Right."}, {"بترمي، مش بترجّع.", "It raises, it does not return."}, {"دي المشكلة اللي بتحلها.", "That is the problem it solves."}},
		Watch: pyT{"- من غير مهلة، فحص واحد معلّق بيوقّف البرنامج كله.\n- ~colony.ticks(5)~ بتحوّل 5 ticks لثواني.", "- Without a timeout, one hanging scan stops the whole program.\n- ~colony.ticks(5)~ turns 5 ticks into seconds."},
		Turn:  pyT{"اديك كل فحص مهلة، وامسك TimeoutError.", "Give each scan a timeout and catch TimeoutError."},
	},
	"13-3-first-wins": {
		ID:   "py143",
		Goal: pyT{"3 درونات بيدوّروا على كريستال حجمه 10. أول ما واحد يلاقيه، الباقي يوقفوا؛ ورجّع الكل (0, 0)", "3 drones search for a size-10 crystal. As soon as one finds it the others stop; bring everyone back to (0, 0)"},
		Hints: [3]pyT{
			{"~found = asyncio.Event()~ في ~main~، وابعتها لكل درون.", "~found = asyncio.Event()~ in ~main~, passed to every drone."},
			{"قبل كل خطوة: ~if found.is_set(): return False~. ولما تلاقيه: ~found.set()~.", "Before each step: ~if found.is_set(): return False~. When you find it: ~found.set()~."},
			{"كل درون يدوّر في صفين (رايح وجاي)، وبعدين يرجع (0, 0).", "Each drone searches two rows (there and back), then returns to (0, 0)."},
		},
		Mission: pyT{"1. 3 درونات، كل واحد بيدوّر في صفين.\n2. أول ما واحد يلاقي الأسطوري (حجم 10): يحصده، والباقي يوقفوا بحثهم.\n3. الكل يرجع (0, 0).", "1. 3 drones, each searching two rows.\n2. As soon as one finds the legendary crystal (size 10): it harvests and the others stop.\n3. Everyone returns to (0, 0)."},
		Idea:    pyT{"~asyncio.Event~ علم مشترك بين الـ coroutines: واحدة تعمل ~set()~، والباقي يسألوا ~is_set()~ ويوقفوا.", "An ~asyncio.Event~ is a flag shared by coroutines: one calls ~set()~ and the others ask ~is_set()~ and stop."},
		Code:    "import asyncio\n\nasync def search(found, name, at):\n    for step in range(3):\n        if found.is_set():\n            return f\"{name} stopped\"\n        if step == at:\n            found.set()\n            return f\"{name} found\"\n        await asyncio.sleep(0.01)\n    return f\"{name} empty\"\n\nasync def main():\n    found = asyncio.Event()\n    print(await asyncio.gather(search(found, \"a\", 1), search(found, \"b\", 9)))\n\nasyncio.run(main())",
		Frames:  []pyFrame{{0, pyT{"a هتلاقيه في الخطوة 1، وb لأ.", "a finds it at step 1; b never does."}, nil, ""}, {8, pyT{"a لقت ورفعت العلم.", "a found it and raised the flag."}, nil, ""}, {6, pyT{"b شافت العلم ووقفت.", "b saw the flag and stopped."}, nil, ""}, {15, pyT{"", ""}, nil, "['a found', 'b stopped']"}},
		Q:       pyT{"ليه ~Event~ مش متغير ~True/False~ عادي؟", "Why an ~Event~ instead of a plain ~True/False~ variable?"},
		Opts:    []pyT{{"عشان كمان تقدر تستناه بـ ~await found.wait()~", "Because you can also wait on it with ~await found.wait()~"}, {"عشان المتغير ممنوع", "Because variables are not allowed"}, {"مفيش فرق خالص", "There is no difference at all"}}, Answer: 0,
		FB:    []pyT{{"صح، وده بيوضّح إن ده إشارة بين coroutines.", "Right, and it says plainly that it is a signal between coroutines."}, {"مسموح، بس Event أوضح.", "Allowed, but an Event says more."}, {"wait() مش موجودة في المتغير.", "A variable has no wait()."}},
		Watch: pyT{"- افحص العلم قبل كل خطوة، مش في الآخر بس.\n- اللي لقاه بيرفع العلم قبل ما يرجع.", "- Check the flag before every step, not only at the end.\n- The finder raises the flag before heading home."},
		Turn:  pyT{"ضيف الـ Event، وافحصه في البحث، وارفعه لما تلاقي.", "Add the Event, check it while searching, and raise it on a find."},
	},
}), []QuizQuestion{
	pyQuiz(pyT{"إزاي تشغّل ~async def main()~؟", "How do you run ~async def main()~?"}, []pyT{{"~asyncio.run(main())~", "~asyncio.run(main())~"}, {"~main()~ بس", "Just ~main()~"}, {"~await main()~ برّه أي دالة", "~await main()~ outside any function"}}, 0, pyT{"main() لوحدها بترجّع coroutine من غير ما تشغّلها.", "main() alone returns a coroutine without running it."}),
	pyQuiz(pyT{"~asyncio.gather(a(), b())~ بترجّع إيه؟", "What does ~asyncio.gather(a(), b())~ return?"}, []pyT{{"list النتايج بنفس الترتيب", "A list of results in the same order"}, {"أسرع نتيجة", "The fastest result"}, {"None", "None"}}, 0, pyT{"الترتيب زي ما كتبتها، مش زي ما خلصت.", "In the order written, not the order finished."}),
	pyQuiz(pyT{"~time.sleep(1)~ جوه coroutine بتعمل إيه؟", "What does ~time.sleep(1)~ do inside a coroutine?"}, []pyT{{"بتوقّف كل الـ coroutines ثانية", "Freezes every coroutine for a second"}, {"زي ~await asyncio.sleep(1)~ بالظبط", "Exactly like ~await asyncio.sleep(1)~"}, {"error", "An error"}}, 0, pyT{"استخدم await asyncio.sleep.", "Use await asyncio.sleep."}),
	pyQuiz(pyT{"~asyncio.wait_for~ بترمي إيه لما المهلة تخلص؟", "What does ~asyncio.wait_for~ raise when time runs out?"}, []pyT{{"~TimeoutError~", "~TimeoutError~"}, {"~KeyError~", "~KeyError~"}, {"مش بترمي", "Nothing"}}, 0, pyT{"وبتلغي الـ coroutine اللي جواها.", "And it cancels the coroutine inside."}),
	pyQuiz(pyT{"~asyncio.Event~ بتتعمل ~set()~ إمتى؟", "When is an ~asyncio.Event~ ~set()~?"}, []pyT{{"لما coroutine تعلن إن حاجة حصلت", "When a coroutine announces something happened"}, {"لوحدها بعد وقت", "By itself after a while"}, {"أول ما تتعمل", "As soon as it is created"}}, 0, pyT{"والباقيين يسألوا is_set() أو يستنوا wait().", "The others ask is_set() or wait()."}),
})
