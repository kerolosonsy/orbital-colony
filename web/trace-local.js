"use strict";

// Level 2 of the debugger's storage (docs/DEBUGGER_TRACE.md): the chunks the
// page already fetched, kept compressed in IndexedDB, so a chunk that left
// the memory window comes back without asking the server. When a finished
// recording is copied whole and every chunk is verified, the debugger goes
// on from this copy alone (seek, ticks and history below repeat the server's
// rules) and the server's copy is deleted.
//
// Everything here is optional: when IndexedDB is missing or fails (private
// browsing, quota, the browser evicting data) the layer turns itself off and
// the server path carries on.
const TraceLocal = (() => {
  const MB = 1 << 20;
  const DB_NAME = "orbital-trace";
  const MAX_BYTES = 100 * MB; // never more than this, whatever the quota
  const UNKNOWN_QUOTA_BYTES = 32 * MB;
  const QUOTA_SHARE = 0.1; // of the origin's quota
  const IDLE_MS = 60 * 1000; // a copy untouched this long may give way to a new one
  const STALE_MS = 10 * 60 * 1000; // left over from a closed tab: deleted
  const MAX_COPIES = 3;
  const TOUCH_MS = 30 * 1000;

  let dbPromise = null;
  function openDB() {
    if (dbPromise) return dbPromise;
    dbPromise = new Promise((resolve) => {
      let req;
      try {
        if (typeof indexedDB === "undefined") return resolve(null);
        req = indexedDB.open(DB_NAME, 1);
      } catch { return resolve(null); }
      req.onupgradeneeded = () => {
        const db = req.result;
        db.createObjectStore("copies", { keyPath: "id" });
        db.createObjectStore("chunks", { keyPath: ["id", "n"] });
      };
      req.onsuccess = () => {
        const db = req.result;
        db.onversionchange = () => db.close();
        resolve(db);
      };
      req.onerror = () => resolve(null);
      req.onblocked = () => resolve(null);
    }).then((db) => {
      if (!db) dbPromise = null; // try again for the next recording
      return db;
    });
    return dbPromise;
  }

  // op runs fn in one transaction and resolves when it commits.
  function op(db, stores, mode, fn) {
    return new Promise((resolve, reject) => {
      let out;
      const t = db.transaction(stores, mode);
      t.oncomplete = () => resolve(out);
      t.onerror = t.onabort = () => reject(t.error || new Error("indexeddb"));
      fn(t, (value) => { out = value; });
    });
  }
  const chunkRange = (id) => IDBKeyRange.bound([id, 0], [id, Infinity]);

  async function limitBytes() {
    try {
      const est = await navigator.storage?.estimate?.();
      if (est?.quota) return Math.min(MAX_BYTES, Math.floor(est.quota * QUOTA_SHARE));
    } catch { /* unknown quota */ }
    return UNKNOWN_QUOTA_BYTES;
  }

  const copies = (db) => op(db, ["copies"], "readonly", (t, done) => {
    const req = t.objectStore("copies").getAll();
    req.onsuccess = () => done(req.result || []);
  });
  const remove = (db, id) => op(db, ["copies", "chunks"], "readwrite", (t) => {
    t.objectStore("copies").delete(id);
    t.objectStore("chunks").delete(chunkRange(id));
  });

  // sweep deletes copies left by closed tabs, and the oldest ones past
  // MAX_COPIES, so recordings never pile up on the device.
  async function sweep(db, keep) {
    const now = Date.now();
    const list = (await copies(db)).filter((c) => c.id !== keep).sort((a, b) => b.touched - a.touched);
    for (const [i, c] of list.entries()) {
      const idle = now - c.touched;
      if (idle > STALE_MS || (i >= MAX_COPIES - 1 && idle > IDLE_MS)) await remove(db, c.id);
    }
  }

  // open returns the copy for session id, or null when IndexedDB is off.
  async function open(id) {
    try {
      const db = await openDB();
      if (!db) return null;
      await sweep(db, id);
      const limit = await limitBytes();
      const record = { id, touched: Date.now(), bytes: 0, complete: false, chunks: 0 };
      await op(db, ["copies"], "readwrite", (t) => t.objectStore("copies").put(record));
      return copy(db, record, limit);
    } catch {
      return null;
    }
  }

  function copy(db, record, limit) {
    let broken = false; // a write failed (quota, private mode): stop writing
    let closed = false;
    const save = () => op(db, ["copies"], "readwrite", (t) => t.objectStore("copies").put(record));
    const timer = setInterval(() => { record.touched = Date.now(); save().catch(() => {}); }, TOUCH_MS);

    // room makes space for size more bytes, deleting only copies nobody has
    // touched for a minute (another open debugger keeps its own).
    async function room(size) {
      if (record.bytes + size > limit) return false;
      const now = Date.now();
      const others = (await copies(db)).filter((c) => c.id !== record.id).sort((a, b) => a.touched - b.touched);
      let total = record.bytes + others.reduce((sum, c) => sum + c.bytes, 0);
      for (const c of others) {
        if (total + size <= limit) break;
        if (now - c.touched < IDLE_MS) continue;
        await remove(db, c.id);
        total -= c.bytes;
      }
      return total + size <= limit;
    }

    return {
      get limit() { return limit; },
      get broken() { return broken; },
      get complete() { return record.complete; },
      fits: (bytes) => !broken && bytes <= limit,
      async get(n) {
        if (closed) return null;
        try {
          return await op(db, ["chunks"], "readonly", (t, done) => {
            const req = t.objectStore("chunks").get([record.id, n]);
            req.onsuccess = () => done(req.result?.gz || null);
          });
        } catch { return null; }
      },
      async has(n) {
        if (closed) return false;
        try {
          return await op(db, ["chunks"], "readonly", (t, done) => {
            const req = t.objectStore("chunks").count([record.id, n]);
            req.onsuccess = () => done(req.result > 0);
          });
        } catch { return false; }
      },
      // put stores chunk n (gzip bytes as the server sent them).
      async put(n, gz) {
        if (closed || broken || !gz) return false;
        try {
          if (await this.has(n)) return true;
          if (!(await room(gz.byteLength))) return false;
          record.bytes += gz.byteLength;
          record.chunks += 1;
          record.touched = Date.now();
          await op(db, ["copies", "chunks"], "readwrite", (t) => {
            t.objectStore("chunks").put({ id: record.id, n, gz });
            t.objectStore("copies").put(record);
          });
          return true;
        } catch {
          broken = true;
          return false;
        }
      },
      // forget drops a chunk that failed its checksum.
      async forget(n) {
        try { await op(db, ["chunks"], "readwrite", (t) => t.objectStore("chunks").delete([record.id, n])); } catch { /* best effort */ }
      },
      // finish marks the copy whole once every one of count chunks is stored.
      async finish(count) {
        if (closed || broken) return false;
        try {
          const stored = await op(db, ["chunks"], "readonly", (t, done) => {
            const req = t.objectStore("chunks").count(chunkRange(record.id));
            req.onsuccess = () => done(req.result);
          });
          if (stored !== count) return false;
          record.complete = true;
          await save();
          return true;
        } catch { return false; }
      },
      async drop() {
        if (closed) return;
        closed = true;
        clearInterval(timer);
        try { await remove(db, record.id); } catch { /* swept later */ }
      },
    };
  }

  // ---- debugging from the browser's copy (same rules as traceapi.go) ----

  const fileOf = (f) => f.file || "main.go";
  const gOf = (f) => f.goroutine || 1;

  function chunkAt(index, step) {
    let lo = 0, hi = index.length;
    while (lo < hi) {
      const mid = (lo + hi) >> 1;
      if (index[mid].start + index[mid].n > step) hi = mid;
      else lo = mid + 1;
    }
    return lo;
  }

  // seek finds the next step of kind (into, over, out, break) after req.from;
  // the index skips chunks that cannot match. chunk(n) loads chunk n.
  async function seek(index, total, state, req, chunk) {
    const keys = new Set(req.breaks || []);
    const g = req.goroutine || 1;
    const depth = req.depth || 0;
    const from = Number(req.from);
    const match = (f) => {
      switch (req.kind) {
        case "into": return true;
        case "break": return keys.has(`${fileOf(f)}:${f.line}`);
        case "over": return gOf(f) === g && (f.depth || 0) <= depth;
        case "out": return gOf(f) === g && (f.depth || 0) < depth;
      }
      return false;
    };
    for (let i = chunkAt(index, from + 1); i < index.length; i++) {
      const c = index[i];
      if (c.start > from + 1) {
        if (req.kind === "into") return { index: c.start, status: "found", state, total };
        if (req.kind === "break") {
          let best = -1;
          for (const k of keys) {
            const at = c.lines?.[k];
            if (at !== undefined && (best < 0 || at < best)) best = at;
          }
          if (best >= 0) return { index: best, status: "found", state, total };
          continue;
        }
        const d = c.md?.[String(g)];
        if (d === undefined || (req.kind === "over" && d > depth) || (req.kind === "out" && d >= depth)) continue;
      }
      const decoded = await chunk(i);
      for (let j = 0; j < decoded.frames.length; j++) {
        const at = decoded.start + j;
        if (at > from && match(decoded.frames[j])) return { index: at, status: "found", state, total };
      }
    }
    return { index: Math.max(0, total - 1), status: "end", state, total };
  }

  // ticks: the first step on each breakpoint line per chunk, for the timeline.
  function ticks(index, total, breaks) {
    let out = [];
    for (const c of index) {
      for (const k of breaks || []) {
        const at = c.lines?.[k];
        if (at !== undefined) out.push(at);
      }
    }
    out.sort((a, b) => a - b);
    if (out.length > 2000) {
      let last = -1;
      out = out.filter((t) => {
        const b = Math.floor((t * 2000) / Math.max(1, total));
        if (b === last) return false;
        last = b;
        return true;
      });
    }
    return { ticks: out, total };
  }

  // history: the values one local had in the current call, oldest first.
  async function history(index, step, name, chunk, maxEntries = 200, maxChunks = 300) {
    const at = chunkAt(index, step);
    if (at >= index.length) return { entries: [], partial: false };
    let current = null;
    const newestFirst = [];
    let pending = "";
    let pendingAt = -1;
    const result = (partial) => {
      if (pendingAt >= 0) newestFirst.push({ index: pendingAt, value: pending });
      return { entries: newestFirst.reverse(), partial };
    };
    for (let i = at; i >= 0 && at - i < maxChunks; i--) {
      const decoded = await chunk(i);
      let j = decoded.frames.length - 1;
      if (i === at) {
        j = step - decoded.start;
        if (j < 0 || j >= decoded.frames.length) return { entries: [], partial: false };
        current = decoded.frames[j];
      }
      for (; j >= 0; j--) {
        const f = decoded.frames[j];
        if (gOf(f) !== gOf(current) || f.func !== current.func || (f.depth || 0) !== (current.depth || 0) || fileOf(f) !== fileOf(current)) continue;
        let value = "", has = false;
        for (const v of f.variables || []) if (v.name === name) { value = v.value; has = true; }
        if (has) {
          if (pendingAt >= 0 && value !== pending) newestFirst.push({ index: pendingAt, value: pending });
          pending = value;
          pendingAt = decoded.start + j;
        }
        if (f.event === "call" || newestFirst.length >= maxEntries) return result(newestFirst.length >= maxEntries);
      }
    }
    return result(at >= maxChunks);
  }

  return { open, seek, ticks, history };
})();

globalThis.TraceLocal = TraceLocal;
if (typeof module !== "undefined") module.exports = TraceLocal;
