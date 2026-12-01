import asyncio

import colony


async def main():
    d = colony.aio.main()
    for x in range(10):
        try:
            purity = await d.deep_scan(timeout=colony.ticks(5))
        except TimeoutError:
            purity = 0
        if purity >= 50:
            await d.harvest()
        if x < 9:
            await d.move(colony.EAST)


asyncio.run(main())
