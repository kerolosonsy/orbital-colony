from collections import deque

import colony

DIRS = [(1, 0, colony.EAST), (-1, 0, colony.WEST), (0, 1, colony.NORTH), (0, -1, colony.SOUTH)]

goal = colony.targets()[0]
world = [colony.layer_grid(z) for z in range(colony.depth())]
w, h = len(world[0]), len(world[0][0])


def walkable(x, y, z):
    if not (0 <= x < w and 0 <= y < h and 0 <= z < len(world)):
        return False
    return z == 0 or world[z][x][y] in (colony.TUNNEL, colony.SHAFT)


start = (0, 0, 0)
parent = {start: start}
q = deque([start])
end = dig_dir = None
while q and end is None:
    x, y, z = c = q.popleft()
    for dx, dy, d in DIRS:
        if z == 2 and (x + dx, y + dy) == (goal.x, goal.y):
            end, dig_dir = c, d
            break
    if end:
        break
    nxt = [(x + dx, y + dy, z) for dx, dy, _ in DIRS]
    if world[z][x][y] == colony.SHAFT:
        nxt.append((x, y, z + 1))
    if z > 0 and world[z - 1][x][y] == colony.SHAFT:
        nxt.append((x, y, z - 1))
    for n in nxt:
        if n not in parent and walkable(*n):
            parent[n] = c
            q.append(n)
path = []
p = end
while p != start:
    path.append(p)
    p = parent[p]
cur = start
for p in reversed(path):
    if p[2] > cur[2]:
        colony.descend()
    elif p[2] < cur[2]:
        colony.ascend()
    elif p[0] > cur[0]:
        colony.move(colony.EAST)
    elif p[0] < cur[0]:
        colony.move(colony.WEST)
    elif p[1] > cur[1]:
        colony.move(colony.NORTH)
    else:
        colony.move(colony.SOUTH)
    cur = p
colony.dig(dig_dir)
