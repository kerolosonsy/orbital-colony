import colony


def go_to(p):
    x, y = colony.position()
    for _ in range(x, p.x):
        colony.move(colony.EAST)
    for _ in range(p.x, x):
        colony.move(colony.WEST)
    for _ in range(y, p.y):
        colony.move(colony.NORTH)
    for _ in range(p.y, y):
        colony.move(colony.SOUTH)


for p in colony.waypoints():
    go_to(p)
