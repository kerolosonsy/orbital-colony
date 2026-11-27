import colony

for i, (name, depth) in enumerate(zip(colony.callsigns(), colony.depths()), start=1):
    colony.report(f"{i}:{name}:{depth}")
