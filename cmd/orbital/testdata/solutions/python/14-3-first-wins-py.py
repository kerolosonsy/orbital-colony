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


async def search(found, d, row):
    await go_to(d, colony.Point(0, row))
    for y in range(row, row + 2):
        for k in range(10):
            if found.is_set():
                return False
            if await d.measure() == 10:
                await d.harvest()
                return True
            if k < 9:
                await d.move(colony.EAST if y % 2 == 0 else colony.WEST)
        if y == row:
            await d.move(colony.NORTH)
    return False


async def run(found, d, row):
    if await search(found, d, row):
        found.set()
    await go_to(d, colony.Point(0, 0))


async def main():
    found = asyncio.Event()
    drones = [colony.aio.main(), await colony.aio.spawn(), await colony.aio.spawn()]
    await asyncio.gather(*(run(found, d, i * 2) for i, d in enumerate(drones)))


asyncio.run(main())
