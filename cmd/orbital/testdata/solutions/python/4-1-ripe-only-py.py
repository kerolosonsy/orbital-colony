import colony

while True:
    if colony.can_harvest():
        colony.harvest()
        colony.plant(colony.MOSS)
    x, y = colony.position()
    if y == 0 and x < 4:
        colony.move(colony.EAST)
    elif y == 0:
        colony.move(colony.NORTH)
    elif x > 0:
        colony.move(colony.WEST)
    else:
        colony.move(colony.SOUTH)
