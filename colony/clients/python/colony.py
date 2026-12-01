"""Control your drone on planet Kepler-G, from Python.

Every drone action (move, harvest, plant, till, wait and the sensors
can_harvest, get_entity, get_ground, measure) costs one tick of energy.
Colony information (count, position, world_size, tick, report) is free.

The simulation runs in colony-host. This module sends it one command per
call over the wire protocol (colony/internal/wire/PROTOCOL.md).
"""

import json
import os
import sys
import threading
import time
from enum import IntEnum
from typing import NamedTuple

from colony_enums import Direction, Entity, Ground

# Names a program uses directly: colony.EAST, colony.MOSS, colony.SOIL.
globals().update({d.name: d for d in Direction})
globals().update({e.name: e for e in Entity})
globals().update({g.name: g for g in Ground})


class Point(NamedTuple):
    """A position on the map. (0, 0) is the bottom-left corner."""

    x: int
    y: int

    def __str__(self):
        return "{%d %d}" % (self.x, self.y)


# ---------- errors ----------


class ColonyError(Exception):
    """Base class for every error a colony command raises."""


class NotRipeError(ColonyError):
    """The plant is not ripe yet."""


class EmptyError(ColonyError):
    """There is nothing to harvest here."""


class StormError(ColonyError):
    """A dust storm interrupted the drone."""


class FaultError(ColonyError):
    """The drone needs repair."""


class LockedError(ColonyError):
    """This command is not unlocked yet."""


class FullError(ColonyError):
    """The storage or buffer is full."""


class Canceled(ColonyError):
    """The context was cancelled."""


class DeadlineExceeded(ColonyError):
    """The context's deadline passed."""


class DroneError(ColonyError):
    """A specific drone is disabled. cause says why (FaultError or StormError)."""

    def __init__(self, msg, drone, cause):
        super().__init__(msg)
        self.drone, self.cause = drone, cause


class DiagnosticError(ColonyError):
    """A failed diagnostic, with its index, short code and message."""

    def __init__(self, msg, index, code, message):
        super().__init__(msg)
        self.index, self.code, self.message = index, code, message


_SENTINELS = {
    "not_ripe": NotRipeError,
    "empty": EmptyError,
    "storm": StormError,
    "fault": FaultError,
    "locked": LockedError,
    "full": FullError,
}


def _error(e):
    if e is None:
        return None
    kind, msg = e.get("kind"), e.get("msg", "")
    if kind == "drone":
        return DroneError(msg, e.get("drone", 0), _error(e.get("cause")))
    if kind == "diagnostic":
        return DiagnosticError(msg, e.get("index", 0), e.get("code", ""), e.get("message", ""))
    if kind == "context":
        return DeadlineExceeded(msg) if e.get("name") == "deadline" else Canceled(msg)
    if kind == "sentinel":
        return _SENTINELS.get(e.get("name"), ColonyError)(msg)
    return ColonyError(msg)


# ---------- wire ----------


def _open(env, mode):
    value = os.environ.get(env)
    if value is None:
        sys.exit("colony: run this program from the game (colony-host starts it)")
    handle = int(value)
    if sys.platform == "win32":
        import msvcrt

        handle = msvcrt.open_osfhandle(handle, 0)
    return os.fdopen(handle, mode, buffering=0)


