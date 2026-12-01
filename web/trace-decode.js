"use strict";

// Chunked debugger traces (docs/DEBUGGER_TRACE.md): decoding a chunk the
// server wrote, and the debugger state machine that rebuilds call stacks,
// executed lines, previous line, changed values and inline values from a
// chunk's checkpoint. cmd/orbital/tracestate.go applies the same rules.
// Shared by the page, the decode worker and the tests.
const TraceDecode = (() => {
  const EVENTS = ["line", "call", "return"];

  function decodeChunk(chunk) {
    const strings = chunk.s || [];
    const str = (i) => (i >= 0 && i < strings.length ? strings[i] : "");
    const last = new Map();
    const frames = new Array(chunk.f.length);
    for (let i = 0; i < chunk.f.length; i++) {
      const raw = chunk.f[i];
      const frame = {
        file: str(raw[1]), line: raw[0], func: str(raw[2]), depth: raw[3], event: EVENTS[raw[4]] || "line",
        goroutine: raw[5], stdout: raw[6], events: raw[7],
      };
      if (raw[8] & 1) frame.truncated = true;
      const key = raw[5] + "|" + raw[3];
      frame.variables = decodeVars(raw[9], last.get(key), str);
      last.set(key, frame.variables);
      if (raw.length > 10) frame.returns = decodeVars(raw[10], null, str);
      frames[i] = frame;
    }
    return { number: chunk.chunk, start: chunk.start, count: chunk.count, frames, checkpoint: chunk.cp };
  }

  function decodeVars(raw, prev, str) {
    if (Array.isArray(raw)) {
      const vars = [];
      for (let i = 0; i + 1 < raw.length; i += 2) vars.push({ name: str(raw[i]), value: str(raw[i + 1]) });
      return vars;
    }
    if (!raw || typeof raw !== "object") return [];
    const vars = (prev || []).slice(0, raw.k);
    while (vars.length < raw.k) vars.push({ name: "", value: "" });
    const c = raw.c || [];
    for (let i = 0; i + 2 < c.length; i += 3) vars[c[i]] = { name: str(c[i + 1]), value: str(c[i + 2]) };
    return vars;
  }

  // ---- debugger state ----

  const gOf = (frame) => frame?.goroutine || 1;
  const fileOf = (frame) => frame?.file || "main.go";
  const ownKey = (frame) => `${gOf(frame)}|${fileOf(frame)}|${frame.func}|${frame.depth || 0}`;

  function emptyState() {
    return { stacks: new Map(), own: new Map(), visited: new Map(), prev: new Map(), seen: new Map(), known: new Map(), drop: [] };
  }

  // fromCheckpoint turns a stored checkpoint (Go JSON) into a live state.
  function fromCheckpoint(cp) {
    const state = emptyState();
    if (!cp) return state;
    for (const [g, entries] of Object.entries(cp.stacks || {})) state.stacks.set(g, entries.map((e) => ({ ...e })));
    for (const [key, own] of Object.entries(cp.own || {})) {
      state.own.set(key, { prev: own.prev ? { event: own.prev.event, line: own.prev.line, vars: own.prev.vars || [] } : null, inline: new Map(Object.entries(own.inline || {})) });
    }
    for (const [file, lines] of Object.entries(cp.visited || {})) state.visited.set(file, new Set(lines));
    for (const [key, pair] of Object.entries(cp.prev || {})) state.prev.set(key, [pair[0], pair[1]]);
    for (const [key, seen] of Object.entries(cp.seen || {})) state.seen.set(key, new Map(Object.entries(seen)));
    for (const [key, vars] of Object.entries(cp.known || {})) state.known.set(key, vars || []);
    return state;
  }

  function flush(state) {
    for (const fn of state.drop) fn(state);
    state.drop = [];
  }

  function effect(before, after) {
    const old = new Map((before || []).map((v) => [v.name, v.value]));
    return (after || []).filter((v) => !old.has(v.name) || old.get(v.name) !== v.value);
  }

  function apply(state, frame, index) {
    flush(state);
    const g = String(gOf(frame));
    const file = fileOf(frame);
    const fn = `${g}|${frame.func}`;
    if (frame.event === "call") {
      if (!state.stacks.has(g)) state.stacks.set(g, []);
      state.stacks.get(g).push({ func: frame.func, file, line: frame.line, depth: frame.depth || 0, index });
      state.own.set(ownKey(frame), { prev: null, inline: new Map() });
    } else if (frame.event === "line" || frame.event === "return") {
      const key = ownKey(frame);
      let own = state.own.get(key);
      if (!own) { own = { prev: null, inline: new Map() }; state.own.set(key, own); }
      if (own.prev && own.prev.event === "line") {
        const changed = effect(own.prev.vars, frame.variables);
        if (changed.length) own.inline.set(String(own.prev.line), changed);
        else own.inline.delete(String(own.prev.line));
      }
      own.prev = { event: frame.event, line: frame.line, vars: frame.variables || [] };
      if (frame.event === "return") {
        const stack = state.stacks.get(g) || [];
        for (let i = stack.length - 1; i >= 0; i--) if (stack[i].func === frame.func) { stack.splice(i, 1); break; }
        state.drop.push((s) => s.own.delete(key));
        if ((frame.depth || 0) === 0) state.drop.push((s) => dropGoroutine(s, g));
      }
    }
    if (frame.event === "line") {
      if (!state.visited.has(file)) state.visited.set(file, new Set());
      state.visited.get(file).add(frame.line);
      const pkey = `${g}|${file}`;
      const prev = state.prev.get(pkey) || [0, 0];
      if (frame.line !== prev[0]) state.prev.set(pkey, [frame.line, prev[0]]);
    }
    if (frame.variables?.length) {
      if (!state.seen.has(fn)) state.seen.set(fn, new Map());
      const seen = state.seen.get(fn);
      for (const v of frame.variables) seen.set(v.name, v.value);
      state.known.set(fn, frame.variables);
    }
  }

  function dropGoroutine(state, g) {
    if (g === "1") return;
    state.stacks.delete(g);
    const prefix = g + "|";
    for (const m of [state.prev, state.seen, state.known]) for (const k of [...m.keys()]) if (k.startsWith(prefix)) m.delete(k);
  }

  // query is what the debugger shows at frame (step index), given the state
  // after every earlier step.
  function query(state, frame, index) {
    flush(state);
    const g = String(gOf(frame));
    const file = fileOf(frame);
    const fn = `${g}|${frame.func}`;
    const stack = (state.stacks.get(g) || []).map((e) => ({ ...e, goroutine: gOf(frame) }));
    if (frame.event === "call") stack.push({ func: frame.func || "?", file, line: frame.line, depth: frame.depth || 0, goroutine: gOf(frame), index });
    const prev = state.prev.get(`${g}|${file}`) || [0, 0];
    const previousLine = frame.line !== prev[0] ? prev[0] : prev[1];
    const seen = state.seen.get(fn) || new Map();
    const changed = (frame.variables || []).filter((v) => seen.has(v.name) && seen.get(v.name) !== v.value).map((v) => v.name);
    const inline = new Map();
    if (frame.event !== "call") {
      const own = state.own.get(ownKey(frame));
      if (own) for (const [line, values] of own.inline) inline.set(Number(line), values);
      if (own?.prev?.event === "line" && (frame.event === "line" || frame.event === "return")) {
        const eff = effect(own.prev.vars, frame.variables);
        if (eff.length) inline.set(own.prev.line, eff);
        else inline.delete(own.prev.line);
      }
      if (frame.event === "line") inline.set(frame.line, frame.variables || []);
    }
    const visited = new Set(state.visited.get(file) || []);
    if (frame.event === "line") visited.add(frame.line);
    return {
      stack, previousLine, changed, visited, lastKnown: state.known.get(fn) || [],
      inlineValuesByLine: Object.fromEntries(inline),
    };
  }

  // stateAt replays frames[0..offset) of a chunk from its checkpoint and
  // answers for frames[offset]. cache keeps the last replay so stepping
  // forward costs one step.
  function stateAt(chunk, offset, cache) {
    let entry = cache && cache.number === chunk.number && cache.offset <= offset ? cache : null;
    if (!entry) entry = { number: chunk.number, offset: 0, state: fromCheckpoint(chunk.checkpoint) };
    for (let i = entry.offset; i < offset; i++) apply(entry.state, chunk.frames[i], chunk.start + i);
    entry.offset = offset;
    return { entry, view: query(entry.state, chunk.frames[offset], chunk.start + offset) };
  }

  // estimateBytes: what a decoded chunk costs in memory, from its JSON size.
  const estimateBytes = (raw) => Math.ceil(Number(raw || 0) * 3) + 4096;

  // obtain gets one chunk, from gzip bytes at hand (the browser's own copy)
  // or from the server; checks its sha256 and decodes it unless decode is
  // false. keep returns the gzip bytes too, for the browser's copy.
  async function obtain({ url, headers, sha, gz, decode = true, keep = false }) {
    const canGunzip = typeof DecompressionStream === "function";
    let plain = null;
    if (!gz) {
      const res = await fetch(canGunzip ? url : url + "?plain=1", { headers });
      if (res.status === 410) throw Object.assign(new Error("expired"), { expired: true });
      if (res.status === 429) throw Object.assign(new Error("busy"), { retry: true });
      if (!res.ok) throw new Error(String(res.status));
      if (canGunzip) gz = await res.arrayBuffer();
      else plain = await res.arrayBuffer();
    }
    if (!plain) {
      if (!canGunzip) throw new Error("gunzip unavailable");
      plain = await new Response(new Blob([gz]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer();
    }
    if (sha && globalThis.crypto?.subtle) {
      const digest = [...new Uint8Array(await crypto.subtle.digest("SHA-256", plain))].map((b) => b.toString(16).padStart(2, "0")).join("");
      if (digest !== sha) throw Object.assign(new Error("checksum"), { checksum: true });
    }
    const chunk = decode ? decodeChunk(JSON.parse(new TextDecoder().decode(plain))) : null;
    return { chunk, compressed: keep && gz ? gz : null };
  }

  return { decodeChunk, fromCheckpoint, apply, query, stateAt, emptyState, estimateBytes, obtain };
})();

globalThis.TraceDecode = TraceDecode;
if (typeof module !== "undefined") module.exports = TraceDecode;
