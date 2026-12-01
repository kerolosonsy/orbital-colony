import colony

sizes = []
for x in range(8):
    sizes.append(colony.measure())
    if x < 7:
        colony.move(colony.EAST)
colony.report(sizes)
