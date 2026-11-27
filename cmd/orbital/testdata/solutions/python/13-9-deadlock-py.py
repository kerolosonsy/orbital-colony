import threading

import colony

# one drill and one cart; every harvest needs both. Always take them in the same order.
drill, cart = threading.Lock(), threading.Lock()


def harvest_with(d):
    with drill, cart:
        d.wait()
        d.harvest()


def work(d, row):
    for _ in range(row):
        d.move(colony.NORTH)
    for x in range(6):
        harvest_with(d)
        if x < 5:
            d.move(colony.EAST)


a, b = colony.main(), colony.spawn()
threads = [threading.Thread(target=work, args=(a, 0)), threading.Thread(target=work, args=(b, 1))]
for t in threads:
    t.start()
for t in threads:
    t.join()
