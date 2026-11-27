import colony


def add_harvest(total, n):
    return total + n  # an int cannot change inside the function: return the new one


total = 0
for x in range(8):
    try:
        n = colony.try_harvest()
    except colony.ColonyError:
        n = 0
    total = add_harvest(total, n)
    if x < 7:
        colony.move(colony.EAST)
colony.report(total)
