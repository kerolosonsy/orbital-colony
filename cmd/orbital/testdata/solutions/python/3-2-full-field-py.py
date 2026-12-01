import colony

d = colony.EAST
for y in range(6):
    for x in range(6):
        colony.harvest()
        if x < 5:
            colony.move(d)
    colony.move(colony.NORTH)
    d = colony.WEST if d == colony.EAST else colony.EAST
