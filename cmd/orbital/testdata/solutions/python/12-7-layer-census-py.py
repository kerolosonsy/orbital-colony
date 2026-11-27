import colony

counts = []
for z in range(1, colony.depth()):
    grid = colony.layer_grid(z)
    counts.append(sum(1 for col in grid for g in col if g in (colony.TUNNEL, colony.SHAFT)))
colony.report(counts)
