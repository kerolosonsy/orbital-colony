import threading

import colony


def harvest_row(d, direction):
    for x in range(10):
        d.harvest()
        if x < 9:
            d.move(direction)


def helper_work(helper):
    helper.move(colony.NORTH)
    helper.move(colony.NORTH)
    harvest_row(helper, colony.EAST)


helper = colony.spawn()
t = threading.Thread(target=helper_work, args=(helper,))
t.start()
harvest_row(colony.main(), colony.EAST)
t.join()
