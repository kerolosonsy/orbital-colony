package levels

// Python chapter 7, Storage: list and append, sorted versus .sort(), counting
// with a dict, and sorting positions with a key.

func pyCh07Sandboxes(english bool) (appendBox, sortBox, countBox, orderBox *LessonSandbox) {
	t := func(ar, en string) string {
		if english {
			return en
		}
		return ar
	}
	appendBox = &LessonSandbox{Kind: "slice-append-sequence", Sequence: []int{5, 2, 8, 4, 1, 7, 3, 6},
		SourceLabel: t("أحجام للتوضيح، مش بيانات المهمة.", "Sample sizes, not mission data."), AppendLabel: t("append الحجم الجاي", "append the next size"),
		ResetLabel: t("من الأول", "Reset"), DoneText: t("الـ list اكتملت: 8 أحجام بالترتيب.", "The list is complete: 8 sizes in order.")}
	sortBox = &LessonSandbox{Kind: "slice-sort-clone", Sequence: []int{5, 2, 8, 4, 1, 7, 3, 6},
		SourceLabel:    t("أحجام للتوضيح، مش بيانات المهمة.", "Sample sizes, not mission data."),
		CloneSortLabel: t("sorted(sizes): نسخة", "sorted(sizes): a copy"), OriginalSortLabel: t("sizes.sort(): الأصل", "sizes.sort(): the original"), ResetLabel: t("من الأول", "Reset"),
		CloneSortText:    t("النسخة المترتبة تحت؛ الأصل فضل زي ما هو.", "The sorted copy is below; the original is unchanged."),
		OriginalSortText: t("الأصل اتغيّر؛ الـ index مبقاش يدل على الخانة.", "The original changed; an index no longer names a tile."),
		ResetText:        t("رجعنا لترتيب البداية.", "Back to the starting order.")}
	countBox = &LessonSandbox{Kind: "map-count", Kinds: []string{"moss", "lichen", "crystal"}, MissingKey: "spore",
		SourceLabel:      t("أنواع للتوضيح، مش بيانات المهمة.", "Sample kinds, not mission data."),
		MissingReadLabel: t("اقرا counts[\"spore\"]", "Read counts[\"spore\"]"), ResetLabel: t("من الأول", "Reset"),
		MissingResult: t("KeyError؛ counts.get(\"spore\", 0) بترجّع 0", "KeyError; counts.get(\"spore\", 0) returns 0"),
		MapOrderLabel: t("الجدول مترتب أبجدياً للعرض؛ الـ dict نفسه بيحتفظ بترتيب الإضافة.", "The table is sorted for display; the dict itself keeps insertion order.")}
	orderBox = &LessonSandbox{Kind: "sort-compare", Sequence: []int{3, 5, 3, 5, 2},
		SourceLabel:        t("أحجام زي اللي هتقيسها.", "Sizes like the ones you will measure."),
		SortDirectionLabel: t("اتجاه الحجم", "Size direction"), SortTieLabel: t("كسر التعادل بالموقع", "Tie-break by position"),
		AscendingLabel: t("تصاعدي", "Ascending"), DescendingLabel: t("تنازلي", "Descending"),
		TieOnLabel: t("شغّال", "On"), TieOffLabel: t("مقفول", "Off"), ResetLabel: t("من الأول", "Reset")}
	return
}

func pyCh07Box(id, text string, box *LessonSandbox) LessonBlock {
	return LessonBlock{ID: id, Kind: "sandbox", Text: text, Sandbox: box}
}

var pyCh07ArAppend, pyCh07ArSort, pyCh07ArCount, pyCh07ArOrder = pyCh07Sandboxes(false)
var pyCh07EnAppend, pyCh07EnSort, pyCh07EnCount, pyCh07EnOrder = pyCh07Sandboxes(true)

