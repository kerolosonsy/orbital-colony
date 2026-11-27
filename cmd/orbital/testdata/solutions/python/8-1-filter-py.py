import colony

sizes = []
for x in range(10):
    sizes.append(colony.measure())
    if x < 9:
        colony.move(colony.EAST)
colony.report([s for s in sizes if s >= 5])
