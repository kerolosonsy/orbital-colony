# Orbital wire protocol

`colony-host` owns the simulation. It starts the player program and answers its
commands. Any language that can read and write lines can be a client.

```
colony-host <program> [args...]
```

The host reads `ORBITAL_LEVEL`, `ORBITAL_TRACE`, `ORBITAL_SEED` and
`ORBITAL_LANG`, writes the trace, and exits with the program's exit code. If the
mission ends first, it kills the program and exits with the mission's code. The
program keeps its own stdin, stdout and stderr.

## Transport

- The program writes requests to the file descriptor in `ORBITAL_WIRE_W` (3).
- The program reads replies from the file descriptor in `ORBITAL_WIRE_R` (4).
- Each message is one JSON object followed by `\n`.
- When the reply stream ends (EOF), the mission is over. Exit quietly with code 0.

## Requests

```json
{"id": 7, "op": "Move", "args": [0, 1]}
```

- `id` is unique per request and must be greater than 0. Replies can arrive out of
  order when several threads send commands.
- `op` is one of the commands in [api.json](api.json), or one of the two special
  ops below.
- `args` holds the positional arguments, in the order given by `params` in
  api.json.

| Special op | Meaning |
| --- | --- |
| `$hello` | Must be the first request. It starts the mission clock. Its reply is `res: [{"unit": ns, "recall": bool, "data": {"depths": [...], "temps": [...], "weights": [...]}}]`. |
| `$cancel` | `{"op":"$cancel","id":N}` cancels the context of the in-flight request N. |

## Replies

```json
{"id": 7, "res": [true]}
```

- `res` holds one JSON value per entry in `results` in api.json.
- `{"id": 7, "panic": "..."}` means the command panicked inside the simulation.
  Crash the program with that message.

## Events

Events have no `id`.

| Event | Meaning |
| --- | --- |
| `{"ev":"recall"}` | The mission context is cancelled. Every drone should go home. |
| `{"ev":"sub","sub":N}` | Subscription N fired (see channels below). |
| `{"ev":"sub","sub":N,"closed":true}` | Subscription N closed. It will not fire again. |

## Types

| api.json type | JSON |
| --- | --- |
| `int`, `float64`, `bool`, `string` | number, number, bool, string |
| `sim.Direction`, `sim.Entity`, `sim.Ground` | integer (enum, same values as Go) |
| `sim.Point` | `{"X":1,"Y":2}` |
| `*sim.Point` | a point or `null` |
| `map[sim.Entity]int` | object keyed by the entity number as a string |
| `context.Context` | `{"deadline": unix_ns, "err": "" \| "canceled" \| "deadline"}`. Send `$cancel` to cancel it later. |
| `any` (Report) | a string. The client formats the value. |
| `any` (Submit) | any JSON value |
| `error` | `null`, or `{"kind", "msg", ...}`. See errors below. |
| `[]sim.Signal` | `[{"kind":"distress","at":{...}} \| {"kind":"supply","amount":n} \| {"kind":"noise","text":"..."}]` |
| `<-chan struct{}` | a subscription id. Watch for `sub` events with that id. |

### Errors

| kind | fields |
| --- | --- |
| `sentinel` | `name`: `fault`, `not_ripe`, `empty`, `storm`, `locked`, `full`, `no_input`, `no_power`, `worn`, `bad_recipe`, `not_here`, `unknown_kind`, `tile_not_free` or `blueprint_not_owned` |
| `drone` | `drone` (id) and `cause` (an error) |
| `diagnostic` | `code`, `index`, `message` |
| `context` | `name`: `canceled` or `deadline` |
| `text` | only `msg` |

Each client maps these to its own language's idiom: a Go sentinel, a Python
exception class, a Rust enum variant.

## Clients

| Language | Client | Missions |
| --- | --- | --- |
| Go | `colony/remote.go` and `colony/remote_gen.go` (`-tags orbital_remote`) | all, with `ORBITAL_HOST=1` |
| Python | `colony/clients/python/colony.py` | the ones with `Starters["python"]` in `colony/levels/python.go` |

The Python client handles every event (recall, storm and shutdown channels), and `colony.aio` wraps the drones for asyncio.

## Regenerating

`go run ./internal/wire/gen` (from `colony/`) rebuilds api.json, the host's
allowlist, the Go client, and the Python enums (`colony_enums.py`) from the methods the `colony` package calls. Run
it after you add or change a command.