class _Wire:
    def __init__(self):
        self._out = _open("ORBITAL_WIRE_W", "wb")
        self._in = _open("ORBITAL_WIRE_R", "rb")
        self._lock = threading.Lock()
        self._next = 0
        self._pending = {}
        self._subs = {}
        threading.Thread(target=self._read, daemon=True).start()

    def _send(self, req):
        try:
            self._out.write((json.dumps(req) + "\n").encode())
        except OSError:
            os._exit(0)  # the mission is over

    def call(self, op, *args, ctx=None):
        """Sends op and waits for the reply. A ctx that ends while waiting
        tells the host to cancel the command's context."""
        slot = [threading.Event(), None]
        with self._lock:
            self._next += 1
            rid = self._next
            self._pending[rid] = slot
            self._send({"id": rid, "op": op, "args": list(args)})
        if ctx is not None:
            def cancel():
                ctx._done.wait()
                if not slot[0].is_set():
                    with self._lock:
                        self._send({"id": rid, "op": "$cancel"})

            threading.Thread(target=cancel, daemon=True).start()
        slot[0].wait()
        reply = slot[1]
        if reply is None:
            os._exit(0)  # the mission ended while this command waited
        if reply.get("panic"):
            raise RuntimeError("colony: " + reply["panic"])
        return reply.get("res") or []

    def sub(self, sid):
        with self._lock:
            return self._subs.setdefault(sid, Channel())

    def _read(self):
        for raw in self._in:
            try:
                reply = json.loads(raw)
            except ValueError:
                continue
            ev = reply.get("ev")
            if ev == "recall":
                _mission._cancel(Canceled("context canceled"))
            elif ev == "sub":
                ch = self.sub(reply.get("sub"))
                ch._close() if reply.get("closed") else ch._put()
            elif not ev:
                with self._lock:
                    slot = self._pending.pop(reply.get("id"), None)
                if slot:
                    slot[1] = reply
                    slot[0].set()
        with self._lock:  # the host closed the connection
            for slot in self._pending.values():
                slot[0].set()
            self._pending.clear()


class Channel:
    """A signal from the colony (storm warning, storm clear, shutdown).
    receive() waits for it; try_receive() checks without waiting."""

    def __init__(self):
        self._cond = threading.Condition()
        self._ready = False
        self.closed = False

    def _put(self):
        with self._cond:
            self._ready = True  # holds one signal, like a buffered channel of 1
            self._cond.notify_all()

    def _close(self):
        with self._cond:
            self.closed = True
            self._cond.notify_all()

    def try_receive(self):
        """True if a signal is waiting (and takes it) or the channel is closed."""
        with self._cond:
            got, self._ready = self._ready, False
            return got or self.closed

    def receive(self, timeout=None):
        """Waits for a signal or for the channel to close. False on timeout."""
        with self._cond:
            if not self._cond.wait_for(lambda: self._ready or self.closed, timeout):
                return False
            self._ready = False
            return True


# ---------- context ----------


class Context:
    """Go's context.Context for colony programs: a deadline and a cancel
    signal that commands like deep_scan respect."""

    def __init__(self, parent=None, deadline=None):
        self._done = threading.Event()
        self._error = None
        self.deadline = deadline  # time.time() seconds, or None
        if parent is not None:
            if parent.deadline is not None and (deadline is None or parent.deadline < deadline):
                self.deadline = parent.deadline
            threading.Thread(target=self._follow, args=(parent,), daemon=True).start()
        if self.deadline is not None:
            delay = self.deadline - time.time()
            timer = threading.Timer(max(delay, 0), self._cancel, args=(DeadlineExceeded("context deadline exceeded"),))
            timer.daemon = True
            timer.start()

    def _follow(self, parent):
        parent._done.wait()
        self._cancel(parent._error)

    def _cancel(self, error):
        if not self._done.is_set():
            self._error = error
            self._done.set()

    def done(self):
        """True once the context has ended."""
        return self._done.is_set()

    def wait(self, timeout=None):
        """Waits until the context ends. False on timeout."""
        return self._done.wait(timeout)

    def err(self):
        """None while active, then Canceled or DeadlineExceeded."""
        return self._error

    def _wire(self):
        e = self._error
        return {
            "deadline": int(self.deadline * 1e9) if self.deadline is not None else 0,
            "err": "deadline" if isinstance(e, DeadlineExceeded) else "canceled" if e else "",
        }


def background():
    """A context that never ends."""
    return Context()


