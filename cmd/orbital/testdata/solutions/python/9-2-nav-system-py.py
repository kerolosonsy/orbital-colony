import colony


class Nav:
    def __init__(self):
        self.x, self.y = 0, 0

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

    def collect(self, p):
        self.go_to(p)
        colony.harvest()


nav = Nav()
for t in colony.targets():
    nav.collect(t)
