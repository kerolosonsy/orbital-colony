import threading

import colony

total = 0
lock = threading.Lock()


def work(d, row):
    global total
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(8):
        try:
            n = d.try_harvest()
        except colony.ColonyError:
            n = 0
        with lock:
            total += n
        if x < 7:
            d.move(colony.EAST)


drones = [colony.main(), colony.spawn(), colony.spawn(), colony.spawn()]
threads = [threading.Thread(target=work, args=(d, row)) for row, d in enumerate(drones)]
for t in threads:
    t.start()
for t in threads:
    t.join()
colony.report(total)