def with_cancel(parent):
    """A child context and the function that cancels it."""
    ctx = Context(parent)
    return ctx, lambda: ctx._cancel(Canceled("context canceled"))


def with_timeout(parent, seconds):
    """A child context that ends after seconds (see ticks), and its cancel."""
    ctx = Context(parent, time.time() + seconds)
    return ctx, lambda: ctx._cancel(Canceled("context canceled"))


_mission = Context()  # cancelled by the base's recall
_wire = _Wire()
_hello = _wire.call("$hello")[0]


# ---------- step recorder ----------
# When the game asks for it (ORBITAL_USER_TRACE), every line main.py runs is
# written as one JSON frame, the format the Go recorder writes, so the map can
# replay the program line by line.


class _CountingOut:
    """Counts the bytes printed, so each frame knows how much output came before it."""

    def __init__(self, out, recorder):
        self._out, self._recorder = out, recorder

    def write(self, s):
        self._recorder.stdout += len(s.encode("utf-8", "replace"))
        return self._out.write(s)

    def __getattr__(self, name):
        return getattr(self._out, name)


class _Recorder:
    FRAMES, BYTES, VALUE, NAME, VARS = 2000, 256 << 10, 160, 96, 64

    def __init__(self, path):
        self.file = open(path, "a", encoding="utf-8")
        self.sim = os.environ.get("ORBITAL_TRACE")
        self.main = os.path.abspath(sys.argv[0])
        self.lock = threading.Lock()
        self.local = threading.local()
        self.threads = {}
        self.frames = self.size = self.stdout = 0
        self.stopped = False

    def start(self):
        sys.stdout = _CountingOut(sys.stdout, self)
        self.local.depth = 0
        # main.py is already running (it imported this module): trace its
        # frame from here on; settrace covers every later call.
        f = sys._getframe()
        while f:
            if self.mine(f):
                f.f_trace, f.f_trace_lines = self.trace_lines, True
            f = f.f_back
        sys.settrace(self.trace_calls)
        threading.settrace(self.trace_calls)

    def mine(self, frame):
        return frame.f_code.co_filename == self.main or os.path.abspath(frame.f_code.co_filename) == self.main

    def trace_calls(self, frame, event, arg):
        if self.stopped or event != "call" or not self.mine(frame):
            return None
        self.local.depth = getattr(self.local, "depth", -1) + 1
        self.record(frame, "call")
        return self.trace_lines

    def trace_lines(self, frame, event, arg):
        if self.stopped:
            return None
        if event == "line":
            self.record(frame, "line")
        elif event == "return":
            self.record(frame, "return", arg)
            self.local.depth = getattr(self.local, "depth", 0) - 1
        return self.trace_lines

    def value(self, v):
        try:
            s = repr(v)
        except Exception:
            s = "<?>"
        return s if len(s) <= self.VALUE else s[: self.VALUE - 1] + "…"

    def variables(self, frame):
        out = []
        for name, v in list(frame.f_locals.items()):
            if name.startswith("__") or type(v).__name__ in ("module", "function", "type", "builtin_function_or_method"):
                continue
            if len(out) == self.VARS:
                break
            out.append({"name": name[: self.NAME], "value": self.value(v)})
        return out

    def record(self, frame, event, ret=None):
        if getattr(self.local, "busy", False):
            return  # a __repr__ in main.py is being formatted
        self.local.busy = True
        try:
            sim = 0
            if self.sim:
                try:
                    sim = os.stat(self.sim).st_size
                except OSError:
                    pass
            ident = threading.get_ident()
            f = {
                "file": "main.py",
                "line": frame.f_lineno,
                "func": frame.f_code.co_name,
                "depth": max(getattr(self.local, "depth", 0), 0),
                "event": event,
                "goroutine": self.threads.setdefault(ident, len(self.threads) + 1),
                "variables": self.variables(frame),
                "stdout": self.stdout,
                "sim": sim,
            }
            if event == "return":
                f["returns"] = [{"name": "", "value": self.value(ret)}]
            line = json.dumps(f, ensure_ascii=False)
            with self.lock:
                if self.stopped:
                    return
                if self.frames >= self.FRAMES or self.size + len(line) + 1 > self.BYTES - 32:
                    self.file.write('{"truncated":true}\n')
                    self.stopped = True
                else:
                    self.file.write(line + "\n")
                    self.frames += 1
                    self.size += len(line) + 1
                self.file.flush()
        finally:
            self.local.busy = False


