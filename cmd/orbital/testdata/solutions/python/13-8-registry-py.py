import threading

import colony


class Registry:
    def __init__(self):
        self.lock = threading.Lock()
        self.sizes = {}

    def record(self, p, size):
        with self.lock:
            self.sizes[p] = size

    def best(self):
        with self.lock:
            return max(self.sizes, key=self.sizes.get)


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
colony.report(reg.best())
