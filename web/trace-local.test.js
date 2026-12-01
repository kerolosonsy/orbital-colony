"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const zlib = require("node:zlib");
const nodeCrypto = require("node:crypto");
const TraceDecode = require("./trace-decode.js");
const TraceLocal = require("./trace-local.js");
const TraceWindow = require("./trace-window.js");

// Recorded by the Go server (TestTraceWriteBrowserFixture), with the
// server's own seek and history answers for every step.
const fixture = JSON.parse(fs.readFileSync(path.join(__dirname, "../cmd/orbital/testdata/trace-fixture.json"), "utf8"));
const chunks = fixture.chunks.map((chunk) => TraceDecode.decodeChunk(chunk));
const total = chunks.reduce((sum, c) => sum + c.count, 0);
const read = async (n) => chunks[n];

test("seek from the browser's copy answers what the server answers", async () => {
  assert.ok(fixture.seeks.length > 100);
  for (const { req, resp } of fixture.seeks) {
    const got = await TraceLocal.seek(fixture.index, total, "completed", req, read);
    assert.deepEqual(got, resp, `${req.kind} from ${req.from}`);
  }
});

test("variable history from the copy answers what the server answers", async () => {
  assert.ok(fixture.histories.some((h) => h.entries.length > 1));
  for (const h of fixture.histories) {
    const got = await TraceLocal.history(fixture.index, h.index, h.name, read);
    assert.deepEqual(got, { entries: h.entries || [], partial: h.partial }, `${h.name} at ${h.index}`);
  }
});

test("timeline ticks from the copy: first hit of each breakpoint per chunk", () => {
  const breaks = fixture.seeks[0].req.breaks;
  const want = [];
  for (const c of chunks) {
    const seen = new Set();
    c.frames.forEach((f, j) => {
      const key = `${f.file || "main.go"}:${f.line}`;
      if (f.event === "line" && breaks.includes(key) && !seen.has(key)) { seen.add(key); want.push(c.start + j); }
    });
  }
  assert.deepEqual(TraceLocal.ticks(fixture.index, total, breaks), { ticks: want.sort((a, b) => a - b), total });
});

test("without IndexedDB the copy is off and nothing fails", async () => {
  assert.equal(await TraceLocal.open("x"), null);
});

// ---- a small in-memory IndexedDB, enough for TraceLocal ----

function fakeIndexedDB({ quotaFail = false } = {}) {
  const cmp = (a, b) => {
    if (Array.isArray(a)) {
      for (let i = 0; i < Math.min(a.length, b.length); i++) { const c = cmp(a[i], b[i]); if (c) return c; }
      return a.length - b.length;
    }
    return a < b ? -1 : a > b ? 1 : 0;
  };
  class Range { constructor(lo, hi) { this.lo = lo; this.hi = hi; } has(k) { return cmp(k, this.lo) >= 0 && cmp(k, this.hi) <= 0; } }
  global.IDBKeyRange = { bound: (lo, hi) => new Range(lo, hi) };
  const data = {};
  const later = (fn) => setTimeout(fn, 0);
  const db = {
    objectStoreNames: { contains: (n) => n in data },
    createObjectStore(name, { keyPath }) { data[name] = { keyPath, rows: new Map() }; },
    close() {},
    transaction(names, mode) {
      const t = { oncomplete: null, onerror: null, onabort: null, pending: 0 };
      const done = () => later(() => { if (--t.pending === 0) t.oncomplete?.(); });
      const request = (fn) => {
        t.pending++;
        const req = {};
        later(() => {
          try { req.result = fn(); req.onsuccess?.(); done(); } catch (error) { t.error = error; t.onerror?.(); }
        });
        return req;
      };
      t.pending++; done(); // an empty transaction still completes
      t.objectStore = (name) => {
        const store = data[name];
        const keyOf = (v) => (Array.isArray(store.keyPath) ? store.keyPath.map((k) => v[k]) : v[store.keyPath]);
        const id = (k) => JSON.stringify(k);
        const matches = (q) => [...store.rows.values()].filter((row) => (q instanceof Range ? q.has(keyOf(row)) : id(keyOf(row)) === id(q)));
        return {
          get: (k) => request(() => store.rows.get(id(k))),
          getAll: () => request(() => [...store.rows.values()]),
          count: (q) => request(() => matches(q).length),
          put: (v) => request(() => {
            if (mode !== "readwrite") throw new Error("readonly");
            if (quotaFail && name === "chunks") throw Object.assign(new Error("quota"), { name: "QuotaExceededError" });
            store.rows.set(id(keyOf(v)), v);
          }),
          delete: (q) => request(() => { for (const row of matches(q)) store.rows.delete(id(keyOf(row))); }),
        };
      };
      return t;
    },
  };
  return {
    data,
    indexedDB: {
      open() {
        const req = { result: db };
        later(() => { if (!data.copies) req.onupgradeneeded?.(); req.onsuccess?.(); });
        return req;
      },
    },
  };
}