if os.environ.get("ORBITAL_USER_TRACE"):
    _Recorder(os.environ["ORBITAL_USER_TRACE"]).start()


def _point(p):
    return None if p is None else Point(p["X"], p["Y"])


def _grid(g):
    return [[Ground(v) for v in col] for col in g or []]


def _go_str(v):
    """Formats v the way Go's fmt.Sprint does, because missions compare
    reports as text: True is "true", [1, 2] is "[1 2]", 2.0 is "2"."""
    if isinstance(v, bool):
        return "true" if v else "false"
    if v is None:
        return "<nil>"
    if isinstance(v, (Direction, Entity, Ground)):
        return str(v)
    if isinstance(v, float):
        if v.is_integer() and abs(v) < 1e21:
            return str(int(v))
        return repr(v)
    if isinstance(v, Point):
        return str(v)
    if isinstance(v, (list, tuple)):
        return "[" + " ".join(_go_str(x) for x in v) + "]"
    if isinstance(v, dict):
        return "map[" + " ".join("%s:%s" % (_go_str(k), _go_str(v[k])) for k in sorted(v)) + "]"
    return str(v)


def _raise(err):
    if err:
        raise _error(err)


# ---------- drones ----------


class Drone:
    """A drone. The module-level functions drive drone 0; spawn() launches more.
    Each drone can be driven from its own thread."""

    def __init__(self, id):
        self.id = id

    def __repr__(self):
        return "Drone(%d)" % self.id

    def move(self, d):
        """Moves one tile. Returns False if a wall is in the way."""
        return _wire.call("Move", self.id, int(d))[0]

    def harvest(self):
        """Collects what is on the tile. Harvesting an unripe plant destroys it."""
        return _wire.call("Harvest", self.id)[0]

    def try_harvest(self):
        """The careful harvest: returns the amount collected, or raises
        NotRipeError, EmptyError or StormError. It never destroys."""
        n, err = _wire.call("TryHarvest", self.id)
        _raise(err)
        return n

    def plant(self, e):
        """Plants e on the tile. MOSS needs SOIL, LICHEN needs ICE."""
        return _wire.call("Plant", self.id, int(e))[0]

    def till(self):
        """Turns REGOLITH into SOIL."""
        return _wire.call("Till", self.id)[0]

    def wait(self):
        """Does nothing for one tick."""
        _wire.call("Wait", self.id)

    def can_harvest(self):
        """Reports whether the tile is ready to harvest."""
        return _wire.call("CanHarvest", self.id)[0]

    def get_entity(self):
        """Returns what is on the tile."""
        return Entity(_wire.call("GetEntity", self.id)[0])

    def get_ground(self):
        """Returns the ground type of the tile."""
        return Ground(_wire.call("GetGround", self.id)[0])

    def measure(self):
        """Returns the size of a crystal on the tile, or 0."""
        return _wire.call("Measure", self.id)[0]

    def position(self):
        """Returns (x, y). (0, 0) is the bottom-left corner. Free: no ticks."""
        x, y = _wire.call("Position", self.id)
        return x, y

    def unload(self):
        """Moves the drone's cargo into storage. Only works at the base."""
        return _wire.call("Unload", self.id)[0]

    def nearest(self):
        """The closest remaining target crystal as a Point, or None. Costs one tick."""
        return _point(_wire.call("Nearest", self.id)[0])

    def export(self, e, n=0):
        """Sells n of e on the orbital market (n <= 0 sells all) and returns the credits."""
        return _wire.call("Export", self.id, int(e), n)[0]

    def swap(self, d):
        """Swaps the crystal under the drone with the one next to it in direction d."""
        return _wire.call("Swap", self.id, int(d))[0]

    def deep_scan(self, ctx):
        """The purity (0-100) of the crystal under the drone. It can take long
        or hang forever: give it a context with a deadline. Raises the
        context's error (DeadlineExceeded, Canceled) if it ends first."""
        n, err = _wire.call("DeepScan", ctx._wire(), self.id, ctx=ctx)
        if err and err.get("kind") == "context" and ctx.err():
            raise ctx.err()  # the context's own reason, as Go returns ctx.Err()
        _raise(err)
        return n

    def dig(self, d):
        """Digs the tile in direction d and collects what was buried there."""
        return _wire.call("Dig", self.id, int(d))[0]

    def dig_down(self):
        """Digs a shaft from this tile to the layer below."""
        return _wire.call("DigDown", self.id)[0]

    def try_dig(self, d):
        """Like dig, but raises an error saying why it failed."""
        _raise(_wire.call("TryDig", self.id, int(d))[0])

    def try_dig_down(self):
        """Like dig_down, but raises an error saying why it failed."""
        _raise(_wire.call("TryDigDown", self.id)[0])

    def descend(self):
        """Goes down the shaft under the drone."""
        return _wire.call("Descend", self.id)[0]

    def ascend(self):
        """Goes up the shaft above the drone."""
        return _wire.call("Ascend", self.id)[0]

    def layer(self):
        """The layer the drone is in: 0 is the surface."""
        return _wire.call("Layer", self.id)[0]

    def depth(self):
        """How many layers the map has."""
        return _wire.call("LayerDepth")[0]

    def grid(self):
        """The ground of the drone's layer: grid[x][y]. Free."""
        return _grid(_wire.call("DroneGrid", self.id)[0])

    def fault(self):
        """None for a healthy drone, else the error (FaultError, StormError)."""
        return _error(_wire.call("Fault", self.id)[0])

    def repair(self):
        """Spends one command repairing a fault."""
        return _wire.call("Repair", self.id)[0]


