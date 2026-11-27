import colony

d = colony.EAST
for y in range(3):
    for x in range(6):
        match colony.get_ground():
            case colony.SOIL:
                colony.plant(colony.MOSS)
            case colony.ICE:
                colony.plant(colony.LICHEN)
            case colony.REGOLITH:
                colony.till()
                colony.plant(colony.MOSS)
        if x < 5:
            colony.move(d)
    colony.move(colony.NORTH)
    d = colony.WEST if d == colony.EAST else colony.EAST
