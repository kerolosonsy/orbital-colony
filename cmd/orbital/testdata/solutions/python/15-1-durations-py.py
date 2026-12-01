import re
from datetime import datetime, timedelta

import colony

UNITS = {"h": 3600, "m": 60, "s": 1, "ms": 1e-3, "us": 1e-6, "µs": 1e-6, "ns": 1e-9}
DURATION = re.compile(r"(\d+(?:\.\d+)?)(ns|us|µs|ms|h|m|s)")


def parse_duration(text):
    """Parses Go's duration format, like "1h30m" or "-45m"."""
    sign = -1 if text.startswith("-") else 1
    body = text.lstrip("+-")
    parts = DURATION.findall(body)
    if not body or "".join(n + u for n, u in parts) != body:
        raise ValueError(text)
    return sign * sum(float(n) * UNITS[u] for n, u in parts)


def format_duration(seconds):
    """Formats seconds the way Go's Duration.String does: "1h30m0s"."""
    if seconds == 0:
        return "0s"
    h, rest = divmod(int(seconds), 3600)
    m = rest // 60
    s = f"{seconds - h * 3600 - m * 60:.9f}".rstrip("0").rstrip(".")  # "1.5", not "1.500000000"
    if h:
        return f"{h}h{m}m{s}s"
    if m:
        return f"{m}m{s}s"
    return f"{s}s"


for order in colony.orders():
    start_text, duration_text = order.split("|")[:2]
    try:
        start = datetime.strptime(start_text, "%Y-%m-%d %H:%M:%S")
        seconds = parse_duration(duration_text)
    except ValueError:
        colony.report("invalid")
        continue
    if seconds < 0 or seconds > 48 * 3600:
        colony.report("invalid")
        continue
    arrival = start + timedelta(seconds=seconds)
    colony.report(arrival.strftime("%Y-%m-%d %H:%M:%S") + "|" + format_duration(seconds))
