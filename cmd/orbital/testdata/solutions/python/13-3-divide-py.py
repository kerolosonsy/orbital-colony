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

def dist(a, b):
    return abs(a.x - b.x) + abs(a.y - b.y)


def collect(d, left):
    while left:
        x, y = d.position()
        here = colony.Point(x, y)
        best = min(left, key=lambda t: dist(here, t))
        go_to(d, best)
        d.harvest()
        left.remove(best)


targets = sorted(colony.targets(), key=lambda p: p.x)
drones = [colony.main(), colony.spawn(), colony.spawn()]
threads = [threading.Thread(target=collect, args=(d, targets[i * 5 : i * 5 + 5])) for i, d in enumerate(drones)]
for t in threads:
    t.start()
for t in threads:
    t.join()
