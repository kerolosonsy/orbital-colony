import colony


def depth_index(depths, target):
    lo, hi = 0, len(depths)
    while lo < hi:
        mid = (lo + hi) // 2
        if depths[mid] < target:
            lo = mid + 1
        else:
            hi = mid
    return lo if lo < len(depths) and depths[lo] == target else -1


def flood(grid, x, y, seen):
    if not (0 <= x < len(grid) and 0 <= y < len(grid[x])) or grid[x][y] == colony.ROCK or (x, y) in seen:
        return 0
    seen.add((x, y))
    return 1 + flood(grid, x + 1, y, seen) + flood(grid, x - 1, y, seen) + flood(grid, x, y + 1, seen) + flood(grid, x, y - 1, seen)


index = depth_index(colony.depths(), colony.reading(0))
count = flood(colony.grid(), 0, 0, set())
colony.report([index, count])
