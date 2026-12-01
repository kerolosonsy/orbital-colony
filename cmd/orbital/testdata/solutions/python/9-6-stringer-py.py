import colony


class Status:
    def __init__(self, moss, crystal):
        self.moss, self.crystal = moss, crystal

    def __str__(self):
        return f"moss={self.moss} crystal={self.crystal}"


colony.report(Status(colony.count(colony.MOSS), colony.count(colony.CRYSTAL)))