_main = Drone(0)


def main():
    """Drone 0, the one the module-level functions control."""
    return _main


def spawn():
    """Launches a new drone from the base, or returns None when the hangar is empty."""
    id = _wire.call("Spawn")[0]
    return None if id < 0 else Drone(id)


move = _main.move
harvest = _main.harvest
try_harvest = _main.try_harvest
plant = _main.plant
till = _main.till
wait = _main.wait
can_harvest = _main.can_harvest
get_entity = _main.get_entity
get_ground = _main.get_ground
measure = _main.measure
position = _main.position
unload = _main.unload
nearest = _main.nearest
export = _main.export
swap = _main.swap
deep_scan = _main.deep_scan
dig = _main.dig
dig_down = _main.dig_down
try_dig = _main.try_dig
try_dig_down = _main.try_dig_down
descend = _main.descend
ascend = _main.ascend
layer = _main.layer
depth = _main.depth
fault = _main.fault
repair = _main.repair


def grid():
    """The surface map: grid[x][y] is the Ground of each tile. Free."""
    return _grid(_wire.call("GroundGrid")[0])


def layer_grid(z):
    """The map of layer z: grid[x][y]. Free."""
    return _grid(_wire.call("LayerGrid", z)[0])


def count(e):
    """How many of e the colony has stored."""
    return _wire.call("Count", int(e))[0]


def world_size():
    """Returns (width, height) of the map."""
    w, h = _wire.call("Size")
    return w, h


def tick():
    """How many ticks have been spent so far."""
    return _wire.call("Now")[0]


def ticks(n):
    """n ticks as seconds of wall-clock time, for with_timeout and time.sleep."""
    return n * _hello["unit"] / 1e9


