# Scalable mission debugger (chunked traces)

The mission debugger records the learner's program and replays it. Small
programs keep the old behaviour (every step sent inline in one response).
Large programs are recorded to disk in chunks while they run, and the browser
keeps only a memory-bounded window of chunks.

## Flow

```
instrumented program ──pipe (JSONL frames)──▶ traceWriter (server)
                                               ├─ inline frames (until 2000 frames / 256KB)
                                               └─ chunk files c000000.gz … + in-memory index
browser ◀── GET meta / chunk / POST seek, ticks, history, beat / DELETE ──┘
   └─ trace-worker.js: fetch → gunzip → sha256 → decode → frames
```

* The recorder (Go template in `trace.go`) streams frames to a pipe
  (`ORBITAL_USER_TRACE_FD`). The pipe gives natural backpressure: a slow
  writer slows the traced program, never the scored run.
* The server never loads a whole trace into RAM. Frames are read line by
  line; each chunk is written to a temp file, checksummed and renamed before
  it is published in the index.
* If the trace ends within the inline limits the response is the legacy
  `frames` array and nothing stays on disk. Otherwise the response carries a
  `session` and the browser pages through it.
* Run (missions): the instrumented twin runs beside the scored program. If
  it is still recording a large trace when the Run answers, the answer
  carries its session at once (the debugger opens on the run and the map
  follows each step's event count). When the twin ends, the server checks it
  produced exactly the scored run's events and output (`sync`: `ok` or
  `failed`); on `failed` the map shows the run's real end and stops
  following. With autoplay, a large recording jumps to the first breakpoint,
  or plays in strides when there is none.
* Python keeps its in-run recorder with its own caps (it records inside the
  scored run, so lifting the caps would slow the judged program). Its file is
  read by the same streaming writer.

## Chunks

A chunk ends at the first of 1,000 frames or 256KB of uncompressed JSON. A
single frame larger than the limit gets a chunk of its own (never dropped).
Each chunk is self-contained:

* `cp` — checkpoint: the debugger state before its first frame (call stacks,
  executed lines, previous line, last values per function, inline effects of
  the open calls).
* `s` — string table (file, function, variable names and values).
* `f` — frames `[line, file, func, depth, event, goroutine, stdout, events,
  flags, vars, returns]`; `vars` is a full list or a delta against the
  previous frame of the same goroutine and depth in the chunk.
* gzip on disk; sha256 of the uncompressed bytes is in the index.

## Limits (defaults, `traceLimits`)

| limit | value |
|---|---|
| steps per trace | 50,000,000 |
| bytes per trace (on disk) | 200MB |
| recording time | 30s |
| global trace storage | 1GB |
| active traces per player | 1 (a new run replaces the old one) |
| concurrent recordings | max(1, CPUs/2) |
| concurrent chunk reads | 8 (requests wait: backpressure) |
| API rate per session | 30 req/s, burst 60 |
| traced program | `GOMAXPROCS=2`, `GOMEMLIMIT=512MiB` (debugger request only) |

When a limit stops recording, every finished step is kept and the session
says why (`steps`, `size`, `time`, `storage`). When no recording slot or disk
space is free, the debugger falls back to the old inline mode (2000 steps).
Storage pressure only evicts sessions that are finished and have missed their
heartbeats; active players are never evicted.

## Session lifecycle

States: `recording`, `completed`, `truncated`, `cancelled`, `failed`,
`expired`.

* Heartbeat every 30s while the debugger is open; inactivity timeout 5 min;
  max lifetime 2h.
* Closing the debugger deletes the session; a new run cancels and deletes the
  previous one first.
* Server start removes trace folders left by dead server processes.
* An unknown or expired session answers 410; the browser shows a clear
  "recording expired, run again" message.
* Seek while `recording` returns `pending` when the target may not be
  recorded yet, so Continue never claims there is no next breakpoint early.

## Browser memory

Budget = 1% of `navigator.deviceMemory` (or 16MB when unknown) × 70%. Chunk
cost is estimated from the uncompressed size (× 3 for decoded objects); the
worker's in-flight chunk and the index are counted too. `performance.memory`
only shrinks the window further when the heap grows past the budget. The
chunks farthest from the current step are evicted first; one decoded copy per
chunk is kept.

## Browser copy (IndexedDB)

Three levels, looked up in order for every chunk:

1. **Memory**: the decoded window above.
2. **IndexedDB** (`web/trace-local.js`): every chunk the page fetched,
   kept as the server's gzip bytes and checked against its sha256 each time
   it is read (a bad chunk is dropped and fetched again).
3. **Server**: the whole recording until the browser has its own.

When a recording is finished (and, for a Run, the server has confirmed it
matches the scored run), the page copies the missing chunks one at a time in
the background, never holding the whole trace. Once every chunk is stored
and verified, the debugger switches to the copy: seek, Continue, ticks and
variable history run in the browser with the same rules and index skipping
as the server (each chunk's index entry carries `lines` and `md`), the
heartbeat stops and the server's copy is deleted.

| local limit | value |
|---|---|
| storage | 10% of the origin's quota, at most 100MB (32MB when unknown) |
| copies kept | 3; one untouched for 10 minutes is deleted |
| making room | only copies untouched for a minute give way |

The copy lives as long as the debugger: closing it or a new run deletes it.
If IndexedDB is missing or fails (private browsing, quota, eviction) the
layer turns off and the server path carries on. If the browser drops part of
a copy after the server's was deleted, the debugger shows the "recording
expired, run again" message.
