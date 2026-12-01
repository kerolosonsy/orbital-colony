import colony

BASE = colony.Point(0, 0)


class Drone:
    def __init__(self):
        self.x, self.y, self.cargo = 0, 0, 0

    def dist(self, p):
        return abs(self.x - p.x) + abs(self.y - p.y)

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


def main():
    d = Drone()
    stored = 0
    left = colony.targets()
    while stored < 30 and left:
        t = min(left, key=d.dist)
        d.go_to(t)
        size = colony.measure()
        if d.cargo + size > 10:
            d.go_to(BASE)
            colony.unload()
            stored += d.cargo
            d.cargo = 0
            if stored >= 30:
                return
            continue
        colony.harvest()
        d.cargo += size
        left.remove(t)
        if stored + d.cargo >= 30:
            d.go_to(BASE)
            colony.unload()
            return
    d.go_to(BASE)
    colony.unload()


main()
