import queue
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
    while (p := jobs.get()) is not None:
        go_to(d, p)
        try:
            results.put(d.try_harvest())
        except colony.ColonyError:
            results.put(0)


jobs, results = queue.Queue(), queue.Queue()
workers = [threading.Thread(target=worker, args=(colony.spawn(), jobs, results)) for _ in range(3)]
for w in workers:
    w.start()
targets = colony.targets()
for t in targets:
    jobs.put(t)
for _ in workers:
    jobs.put(None)  # one stop signal per worker
total = sum(results.get() for _ in targets)
colony.report(total)
