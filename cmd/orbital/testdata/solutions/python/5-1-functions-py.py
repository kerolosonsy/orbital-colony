import colony


def harvest_row(n, d):
    for i in range(n):
        colony.harvest()
        if i < n - 1:
            colony.move(d)


def up(n):
    for _ in range(n):
        colony.move(colony.NORTH)


harvest_row(8, colony.EAST)
up(2)
harvest_row(8, colony.WEST)
up(2)
harvest_row(8, colony.EAST)
