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

def dist(a, b):
    return abs(a.x - b.x) + abs(a.y - b.y)


total = 0
calls = []
for s in colony.signals():
    match s:
        case colony.Distress(at=at):
            calls.append(at)
        case colony.Supply(amount=amount):
            total += amount
colony.report(total)
here = colony.Point(0, 0)
while calls:
    here = min(calls, key=lambda c: dist(here, c))
    go_to(colony.main(), here)
    calls.remove(here)
