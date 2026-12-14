// Triggers (add-triggers): visible, size and interval, from the marker kind
// t, each owned by its element's part of the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { IntersectionObserver, ResizeObserver, install, intersect, observedWith, observing, resize } from "./fakeObservers.mjs";

const marker = (field, ref, payload) => ({ [`data-ts-${ref}`]: `t ${field} ${JSON.stringify(payload)}` });

// gate holds the interval handler c1.2 until a test resolves it.
let gate = Promise.withResolvers();
const table = {
  c1: [
    [(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],
    [(w, h) => (width, height) => { w.set(width); h.set(height); }, ["si", "si"]],
    [(n) => async () => { n.set($.add(n.get(), 1n)); await gate.promise; }, ["si"]],
  ],
};
const count = [0, "i", "0"];
const width = [1, "i", "0"];
const height = [2, "i", "0"];

// Scenario "Scrolled into view".
test("visible runs on each entering, the first report included", (t) => {
  install(t);
  const el = h("div", marker("visible", "c1.0", [count]));
  const { signals } = start(makeDocument(el), table);
  assert.equal(observing(IntersectionObserver, el), 1);
  intersect(el, true);
  intersect(el, true);
  intersect(el, false);
  intersect(el, true);
  assert.equal(signals.get("0").get(), 2n);
});

test("visible with once runs the first time and stops observing", (t) => {
  install(t);
  const el = h("div", marker("visible/once", "c1.0", [count]));
  const { signals } = start(makeDocument(el), table);
  intersect(el, false);
  assert.equal(signals.get("0").get(), 0n);
  intersect(el, true);
  assert.equal(observing(IntersectionObserver, el), 0);
  intersect(el, false);
  intersect(el, true);
  assert.equal(signals.get("0").get(), 1n);
});

// Scenario "First size and a change".
test("size runs with the first size and each change of the whole pixels", (t) => {
  install(t);
  const el = h("div", { ...marker("size", "c1.1", [width, height]), ...marker("size", "c1.0", [count]) });
  const { signals } = start(makeDocument(el), table);
  resize(el, 200, 50);
  assert.deepEqual([signals.get("1").get(), signals.get("2").get()], [200n, 50n]);
  resize(el, 200.2, 50);
  assert.equal(signals.get("0").get(), 1n, "the same whole pixels");
  resize(el, 300, 50);
  assert.deepEqual([signals.get("1").get(), signals.get("2").get(), signals.get("0").get()], [300n, 50n, 2n]);
});

test("size observes the border box and applies debounce", (t) => {
  install(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("div", marker("size/debounce:100", "c1.1", [width, height]));
  const { signals } = start(makeDocument(el), table);
  assert.deepEqual(observedWith(ResizeObserver, el), [{ box: "border-box" }]);
  resize(el, 10, 10);
  resize(el, 20, 20);
  t.mock.timers.tick(99);
  assert.equal(signals.get("1").get(), 0n);
  t.mock.timers.tick(1);
  assert.deepEqual([signals.get("1").get(), signals.get("2").get()], [20n, 20n]);
});

// Scenario "Hidden document".
test("interval runs every period, never while hidden, and at once when shown after it came due", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const el = h("p", marker("interval/every:1000", "c1.0", [count]));
  const doc = makeDocument(el);
  const { signals } = start(doc, table);
  t.mock.timers.tick(999);
  assert.equal(signals.get("0").get(), 0n);
  t.mock.timers.tick(1);
  await settle();
  assert.equal(signals.get("0").get(), 1n);
  doc.fakeVisibility = "hidden";
  doc.dispatch("visibilitychange");
  t.mock.timers.tick(5000);
  await settle();
  assert.equal(signals.get("0").get(), 1n, "nothing while hidden");
  doc.fakeVisibility = "visible";
  doc.dispatch("visibilitychange");
  t.mock.timers.tick(0);
  await settle();
  assert.equal(signals.get("0").get(), 2n, "the run that came due");
  t.mock.timers.tick(999);
  await settle();
  assert.equal(signals.get("0").get(), 2n);
  t.mock.timers.tick(1);
  await settle();
  assert.equal(signals.get("0").get(), 3n);
});

// Scenario "Slow handler".
test("interval waits for an awaiting run before it counts the next period", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  gate = Promise.withResolvers();
  const el = h("p", marker("interval/every:100", "c1.2", [count]));
  const { signals } = start(makeDocument(el), table);
  t.mock.timers.tick(100);
  await settle();
  t.mock.timers.tick(1000);
  await settle();
  assert.equal(signals.get("0").get(), 1n, "no second run while the first awaits");
  gate.resolve();
  await settle();
  t.mock.timers.tick(99);
  await settle();
  assert.equal(signals.get("0").get(), 1n);
  t.mock.timers.tick(1);
  await settle();
  assert.equal(signals.get("0").get(), 2n);
});

