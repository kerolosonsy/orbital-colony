import colony


def drill_bay():
    colony.dock()
    try:
        colony.drill()
    except RuntimeError as fault:
        print("drill recovered:", fault)
    finally:
        colony.undock()


attempts = colony.drill_attempts()
for _ in range(attempts):
    drill_bay()
colony.move(colony.EAST)
colony.report(f"ready:{attempts}")
