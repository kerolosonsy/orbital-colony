package levels

import (
	"fmt"

	"orbital/colony/i18n"
	"orbital/colony/internal/sim"
)

// trackWorlds are worlds made for a non-Go track's own missions. They are not
// Go missions, so they stay out of All; addTrack finds them here first.
var trackWorlds = map[string]*Level{
	// Python 8-1: keep only the big crystals, in a comprehension.
	"py-filter": {
		ID: "py-filter", Title: "فرز سريع", Goal: "قيس الصف كله، وابعت list فيها الأحجام اللي 5 أو أكتر بس، بالترتيب",
		En:  &LevelText{Title: "Quick Sort-Out", Goal: "Measure the whole row and report a list of only the sizes of 5 or more, in order"},
		Par: 19, Gold: 19, MaxTicks: 80,
		Setup: func(w *sim.World) {
			w.Init(10, 2, sim.Regolith)
			var big []int
			for x := 0; x < 10; x++ {
				t := w.At(x, 0)
				t.Entity, t.Size = sim.Crystal, 1+w.Rand.Intn(9)
				if t.Size >= 5 {
					big = append(big, t.Size)
				}
			}
			want := fmt.Sprint(big)
			w.Check = func(w *sim.World) (bool, string) {
				if reported(w, want) {
					return true, i18n.T("الفرز وصل صح", "The sort-out is correct")
				}
				if n := len(w.Reports); n > 0 {
					return false, i18n.T("القاعدة استلمت ", "Base received ") + w.Reports[n-1] + i18n.T(" — مش مطابق", " — does not match")
				}
				return false, i18n.T("القاعدة مستنية list الأحجام الكبيرة", "Base is waiting for the list of big sizes")
			}
		},
	},
	// Python 8-2: number the crew and pair each name with a depth.
	"py-pairs": {
		ID: "py-pairs", Title: "كشف الطاقم", Goal: "لكل اسم في ~colony.callsigns()~ ابعت ~رقم:الاسم:العمق~، والترقيم من 1",
		En:  &LevelText{Title: "Crew Roll", Goal: "For each name in ~colony.callsigns()~ report ~number:name:depth~, numbered from 1"},
		Par: 0, Gold: 0, MaxTicks: 40,
		Setup: func(w *sim.World) {
			w.Init(4, 2, sim.Regolith)
			names := []string{"nova", "orbit", "comet", "pulsar", "quasar", "zenith", "aurora", "vega"}
			w.Rand.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
			n := 3 + w.Rand.Intn(3)
			w.Data.Callsigns = names[:n]
			w.Data.Depths = make([]int, n)
			want := make([]string, n)
			for i := range w.Data.Callsigns {
				w.Data.Depths[i] = 10 + w.Rand.Intn(90)
				want[i] = fmt.Sprintf("%d:%s:%d", i+1, w.Data.Callsigns[i], w.Data.Depths[i])
			}
			w.Check = func(w *sim.World) (bool, string) {
				got := len(w.Reports)
				for i := 0; i < got && i < n; i++ {
					if w.Reports[i] != want[i] {
						return false, fmt.Sprintf(i18n.T("التقرير %d المفروض %s", "Report %d should be %s"), i+1, want[i])
					}
				}
				if got == n {
					return true, i18n.T("الكشف كامل", "The roll is complete")
				}
				return false, fmt.Sprintf(i18n.T("%d من %d تقارير", "%d of %d reports"), min(got, n), n)
			}
		},
	},
}
