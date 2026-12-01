import heapq

import colony

def walk(path):
    x, y = colony.position()
    for p in path:
        if p.x > x:
            colony.move(colony.EAST)
        elif p.x < x:
            colony.move(colony.WEST)
        elif p.y > y:
            colony.move(colony.NORTH)
        else:
            colony.move(colony.SOUTH)
        x, y = p.x, p.y


def neighbors(grid, p):
    for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
        q = colony.Point(p.x + dx, p.y + dy)
        if 0 <= q.x < len(grid) and 0 <= q.y < len(grid[0]) and grid[q.x][q.y] != colony.ROCK:
            yield q


def route(parent, start, goal):
    path = []
    p = goal
    while p != start:
        path.append(p)
        p = parent[p]
    return path[::-1]


def cost(g):
    return 4 if g == colony.ICE else 1


grid = colony.grid()
start, goal = colony.Point(0, 0), colony.targets()[0]
dist = {start: 0}
parent = {start: start}
heap = [(0, start)]
while heap:
    d, p = heapq.heappop(heap)
    if d > dist[p]:
        continue
    for n in neighbors(grid, p):
        nd = d + cost(grid[n.x][n.y])
        if n not in dist or nd < dist[n]:
            dist[n], parent[n] = nd, p
            heapq.heappush(heap, (nd, n))
walk(route(parent, start, goal))
colony.harvest()
