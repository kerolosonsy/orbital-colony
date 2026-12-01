import colony


def report_moss():
    colony.report(f"moss={colony.count(colony.MOSS)}")


def report_crystal():
    colony.report(f"crystal={colony.count(colony.CRYSTAL)}")


def wait_step():
    colony.wait()
    colony.report("wait")


COMMANDS = {"moss": report_moss, "crystal": report_crystal, "wait": wait_step}


def execute(action):
    action()


def counter():
    count = 0

    def add():
        nonlocal count
        count += 1
        return count

    return add


known = counter()
count = 0
for i in range(colony.order_count()):
    command = colony.order(i).strip()
    action = COMMANDS.get(command)
    if action is None:
        colony.report(f"unknown:{command}")
    else:
        execute(action)
        count = known()
colony.report(count)
