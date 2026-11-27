import colony

sizes = []
for x in range(10):
    sizes.append(colony.measure())
    if x < 9:
        colony.move(colony.EAST)
threshold = sorted(sizes)[-3]
lowest = min(x for x, s in enumerate(sizes) if s >= threshold)
for x in range(9, lowest - 1, -1):
    if sizes[x] >= threshold:
        colony.harvest()
    if x > lowest:
        colony.move(colony.WEST)
