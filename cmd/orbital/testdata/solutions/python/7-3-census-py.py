import colony

counts = {}
d = colony.EAST
for y in range(4):
    for x in range(6):
        e = colony.get_entity()
        if e != colony.EMPTY:
            counts[e] = counts.get(e, 0) + 1
        if x < 5:
            colony.move(d)
    if y < 3:
        colony.move(colony.NORTH)
    d = colony.WEST if d == colony.EAST else colony.EAST
colony.report(counts)