// A run that never settles would stop the interval silently: after 30
// seconds the console says so, as for effects.
test("an interval whose run has not finished after 30 seconds is reported once", async (t) => {
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  gate = Promise.withResolvers();
  const el = h("p", marker("interval/every:100", "c1.2", [count]));
  start(makeDocument(el), table);
  t.mock.timers.tick(100);
  await settle();
  t.mock.timers.tick(29_999);
  assert.equal(errors.length, 0);
  t.mock.timers.tick(1);
  assert.deepEqual(errors, [["templstack: interval c1.2: its handler has not finished after 30 seconds; the interval stays paused until it does"]]);
  gate.resolve();
  await settle();
  t.mock.timers.tick(60_000);
  await settle();
  assert.equal(errors.length, 1, "a run that finishes in time says nothing");
});

// Scenario "Navigation in place".
test("a released part stops its triggers", async (t) => {
  install(t);
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const seen = h("div", marker("visible", "c1.0", [count]));
  const sized = h("div", marker("size", "c1.0", [count]));
  const ticking = h("p", marker("interval/every:100", "c1.0", [count]));
  const doc = makeDocument(seen, sized, ticking);
  const page = start(doc, table);
  page.dispose();
  assert.equal(observing(IntersectionObserver, seen) + observing(ResizeObserver, sized), 0);
  assert.equal(doc.listenerCount("visibilitychange"), 0);
  intersect(seen, true);
  resize(sized, 5, 5);
  t.mock.timers.tick(1000);
  await settle();
  assert.equal(page.signals.get("0").get(), 0n);
});

test("malformed triggers, and a browser without the observer, bind nothing and are reported", (t) => {
  const errors = captureErrors(t);
  const el = h("div", marker("visible", "c1.0", [count]));
  start(makeDocument(el), table);
  assert.match(String(errors[0][1]), /no IntersectionObserver/);
  install(t);
  for (const field of ["visible/prevent", "hidden", "interval", "interval/every:50", "size/once", "visible/once,once"]) {
    const bad = h("div", marker(field, "c1.0", [count]));
    start(makeDocument(bad), table);
    assert.equal(observing(IntersectionObserver, bad) + observing(ResizeObserver, bad), 0, field);
  }
  assert.equal(errors.length, 7);
  for (const [message] of errors) assert.match(String(message), /binding c1\.0 skipped/);
});

test("a trigger marker without the page's token binds nothing", (t) => {
  install(t);
  const el = h("div", { "data-ts-c1.0": `t visible ${JSON.stringify([count])}` });
  start(makeDocument(el), table, { token: "OTHERTOKEN" });
  assert.equal(observing(IntersectionObserver, el), 0);
});

test("an interval released while its run awaits runs no more after the run settles", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  gate = Promise.withResolvers();
  const el = h("p", marker("interval/every:100", "c1.2", [count]));
  const page = start(makeDocument(el), table);
  t.mock.timers.tick(100);
  await settle();
  page.dispose();
  gate.resolve();
  await settle();
  t.mock.timers.tick(10_000);
  await settle();
  assert.equal(page.signals.get("0").get(), 1n);
});

// A shard rendered again binds its new content anew, kept elements too: a
// visible trigger observes again (with once, it may run once more) and a
// size trigger reports the size again.
test("visible with once and size run again for a kept element of a shard rendered again", async (t) => {
  install(t);
  const content = () => [h("div", marker("visible/once", "c1.0", [["1:0", "i", "0"]])), h("p", marker("size", "c1.0", [["1:1", "i", "0"]]))];
  const fakeRequests = fakeFetch(() => [200, "text/html; charset=utf-8", "<p>new</p>"]);
  const { fetch } = fakeRequests;
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), ...content(), comment("/ts#"));
  doc.fragments.set("<p>new</p>", content);
  const owner = start(doc, table, { fetch });
  const box = doc.querySelector("div");
  const sized = doc.querySelector("p");
  intersect(box, true);
  resize(sized, 10, 10);
  const { requests } = fakeRequests;
  owner.signals.get("0").set("again");
  await settle();
  await settle();
  assert.equal(requests.length, 1, "rendered again");
  assert.equal(doc.querySelector("div"), box, "the element is kept");
  assert.equal(doc.querySelector("p"), sized, "the element is kept");
  assert.equal(observing(IntersectionObserver, box), 1);
  assert.equal(observing(ResizeObserver, sized), 1);
  intersect(box, true);
  resize(sized, 10, 10);
  assert.equal(owner.signals.get('"1:0"').get(), 1n, "visible ran again, once");
  assert.equal(owner.signals.get('"1:1"').get(), 1n, "size reported again");
});