var _ = registerPythonChapter(7, map[string]pyLessonText{
	"6-1-survey": {
		Ar: LevelText{
			Hints: []string{
				"~sizes = []~ وبعدين ~sizes.append(colony.measure())~ في كل خانة.",
				"8 خانات: قيس، واتحرّك لو دي مش آخر خانة.",
				"في الآخر ~colony.report(sizes)~ مرة واحدة.",
			},
			Steps: []LessonStep{
				{ID: "py71.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py71.mission", "1. قيس الكريستال في 8 خانات.\n2. خزّن الأحجام بالترتيب في list واحدة.\n3. ابعت الـ list كلها مرة واحدة.")}},
				{ID: "py71.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py71.append", "الـ list بتشيل كذا قيمة بالترتيب. ~[]~ list فاضية، و~.append(v)~ بتضيف في الآخر، و~len~ بتقولك فيها كام عنصر.",
					"sizes = []\nfor x in range(3):\n    sizes.append(x * 2)\nprint(sizes, len(sizes))",
					[]LessonFrame{{Line: 0, Caption: "list فاضية بتكبر مع كل لفة."}, {Line: 1, Caption: "فاضية.", Variables: []LessonVariable{{Name: "sizes", Value: "[]"}}}, {Line: 3, Caption: "أول عنصر.", Variables: []LessonVariable{{Name: "sizes", Value: "[0]"}}}, {Line: 3, Caption: "اتضاف في الآخر.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2]"}}}, {Line: 3, Caption: "3 عناصر بالترتيب.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2, 4]"}}}, {Line: 4, Caption: "الـ list وطولها.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2, 4]"}}, Output: "[0, 2, 4] 3"}})}},
				{ID: "py71.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py71.predict", "بعد ~sizes = [5]~ و~sizes.append(2)~، ~sizes[-1]~ بكام؟", []string{"5", "2", "error"}, 1,
						[]string{"~sizes[0]~ هي اللي 5.", "صح: append بتضيف في الآخر، و-1 آخر عنصر.", "-1 مسموحة: آخر عنصر."}),
					pyCh07Box("py71.sequence", "ضيف الأحجام بالترتيب وراقب ~len~ والـ index.", pyCh07ArAppend),
				}},
				{ID: "py71.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py71.watch", "- الـ index بيبدأ من 0: أول حجم ~sizes[0]~.\n- ~colony.report(sizes)~ بتبعت الـ list كلها في تقرير واحد.")}},
				{ID: "py71.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py71.turn", "قيس الـ 8 خانات في list، وابعتها.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~sizes = []~, then ~sizes.append(colony.measure())~ on every tile.",
				"8 tiles: measure, and move unless it is the last tile.",
				"At the end, ~colony.report(sizes)~ once.",
			},
			Steps: []LessonStep{
				{ID: "py71.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py71.mission", "1. Measure the crystal on 8 tiles.\n2. Store the sizes in order in one list.\n3. Report the whole list at once.")}},
				{ID: "py71.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py71.append", "A list holds several values in order. ~[]~ is an empty list, ~.append(v)~ adds at the end, and ~len~ says how many items it has.",
					"sizes = []\nfor x in range(3):\n    sizes.append(x * 2)\nprint(sizes, len(sizes))",
					[]LessonFrame{{Line: 0, Caption: "An empty list grows with every lap."}, {Line: 1, Caption: "Empty.", Variables: []LessonVariable{{Name: "sizes", Value: "[]"}}}, {Line: 3, Caption: "The first item.", Variables: []LessonVariable{{Name: "sizes", Value: "[0]"}}}, {Line: 3, Caption: "Added at the end.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2]"}}}, {Line: 3, Caption: "3 items, in order.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2, 4]"}}}, {Line: 4, Caption: "The list and its length.", Variables: []LessonVariable{{Name: "sizes", Value: "[0, 2, 4]"}}, Output: "[0, 2, 4] 3"}})}},
				{ID: "py71.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py71.predict", "After ~sizes = [5]~ and ~sizes.append(2)~, what is ~sizes[-1]~?", []string{"5", "2", "An error"}, 1,
						[]string{"~sizes[0]~ is the 5.", "Right: append adds at the end, and -1 is the last item.", "-1 is allowed: the last item."}),
					pyCh07Box("py71.sequence", "Add the sizes in order and watch ~len~ and the index.", pyCh07EnAppend),
				}},
				{ID: "py71.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py71.watch", "- Indexes start at 0: the first size is ~sizes[0]~.\n- ~colony.report(sizes)~ sends the whole list in one report.")}},
				{ID: "py71.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py71.turn", "Measure the 8 tiles into a list, and report it.")}},
			},
		},
	},
	"6-2-top-three": {
		Ar: LevelText{
			Hints: []string{
				"قيس الـ 10 خانات في list وإنت رايح يمين.",
				"~threshold = sorted(sizes)[-3]~: أصغر واحد في التلات الكبار.",
				"ارجع شمال من x = 9، واحصد كل خانة حجمها ~>= threshold~، ووقف عند أقربهم للبداية.",
			},
			Steps: []LessonStep{
				{ID: "py72.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py72.mission", "1. الدرون بيشيل 3 كريستالات بس: هات أكبر 3 من 10.\n2. قيس الكل الأول (في list).\n3. ارجع واحصد الكبار بس، من غير ما تمشي أكتر من اللازم.")}},
				{ID: "py72.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py72.sorted", "~sorted(sizes)~ بترجّع نسخة جديدة مترتبة وبتسيب الأصل زي ما هو، فالـ index في الأصل لسه بيدل على الخانة. و~[-2:]~ بتاخد آخر عنصرين.",
					"sizes = [5, 2, 8, 4]\ntop = sorted(sizes)\nprint(top[-2:])\nprint(sizes)",
					[]LessonFrame{{Line: 0, Caption: "تابع الأصل وهو بيفضل زي ما هو."}, {Line: 1, Caption: "الأحجام بترتيب الخانات.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}}}, {Line: 2, Caption: "نسخة مترتبة.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}}, {Line: 3, Caption: "آخر اتنين = أكبر اتنين.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}, Output: "[5, 8]"}, {Line: 4, Caption: "الأصل لسه بترتيب الخانات.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}, Output: "[5, 8]\n[5, 2, 8, 4]"}})}},
				{ID: "py72.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py72.predict", "لو عملت ~sizes.sort()~، هل ~sizes[3]~ لسه حجم الخانة 3؟", []string{"أيوه", "لأ: ~.sort()~ غيّرت ترتيب الأصل", "error"}, 1,
						[]string{"~.sort()~ بتغيّر الـ list نفسها.", "صح: عشان كده استخدم ~sorted~ وخلّي الأصل.", "مفيش error؛ بس المعنى اتغيّر."}),
					pyCh07Box("py72.sort", "رتّب الأصل أو نسخة، وراقب الأحجام والـ index.", pyCh07ArSort),
				}},
				{ID: "py72.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py72.watch", "- ~sorted(sizes)~ نسخة؛ ~sizes.sort()~ بتغيّر الأصل.\n- لو فيه أحجام متساوية مع التالت، ~>= threshold~ ممكن تمسك أكتر من 3: هنا الأحجام كلها مختلفة، فمفيش تعادل.")}},
				{ID: "py72.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py72.turn", "احسب الـ threshold من نسخة مترتبة، وارجع احصد الكبار بس.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Measure the 10 tiles into a list on the way right.",
				"~threshold = sorted(sizes)[-3]~: the smallest of the top three.",
				"Walk back left from x = 9, harvest every tile with size ~>= threshold~, and stop at the one nearest the start.",
			},
			Steps: []LessonStep{
				{ID: "py72.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py72.mission", "1. The drone carries only 3 crystals: bring the 3 biggest of 10.\n2. Measure them all first (into a list).\n3. Go back and harvest only the big ones, without walking further than needed.")}},
				{ID: "py72.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py72.sorted", "~sorted(sizes)~ returns a new sorted copy and leaves the original alone, so an index into the original still names a tile. ~[-2:]~ takes the last two items.",
					"sizes = [5, 2, 8, 4]\ntop = sorted(sizes)\nprint(top[-2:])\nprint(sizes)",
					[]LessonFrame{{Line: 0, Caption: "Watch the original stay the same."}, {Line: 1, Caption: "The sizes in tile order.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}}}, {Line: 2, Caption: "A sorted copy.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}}, {Line: 3, Caption: "The last two = the two biggest.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}, Output: "[5, 8]"}, {Line: 4, Caption: "The original is still in tile order.", Variables: []LessonVariable{{Name: "sizes", Value: "[5, 2, 8, 4]"}, {Name: "top", Value: "[2, 4, 5, 8]"}}, Output: "[5, 8]\n[5, 2, 8, 4]"}})}},
				{ID: "py72.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py72.predict", "After ~sizes.sort()~, is ~sizes[3]~ still the size of tile 3?", []string{"Yes", "No: ~.sort()~ reordered the original", "An error"}, 1,
						[]string{"~.sort()~ changes the list itself.", "Right: that is why you use ~sorted~ and keep the original.", "No error; the meaning changed."}),
					pyCh07Box("py72.sort", "Sort the original or a copy, and watch the sizes and indexes.", pyCh07EnSort),
				}},
				{ID: "py72.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py72.watch", "- ~sorted(sizes)~ is a copy; ~sizes.sort()~ changes the original.\n- With sizes equal to the third, ~>= threshold~ could catch more than 3: here every size is different, so there are no ties.")}},
				{ID: "py72.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py72.turn", "Compute the threshold from a sorted copy, then go back and harvest only the big ones.")}},
			},
		},
	},
	"6-3-census": {
		Ar: LevelText{
			Hints: []string{
				"~counts = {}~ و~counts[e] = counts.get(e, 0) + 1~.",
				"لف على الـ 6 × 4 زي الثعبان، وعدّ ~colony.get_entity()~ لو مش ~colony.EMPTY~.",
				"في الآخر ~colony.report(counts)~.",
			},
			Steps: []LessonStep{
				{ID: "py73.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py73.mission", "1. لف على الخريطة كلها (6 × 4).\n2. عدّ كل نوع: moss وlichen وcrystal.\n3. ابعت الـ dict اللي فيه العدد.")}},
				{ID: "py73.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py73.dict", "الـ dict بيربط مفتاح بقيمة: هنا النوع ← عدده. ~counts.get(e, 0)~ بترجّع العدد لو موجود، و0 لو أول مرة.",
					"counts = {}\nfor e in [\"moss\", \"ice\", \"moss\"]:\n    counts[e] = counts.get(e, 0) + 1\nprint(counts)",
					[]LessonFrame{{Line: 0, Caption: "تابع العداد لكل نوع."}, {Line: 1, Caption: "فاضي.", Variables: []LessonVariable{{Name: "counts", Value: "{}"}}}, {Line: 3, Caption: "\"moss\" أول مرة: 0 + 1.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 1}"}}}, {Line: 3, Caption: "\"ice\" جديد.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 1, 'ice': 1}"}}}, {Line: 3, Caption: "\"moss\" تاني: 1 + 1.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 2, 'ice': 1}"}}}, {Line: 4, Caption: "العدد لكل نوع.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 2, 'ice': 1}"}}, Output: "{'moss': 2, 'ice': 1}"}})}},
				{ID: "py73.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py73.predict", "~counts[\"spore\"]~ لو المفتاح مش موجود؟", []string{"0", "KeyError", "~None~"}, 1,
						[]string{"0 بييجي من ~counts.get(\"spore\", 0)~ بس.", "صح: الأقواس المربعة بتطلع KeyError لمفتاح غايب.", "~.get~ هي اللي بترجّع None."}),
					pyCh07Box("py73.count", "اضغط نوع: عداده بيزيد. جرّب تقرا مفتاح مش موجود.", pyCh07ArCount),
				}},
				{ID: "py73.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py73.watch", "- ~counts.get(e, 0)~ بتحل مشكلة أول مرة للمفتاح.\n- متعدّش الخانات الفاضية (~colony.EMPTY~).")}},
				{ID: "py73.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py73.turn", "لف على الخريطة، وعدّ كل نوع في dict، وابعته.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"~counts = {}~ and ~counts[e] = counts.get(e, 0) + 1~.",
				"Sweep the 6 × 4 map like a snake, counting ~colony.get_entity()~ when it is not ~colony.EMPTY~.",
				"At the end, ~colony.report(counts)~.",
			},
			Steps: []LessonStep{
				{ID: "py73.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py73.mission", "1. Sweep the whole map (6 × 4).\n2. Count each kind: moss, lichen and crystal.\n3. Report the dict of counts.")}},
				{ID: "py73.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py73.dict", "A dict maps a key to a value: here a kind → its count. ~counts.get(e, 0)~ returns the count when it exists, and 0 the first time.",
					"counts = {}\nfor e in [\"moss\", \"ice\", \"moss\"]:\n    counts[e] = counts.get(e, 0) + 1\nprint(counts)",
					[]LessonFrame{{Line: 0, Caption: "Follow the count for each kind."}, {Line: 1, Caption: "Empty.", Variables: []LessonVariable{{Name: "counts", Value: "{}"}}}, {Line: 3, Caption: "\"moss\" the first time: 0 + 1.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 1}"}}}, {Line: 3, Caption: "\"ice\" is new.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 1, 'ice': 1}"}}}, {Line: 3, Caption: "\"moss\" again: 1 + 1.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 2, 'ice': 1}"}}}, {Line: 4, Caption: "The count of each kind.", Variables: []LessonVariable{{Name: "counts", Value: "{'moss': 2, 'ice': 1}"}}, Output: "{'moss': 2, 'ice': 1}"}})}},
				{ID: "py73.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py73.predict", "What does ~counts[\"spore\"]~ give when the key is missing?", []string{"0", "KeyError", "~None~"}, 1,
						[]string{"0 comes only from ~counts.get(\"spore\", 0)~.", "Right: square brackets raise KeyError for a missing key.", "~.get~ is the one that returns None."}),
					pyCh07Box("py73.count", "Press a kind: its count goes up. Try reading a missing key.", pyCh07EnCount),
				}},
				{ID: "py73.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py73.watch", "- ~counts.get(e, 0)~ handles a key's first time.\n- Do not count empty tiles (~colony.EMPTY~).")}},
				{ID: "py73.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py73.turn", "Sweep the map, count each kind in a dict, and report it.")}},
			},
		},
	},
	"6-4-stock-order": {
		Ar: LevelText{
			Hints: []string{
				"امسح سطر ~print(colony.measure())~ من الـ starter: بيضيّع tick. وقيس الصف كله في ~sizes~.",
				"~sorted(range(width), key=lambda x: (-sizes[x], x))~.",
				"ابعت الـ list المترتبة بـ ~colony.report~.",
			},
			Steps: []LessonStep{
				{ID: "py74.mission-step", Title: "المهمة", Blocks: []LessonBlock{pyMarkdown("py74.mission", "1. قيس الكريستال في الصف كله.\n2. رتّب المواقع: الأكبر حجماً الأول، وعند التعادل الموقع الأصغر الأول.\n3. ابعت المواقع المترتبة.")}},
				{ID: "py74.idea-step", Title: "الفكرة", Blocks: []LessonBlock{pyWalkthrough("py74.key", "~sorted~ بتاخد ~key~: دالة بتقول ترتّب كل عنصر على أساس إيه. الـ tuple بتتقارن عنصر عنصر، فـ ~(-size, x)~ معناها الحجم تنازلي، وعند التعادل الموقع تصاعدي.",
					"sizes = [3, 5, 3]\norder = sorted(range(3), key=lambda x: (-sizes[x], x))\nprint(order)",
					[]LessonFrame{{Line: 0, Caption: "حجمين متساويين (3): مين ييجي الأول؟"}, {Line: 1, Caption: "المواقع 0 و1 و2.", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}}}, {Line: 2, Caption: "المفاتيح: 0 ← (-3, 0)، 1 ← (-5, 1)، 2 ← (-3, 2).", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}, {Name: "order", Value: "[1, 0, 2]"}}}, {Line: 3, Caption: "الحجم 5 الأول، وبعدين التعادل بالموقع.", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}, {Name: "order", Value: "[1, 0, 2]"}}, Output: "[1, 0, 2]"}})}},
				{ID: "py74.try-step", Title: "جرّب", Blocks: []LessonBlock{
					pyQuestion("py74.predict", "في ~key=lambda x: (-sizes[x], x)~، ليه السالب قبل الحجم؟", []string{"عشان الأكبر ييجي الأول", "عشان الأصغر ييجي الأول", "مالوش لازمة"}, 0,
						[]string{"صح: sorted تصاعدي، والسالب بيقلب الحجم بس.", "من غير السالب الأصغر هو اللي ييجي الأول.", "من غيره الترتيب هيبقى تصاعدي بالحجم."}),
					pyCh07Box("py74.order", "اقلب اتجاه الحجم وكسر التعادل لحد ما توصل للترتيب المطلوب.", pyCh07ArOrder),
				}},
				{ID: "py74.watch-step", Title: "خد بالك", Blocks: []LessonBlock{pyMarkdown("py74.watch", "- رتّب المواقع (~range(width)~)، مش الأحجام، وإلا المواقع تضيع.\n- كل ~measure~ وكل ~move~ بـ tick: متتحركش بعد آخر خانة.")}},
				{ID: "py74.turn-step", Title: "دورك", Blocks: []LessonBlock{pyMarkdown("py74.turn", "قيس الصف، رتّب المواقع بـ key، وابعتها.")}},
			},
		},
		En: LevelText{
			Hints: []string{
				"Delete the starter's ~print(colony.measure())~: it wastes a tick. Measure the whole row into ~sizes~.",
				"~sorted(range(width), key=lambda x: (-sizes[x], x))~.",
				"Report the sorted list with ~colony.report~.",
			},
			Steps: []LessonStep{
				{ID: "py74.mission-step", Title: "Mission", Blocks: []LessonBlock{pyMarkdown("py74.mission", "1. Measure the crystal along the whole row.\n2. Sort the positions: biggest first, and on a tie the smaller position first.\n3. Report the sorted positions.")}},
				{ID: "py74.idea-step", Title: "Idea", Blocks: []LessonBlock{pyWalkthrough("py74.key", "~sorted~ takes a ~key~: a function saying what to sort each item by. Tuples compare item by item, so ~(-size, x)~ means size descending, then position ascending on a tie.",
					"sizes = [3, 5, 3]\norder = sorted(range(3), key=lambda x: (-sizes[x], x))\nprint(order)",
					[]LessonFrame{{Line: 0, Caption: "Two equal sizes (3): which comes first?"}, {Line: 1, Caption: "Positions 0, 1 and 2.", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}}}, {Line: 2, Caption: "The keys: 0 → (-3, 0), 1 → (-5, 1), 2 → (-3, 2).", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}, {Name: "order", Value: "[1, 0, 2]"}}}, {Line: 3, Caption: "Size 5 first, then the tie by position.", Variables: []LessonVariable{{Name: "sizes", Value: "[3, 5, 3]"}, {Name: "order", Value: "[1, 0, 2]"}}, Output: "[1, 0, 2]"}})}},
				{ID: "py74.try-step", Title: "Try it", Blocks: []LessonBlock{
					pyQuestion("py74.predict", "In ~key=lambda x: (-sizes[x], x)~, why the minus before the size?", []string{"So the biggest comes first", "So the smallest comes first", "It is not needed"}, 0,
						[]string{"Right: sorted is ascending; the minus flips the size only.", "Without the minus the smallest comes first.", "Without it the order would be ascending by size."}),
					pyCh07Box("py74.order", "Flip the size direction and the tie-break until you reach the order the mission wants.", pyCh07EnOrder),
				}},
				{ID: "py74.watch-step", Title: "Watch out", Blocks: []LessonBlock{pyMarkdown("py74.watch", "- Sort the positions (~range(width)~), not the sizes, or the positions are lost.\n- Every ~measure~ and ~move~ costs a tick: do not move past the last tile.")}},
				{ID: "py74.turn-step", Title: "Your turn", Blocks: []LessonBlock{pyMarkdown("py74.turn", "Measure the row, sort the positions with a key, and report them.")}},
			},
		},
	},
}, []QuizQuestion{
	{QuizText: QuizText{Question: "~len([4, 7, 1])~ بكام؟", Options: []string{"3", "12", "7"}, Explanation: "len بتعد العناصر، مش بتجمعها."}, Answer: 0,
		En: QuizText{Question: "What is ~len([4, 7, 1])~?", Options: []string{"3", "12", "7"}, Explanation: "len counts the items; it does not add them."}},
	{QuizText: QuizText{Question: "إيه الفرق بين ~sorted(a)~ و~a.sort()~؟", Options: []string{"مفيش فرق", "sorted بترجّع نسخة، و.sort() بتغيّر a نفسها", ".sort() بترجّع نسخة"}, Explanation: "a.sort() بترجّع None وبترتّب a في مكانها."}, Answer: 1,
		En: QuizText{Question: "What is the difference between ~sorted(a)~ and ~a.sort()~?", Options: []string{"None", "sorted returns a copy; .sort() changes a itself", ".sort() returns a copy"}, Explanation: "a.sort() returns None and sorts a in place."}},
	{QuizText: QuizText{Question: "~a[-1]~ بترجّع إيه؟", Options: []string{"أول عنصر", "آخر عنصر", "error"}, Explanation: "الأرقام السالبة بتعد من الآخر."}, Answer: 1,
		En: QuizText{Question: "What does ~a[-1]~ return?", Options: []string{"The first item", "The last item", "An error"}, Explanation: "Negative indexes count from the end."}},
	{QuizText: QuizText{Question: "~d.get(\"x\", 0)~ لو ~\"x\"~ مش موجود؟", Options: []string{"KeyError", "0", "~None~"}, Explanation: "التاني في get هو القيمة لو المفتاح غايب."}, Answer: 1,
		En: QuizText{Question: "What does ~d.get(\"x\", 0)~ give when ~\"x\"~ is missing?", Options: []string{"KeyError", "0", "~None~"}, Explanation: "get's second argument is the value for a missing key."}},
	{QuizText: QuizText{Question: "~sorted([3, 1, 2], reverse=True)~ بكام؟", Options: []string{"~[1, 2, 3]~", "~[3, 2, 1]~", "~[3, 1, 2]~"}, Explanation: "reverse=True بترتّب تنازلي."}, Answer: 1,
		En: QuizText{Question: "What is ~sorted([3, 1, 2], reverse=True)~?", Options: []string{"~[1, 2, 3]~", "~[3, 2, 1]~", "~[3, 1, 2]~"}, Explanation: "reverse=True sorts descending."}},
})
