// Handler options (add-handler-options): the event field EVENT/OPTIONS of a
// handler marker, applied when the event fires.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { settle } from "./taskEnd.mjs";
import { comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { listenerOptions } from "./fakeDomExtra.mjs";

const marker = (kind, field, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${field} ${JSON.stringify(payload)}` });

// a0.0 counts, a0.1 keeps the value the handler sees.
const table = {
  a0: [
    [(n) => () => { n.set($.add(n.get(), 1n)); }, "s"],
    [(last) => (e) => { last.set(e.value()); }, "s"],
  ],
};
const count = [0, "i", "0"];
const last = [1, "t", ""];

// event builds the fields of a dispatched event that records preventDefault
// and stopPropagation.
const event = (fields = {}) => ({
  ...fields,
  preventDefault() {
    this.defaultPrevented = true;
  },
  stopPropagation() {
    this.stopped = true;
  },
});

// Scenario "Prevent only for the filtered key".
test("keys filter first, and prevent acts only for an event that passes", () => {
  const input = h("input", marker("e", "keydown/prevent,keys:enter", "a0.0", [count]));
  const { signals } = start(makeDocument(input), table);
  const a = input.dispatch("keydown", event({ key: "a" }));
  const enter = input.dispatch("keydown", event({ key: "Enter" }));
  const shifted = input.dispatch("keydown", event({ key: "Enter", shiftKey: true }));
  assert.equal(a.defaultPrevented, undefined);
  assert.equal(enter.defaultPrevented, true);
  assert.equal(shifted.defaultPrevented, undefined, "a modifier not listed");
  assert.equal(signals.get("0").get(), 1n);
});

test("keys need exactly the listed modifiers and match a letter in either case", () => {
  const input = h("input", marker("e", "keydown/keys:ctrl+shift+s", "a0.0", [count]));
  const { signals } = start(makeDocument(input), table);
  input.dispatch("keydown", event({ key: "S", ctrlKey: true, shiftKey: true }));
  input.dispatch("keydown", event({ key: "s", ctrlKey: true }));
  input.dispatch("keydown", event({ key: "S", ctrlKey: true, shiftKey: true, altKey: true }));
  assert.equal(signals.get("0").get(), 1n);
});

test("space and named keys match KeyboardEvent.key", () => {
  const space = h("input", marker("e", "keyup/keys:space", "a0.0", [count]));
  const pageUp = h("input", marker("e", "keyup/keys:pageup", "a0.0", [count]));
  const { signals } = start(makeDocument(space, pageUp), table);
  space.dispatch("keyup", event({ key: " " }));
  space.dispatch("keyup", event({ key: "Space" }));
  pageUp.dispatch("keyup", event({ key: "PageUp" }));
  assert.equal(signals.get("0").get(), 2n);
});

// The Enter that confirms an input method's composition is not a key of the
// page: it neither runs the handler nor is prevented.
test("keys do not match while an input method is composing", () => {
  const input = h("input", marker("e", "keydown/prevent,keys:enter", "a0.0", [count]));
  const { signals } = start(makeDocument(input), table);
  const composing = input.dispatch("keydown", event({ key: "Enter", isComposing: true }));
  assert.equal(composing.defaultPrevented, undefined);
  assert.equal(signals.get("0").get(), 0n);
  input.dispatch("keydown", event({ key: "Enter" }));
  assert.equal(signals.get("0").get(), 1n);
});

test("stop stops the propagation", () => {
  const el = h("button", marker("e", "click/stop", "a0.0", [count]));
  start(makeDocument(el), table);
  assert.equal(el.dispatch("click", event()).stopped, true);
});

// Scenario "Once".
test("once runs one time and removes the listener", () => {
  const el = h("button", marker("e", "keydown/once,keys:enter", "a0.0", [count]));
  const { signals } = start(makeDocument(el), table);
  el.dispatch("keydown", event({ key: "a" }));
  assert.equal(el.listenerCount("keydown"), 1, "an event that fails the filters keeps it");
  el.dispatch("keydown", event({ key: "Enter" }));
  el.dispatch("keydown", event({ key: "Enter" }));
  assert.equal(signals.get("0").get(), 1n);
  assert.equal(el.listenerCount("keydown"), 0);
});

// Scenario "Self".
test("self runs only for an event at the element itself", () => {
  const child = h("div");
  const backdrop = h("div", marker("e", "click/self", "a0.0", [count]), child);
  const { signals } = start(makeDocument(backdrop), table);
  backdrop.dispatch("click", event({ target: child }));
  assert.equal(signals.get("0").get(), 0n);
  backdrop.dispatch("click", event());
  assert.equal(signals.get("0").get(), 1n);
});

test("capture and passive are options of the listener; passive is left out unless set", () => {
  const el = h("div", marker("e", "wheel/capture,passive", "a0.0", [count]));
  const doc = makeDocument(el, h("p", marker("d", "wheel", "a0.0", [count])));
  start(doc, table);
  assert.deepEqual(listenerOptions.get(el).get("wheel"), [{ capture: true, passive: true }]);
  assert.deepEqual(listenerOptions.get(doc).get("wheel"), [{ capture: false }]);
});

// Browsers make wheel and touch listeners of the window, the document and
// the body passive by default, where preventDefault does nothing: prevent
// asks for a listener that is not.
test("prevent makes the listener not passive", () => {
  const el = h("div", marker("w", "wheel/prevent", "a0.0", [count]));
  const doc = makeDocument(el, h("p", marker("e", "touchmove/prevent,capture", "a0.0", [count])));
  const view = withWindow(doc);
  start(doc, table);
  assert.deepEqual(listenerOptions.get(view).get("wheel"), [{ capture: false, passive: false }]);
  assert.deepEqual(listenerOptions.get(doc.querySelector("p")).get("touchmove"), [{ capture: true, passive: false }]);
});

// Scenarios "Click elsewhere" and "Hidden menu".
test("outside listens on the document in the capture phase for events outside the element", () => {
  const item = h("li");
  const menu = h("ul", marker("e", "click/outside", "a0.0", [count]), item);
  const elsewhere = h("p");
  const doc = makeDocument(menu, elsewhere);
  const { signals } = start(doc, table);
  assert.equal(menu.listenerCount("click"), 0);
  assert.deepEqual(listenerOptions.get(doc).get("click"), [{ capture: true }, { capture: true }], "the drag's bookkeeping, here without a window, and the handler");
  doc.dispatch("click", event({ target: item }));
  doc.dispatch("click", event({ target: menu }));
  assert.equal(signals.get("0").get(), 0n);
  doc.dispatch("click", event({ target: elsewhere }));
  assert.equal(signals.get("0").get(), 1n);
  menu.setAttribute("hidden", "");
  doc.dispatch("click", event({ target: elsewhere }));
  assert.equal(signals.get("0").get(), 1n, "hidden");
  menu.removeAttribute("hidden");
  doc.removeChild(menu);
  doc.dispatch("click", event({ target: elsewhere }));
  assert.equal(signals.get("0").get(), 1n, "not in the document");
});

// A text selection dragged from a field in a dropdown to outside it ends
// in a click outside: a click whose pointerdown was inside is not outside.
test("outside skips a click that began inside the element", () => {
  const field = h("input");
  const menu = h("div", marker("e", "click/outside", "a0.0", [count]), field);
  const elsewhere = h("p");
  const doc = makeDocument(menu, elsewhere);
  const { signals } = start(doc, table);
  doc.dispatch("pointerdown", event({ target: field }));
  doc.dispatch("click", event({ target: elsewhere }));
  assert.equal(signals.get("0").get(), 0n);
  doc.dispatch("pointerdown", event({ target: elsewhere }));
  doc.dispatch("click", event({ target: elsewhere }));
  assert.equal(signals.get("0").get(), 1n);
});

// Inside a shadow root the event's target is the host: composedPath tells
// that the event came from inside the element.
test("outside counts an event from inside a shadow root as inside", () => {
  const menu = h("div", marker("e", "click/outside", "a0.0", [count]));
  const host = h("span");
  const doc = makeDocument(menu, host);
  const { signals } = start(doc, table);
  doc.dispatch("click", event({ target: host, composedPath: () => [host, menu, doc] }));
  assert.equal(signals.get("0").get(), 0n);
});

test("an element handler reads no other element with outside", () => {
  const input = h("input", { value: "mine", ...marker("e", "click/outside", "a0.1", [last]) });
  const other = h("input", { value: "other" });
  const doc = makeDocument(input, other);
  const { signals } = start(doc, table);
  doc.dispatch("click", event({ target: other }));
  assert.equal(signals.get("1").get(), "mine");
});

// Scenario "Debounce".
test("debounce runs once after the last event, with its snapshot, and prevents at once", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const input = h("input", { value: "", ...marker("e", "input/prevent,debounce:300", "a0.1", [last]) });
  const { signals } = start(makeDocument(input), table);
  for (const [at, value] of [[0, "a"], [100, "ab"], [100, "abc"]]) {
    t.mock.timers.tick(at);
    input.value = value;
    assert.equal(input.dispatch("input", event()).defaultPrevented, true);
  }
  t.mock.timers.tick(299);
  assert.equal(signals.get("1").get(), "");
  t.mock.timers.tick(1);
  assert.equal(signals.get("1").get(), "abc");
});

// Scenario "Throttle".
test("throttle runs at once, then at the end of the period with the latest snapshot", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const input = h("input", { value: "", ...marker("e", "input/throttle:1000", "a0.1", [last]), ...marker("e", "input/throttle:1000", "a0.0", [count]) });
  const { signals } = start(makeDocument(input), table);
  for (const [at, value] of [[0, "a"], [100, "b"], [800, "c"]]) {
    t.mock.timers.tick(at);
    input.value = value;
    input.dispatch("input", event());
  }
  assert.equal(signals.get("1").get(), "a");
  assert.equal(signals.get("0").get(), 1n);
  t.mock.timers.tick(100);
  assert.equal(signals.get("1").get(), "c");
  assert.equal(signals.get("0").get(), 2n);
  t.mock.timers.tick(1000);
  assert.equal(signals.get("0").get(), 2n, "no event in the second period");
});

// Scenario "Released while pending".
test("a pending debounced run is dropped when its part of the page is released", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("button", marker("e", "click/debounce:300", "a0.0", [count]));
  const page = start(makeDocument(el), table);
  el.dispatch("click", event());
  page.dispose();
  t.mock.timers.tick(1000);
  assert.equal(page.signals.get("0").get(), 0n);
});

// Scenario "Unknown option": nothing is bound, the reference is reported.
test("malformed options bind nothing and name the reference", (t) => {
  const errors = captureErrors(t);
  for (const field of ["click/prevent,later", "click/stop,prevent", "click/passive,prevent", "click/", "click/debounce:0", "keydown/keys:Enter"]) {
    const el = h("button", marker("e", field, "a0.0", [count]));
    start(makeDocument(el), table);
    assert.equal(el.listenerCount(field.split("/")[0]), 0, field);
  }
  const view = withWindow(makeDocument());
  const el = h("div", marker("w", "click/outside", "a0.0", [count]));
  const doc = makeDocument(el);
  doc.defaultView = view;
  start(doc, table);
  assert.equal(doc.listenerCount("click") + view.listenerCount("click"), 0);
  assert.equal(errors.length, 7);
  for (const [message] of errors) assert.match(String(message), /binding a0\.0 skipped/);
});

test("a throttle's trailing run is dropped when its part of the page is released", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("button", marker("e", "click/throttle:1000", "a0.0", [count]));
  const page = start(makeDocument(el), table);
  el.dispatch("click", event());
  el.dispatch("click", event());
  assert.equal(page.signals.get("0").get(), 1n);
  page.dispose();
  t.mock.timers.tick(5000);
  assert.equal(page.signals.get("0").get(), 1n);
});

// A kept element of a shard rendered again is bound from its new marker:
// options that changed take effect.
test("a kept element's handler follows changed options across a shard render", async () => {
  const first = h("button", { id: "b", ...marker("e", "click", "a0.0", [["1:0", "i", "0"]]) });
  const again = () => [h("button", { id: "b", ...marker("e", "click/once", "a0.0", [["1:0", "i", "0"]]) })];
  const { fetch } = fakeFetch(() => [200, "text/html; charset=utf-8", "<p>new</p>"]);
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), first, comment("/ts#"));
  doc.fragments.set("<p>new</p>", again);
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("again");
  await settle();
  assert.equal(doc.querySelector("button"), first, "the element is kept");
  const n = owner.signals.get('"1:0"');
  const before = n.get();
  first.dispatch("click", event());
  first.dispatch("click", event());
  assert.equal(n.get(), before + 1n, "once");
  assert.equal(first.listenerCount("click"), 0);
});