def report(v):
    """Transmits a value to the base."""
    _wire.call("Report", _go_str(v))


def submit(key, v):
    """Submits an answer for key."""
    return _wire.call("Submit", key, v)[0]


def waypoints():
    """The points the drone must visit, in order."""
    return [_point(p) for p in _wire.call("WaypointList")[0] or []]


def targets():
    """The positions of this mission's target tiles."""
    return [_point(p) for p in _wire.call("TargetList")[0] or []]


def price(e):
    """What one unit of e sells for right now (0 before the market screen upgrade)."""
    return _wire.call("Price", int(e))[0]


def credits():
    """The colony's credits."""
    return _wire.call("Credits")[0]


# ---------- mission data ----------


def depths():
    """This mission's depth readings."""
    return list(_hello["data"]["depths"] or [])


def temperatures():
    """This mission's temperature readings."""
    return list(_hello["data"]["temps"] or [])


def weights():
    """This mission's weights in kg."""
    return list(_hello["data"]["weights"] or [])


def callsigns():
    return _wire.call("CallsignList")[0] or []


def callsign(i):
    return _wire.call("Callsign", i)[0]


def readings():
    return _wire.call("ReadingList")[0] or []


def reading_count():
    return _wire.call("ReadingCount")[0]


def reading(i):
    return _wire.call("Reading", i)[0]


def orders():
    return _wire.call("OrderList")[0] or []


def order_count():
    return _wire.call("OrderCount")[0]


def order(i):
    return _wire.call("Order", i)[0]


def cargo_amount(kind):
    return _wire.call("CargoAmount", kind)[0]


def invoice():
    """Returns (total_cents, people)."""
    total, people = _wire.call("Invoice")
    return total, people


def diagnostic_count():
    return _wire.call("DiagnosticCount")[0]


def diagnose(i):
    """None when bay i is healthy, else its DiagnosticError (returned, not raised)."""
    return _error(_wire.call("Diagnose", i)[0])


def fault_code(err):
    """The code of the DiagnosticError in err's cause chain, or ""."""
    while err is not None:
        if isinstance(err, DiagnosticError):
            return err.code
        err = err.__cause__ or err.__context__
    return ""


def dock():
    _wire.call("Dock")


def undock():
    _wire.call("Undock")


def drill():
    """Drills the docked bay. It can fail with an exception."""
    _wire.call("Drill")


def drill_attempts():
    return _wire.call("DrillAttempts")[0]


class Question(NamedTuple):
    prompt: str
    choices: list


def exam():
    return [Question(q["Prompt"], q["Choices"] or []) for q in _wire.call("Exam")[0] or []]


def answer(i, choice):
    return _wire.call("Answer", i, choice)[0]


class RescueRequest(NamedTuple):
    id: int
    priority: int


def rescue_arrivals():
    """The wave of requests released by the previous successful rescue."""
    return [RescueRequest(r["ID"], r["Priority"]) for r in _wire.call("RescueArrivals")[0] or []]


def rescue(id):
    return _wire.call("Rescue", id)[0]


def trace_command(ctx, stage):
    """Records that stage ran under ctx (its deadline and whether it ended)."""
    _wire.call("TraceCommand", ctx._wire(), stage)


# ---------- signals ----------


class Distress(NamedTuple):
    at: Point


class Supply(NamedTuple):
    amount: int


class Noise(NamedTuple):
    text: str


def signals():
    """Every radio signal: Distress, Supply or Noise. Tell them apart with isinstance or match."""
    out = []
    for s in _wire.call("SignalList")[0] or []:
        if s["kind"] == "distress":
            out.append(Distress(_point(s["at"])))
        elif s["kind"] == "supply":
            out.append(Supply(s.get("amount", 0)))
        else:
            out.append(Noise(s.get("text", "")))
    return out


def storm_warning():
    """A Channel that receives a signal shortly before a dust storm hits."""
    return _wire.sub(_wire.call("StormWarning")[0])


