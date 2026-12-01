"use strict";
/* global TraceDecode */

// A debugger recording kept on the server (docs/DEBUGGER_TRACE.md). The page
// holds only a window of decoded chunks that fits a memory budget of 1% of
// the device's memory (70% of it, for safety); the chunks farthest from the
// current step leave first and come back from the server when needed.
const TraceWindow = (() => {
  const MB = 1 << 20;
  const HEARTBEAT_MS = 30000;

  // budgetBytes is 70% of 1% of the device memory, or of 16MB when the
  // browser does not say (Safari, Firefox).
  function budgetBytes(nav = typeof navigator !== "undefined" ? navigator : {}) {
    const gb = Number(nav.deviceMemory);
    const base = gb > 0 ? gb * 1024 * MB * 0.01 : 16 * MB;
    return Math.floor(base * 0.7);
  }

  let sharedWorker = null;
  function worker() {
    if (sharedWorker !== null) return sharedWorker;
    try { sharedWorker = typeof Worker === "function" ? new Worker("/static/trace-worker.js") : false; } catch { sharedWorker = false; }
    if (sharedWorker) {
      sharedWorker.pending = new Map();
      sharedWorker.nextId = 1;
      sharedWorker.onmessage = (event) => {
        const job = sharedWorker.pending.get(event.data.id);
        if (!job) return;
        sharedWorker.pending.delete(event.data.id);
        if (event.data.error) job.reject(Object.assign(new Error(event.data.error), { expired: event.data.expired, retry: event.data.retry }));
        else job.resolve(event.data.chunk);
      };
      sharedWorker.onerror = () => { sharedWorker = false; };
    }
    return sharedWorker;
  }

  // decodeHere is the fallback when workers are unavailable.
  async function decodeHere(url, headers, sha) {
    const gunzip = typeof DecompressionStream === "function";
    const res = await fetch(gunzip ? url : url + "?plain=1", { headers });
    if (res.status === 410) throw Object.assign(new Error("expired"), { expired: true });
    if (res.status === 429) throw Object.assign(new Error("busy"), { retry: true });
    if (!res.ok) throw new Error(String(res.status));
    let plain = await res.arrayBuffer();
    if (gunzip) plain = await new Response(new Blob([plain]).stream().pipeThrough(new DecompressionStream("gzip"))).arrayBuffer();
    if (sha && globalThis.crypto?.subtle) {
      const digest = [...new Uint8Array(await crypto.subtle.digest("SHA-256", plain))].map((b) => b.toString(16).padStart(2, "0")).join("");
      if (digest !== sha) throw new Error("checksum");
    }
    return TraceDecode.decodeChunk(JSON.parse(new TextDecoder().decode(plain)));
  }

  function fetchChunk(url, headers, sha) {
    const w = worker();
    if (!w) return decodeHere(url, headers, sha);
    return new Promise((resolve, reject) => {
      const id = w.nextId++;
      w.pending.set(id, { resolve, reject });
      w.postMessage({ id, url: new URL(url, location.href).href, headers, sha });
    });
  }

  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  // open starts following session view (from the trace response).
  function open(view, options = {}) {
    const headers = options.headers || {};
    const base = `/api/trace/s/${encodeURIComponent(view.id)}`;
    const budget = options.budget || budgetBytes();
    const session = {
      id: view.id, meta: { ...view }, index: [], depth: [], chunks: new Map(), inflight: new Map(),
      current: 0, closed: false, expired: false, waiters: new Set(), shrink: 1, heapBase: heap(), cache: null, onUpdate: options.onUpdate || (() => {}), onExpired: options.onExpired || (() => {}),
    };
    const call = async (path, init = {}) => {
      for (let attempt = 0; ; attempt++) {
        const res = await fetch(base + path, { ...init, headers: { ...headers, ...(init.headers || {}) } });
        if (res.status === 410) { markExpired(); throw Object.assign(new Error("expired"), { expired: true }); }
        if (res.status === 429 && attempt < 5) { await sleep(400 * (attempt + 1)); continue; }
        if (!res.ok) throw new Error(`${res.status}`);
        return res.json();
      }
    };
    const post = (path, body) => call(path, { method: "POST", body: JSON.stringify(body || {}), headers: { "Content-Type": "application/json" } });

    function markExpired() {
      if (session.expired || session.closed) return;
      session.expired = true;
      session.meta.state = "expired";
      stopTimers();
      session.chunks.clear();
      for (const waiter of session.waiters) waiter.resolve();
      session.waiters.clear();
      session.onExpired();
    }

    function heap() {
      const m = typeof performance !== "undefined" && performance.memory;
      return m ? m.usedJSHeapSize : 0;
    }

    function takeMeta(meta) {
      const { index, depth, from, ...rest } = meta;
      Object.assign(session.meta, rest);
      if (Array.isArray(index)) for (const entry of index) session.index[entry.i] = { i: entry.i, start: entry.start, n: entry.n, raw: entry.raw, sha: entry.sha };
      if (Array.isArray(depth)) session.depth = depth;
      for (const waiter of [...session.waiters]) {
        if (chunkNumberFor(waiter.index) >= 0) { session.waiters.delete(waiter); waiter.resolve(); }
        else if (session.meta.state !== "recording") { session.waiters.delete(waiter); waiter.resolve(); }
      }
      session.onUpdate(session);
    }

    // follow the recording: long polls while it is still recording
    let following = false;
    async function follow() {
      if (following) return;
      following = true;
      try { await followLoop(); } finally { following = false; }
    }
    async function followLoop() {
      while (!session.closed && !session.expired) {
        try {
          takeMeta(await call(`?from=${session.index.length}&wait=${session.meta.state === "recording" ? 1 : 0}`));
        } catch (error) {
          if (error.expired) return;
          await sleep(2000); // offline or server busy: try again, the session may still be alive
          continue;
        }
        if (session.meta.state !== "recording") return;
      }
    }

    let beatTimer = null;
    async function beat() {
      if (session.closed || session.expired) return;
      try {
        const state = await post("/beat");
        if (state.state !== session.meta.state || state.chunks !== session.index.length) follow();
      } catch { /* expired is handled in call; offline retries on the next beat */ }
    }
    function onVisible() { if (typeof document === "undefined" || document.visibilityState === "visible") beat(); }
    function stopTimers() {
      clearInterval(beatTimer);
      if (typeof document !== "undefined") document.removeEventListener("visibilitychange", onVisible);
      if (typeof window !== "undefined") window.removeEventListener("online", onVisible);
    }
    beatTimer = setInterval(beat, HEARTBEAT_MS);
    if (typeof document !== "undefined") document.addEventListener("visibilitychange", onVisible);
    if (typeof window !== "undefined") window.addEventListener("online", onVisible);

    // ---- chunk window ----

    function chunkNumberFor(index) {
      const list = session.index;
      let lo = 0, hi = list.length - 1;
      while (lo <= hi) {
        const mid = (lo + hi) >> 1;
        const c = list[mid];
        if (!c) return -1;
        if (index < c.start) hi = mid - 1;
        else if (index >= c.start + c.n) lo = mid + 1;
        else return mid;
      }
      return -1;
    }

    function maxRaw() {
      let m = 0;
      for (const c of session.index) if (c && c.raw > m) m = c.raw;
      return m;
    }

    // room is the budget left for decoded chunks: the index, the worker's
    // chunk in flight and the parse buffers are paid for first.
    function room() {
      const indexCost = session.index.length * 160 + session.depth.length * 32;
      const inFlight = TraceDecode.estimateBytes(maxRaw()) + maxRaw() * 2;
      const grown = heap() && session.heapBase ? heap() - session.heapBase : 0;
      if (grown > budget * 1.5) session.shrink = Math.max(0.25, session.shrink * 0.75); // the heap says more than our estimate
      return Math.max(0, budget * session.shrink - indexCost - inFlight);
    }

    function used() {
      let total = 0;
      for (const c of session.chunks.values()) total += c.bytes;
      return total;
    }

    // evict drops the chunks farthest from the current step until the
    // window fits; the current chunk always stays.
    function evict() {
      const limit = room();
      if (used() <= limit) return;
      const here = chunkNumberFor(session.current);
      const order = [...session.chunks.keys()].filter((n) => n !== here).sort((a, b) => Math.abs(b - here) - Math.abs(a - here));
      for (const n of order) {
        if (used() <= limit) break;
        session.chunks.delete(n);
        if (session.cache?.number === n) session.cache = null;
      }
    }

    function load(number) {
      if (session.chunks.has(number)) return Promise.resolve(session.chunks.get(number).chunk);
      if (session.inflight.has(number)) return session.inflight.get(number);
      const meta = session.index[number];
      if (!meta) return Promise.reject(new Error("not recorded yet"));
      const job = (async () => {
        for (let attempt = 0; ; attempt++) {
          try {
            const chunk = await fetchChunk(`${base}/c/${number}`, headers, meta.sha);
            if (session.closed || session.expired) return chunk;
            session.chunks.set(number, { chunk, bytes: TraceDecode.estimateBytes(meta.raw) });
            evict();
            return chunk;
          } catch (error) {
            if (error.expired) { markExpired(); throw error; }
            if (attempt >= 3) throw error;
            await sleep(500 * (attempt + 1));
          }
        }
      })().finally(() => session.inflight.delete(number));
      session.inflight.set(number, job);
      return job;
    }

    // live getters (Object.assign would copy their values once)
    Object.defineProperties(session, {
      total: { get: () => Number(session.meta.total) || 0 },
      recording: { get: () => session.meta.state === "recording" },
      final: { get: () => !session.expired && session.meta.state !== "recording" },
    });
    Object.assign(session, {
      budget,
      // frame returns the step if its chunk is in memory.
      frame(index) {
        const n = chunkNumberFor(index);
        const c = n >= 0 && session.chunks.get(n);
        return c ? c.chunk.frames[index - c.chunk.start] : null;
      },
      async ensure(index) {
        let n = chunkNumberFor(index);
        if (n < 0 && !session.closed && !session.expired && (session.recording || !session.index.length)) {
          // the index has not reached this step yet: wait for the next update
          await new Promise((resolve) => session.waiters.add({ index, resolve }));
          n = chunkNumberFor(index);
        }
        if (n < 0) return null;
        const chunk = await load(n);
        // keep the neighbours warm (playback and stepping across a boundary)
        if (n + 1 < session.index.length && index - chunk.start > chunk.count * 0.7) load(n + 1).catch(() => {});
        if (n > 0 && index - chunk.start < chunk.count * 0.3 && room() > used() + TraceDecode.estimateBytes(session.index[n - 1]?.raw)) load(n - 1).catch(() => {});
        return chunk.frames[index - chunk.start];
      },
      setCurrent(index) { session.current = index; },
      // view is the derived debugger state at index (its chunk is loaded).
      view(index) {
        const n = chunkNumberFor(index);
        const c = n >= 0 && session.chunks.get(n);
        if (!c) return null;
        const { entry, view } = TraceDecode.stateAt(c.chunk, index - c.chunk.start, session.cache);
        session.cache = entry;
        return view;
      },
      seek(body) { return post("/seek", body); },
      ticks(breaks) { return post("/ticks", { breaks }); },
      history(index, name) { return post("/history", { index, name }); },
      loadedChunks() { return session.chunks.size; },
      usedBytes: used,
      close() {
        if (session.closed) return;
        session.closed = true;
        stopTimers();
        for (const waiter of session.waiters) waiter.resolve();
        session.waiters.clear();
        session.chunks.clear();
        fetch(base, { method: "DELETE", headers, keepalive: true }).catch(() => {});
      },
    });
    follow();
    return session;
  }

  return { open, budgetBytes };
})();

globalThis.TraceWindow = TraceWindow;
if (typeof module !== "undefined") module.exports = TraceWindow;
