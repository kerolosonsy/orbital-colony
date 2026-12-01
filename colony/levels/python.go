package levels

// The Python track: its own chapters and order, on the shared worlds. Lessons
// and hints are written chapter by chapter; until then a mission shows the
// world's goal. Reference solutions: cmd/orbital/testdata/solutions/python.

var pythonChapters = []Chapter{
	{N: 1, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "الهبوط", TitleEn: "Landing", Concept: "استدعاء الدوال وترتيب الأوامر", ConceptEn: "Function calls and command order", Ready: true},
	{N: 2, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "التليمتري", TitleEn: "Telemetry", Concept: "المتغيرات والأنواع وf-strings وstr مقابل bytes", ConceptEn: "Variables, types, f-strings, str vs bytes", Ready: true},
	{N: 3, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "الحلقات", TitleEn: "Loops", Concept: "for وrange وwhile", ConceptEn: "for, range and while", Ready: true},
	{N: 4, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "القرارات", TitleEn: "Decisions", Concept: "if/elif وmatch", ConceptEn: "if/elif and match", Ready: true},
	{N: 5, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "الدوال", TitleEn: "Functions", Concept: "def والقيم الافتراضية وclosures", ConceptEn: "def, defaults and closures", Ready: true},
	{N: 6, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "الأخطاء", TitleEn: "Errors", Concept: "try/except/finally وraise وNone", ConceptEn: "try/except/finally, raise and None", Ready: true},
	{N: 7, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "المخازن", TitleEn: "Storage", Concept: "list وdict وset وtuple وsorted", ConceptEn: "list, dict, set, tuple and sorted", Ready: true},
	{N: 8, Track: "الأساسيات", TrackEn: "Fundamentals", Title: "Pythonic", TitleEn: "Pythonic", Concept: "comprehensions وenumerate/zip وgenerators", ConceptEn: "comprehensions, enumerate/zip and generators", Ready: true},
	{N: 9, Track: "الكائنات", TrackEn: "Objects", Title: "الكلاسات", TitleEn: "Classes", Concept: "class والوراثة وdunder وEnum وmutability", ConceptEn: "class, inheritance, dunders, Enum and mutability", Ready: true},
	{N: 10, Track: "الكائنات", TrackEn: "Objects", Title: "البروتوكولات", TitleEn: "Protocols", Concept: "duck typing وisinstance وmatch على الأنواع", ConceptEn: "duck typing, isinstance and matching on types", Ready: true},
	{N: 11, Track: "الكائنات", TrackEn: "Objects", Title: "type hints", TitleEn: "Type hints", Concept: "TypeVar وGeneric", ConceptEn: "TypeVar and Generic", Ready: true},
	{N: 12, Track: "الحِرفة", TrackEn: "Craft", Title: "الخوارزميات", TitleEn: "Algorithms", Concept: "BFS والترتيب وheapq وrecursion والطبقات", ConceptEn: "BFS, sorting, heapq, recursion and layers", Ready: true},
	{N: 13, Track: "التزامن", TrackEn: "Concurrency", Title: "الـ threads", TitleEn: "Threads", Concept: "threading وqueue وLock وdeadlock", ConceptEn: "threading, queue, Lock and deadlock", Ready: true},
	{N: 14, Track: "التزامن", TrackEn: "Concurrency", Title: "asyncio", TitleEn: "asyncio", Concept: "async/await وgather والمهلات والإلغاء", ConceptEn: "async/await, gather, timeouts and cancellation", Ready: true},
	{N: 15, Track: "البيانات", TrackEn: "Data", Title: "الوقت والبيانات", TitleEn: "Time and Data", Concept: "datetime وtimedelta", ConceptEn: "datetime and timedelta", Ready: true},
}

