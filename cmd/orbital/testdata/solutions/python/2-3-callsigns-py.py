import colony

for i in range(2):
    name = colony.callsign(i)
    colony.report(len(name.encode()))  # bytes
    colony.report(len(name))  # characters
    colony.report(name[0])
    colony.report(name[-1])
