import colony

d = colony.EAST
while True:
    for x in range(3):
        for y in range(3):
            colony.harvest()
            colony.plant(colony.MOSS)
            if y < 2:
                colony.move(colony.NORTH if x % 2 == 0 else colony.SOUTH)
        if not colony.move(d):
            d = colony.WEST if d == colony.EAST else colony.EAST
            colony.move(d)