// pythonOrder is the Python track: each mission's place and the Go world it
// plays on.
var pythonOrder = []struct{ ID, World string }{
	{"1-1-first-signal", "1-1-first-signal"}, {"1-2-first-harvest", "1-2-first-harvest"}, {"1-3-planting", "1-3-planting"},
	{"2-1-inventory", "2-1-inventory"}, {"2-2-survey", "2-2-survey"}, {"2-3-callsigns", "2-3-callsigns"},
	{"3-1-long-row", "3-1-long-row"}, {"3-2-full-field", "3-2-full-field"}, {"3-3-endless", "3-3-endless"},
	{"4-1-ripe-only", "4-1-ripe-only"}, {"4-2-terrain", "4-2-terrain"}, {"4-3-checkpoint", "4-3-checkpoint"},
	{"5-1-functions", "5-1-functions"}, {"5-2-command-table", "5-5-command-table"},
	{"6-1-storm", "5-2-storm"}, {"6-2-fault-log", "5-3-fault-log"}, {"6-3-undock", "5-4-undock"}, {"6-4-nil-radar", "8-3-nil-radar"},
	{"7-1-survey", "6-1-survey"}, {"7-2-top-three", "6-2-top-three"}, {"7-3-census", "6-3-census"}, {"7-4-stock-order", "6-4-stock-order"},
	{"8-1-filter", "py-filter"}, {"8-2-pairs", "py-pairs"}, {"8-3-snake", "3-2-full-field"},
	{"9-1-waypoints", "7-1-waypoints"}, {"9-2-nav-system", "7-2-nav-system"}, {"9-3-shortest-route", "7-3-shortest-route"},
	{"9-4-composite-units", "7-4-composite-units"}, {"9-5-crew-exam", "7-5-crew-exam"}, {"9-6-stringer", "9-1-stringer"},
	{"9-7-units", "2-4-units"}, {"9-8-copy-bug", "8-1-copy-bug"}, {"9-9-cargo-runs", "8-2-cargo-runs"},
	{"10-1-autopilot", "9-2-autopilot"}, {"10-2-signals", "9-3-signals"},
	{"11-1-generic-max", "14-1-generic-max"}, {"11-2-stack", "14-2-stack"}, {"11-3-constraints", "14-3-constraints"},
	{"12-1-bfs", "15-1-bfs"}, {"12-2-sorting", "15-2-sorting"}, {"12-3-dijkstra", "15-3-dijkstra"}, {"12-4-deep-probe", "15-4-deep-probe"},
	{"12-5-rescue-priority", "15-5-rescue-priority"}, {"12-6-first-shaft", "17-1-first-shaft"}, {"12-7-layer-census", "17-2-layer-census"},
	{"12-8-deep-geode", "17-3-deep-geode"},
	{"13-1-second-drone", "10-1-second-drone"}, {"13-2-swarm", "10-2-swarm"}, {"13-3-divide", "10-3-divide"},
	{"13-4-scout", "11-1-scout"}, {"13-5-worker-pool", "11-2-worker-pool"}, {"13-6-storm", "11-3-storm"},
	{"13-7-shared-total", "12-1-shared-total"}, {"13-8-registry", "12-2-registry"}, {"13-9-deadlock", "12-3-deadlock"},
	{"14-1-recall", "13-1-recall"}, {"14-2-timeouts", "13-2-timeouts"}, {"14-3-first-wins", "13-3-first-wins"},
	{"15-1-durations", "19-1-durations"},
}

// Python is the Python track.
var Python *Track

// init runs after the chNN.go files (Go runs a package's files in name
// order), so every world is registered.
func init() {
	missions := make([]trackMission, len(pythonOrder))
	for i, m := range pythonOrder {
		starter, ok := pythonStarters[m.ID]
		if !ok {
			starter, ok = pythonStarters[m.World]
		}
		if !ok {
			panic("python track: no starter for " + m.World)
		}
		missions[i] = trackMission{ID: m.ID, World: m.World, Starter: starter}
		lesson, ok := pythonLessons[m.ID]
		if !ok {
			lesson, ok = pythonLessons[m.World]
		}
		if ok {
			missions[i].Ar, missions[i].En = &lesson.Ar, &lesson.En
		}
	}
	for i := range pythonChapters {
		pythonChapters[i].Quiz = pythonQuizzes[pythonChapters[i].N]
	}
	Python = addTrack("python", "py", pythonChapters, missions)
}

