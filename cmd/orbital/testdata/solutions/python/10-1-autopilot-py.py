import colony


class Farmer:
    def plan(self, t):
        match t.ground:
            case colony.ICE:
                return [colony.PLANT_LICHEN]
            case colony.REGOLITH:
                return [colony.DO_TILL, colony.PLANT_MOSS]
            case colony.SOIL:
                if t.entity == colony.MOSS and t.ripe:
                    return [colony.DO_HARVEST, colony.PLANT_MOSS]
                return [colony.PLANT_MOSS]
        return []


colony.autopilot(Farmer())
