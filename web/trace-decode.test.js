"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const TraceDecode = require("./trace-decode.js");
const TraceWindow = require("./trace-window.js");
const Debugger = require("./debugger.js");

// Recorded by the Go server (TestTraceWriteBrowserFixture): a program with
// recursion and a goroutine, cut into small chunks.
const fixture = JSON.parse(fs.readFileSync(path.join(__dirname, "../cmd/orbital/testdata/trace-fixture.json"), "utf8"));
const chunks = fixture.chunks.map((chunk) => TraceDecode.decodeChunk(chunk));
const frames = chunks.flatMap((chunk) => chunk.frames);

const plain = (value) => JSON.parse(JSON.stringify(value));
const viewPlain = (view) => ({ ...view, visited: [...view.visited].sort((a, b) => a - b) });

test("browser decodes the server's chunks into the recorded steps", () => {
  assert.ok(chunks.length > 1);
  assert.ok(new Set(frames.map((f) => f.goroutine)).size > 1, "fixture covers a goroutine");
  assert.deepEqual(plain(frames), plain(fixture.frames));
});

test("each chunk's checkpoint rebuilds the same state as replaying from the start", () => {
  const state = TraceDecode.emptyState();
  let index = 0;
  for (const chunk of chunks) {
    for (let offset = 0; offset < chunk.count; offset++, index++) {
      const fromStart = TraceDecode.query(state, frames[index], index);
      const { view } = TraceDecode.stateAt(chunk, offset, null);
      assert.deepEqual(viewPlain(view), viewPlain(fromStart), `step ${index}`);
      TraceDecode.apply(state, frames[index], index);
    }
  }
});

test("stepping forward reuses the replay cache and stays exact", () => {
  const chunk = chunks[1];
  let cache = null;
  for (let offset = 0; offset < chunk.count; offset++) {
    const { entry, view } = TraceDecode.stateAt(chunk, offset, cache);
    cache = entry;
    assert.deepEqual(viewPlain(view), viewPlain(TraceDecode.stateAt(chunk, offset, null).view));
  }
});

// The remote debugger must show what the inline one shows for the same steps.
function fakeDOM() {
  const make = () => ({
    hidden: false, textContent: "", innerHTML: "", value: "0", max: "0", disabled: false, title: "", dataset: {},
    classList: { toggle() {}, add() {}, remove() {}, contains: () => false },
    setAttribute() {}, querySelectorAll: () => [], onclick: null, oninput: null,
  });
  const ids = ["debugger-toolbar", "debugger-controls", "debugger-status", "debugger-counter", "debugger-slider", "debugger-panel",
    "debugger-variables", "debugger-stack", "debugger-output", "debugger-order", "debugger-collapse", "debugger-where-text"];
  const els = Object.fromEntries(ids.map((id) => [`#${id}`, make()]));
  global.document = { documentElement: { lang: "en" }, querySelector: (s) => els[s] || null, querySelectorAll: () => [], addEventListener() {}, removeEventListener() {} };
  global.matchMedia = () => ({ matches: false });
  return els;
}

test("checkpoint state matches the inline debugger's stack, lines and values", () => {
  const els = fakeDOM();
  Debugger.bind({ renderEditor() {}, getFile: () => "main.go", getBreakpoints: () => [] });
  Debugger.startWith("fixture", { available: true, frames: plain(frames), stdout: "" }, {});
  let index = 0;
  for (const chunk of chunks) {
    for (let offset = 0; offset < chunk.count; offset++, index++) {
      els["#debugger-slider"].value = String(index);
      els["#debugger-slider"].oninput();
      const legacy = Debugger.editorState("main.go");
      const { view } = TraceDecode.stateAt(chunk, offset, null);
      const stack = Debugger.callStackAt(frames, index).map(({ func, line, index: at }) => ({ func, line, at }));
      assert.deepEqual(view.stack.map(({ func, line, index: at }) => ({ func, line, at })), stack, `stack at ${index}`);
      if (!legacy.active) continue;
      assert.equal(view.previousLine, legacy.previousLine, `previous line at ${index}`);
      assert.deepEqual([...view.visited].sort(), [...legacy.visited].sort(), `visited at ${index}`);
      assert.deepEqual(plain(view.inlineValuesByLine), plain(legacy.inlineValuesByLine), `inline values at ${index}`);
      for (const name of legacy.changed) assert.ok(view.changed.includes(name), `changed ${name} at ${index}`);
    }
  }
  Debugger.clear();
});

test("memory budget is 70% of 1% of device memory, 16MB when unknown", () => {
  assert.equal(TraceWindow.budgetBytes({ deviceMemory: 8 }), Math.floor(8 * 1024 * 1024 * 1024 * 0.01 * 0.7));
  assert.equal(TraceWindow.budgetBytes({}), Math.floor(16 * 1024 * 1024 * 0.7));
});

test("a session's total and state follow the server while it records", async () => {
  const pages = [
    { state: "recording", total: 1000, index: [{ i: 0, start: 0, n: 1000, raw: 10, sha: "" }], depth: [] },
    { state: "completed", total: 2500, index: [{ i: 1, start: 1000, n: 1500, raw: 10, sha: "" }], depth: [] },
  ];
  const realFetch = global.fetch;
  global.fetch = async () => ({ status: 200, ok: true, json: async () => pages.shift() || { state: "completed", total: 2500, index: [], depth: [] } });
  try {
    let updates = 0;
    const session = TraceWindow.open({ id: "x", state: "recording", total: 0 }, { onUpdate: () => updates++ });
    for (let i = 0; i < 20 && session.recording; i++) await new Promise((r) => setTimeout(r, 5));
    assert.equal(session.total, 2500);
    assert.equal(session.recording, false);
    assert.equal(session.final, true);
    assert.ok(updates >= 2);
    session.close();
  } finally {
    global.fetch = realFetch;
  }
});
