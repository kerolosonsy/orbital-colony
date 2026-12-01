import colony

total = 0
for x in range(8):
    while True:
        try:
            total += colony.try_harvest()
            break
        except colony.StormError:
            continue
    if x < 7:
        colony.move(colony.EAST)
colony.report(total)
