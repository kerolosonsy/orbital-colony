import queue
import threading

import colony

DONE = None
scout = colony.spawn()
found = queue.Queue()


def scan():
    for x in range(12):
        if scout.measure() >= 5:
            found.put(x)
        if x < 11:
            scout.move(colony.EAST)
    found.put(DONE)


threading.Thread(target=scan).start()
at = 0
while (x := found.get()) is not DONE:
    while at < x:
        colony.move(colony.EAST)
        at += 1
    colony.harvest()
