import asyncio

import colony


async def go_to(d, p):
    x, y = await d.position()
    for _ in range(p.x, x):
        await d.move(colony.WEST)
    for _ in range(x, p.x):
        await d.move(colony.EAST)
    for _ in range(p.y, y):
        await d.move(colony.SOUTH)
    for _ in range(y, p.y):
        await d.move(colony.NORTH)


async def work(d, rows):
    try:
        for row in rows:
            for k in range(9):
                x = k if row % 2 == 0 else 8 - k
                if colony.mission().done():
                    return
                await go_to(d, colony.Point(x, row))
                if colony.mission().done():
                    return
                await d.harvest()
    finally:
        await go_to(d, colony.Point(0, 0))


async def main():
    drones = [colony.aio.main(), await colony.aio.spawn(), await colony.aio.spawn()]
    plan = [[0, 1], [2, 3], [4]]
    await asyncio.gather(*(work(d, plan[i]) for i, d in enumerate(drones)))
    await colony.aio.recalled()
    await asyncio.Event().wait()  # stay until the base ends the mission


asyncio.run(main())