// pythonStarters are the starters of the Python missions, by the Go world they
// play on.
var pythonStarters = map[string]string{
	"13-1-recall": `import asyncio

import colony


async def work(d, row):
    """بيحصد صف row لحد ما القاعدة تعلن الرجوع، وبعدين يرجع (0, 0)"""
    for _ in range(row):
        await d.move(colony.NORTH)
    while True:
        if colony.mission().done():
            print("درون", d.id, "راجع")
            # ارجع لـ (0, 0)
            return
        await d.harvest()
        await d.move(colony.EAST)


async def main():
    drones = [colony.aio.main(), await colony.aio.spawn(), await colony.aio.spawn()]
    await asyncio.gather(*(work(d, i * 2) for i, d in enumerate(drones)))


asyncio.run(main())
`,
	"13-2-timeouts": `import asyncio

import colony


async def main():
    d = colony.aio.main()
    for x in range(10):
        purity = await d.deep_scan()  # ⚠️ ممكن تعلّق للأبد
        print("x =", x, "نقاء", purity)
        if purity >= 50:
            await d.harvest()
        if x < 9:
            await d.move(colony.EAST)


asyncio.run(main())
`,
	"13-3-first-wins": `import asyncio

import colony


async def go_to(d, p):
    x, y = await d.position()
    for _ in range(p.x, x):
        await d.move(colony.WEST)
    for _ in range(x, p.x):
        await d.move(colony.EAST)
    for _ in range(p.y, y):
        await d.move(colony.SOUTH)
    for _ in range(y, p.y):
        await d.move(colony.NORTH)


async def search(d, row):
    """بيدوّر في صفين. بيرجّع True لو لقى الأسطوري"""
    await go_to(d, colony.Point(0, row))
    for x in range(10):
        # لو درون تاني لقاه: وقّف
        if await d.measure() == 10:
            await d.harvest()
            return True
        if x < 9:
            await d.move(colony.EAST)
    # ... الصف التاني
    return False


async def run(d, row):
    await search(d, row)
    await go_to(d, colony.Point(0, 0))


async def main():
    drones = [colony.aio.main(), await colony.aio.spawn(), await colony.aio.spawn()]
    await asyncio.gather(*(run(d, i * 2) for i, d in enumerate(drones)))


asyncio.run(main())
`,
	"py-filter": `import colony

sizes = []
for x in range(10):
    sizes.append(colony.measure())
    if x < 9:
        colony.move(colony.EAST)

# اكتب list comprehension فيها الأحجام اللي 5 أو أكتر بس، وابعتها
`,
	"py-pairs": `import colony

names = colony.callsigns()
depths = colony.depths()
print(names, depths)
# لكل اسم ابعت "رقم:الاسم:العمق"، والترقيم من 1 (enumerate وzip)
`,
	"8-3-snake": `import colony


def snake(width, height):
    """بتطلّع خانات الحقل بالترتيب زي الثعبان"""
    for y in range(height):
        yield (0, y)  # كمّل: كل خانات الصف، يمين في الصفوف الزوجية وشمال في الفردية


for x, y in snake(6, 6):
    print(x, y)
`,
	"1-1-first-signal": `import colony

colony.move(colony.EAST)
# كمّل هنا...
`,
	"1-2-first-harvest": `import colony

colony.move(colony.EAST)
colony.harvest()
`,
	"1-3-planting": `import colony

colony.move(colony.EAST)
colony.till()
# ازرع هنا...
`,
	"2-1-inventory": `import colony

moss = colony.count(colony.MOSS)
print("طحالب في المخزن:", moss)

# اعرف عدد الكريستال، واجمعهم، وابعت المجموع بـ colony.report
`,
	"2-2-survey": `import colony

width, height = colony.world_size()
print("العرض:", width, "الطول:", height)

# المساحة = العرض × الطول
# المحيط = 2 × (العرض + الطول)
`,
	"2-3-callsigns": `import colony

print(colony.callsign(0))
# لكل اسم من الاتنين ابعت 4 تقارير بالترتيب:
# عدد الـ bytes، وعدد الحروف، وأول حرف، وآخر حرف
`,
	"2-4-units": `import colony

print(colony.cargo_amount(0))
# عرّف أنواع الشحنات (Enum): cell=0 وpack=1 وcrate=2
# pack = 6 cells، وcrate = 24 cell. ابعت المجموع بالـ cells
`,
	"3-1-long-row": `import colony

for i in range(3):
    colony.move(colony.EAST)
`,
	"3-2-full-field": `import colony

# for جوه for:
# الحلقة الخارجية للصفوف، والداخلية للخانات في كل صف
colony.harvest()
`,
	"3-3-endless": `import colony

while colony.count(colony.MOSS) < 30:
    # لف على الحقل: احصد اللي نضج، وازرع مكانه
    pass
`,
	"4-1-ripe-only": `import colony

while True:
    if colony.can_harvest():
        pass  # ...
    # اتحرّك للخانة اللي بعدها
`,
	"4-2-terrain": `import colony

match colony.get_ground():
    case colony.SOIL:
        pass  # ...
    case colony.ICE:
        pass  # ...
`,
	"4-3-checkpoint": `import colony

print(colony.reading(0))
# لكل قراءة ابعت تصنيفها: invalid لو برا 0..100، low تحت 20، ready تحت 50، high تحت 80، وإلا alert
`,
	"5-1-functions": `import colony


def harvest_row(n, d):
    """تحصد صف كامل طوله n وهي ماشية في الاتجاه d"""
    pass  # ...


harvest_row(8, colony.EAST)
# ...
`,
	"5-2-storm": `import colony

try:
    n = colony.try_harvest()
    print("جمعت:", n)
except colony.StormError as err:
    print("عاصفة!", err)
`,
	"5-3-fault-log": `import colony

print(colony.diagnostic_count())
# لكل bay فيها عطل (colony.diagnose(i) مش None): لفّ الـ error في واحد جديد "bay i: ..."
# (wrapped.__cause__ = err)، وابعت colony.fault_code(wrapped)، وفي الآخر ابعت السجل كله سطر لكل عطل
`,
	"5-4-undock": `import colony

print(colony.drill_attempts())
# لكل محاولة: dock، وdrill (ممكن يرمي exception)، وundock مهما حصل (try/finally)
# بعدها اتحرّك خطوة East وابعت "ready:<عدد المحاولات>"
`,
	"5-5-command-table": `import colony

print(colony.order_count())
# اعمل dict من اسم الأمر للـ function بتاعته (moss وcrystal وwait)، ونفّذ كل order معروف،
# وابعت "unknown:<الأمر>" للمجهول، وفي الآخر عدد الأوامر المعروفة (بـ closure)
`,
	"6-1-survey": `import colony

sizes = []  # list فاضية

sizes.append(colony.measure())
print(sizes, len(sizes))

# كمّل لحد آخر الصف، وبعدين ابعت sizes كلها بـ colony.report
`,
	"6-2-top-three": `import colony

sizes = [0] * 10
for x in range(10):
    sizes[x] = colony.measure()
    if x < 9:
        colony.move(colony.EAST)
print("الأحجام:", sizes)

# دلوقتي الدرون عند x = 9. حدّد أكبر 3 ورجّع احصدهم
`,
	"6-3-census": `import colony

counts = {}

e = colony.get_entity()
counts[e] = counts.get(e, 0) + 1
print(counts)

# لف على الخريطة كلها (6×4) وعدّ، وبعدين ابعت counts
`,
	"6-4-stock-order": `import colony

print(colony.measure())
# قيس الصف كله، ورتّب المواقع بالحجم تنازلي، وعند التعادل بالموقع تصاعدي (sorted بـ key)
`,
	"7-1-waypoints": `import colony


def go_to(p):
    """تحرّك الدرون لحد النقطة p"""
    x, y = colony.position()
    while x < p.x:
        colony.move(colony.EAST)
        x += 1
    while y < p.y:
        colony.move(colony.NORTH)
        y += 1
    # كمّل باقي الاتجاهات...


points = colony.waypoints()
print(points)
go_to(points[0])
`,
	"7-2-nav-system": `import colony


class Nav:
    """بيفتكر مكان الدرون بنفسه"""

    def __init__(self):
        self.x, self.y = 0, 0

    def go_to(self, p):
        """بتحرّك الدرون لـ p وبتحدّث مكانه"""
        while self.x < p.x:
            colony.move(colony.EAST)
            self.x += 1
        # ...


nav = Nav()
for t in colony.targets():
    nav.go_to(t)
    # ...
`,
	"7-3-shortest-route": `import colony


class Spot:
    def __init__(self, x, y):
        self.x, self.y = x, y

    def dist(self, o):
        """عدد الحركات من self لـ o"""
        return abs(self.x - o.x) + abs(self.y - o.y)


here = Spot(0, 0)
for t in colony.targets():
    s = Spot(t.x, t.y)
    print((s.x, s.y), "بعيدة", here.dist(s))
`,
	"7-4-composite-units": `import colony

print(colony.invoice())
# اعمل class Ledger فيه total_cents وpeople، وclass CrewUnit يورثه وفيه method shares
# بتقسّم الفاتورة بالتساوي، والباقي يتوزع cent cent على الأوائل. ابعت الـ list
`,
	"7-5-crew-exam": `import colony

print(colony.exam())
# جاوب كل سؤال ليه اختيارات: moss على soil، وlichen على ice، وcrystal على regolith
# وابعت نسبة الإجابات الصح من الأسئلة اللي جاوبتها (رقم صحيح)
`,
	"8-1-copy-bug": `import colony


def add_harvest(total, n):
    """المفروض تزوّد total بـ n... بس فيه حاجة غلط"""
    total += n


total = 0
for x in range(8):
    try:
        n = colony.try_harvest()
    except colony.ColonyError:
        n = 0
    add_harvest(total, n)
    if x < 7:
        colony.move(colony.EAST)
print("المجموع:", total)
colony.report(total)
`,
	"8-2-cargo-runs": `import colony

BASE = colony.Point(0, 0)


class Drone:
    def __init__(self):
        self.x, self.y, self.cargo = 0, 0, 0

    def load(self, n):
        """بتسجّل إن الدرون شال n"""
        cargo = self.cargo + n

    def go_to(self, p):
        while self.x < p.x:
            colony.move(colony.EAST)
            self.x += 1
        while self.x > p.x:
            colony.move(colony.WEST)
            self.x -= 1
        while self.y < p.y:
            colony.move(colony.NORTH)
            self.y += 1
        while self.y > p.y:
            colony.move(colony.SOUTH)
            self.y -= 1


d = Drone()
for t in colony.targets():
    d.go_to(t)
    size = colony.measure()
    if d.cargo + size > 10:
        d.go_to(BASE)
        colony.unload()
        d.cargo = 0
        d.go_to(t)
    colony.harvest()
    d.load(size)
`,
	"8-3-nil-radar": `import colony

p = colony.nearest()  # colony.Point أو None
print("الهدف:", p)

# كرّر: روح لـ p، احصد، واسأل الرادار تاني.
# الرادار بيرجّع None لما الأهداف تخلص.
`,
	"9-1-stringer": `import colony


class Status:
    def __init__(self, moss, crystal):
        self.moss, self.crystal = moss, crystal


s = Status(colony.count(colony.MOSS), colony.count(colony.CRYSTAL))
print(s)  # بيطبع <__main__.Status object at ...>… مش الشكل المطلوب
colony.report(s)
`,
	"9-2-autopilot": `import colony


class Farmer:
    """هيبقى الـ planner بتاعنا"""

    def plan(self, t):
        """بيقول للطيار الآلي يعمل إيه في كل خانة"""
        match t.ground:
            case colony.ICE:
                return [colony.PLANT_LICHEN]
        return []


colony.autopilot(Farmer())
`,
	"9-3-signals": `import colony

for s in colony.signals():
    print(type(s).__name__, s)
`,
	"10-1-second-drone": `import threading

import colony


def harvest_row(d, direction):
    for x in range(10):
        d.harvest()
        if x < 9:
            d.move(direction)


helper = colony.spawn()  # درون جديد عند (0, 0)

# شغّل الـ helper في thread: يطلع North مرتين ويحصد صف y = 2

harvest_row(colony.main(), colony.EAST)  # إنت بتحصد صف y = 0
`,
	"10-2-swarm": `import threading

import colony


def work(d, row):
    print("درون", d.id, "رايح للصف", row)
    # اطلع للصف row، واحصده كله


for row in range(1, 4):
    d = colony.spawn()
    # شغّل work(d, row) في thread
work(colony.main(), 0)
`,
	"10-3-divide": `import threading

import colony


def go_to(d, p):
    x, y = d.position()
    for _ in range(x, p.x):
        d.move(colony.EAST)
    for _ in range(p.x, x):
        d.move(colony.WEST)
    for _ in range(y, p.y):
        d.move(colony.NORTH)
    for _ in range(p.y, y):
        d.move(colony.SOUTH)


def collect(d, targets):
    for t in targets:
        go_to(d, t)
        d.harvest()


targets = colony.targets()
drones = [colony.main(), colony.spawn(), colony.spawn()]

# قسّم targets على الـ 3 درونات، وكل واحد يشتغل في thread
collect(colony.main(), targets)
`,
	"11-1-scout": `import queue
import threading

import colony

scout = colony.spawn()
found = queue.Queue()  # هنبعت فيها الـ x بتاع كل كريستال كبير


def scan():
    for x in range(12):
        if scout.measure() >= 5:
            found.put(x)
        if x < 11:
            scout.move(colony.EAST)
    found.put(None)  # خلاص، مفيش حاجة تانية جاية


threading.Thread(target=scan).start()

# استقبل من found، وروح احصد كل x
x = found.get()
print("أول كريستال كبير عند", x)
`,
	"11-2-worker-pool": `import queue
import threading

import colony


def go_to(d, p):
    x, y = d.position()
    for _ in range(x, p.x):
        d.move(colony.EAST)
    for _ in range(p.x, x):
        d.move(colony.WEST)
    for _ in range(y, p.y):
        d.move(colony.NORTH)
    for _ in range(p.y, y):
        d.move(colony.SOUTH)


def worker(d, jobs, results):
    """بياخد شغل من jobs لحد ما ييجي None، ويبعت اللي جمعه في results"""
    while (p := jobs.get()) is not None:
        go_to(d, p)
        try:
            results.put(d.try_harvest())
        except colony.ColonyError:
            results.put(0)


jobs, results = queue.Queue(), queue.Queue()

# 1. شغّل 3 workers (كل واحد بدرون من colony.spawn) في threads
# 2. ابعت كل الأهداف في jobs، وبعدها None لكل worker
# 3. اجمع من results وابعت المجموع بـ colony.report
`,
	"11-3-storm": `import colony

warning = colony.storm_warning()  # بيوصل فيها إنذار قبل العاصفة بـ 14 tick
calm = colony.storm_clear()  # بتتقفل لما العاصفة تخلص

while True:
    if warning.try_receive():
        print("إنذار! راجعين للقاعدة")
        # ارجع لـ (0, 0) واستنى calm.receive()
    colony.harvest()
    colony.move(colony.EAST)
`,
	"12-1-shared-total": `import threading
import time

import colony

total = 0


def work(d, row):
    global total
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(8):
        try:
            n = d.try_harvest()
        except colony.ColonyError:
            n = 0
        current = total  # ⚠️ 4 threads بيقروا ويكتبوا هنا في نفس الوقت
        time.sleep(0)
        total = current + n
        if x < 7:
            d.move(colony.EAST)


drones = [colony.main(), colony.spawn(), colony.spawn(), colony.spawn()]
threads = [threading.Thread(target=work, args=(d, row)) for row, d in enumerate(drones)]
for t in threads:
    t.start()
for t in threads:
    t.join()
colony.report(total)
`,
	"12-2-registry": `import threading

import colony


class Registry:
    """سجل مشترك بين الدرونات"""

    def __init__(self):
        self.sizes = {}

    def record(self, p, size):
        self.sizes[p] = size  # ⚠️ محتاج Lock مع أكتر من thread


reg = Registry()


def work(d, row):
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(10):
        reg.record(colony.Point(x, row), d.measure())
        if x < 9:
            d.move(colony.EAST)


drones = [colony.main(), colony.spawn(), colony.spawn()]
threads = [threading.Thread(target=work, args=(d, row)) for row, d in enumerate(drones)]
for t in threads:
    t.start()
for t in threads:
    t.join()

# لف على reg.sizes وابعت مكان أكبر واحد بـ colony.report
`,
	"12-3-deadlock": `import threading

import colony

# في المستعمرة مثقاب واحد وعربية واحدة. كل حصاد محتاج الاتنين.
drill, cart = threading.Lock(), threading.Lock()


def harvest_with(d, first, second):
    with first:
        d.wait()  # بيجهّز العدة
        with second:
            d.harvest()


def work(d, row, first, second):
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(6):
        harvest_with(d, first, second)
        if x < 5:
            d.move(colony.EAST)


a, b = colony.main(), colony.spawn()
threads = [
    threading.Thread(target=work, args=(a, 0, drill, cart)),
    threading.Thread(target=work, args=(b, 1, cart, drill)),
]
for t in threads:
    t.start()
for t in threads:
    t.join()
`,
	"14-1-generic-max": `import colony


def max_int(xs: list[int]) -> int:
    m = xs[0]
    for x in xs[1:]:
        if x > m:
            m = x
    return m


# max_float نسخة طبق الأصل… بس للـ float 😩 (جرّب TypeVar)

depths = colony.depths()  # list[int]
temps = colony.temperatures()  # list[float]
print(depths, temps)
colony.report(max_int(depths))
`,
	"14-2-stack": `from typing import Generic, TypeVar

import colony

T = TypeVar("T")


class Stack(Generic[T]):
    """آخر حاجة تدخل، أول حاجة تطلع"""

    def __init__(self):
        self.items: list[T] = []

    def push(self, v: T):
        self.items.append(v)

    def pop(self) -> T | None:
        """بترجّع آخر عنصر وبتشيله. None لو فاضية"""
        return None


def opposite(d):
    return colony.Direction((d + 2) % 4)


path: Stack[colony.Direction] = Stack()
path.push(colony.NORTH)
print(path.items, opposite(colony.NORTH))
# استكشف: جرّب كل اتجاه. لو move نجحت، اعمل push. لو كله مقفول، pop وارجع
`,
	"14-3-constraints": `from typing import TypeVar

import colony

Number = TypeVar("Number", int, float)


def total(xs: list[Number]) -> Number:
    t = 0
    for x in xs:
        t += x
    return t


print(colony.depths(), colony.weights(), colony.temperatures())
colony.report(total(colony.depths()))
colony.report(total(colony.temperatures()))
# ابعت مجموع الأوزان كمان، بالترتيب: الأعماق، الأوزان، الحرارة
`,
	"15-1-bfs": `import colony

grid = colony.grid()  # grid[x][y] = colony.ROCK أو غيره
w, h = len(grid), len(grid[0])
print("الخريطة", w, "×", h)

goal = colony.targets()[0]  # مكان الكريستال
print("الهدف", goal)

# 1. BFS من (0, 0): queue (collections.deque) + dict بيفتكر جيت لكل خانة منين
# 2. ارجع من goal للبداية عن طريق الـ parents، واعكس الطريق
# 3. امشي فيه خطوة خطوة، واحصد
`,
	"15-2-sorting": `import colony

sizes = [0] * 8
for x in range(8):
    sizes[x] = colony.measure()
    if x < 7:
        colony.move(colony.EAST)
print(sizes)

# colony.swap(colony.WEST) بتبدّل الكريستال اللي تحتك مع اللي على شمالك
# رتّبهم، وحدّث sizes إنت كمان عشان تفتكر الترتيب
`,
	"15-3-dijkstra": `import colony


def cost(g):
    """تكلفة إنك تدخل خانة أرضها g"""
    return 4 if g == colony.ICE else 1


grid = colony.grid()
print(len(grid), len(grid[0]), cost(grid[1][0]))
# BFS بيلاقي أقل عدد خطوات… بس مش أقل وقت. محتاج Dijkstra (heapq)
`,
	"15-4-deep-probe": `import colony


def depth_index(depths, target):
    return -1


def flood(grid, x, y, seen):
    return 0


index = depth_index(colony.depths(), colony.reading(0))
count = flood(colony.grid(), 0, 0, set())
colony.report([index, count])
`,
	"15-5-rescue-priority": `import heapq

import colony


def main():
    q = []
    for request in colony.rescue_arrivals():
        heapq.heappush(q, (request.id, request.id))  # (المفتاح، الـ id)
    served = 0
    while q:
        _, id = heapq.heappop(q)
        if not colony.rescue(id):
            return
        served += 1
        # ضيف الموجة الجديدة هنا.
    colony.report(served)


main()
`,
	"17-1-first-shaft": `import colony

colony.dig_down()  # البير ده بيوصل السطح بالطبقة اللي تحته
colony.descend()  # انزل فيه
print("أنا دلوقتي في الطبقة", colony.layer())

# الحديد مدفون في الصخر شرقك. dig(EAST) بيحفر الخانة وبيطلّع اللي فيها
`,
	"17-2-layer-census": `import colony

print("عدد الطبقات:", colony.depth())
layer1 = colony.layer_grid(1)  # layer1[x][y]
print(len(layer1), "×", len(layer1[0]))

# لكل طبقة من 1 لـ 3: عدّ الخانات اللي هي TUNNEL أو SHAFT
# وابعت النتيجة كـ list بـ colony.report
`,
	"17-3-deep-geode": `import colony

goal = colony.targets()[0]  # مكان الجيود في الطبقة 2
world = [colony.layer_grid(z) for z in range(colony.depth())]
print("الجيود عند", goal, "الطبقات:", len(world))

# BFS من (0, 0, 0): الجيران 4 اتجاهات في نفس الطبقة،
# + لتحت لو الخانة SHAFT، + لفوق لو اللي فوقك SHAFT.
# ووقف أول ما توصل لخانة جنب الجيود، واحفره بـ dig.
`,
	"19-1-durations": `import colony

for order in colony.orders():
    colony.report("لسه مخلصتش")
`,
}
