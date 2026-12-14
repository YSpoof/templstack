// A handler that calls e.PreventDefault() (add-conditional-prevent): the
// generator writes the option active, which keeps its listener from being
// passive and hands the handler the live event's preventDefault.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { listenerOptions } from "./fakeDomExtra.mjs";

const marker = (kind, field, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${field} ${JSON.stringify(payload)}` });

// a0.0 prevents Enter while the list is open and counts every key.
const table = {
  a0: [
    [(open, n) => (e) => { if ((open.get() && (e.key() === "Enter"))) { e.preventDefault(); } n.set($.add(n.get(), 1n)); }, "ss"],
  ],
};
const open = [0, "b", true];
const count = [1, "i", "0"];

const event = (fields = {}) => ({
  ...fields,
  preventDefault() {
    this.defaultPrevented = true;
  },
});

// Scenario "Enter chooses while the list is open".
test("the default is prevented only when the handler calls PreventDefault", () => {
  const input = h("input", marker("e", "keydown/active", "a0.0", [open, count]));
  const { signals } = start(makeDocument(input), table);
  assert.equal(input.dispatch("keydown", event({ key: "Enter" })).defaultPrevented, true);
  assert.equal(input.dispatch("keydown", event({ key: "a" })).defaultPrevented, undefined);
  signals.get("0").set(false);
  assert.equal(input.dispatch("keydown", event({ key: "Enter" })).defaultPrevented, undefined, "closed: the form submits");
  assert.equal(signals.get("1").get(), 3n);
});

test("active makes the listener not passive, with the other options", () => {
  const el = h("div", marker("w", "wheel/active", "a0.0", [open, count]));
  const doc = makeDocument(el, h("p", marker("e", "keydown/stop,capture,active,keys:enter", "a0.0", [open, count])));
  const view = withWindow(doc);
  start(doc, table);
  assert.deepEqual(listenerOptions.get(view).get("wheel"), [{ capture: false, passive: false }]);
  assert.deepEqual(listenerOptions.get(doc.querySelector("p")).get("keydown"), [{ capture: true, passive: false }]);
});

test("a handler without active is registered as before and gets no preventDefault", () => {
  const seen = [];
  const reads = { a1: [[() => (e) => { seen.push(typeof e.preventDefault); }, ""]] };
  const el = h("div", marker("e", "wheel", "a1.0", []));
  const p = h("p", marker("e", "keydown/keys:enter", "a1.0", []));
  start(makeDocument(el, p), reads);
  assert.deepEqual(listenerOptions.get(el).get("wheel"), [{ capture: false }]);
  assert.deepEqual(listenerOptions.get(p).get("keydown"), [{ capture: false }]);
  el.dispatch("wheel", event());
  assert.deepEqual(seen, ["undefined"]);
});

// The generator refuses these; a marker that holds one binds nothing.
test("active with prevent, passive, outside or a delay binds nothing", (t) => {
  const errors = captureErrors(t);
  for (const field of ["keydown/prevent,active", "wheel/passive,active", "click/active,outside", "input/active,debounce:300", "scroll/active,throttle:300"]) {
    const el = h("p", marker("e", field, "a0.0", [open, count]));
    start(makeDocument(el), table);
    assert.equal(el.listenerCount(field.split("/")[0]), 0, field);
  }
  assert.equal(errors.length, 5);
});
