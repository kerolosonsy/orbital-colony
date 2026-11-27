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


d = colony.main()
warning = colony.storm_warning()
calm = colony.storm_clear()
w, h = colony.world_size()
path = []
for y in range(h):
    for i in range(w):
        x = i if y % 2 == 0 else w - 1 - i
        if x + y > 0:
            path.append(colony.Point(x, y))
for p in path:
    if warning.try_receive():
        x, y = d.position()
        go_to(d, colony.Point(0, 0))
        calm.receive()
        go_to(d, colony.Point(x, y))
    go_to(d, p)
    d.harvest()
