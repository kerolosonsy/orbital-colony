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


p = colony.nearest()
while p is not None:
    go_to(colony.main(), p)
    colony.harvest()
    p = colony.nearest()
