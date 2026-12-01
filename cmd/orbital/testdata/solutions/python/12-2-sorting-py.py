import colony

n = 8
s = []
for x in range(n):
    s.append(colony.measure())
    if x < n - 1:
        colony.move(colony.EAST)
at = n - 1


def walk(to):
    global at
    while at > to:
        colony.move(colony.WEST)
        at -= 1
    while at < to:
        colony.move(colony.EAST)
        at += 1


def swap_at(i):
    walk(i)
    colony.swap(colony.EAST)
    s[i], s[i + 1] = s[i + 1], s[i]


swapped = True
while swapped:
    swapped = False
    for i in range(n - 2, -1, -1):
        if s[i] > s[i + 1]:
            swap_at(i)
            swapped = True
    for i in range(n - 1):
        if s[i] > s[i + 1]:
            swap_at(i)
            swapped = True