def storm_clear():
    """A Channel that closes when the warned storm clears. Fetch it after each warning."""
    return _wire.sub(_wire.call("StormClear")[0])


def shutdown():
    """A Channel that closes when the base orders a shutdown."""
    return _wire.sub(_wire.call("Shutdown")[0])


def mission():
    """The mission's context: cancelled when the base orders every drone home."""
    return _mission


# ---------- autopilot ----------


class Tile(NamedTuple):
    """What the autopilot tells your planner about one tile."""

    x: int
    y: int
    ground: Ground
    entity: Entity
    ripe: bool


class Action(IntEnum):
    DO_HARVEST = 1
    DO_TILL = 2
    PLANT_MOSS = 3
    PLANT_LICHEN = 4


DO_HARVEST, DO_TILL, PLANT_MOSS, PLANT_LICHEN = Action


def autopilot(planner):
    """Flies to (0, 0) and sweeps the map row by row, asking planner.plan(tile)
    (or planner(tile)) for the actions on every tile. Reading tiles is free;
    actions and moves cost ticks as usual."""
    plan = planner.plan if hasattr(planner, "plan") else planner
    w, h = world_size()
    x, y = position()
    for _ in range(x):
        move(WEST)
    for _ in range(y):
        move(SOUTH)
    for y in range(h):
        for i in range(w):
            x, d = (i, EAST) if y % 2 == 0 else (w - 1 - i, WEST)
            g, e, ripe = _wire.call("Peek", x, y)
            for a in plan(Tile(x, y, Ground(g), Entity(e), ripe)) or []:
                if a == DO_HARVEST:
                    harvest()
                elif a == DO_TILL:
                    till()
                elif a == PLANT_MOSS:
                    plant(MOSS)
                elif a == PLANT_LICHEN:
                    plant(LICHEN)
            if i < w - 1:
                move(d)
        if y < h - 1:
            move(NORTH)


# ---------- asyncio ----------


class AsyncDrone:
    """A drone whose commands are awaitable: ~await d.move(colony.EAST)~.
    Each command runs on a worker thread, so many drones can wait at once."""

    def __init__(self, drone):
        self._drone = drone

    @property
    def id(self):
        return self._drone.id

    def __repr__(self):
        return "AsyncDrone(%d)" % self._drone.id

    def __getattr__(self, name):
        command = getattr(self._drone, name)

        async def call(*args):
            import asyncio

            return await asyncio.to_thread(command, *args)

        return call

    async def deep_scan(self, timeout=None):
        """The purity of the crystal under the drone. It can hang forever, so
        give it a timeout in seconds (see ticks): it raises TimeoutError, as
        asyncio.wait_for does, but the simulation measures the time itself,
        so thread overhead never cuts a scan short. Cancelling the await
        cancels the scan in the simulation too."""
        import asyncio

        cancels = []

        def scan():
            # the clock starts here, on the worker thread, right before the
            # command goes out: the hop to this thread does not count
            if timeout is None:
                ctx, cancel = with_cancel(background())
            else:
                ctx, cancel = with_timeout(background(), timeout)
            cancels.append(cancel)
            return self._drone.deep_scan(ctx)

        try:
            return await asyncio.to_thread(scan)
        except DeadlineExceeded as err:
            raise TimeoutError(str(err)) from err
        except asyncio.CancelledError:
            for cancel in cancels:
                cancel()
            raise


class _Aio:
    """colony.aio: the drones as asyncio coroutines."""

    def main(self):
        """Drone 0, with awaitable commands."""
        return AsyncDrone(_main)

    async def spawn(self):
        """Launches a new drone (or returns None when the hangar is empty)."""
        import asyncio

        d = await asyncio.to_thread(spawn)
        return None if d is None else AsyncDrone(d)

    async def recalled(self):
        """Waits until the base orders every drone home."""
        import asyncio

        await asyncio.to_thread(_mission.wait)


aio = _Aio()
