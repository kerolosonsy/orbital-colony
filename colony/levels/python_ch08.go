package levels

// Python chapter 8, Pythonic: list comprehensions, enumerate and zip, and
// generators with yield.

var _ = registerPythonChapter(8, pyLessons(map[string]pyLesson{
	"py-filter": {
		ID: "py81",
		Hints: [3]pyT{
			{"الـ starter بيقيس الصف في ~sizes~.", "The starter measures the row into ~sizes~."},
			{"~[s for s in sizes if s >= 5]~.", "~[s for s in sizes if s >= 5]~."},
			{"ابعتها بـ ~colony.report~ في تقرير واحد.", "Report it with ~colony.report~ in one report."},
		},
		Mission: pyT{"1. قيس الـ 10 كريستالات (الـ starter بيعملها).\n2. خلّي الأحجام اللي 5 أو أكتر بس، بالترتيب.\n3. في سطر واحد: list comprehension.", "1. Measure the 10 crystals (the starter does it).\n2. Keep only the sizes of 5 or more, in order.\n3. In one line: a list comprehension."},
		Idea:    pyT{"الـ list comprehension بتبني list من list تانية في سطر: ~[تعبير for عنصر in list if شرط]~.", "A list comprehension builds a list from another in one line: ~[expression for item in list if condition]~."},
		Code:    "sizes = [3, 7, 5, 1, 9]\nbig = [s for s in sizes if s >= 5]\ndoubled = [s * 2 for s in big]\nprint(big, doubled)",
		Frames:  []pyFrame{{0, pyT{"فلترة، وبعدين تحويل.", "A filter, then a transform."}, nil, ""}, {2, pyT{"اللي ≥ 5 بس.", "Only those ≥ 5."}, []LessonVariable{v("big", "[7, 5, 9]")}, ""}, {3, pyT{"كل واحد × 2.", "Each one × 2."}, []LessonVariable{v("big", "[7, 5, 9]"), v("doubled", "[14, 10, 18]")}, ""}, {4, pyT{"", ""}, nil, "[7, 5, 9] [14, 10, 18]"}},
		Q:       pyT{"~[x for x in range(5) if x % 2 == 0]~ بكام؟", "What is ~[x for x in range(5) if x % 2 == 0]~?"},
		Opts:    []pyT{{"~[0, 2, 4]~", "~[0, 2, 4]~"}, {"~[1, 3]~", "~[1, 3]~"}, {"~[0, 1, 2, 3, 4]~", "~[0, 1, 2, 3, 4]~"}}, Answer: 0,
		FB:    []pyT{{"صح: الزوجي بس.", "Right: the even ones."}, {"دول الفردي.", "Those are the odd ones."}, {"فيه شرط.", "There is a condition."}},
		Watch: pyT{"- الترتيب بيفضل زي الأصل.\n- ~if~ في الآخر بتفلتر؛ التعبير في الأول بيحوّل.", "- The order stays as in the original.\n- The ~if~ at the end filters; the expression at the start transforms."},
		Turn:  pyT{"ضيف سطر الـ comprehension وابعته.", "Add the comprehension line and report it."},
	},
	"py-pairs": {
		ID: "py82",
		Hints: [3]pyT{
			{"~zip(names, depths)~ بتمشي على الاتنين مع بعض.", "~zip(names, depths)~ walks both together."},
			{"~enumerate(..., start=1)~ بتدّي رقم يبدأ من 1.", "~enumerate(..., start=1)~ numbers from 1."},
			{"~for i, (name, depth) in enumerate(zip(names, depths), start=1): colony.report(f\"{i}:{name}:{depth}\")~.", "~for i, (name, depth) in enumerate(zip(names, depths), start=1): colony.report(f\"{i}:{name}:{depth}\")~."},
		},
		Mission: pyT{"1. عندك أسماء الطاقم وأعماق، بنفس الترتيب.\n2. لكل واحد ابعت ~رقم:الاسم:العمق~ والترقيم من 1، مثلاً ~1:nova:42~.\n3. من غير index يدوي.", "1. You have crew names and depths, in the same order.\n2. For each one report ~number:name:depth~ numbered from 1, e.g. ~1:nova:42~.\n3. Without a manual index."},
		Idea:    pyT{"~zip(a, b)~ بتمشي على list-ين مع بعض، و~enumerate~ بتدّي العداد. مع بعض بيغنوا عن ~range(len(...))~.", "~zip(a, b)~ walks two lists together and ~enumerate~ gives a counter. Together they replace ~range(len(...))~."},
		Code:    "names = [\"nova\", \"vega\"]\ndepths = [42, 17]\nfor i, (name, depth) in enumerate(zip(names, depths), start=1):\n    print(f\"{i}:{name}:{depth}\")",
		Frames:  []pyFrame{{0, pyT{"zip بيعمل أزواج، وenumerate بيرقّمها.", "zip makes pairs; enumerate numbers them."}, nil, ""}, {4, pyT{"الزوج الأول.", "The first pair."}, []LessonVariable{v("i", "1"), v("name", "'nova'"), v("depth", "42")}, "1:nova:42"}, {4, pyT{"التاني.", "The second."}, []LessonVariable{v("i", "2"), v("name", "'vega'"), v("depth", "17")}, "1:nova:42\n2:vega:17"}},
		Q:       pyT{"~list(zip([1, 2], [\"a\", \"b\"]))~ بكام؟", "What is ~list(zip([1, 2], [\"a\", \"b\"]))~?"},
		Opts:    []pyT{{"~[(1, 'a'), (2, 'b')]~", "~[(1, 'a'), (2, 'b')]~"}, {"~[1, 2, 'a', 'b']~", "~[1, 2, 'a', 'b']~"}, {"~[(1, 2), ('a', 'b')]~", "~[(1, 2), ('a', 'b')]~"}}, Answer: 0,
		FB:    []pyT{{"صح: أزواج بالترتيب.", "Right: pairs in order."}, {"zip مش بيلزق.", "zip does not concatenate."}, {"بيزوّج الأول مع الأول.", "It pairs first with first."}},
		Watch: pyT{"- ~(name, depth)~ بين أقواس عشان تفك الزوج اللي جاي من zip.\n- ~start=1~، مش 0.", "- ~(name, depth)~ in parentheses unpacks the pair from zip.\n- ~start=1~, not 0."},
		Turn:  pyT{"لف بـ enumerate وzip وابعت كل سطر.", "Loop with enumerate and zip and report each line."},
	},
	"8-3-snake": {
		ID:   "py83",
		Goal: pyT{"احصد الحقل كله 6×6 بـ generator بيطلّع الخانات زي الثعبان", "Harvest the whole 6×6 field with a generator yielding the tiles snake-wise"},
		Hints: [3]pyT{
			{"جوه ~snake~: لكل ~y~، ~xs = range(width)~ لو y زوجي و~range(width - 1, -1, -1)~ لو فردي.", "Inside ~snake~: for each ~y~, ~xs = range(width)~ when y is even and ~range(width - 1, -1, -1)~ when odd."},
			{"~for x in xs: yield x, y~.", "~for x in xs: yield x, y~."},
			{"برّه: ~for x, y in snake(6, 6):~ اتحرّك من مكانك لـ (x, y) واحصد.", "Outside: ~for x, y in snake(6, 6):~ move from where you are to (x, y) and harvest."},
		},
		Mission: pyT{"1. احصد الـ 36 طحلب.\n2. الطريق زي الثعبان في دالة generator لوحدها.\n3. الـ loop اللي برّه بتمشي وتحصد بس.", "1. Harvest all 36 moss.\n2. The snake path lives in its own generator function.\n3. The outer loop only walks and harvests."},
		Idea:    pyT{"الـ generator دالة فيها ~yield~: بترجّع قيمة وتقف لحد ما الـ ~for~ تطلب الجاية. ده بيفصل \"أروح فين\" عن \"أعمل إيه\".", "A generator is a function with ~yield~: it hands back a value and pauses until the ~for~ asks for the next. That separates \"where to go\" from \"what to do\"."},
		Code:    "def countdown(n):\n    while n > 0:\n        yield n\n        n -= 1\n\nfor x in countdown(3):\n    print(x)",
		Frames:  []pyFrame{{0, pyT{"تابع الدالة وهي بتقف وتكمّل.", "Watch the function pause and resume."}, nil, ""}, {3, pyT{"yield 3: وقفت.", "yield 3: paused."}, []LessonVariable{v("n", "3")}, ""}, {7, pyT{"", ""}, []LessonVariable{v("x", "3")}, "3"}, {3, pyT{"كمّلت من مكانها: yield 2.", "Resumed where it was: yield 2."}, []LessonVariable{v("n", "2")}, "3"}, {7, pyT{"", ""}, []LessonVariable{v("x", "2")}, "3\n2"}, {7, pyT{"وبعدين 1، والدالة خلصت.", "Then 1, and the function ends."}, []LessonVariable{v("x", "1")}, "3\n2\n1"}},
		Q:       pyT{"~list(countdown(2))~ بكام؟", "What is ~list(countdown(2))~?"},
		Opts:    []pyT{{"~[2, 1]~", "~[2, 1]~"}, {"~[1, 2]~", "~[1, 2]~"}, {"~2~", "~2~"}}, Answer: 0,
		FB:    []pyT{{"صح.", "Right."}, {"بتعد لتحت.", "It counts down."}, {"generator بيطلّع كذا قيمة.", "A generator yields several values."}},
		Watch: pyT{"- ~range(5, -1, -1)~ بتعد 5 لحد 0.\n- الـ generator مش بيعمل حاجة لحد ما تلف عليه.", "- ~range(5, -1, -1)~ counts 5 down to 0.\n- A generator does nothing until you loop over it."},
		Turn:  pyT{"كمّل ~snake~، ولف عليها: امشي واحصد.", "Finish ~snake~ and loop over it: walk and harvest."},
	},
}), []QuizQuestion{
	pyQuiz(pyT{"~[n * n for n in range(3)]~؟", "~[n * n for n in range(3)]~?"}, []pyT{{"~[0, 1, 4]~", "~[0, 1, 4]~"}, {"~[1, 4, 9]~", "~[1, 4, 9]~"}, {"~9~", "~9~"}}, 0, pyT{"range(3) = 0 و1 و2.", "range(3) = 0, 1, 2."}),
	pyQuiz(pyT{"~enumerate([\"a\", \"b\"])~ بتدّي إيه؟", "What does ~enumerate([\"a\", \"b\"])~ give?"}, []pyT{{"~(0, 'a')~ و~(1, 'b')~", "~(0, 'a')~ and ~(1, 'b')~"}, {"~'a'~ و~'b'~ بس", "Only ~'a'~ and ~'b'~"}, {"~0~ و~1~ بس", "Only ~0~ and ~1~"}}, 0, pyT{"العداد والعنصر مع بعض.", "The counter and the item together."}),
	pyQuiz(pyT{"~zip~ لو الـ lists مش نفس الطول؟", "~zip~ with lists of different lengths?"}, []pyT{{"بيقف عند الأقصر", "Stops at the shortest"}, {"error", "An error"}, {"بيكمّل بـ None", "Pads with None"}}, 0, pyT{"zip بيقف أول ما واحدة تخلص.", "zip stops when one runs out."}),
	pyQuiz(pyT{"إيه اللي بيخلي الدالة generator؟", "What makes a function a generator?"}, []pyT{{"~yield~ جواها", "~yield~ inside it"}, {"~return~ جواها", "~return~ inside it"}, {"اسمها", "Its name"}}, 0, pyT{"وجود yield كفاية.", "Having yield is enough."}),
	pyQuiz(pyT{"~sum(x for x in [1, 2, 3])~؟", "~sum(x for x in [1, 2, 3])~?"}, []pyT{{"6", "6"}, {"~[1, 2, 3]~", "~[1, 2, 3]~"}, {"error", "An error"}}, 0, pyT{"generator expression جوه sum.", "A generator expression inside sum."}),
})