// A whole session served from gzip chunks, the way the server serves them.
function fakeServer(view) {
  const gz = fixture.chunks.map((c) => zlib.gzipSync(Buffer.from(JSON.stringify(c))));
  const index = fixture.index.map((c, n) => ({ ...c, bytes: gz[n].length, sha: nodeCrypto.createHash("sha256").update(JSON.stringify(fixture.chunks[n])).digest("hex") }));
  const calls = [];
  const fetch = async (url, init = {}) => {
    calls.push(`${init.method || "GET"} ${url}`);
    const chunk = /\/c\/(\d+)/.exec(url);
    if (chunk) {
      const bytes = gz[Number(chunk[1])];
      return { status: 200, ok: true, arrayBuffer: async () => bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.length) };
    }
    if (/\/seek$|\/ticks$|\/history$/.test(url)) return { status: 200, ok: true, json: async () => ({ index: 0, status: "found", ticks: [], entries: [] }) };
    if (url.includes("wait=1")) await new Promise((r) => setTimeout(r, 5)); // a long poll
    return { status: 200, ok: true, json: async () => ({ ...view, chunks: index.length, index, depth: [] }) };
  };
  return { fetch, calls };
}

// each test gets its own module (it keeps its database open)
function freshLocal() {
  delete require.cache[require.resolve("./trace-local.js")];
  return require("./trace-local.js");
}

async function until(check, what) {
  for (let i = 0; i < 400; i++) {
    if (await check()) return;
    await new Promise((r) => setTimeout(r, 5));
  }
  assert.fail(`timed out waiting for ${what}`);
}

function withGlobals(globals, fn) {
  const saved = Object.fromEntries(Object.keys(globals).map((k) => [k, global[k]]));
  Object.assign(global, globals);
  return fn().finally(() => {
    for (const [k, v] of Object.entries(saved)) {
      if (v === undefined) delete global[k];
      else global[k] = v;
    }
    delete global.IDBKeyRange;
  });
}

test("a finished recording is copied whole, then debugged from the copy and deleted on the server", async () => {
  const idb = fakeIndexedDB();
  const server = fakeServer({ id: "s1", state: "completed", total, sync: "ok" });
  await withGlobals({ indexedDB: idb.indexedDB, fetch: server.fetch, TraceLocal: freshLocal() }, async () => {
    const session = TraceWindow.open({ id: "s1", state: "completed", total });
    await until(() => session.local, "the copy");
    assert.equal(idb.data.chunks.rows.size, chunks.length);
    assert.ok(server.calls.includes("DELETE /api/trace/s/s1"), "server copy deleted");

    const before = server.calls.length;
    const frame = await session.ensure(40);
    assert.deepEqual(JSON.parse(JSON.stringify(frame)), JSON.parse(JSON.stringify(fixture.frames[40])));
    for (const { req, resp } of fixture.seeks.slice(0, 40)) assert.deepEqual(await session.seek(req), resp);
    const h = fixture.histories.find((x) => x.entries.length > 1);
    assert.deepEqual(await session.history(h.index, h.name), { entries: h.entries, partial: h.partial });
    assert.equal(server.calls.length, before, "nothing more asked of the server");

    session.close();
    await until(() => idb.data.copies.rows.size === 0, "the copy dropped on close");
    assert.equal(idb.data.chunks.rows.size, 0);
  });
});

test("while the run is still checked against the scored run, the server copy stays", async () => {
  const idb = fakeIndexedDB();
  const server = fakeServer({ id: "s2", state: "completed", total, sync: "pending" });
  await withGlobals({ indexedDB: idb.indexedDB, fetch: server.fetch, TraceLocal: freshLocal() }, async () => {
    const session = TraceWindow.open({ id: "s2", state: "completed", total });
    await session.ensure(0);
    await new Promise((r) => setTimeout(r, 60));
    assert.equal(session.local, false);
    assert.ok(!server.calls.includes("DELETE /api/trace/s/s2"));
    assert.ok(idb.data.chunks.rows.size >= 1, "chunks it loaded are kept compressed");
    session.close();
  });
});

test("when storage fails the debugger stays on the server", async () => {
  const idb = fakeIndexedDB({ quotaFail: true });
  const server = fakeServer({ id: "s3", state: "completed", total, sync: "ok" });
  await withGlobals({ indexedDB: idb.indexedDB, fetch: server.fetch, TraceLocal: freshLocal() }, async () => {
    const session = TraceWindow.open({ id: "s3", state: "completed", total });
    const frame = await session.ensure(50);
    assert.equal(frame.line, fixture.frames[50].line);
    await new Promise((r) => setTimeout(r, 60));
    assert.equal(session.local, false);
    assert.ok(!server.calls.includes("DELETE /api/trace/s/s3"));
    await session.seek({ from: 0, kind: "into" });
    assert.ok(server.calls.some((c) => c.endsWith("/seek")), "seek asked of the server");
    session.close();
  });
});
