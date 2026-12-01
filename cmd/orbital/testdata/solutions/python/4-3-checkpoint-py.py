import colony

for i in range(colony.reading_count()):
    n = colony.reading(i)
    if n < 0 or n > 100:
        band = "invalid"
    elif n < 20:
        band = "low"
    elif n < 50:
        band = "ready"
    elif n < 80:
        band = "high"
    else:
        band = "alert"
    colony.report(band)
