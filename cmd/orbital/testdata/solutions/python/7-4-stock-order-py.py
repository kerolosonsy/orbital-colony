import colony

width, _ = colony.world_size()
sizes = []
for x in range(width):
    sizes.append(colony.measure())
    if x + 1 < width:
        colony.move(colony.EAST)
positions = sorted(range(width), key=lambda x: (-sizes[x], x))
colony.report(positions)
