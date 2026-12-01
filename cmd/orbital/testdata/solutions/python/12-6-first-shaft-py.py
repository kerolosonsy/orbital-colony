import colony

colony.dig_down()
colony.descend()
for _ in range(3):
    colony.dig(colony.EAST)
    colony.move(colony.EAST)
for _ in range(3):
    colony.move(colony.WEST)
colony.ascend()
