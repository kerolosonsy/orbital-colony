import colony

log = []
for i in range(colony.diagnostic_count()):
    err = colony.diagnose(i)
    if err is not None:
        wrapped = colony.ColonyError(f"bay {i}: {err}")
        wrapped.__cause__ = err
        colony.report(colony.fault_code(wrapped))
        log.append(str(wrapped))
if log:
    colony.report("\n".join(log))
