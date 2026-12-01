import threading

import colony


def work(d, row):
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(8):
        d.harvest()
        if x < 7:
            d.move(colony.EAST)


threads = [threading.Thread(target=work, args=(colony.spawn(), row)) for row in range(1, 4)]
for t in threads:
    t.start()
work(colony.main(), 0)
for t in threads:
    t.join()
