from typing import Generic, TypeVar

import colony

T = TypeVar("T")


class Stack(Generic[T]):
    def __init__(self):
        self.items: list[T] = []

    def push(self, v: T):
        self.items.append(v)

    def pop(self) -> T | None:
        return self.items.pop() if self.items else None


DELTA = {colony.NORTH: (0, 1), colony.EAST: (1, 0), colony.SOUTH: (0, -1), colony.WEST: (-1, 0)}


def opposite(d):
    return colony.Direction((d + 2) % 4)


w, h = colony.world_size()
path: Stack[colony.Direction] = Stack()
at = (0, 0)
seen = {at}
while colony.get_entity() != colony.CRYSTAL:
    moved = False
    for d in (colony.NORTH, colony.EAST, colony.SOUTH, colony.WEST):
        n = (at[0] + DELTA[d][0], at[1] + DELTA[d][1])
        if not (0 <= n[0] < w and 0 <= n[1] < h) or n in seen:
            continue
        seen.add(n)
        if colony.move(d):
            at, moved = n, True
            path.push(d)
            break
    if not moved:
        back = opposite(path.pop())
        colony.move(back)
        at = (at[0] + DELTA[back][0], at[1] + DELTA[back][1])
colony.harvest()
while (d := path.pop()) is not None:
    colony.move(opposite(d))
