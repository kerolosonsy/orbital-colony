import colony


class Ledger:
    def __init__(self, total_cents, people):
        self.total_cents, self.people = total_cents, people


class CrewUnit(Ledger):
    def shares(self):
        base, extra = divmod(self.total_cents, self.people)
        return [base + (1 if i < extra else 0) for i in range(self.people)]


total, people = colony.invoice()
colony.report(CrewUnit(total, people).shares())
