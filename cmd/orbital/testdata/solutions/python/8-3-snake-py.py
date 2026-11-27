import colony


def snake(width, height):
    for y in range(height):
        xs = range(width) if y % 2 == 0 else range(width - 1, -1, -1)
        for x in xs:
            yield x, y


cx, cy = 0, 0
for x, y in snake(6, 6):
    while cx < x:
        colony.move(colony.EAST)
        cx += 1
    while cx > x:
        colony.move(colony.WEST)
        cx -= 1
    while cy < y:
        colony.move(colony.NORTH)
        cy += 1
    colony.harvest()
