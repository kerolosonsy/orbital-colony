"use strict";

const assert = require("node:assert/strict");
const test = require("node:test");
const { runRoute, goSource } = require("./demo");

const firstSignal = { Width: 6, Height: 3, Optimal: 3, Start: { X: 0, Y: 0 }, Beacon: { X: 3, Y: 0 } };

test("three East calls reach the beacon using the shortest route", () => {
  assert.deepEqual(runRoute(firstSignal, ["East", "East", "East"]),
    { X: 3, Y: 0, blocked: 0, success: true, optimal: true });
});

test("a run is judged at its final position, even if it visits the target", () => {
  assert.equal(runRoute(firstSignal, ["East", "East", "East", "West"]).success, false);
});

test("north increases Y and moves outside the grid leave the drone in place", () => {
  assert.deepEqual(runRoute(firstSignal, ["West", "North", "East"]),
    { X: 1, Y: 1, blocked: 1, success: false, optimal: false });
});

test("the code preview keeps each direction in program order", () => {
  assert.match(goSource(["East", "North"]), /colony\.Move\(colony\.East\)\n    colony\.Move\(colony\.North\)/);
});

test("lesson controls keep the Go preview, drone and language in sync", () => {
  const fs = require("node:fs");
  const path = require("node:path");
  const vm = require("node:vm");
  const { TestElement } = require("../../../web/sandbox/harness");
  const html = fs.readFileSync(path.join(__dirname, "index.html"), "utf8");
  class DemoElement extends TestElement {
    addEventListener(event, callback) {
      assert.equal(event, "click");
      this.onclick = callback;
    }
  }
  const nodes = Object.fromEntries(Array.from(html.matchAll(/<(\w+)[^>]*\bid="([^"]+)"/g),
    ([, tag, id]) => [id, new DemoElement(tag)]));
  const moves = Array.from(html.matchAll(/<button[^>]*\bdata-move="([^"]+)"/g), ([, direction]) => {
    const button = new DemoElement("button");
    button.dataset.move = direction;
    return button;
  });
  const document = {
    documentElement: new DemoElement("html"),
    createElement: (tag) => new DemoElement(tag),
    getElementById: (id) => nodes[id],
    querySelectorAll(selector) {
      assert.equal(selector, "[data-move]");
      return moves;
    },
  };
  const mission = {
    ...firstSignal,
    English: { Title: "First Signal", Goal: "Reach the beacon." },
    Arabic: { Title: "أول إشارة", Goal: "وصّل للمنارة." },
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, "demo.js"), "utf8"), { mission, document });

  const preview = () => Array.from(nodes.source.textContent.matchAll(/colony\.Move\(colony\.(\w+)\)/g),
    ([, direction]) => direction);
  const droneCell = () => nodes.map.children.findIndex((cell) => cell.querySelector(".drone"));
  const cellAt = (x, y) => (mission.Height - 1 - y) * mission.Width + x;

  assert.deepEqual(preview(), ["East"]);
  assert.equal(droneCell(), cellAt(0, 0));
  moves.find((button) => button.dataset.move === "North").click();
  assert.deepEqual(preview(), ["East", "North"]);
  nodes.run.click();
  assert.equal(droneCell(), cellAt(1, 1));
  assert.match(nodes.status.textContent, /Drone \(1, 1\)/);

  nodes.undo.click();
  assert.deepEqual(preview(), ["East"]);
  assert.equal(droneCell(), cellAt(0, 0));
  nodes.run.click();
  nodes.language.click();
  assert.equal(document.documentElement.lang, "ar");
  assert.equal(document.documentElement.dir, "rtl");
  assert.equal(nodes["mission-title"].textContent, mission.Arabic.Title);
  assert.match(nodes.status.textContent, /الدرون \(1، 0\)/);
  assert.equal(droneCell(), cellAt(1, 0));

  nodes.undo.click();
  assert.deepEqual(preview(), []);
  assert.equal(nodes.run.disabled, true);
  nodes.reset.click();
  assert.deepEqual(preview(), ["East"]);
  assert.equal(nodes.run.disabled, false);
  assert.equal(droneCell(), cellAt(0, 0));
  assert.equal(document.documentElement.dir, "rtl");
});
