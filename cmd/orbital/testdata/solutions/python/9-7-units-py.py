from enum import IntEnum

import colony


class CargoKind(IntEnum):
    CELL = 0
    PACK = 1
    CRATE = 2


FACTOR = {CargoKind.CELL: 1, CargoKind.PACK: 6, CargoKind.CRATE: 24}

total = sum(colony.cargo_amount(kind) * FACTOR[kind] for kind in CargoKind)
colony.report(total)
