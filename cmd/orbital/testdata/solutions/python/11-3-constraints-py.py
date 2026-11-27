from typing import TypeVar

import colony

Number = TypeVar("Number", int, float)


def total(xs: list[Number]) -> Number:
    t = 0
    for x in xs:
        t += x
    return t


colony.report(total(colony.depths()))
colony.report(total(colony.weights()))
colony.report(total(colony.temperatures()))
