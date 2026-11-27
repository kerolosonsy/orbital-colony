from typing import TypeVar

import colony

T = TypeVar("T", int, float)


def biggest(xs: list[T]) -> T:
    m = xs[0]
    for x in xs[1:]:
        m = max(m, x)
    return m


colony.report(biggest(colony.depths()))
colony.report(biggest(colony.temperatures()))
