// Application events (add-app-events): events a procedure emits, dispatched
// on the window; rx.Dispatch from a handler; the detail a handler reads; the
// checks of the emit header; the shared table.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { appEventLimits, isAppEvent, parseEmitted } from "../appEvents.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";

// answer is a 200 answer of the int value with the emit header text.
const answer = (value, emitted) => [200, "application/json", JSON.stringify(["i", value]), "", { "X-Templstack-Emit": emitted }];

// The translated forms of `n.Set(p.Call(n.Get()))`, of a window handler
// `msg.Set(e.Detail())`, and of a handler that dispatches.
const table = {
  c: [
    [(n, p) => async () => { n.set((await p.call(n.get()))); }, "sp"],
    [(msg) => (e) => { msg.set(e.detail()); }, "s"],
    [(after, seen) => (e) => { $.dispatch(e, "todo:saved", "7"); after.set(seen.get()); }, "ss"],
    [(d) => (e) => { $.dispatch(e, "todo:saved", d.get()); }, "s"],
  ],
};

// page binds a button that calls procedure p, a window handler of app:toast
// that keeps the detail in msg (signal 1), and returns what a test needs.
const page = (t, entry = "p", options = {}) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, options);
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"], entry]) });
  const toast = h("div", { "data-ts-c.1": `w app:toast ${JSON.stringify([[1, "t", ""]])}` });
  const doc = makeDocument(button, toast);
  const view = withWindow(doc);
  const log = [];
  const owner = start(doc, table, { fetch });
  const { signals } = owner;
  const n = signals.get("0");
  view.addEventListener("app:toast", (e) => log.push([e.type, e.detail, e.bubbles, n.get()]));
  view.addEventListener("cart-changed", (e) => log.push([e.type, e.detail, e.bubbles, n.get()]));
  return { errors, requests, view, log, n, msg: signals.get("1"), click: () => button.dispatch("click"), owner };
};

// Scenarios "Before the handler resumes" and "Toast on the window".
test("emitted events are dispatched on the window before the handler resumes", async (t) => {
  const { errors, requests, log, n, msg, click } = page(t);
  click();
  await settle();
  requests[0].respond(...answer("5", '[["app:toast","saved \\u2713"],["cart-changed",""]]'));
  await settle();
  assert.deepEqual(log, [
    ["app:toast", "saved \u2713", false, 0n],
    ["cart-changed", "", false, 0n],
  ]);
  assert.equal(n.get(), 5n);
  assert.equal(msg.get(), "saved \u2713");
  assert.deepEqual(errors, []);
});

// Scenario "After a redirect". Shown in place, the destination released the
// old page; the fake navigation does so.
test("the events of a redirect answer are dispatched after the destination is shown", async (t) => {
  const followed = [];
  let shown = null;
  $.navigateWith({ go: async (to) => (followed.push(to), shown.dispose()), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, view, click, owner } = page(t);
  shown = owner;
  const seen = [];
  view.addEventListener("app:toast", () => seen.push([...followed]));
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/account", "X-Templstack-Emit": '[["app:toast","welcome"]]' });
  await settle();
  assert.deepEqual(seen, [["/account"]]);
  assert.deepEqual(errors, []);
});

// A destination that loads as a document, a refused route or an aborted
// navigation leaves the page as it is: its handlers must not get the events.
test("the events of a redirect answer that was not shown in place are dropped", async (t) => {
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, log, click } = page(t);
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/elsewhere", "X-Templstack-Emit": '[["app:toast","welcome"]]' });
  await settle();
  assert.deepEqual(followed, ["/elsewhere"]);
  assert.deepEqual(log, []);
  assert.deepEqual(errors, []);
});

// A latest call replaced while its redirect is followed: its answer is
// ignored, its events too, even when the destination is shown in place.
test("a call replaced while its redirect is followed dispatches no event", async (t) => {
  const arrived = Promise.withResolvers();
  let shown = null;
  $.navigateWith({ go: async () => (await arrived.promise, shown.dispose()), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, log, click, owner } = page(t, ["p", "latest"]);
  shown = owner;
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/next", "X-Templstack-Emit": '[["app:toast","old"]]' });
  await settle();
  click();
  await settle();
  arrived.resolve();
  await settle();
  assert.deepEqual(log, []);
  assert.deepEqual(errors, []);
});

// A page without a window (a document of DOMParser) cannot dispatch the
// events: they are reported once and skipped, and the result is delivered.
test("events of a page without a window are reported and the result delivered", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const failedText = h("span", {}, [comment(`ts$ c.4 ${JSON.stringify(["p"])}`), comment("/ts$")]);
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"], "p"]) });
  const { signals } = start(makeDocument(button, failedText), { c: [...table.c, [(p) => p.failed(), "p"]] }, { fetch });
  button.dispatch("click");
  await settle();
  requests[0].respond(...answer("4", '[["app:toast","x"]]'));
  await settle();
  assert.equal(signals.get("0").get(), 4n);
  assert.equal(failedText.textContent, "");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /no window/);
});

// Scenario "Failed call".
test("a failed answer dispatches no event", async (t) => {
  const { requests, log, click } = page(t);
  click();
  await settle();
  requests[0].respond(500, "text/plain", "boom", "", { "X-Templstack-Emit": '[["app:toast","x"]]' });
  await settle();
  assert.deepEqual(log, []);
});

// The answer of a replaced call is ignored, its events too.
test("a replaced call dispatches no event", async (t) => {
  const { errors, requests, log, click } = page(t, ["p", "latest"], { ignoreAbort: true });
  click();
  await settle();
  click();
  await settle();
  requests[0].respond(...answer("1", '[["app:toast","old"]]'));
  requests[1].respond(...answer("2", '[["app:toast","new"]]'));
  await settle();
  assert.deepEqual(log, [["app:toast", "new", false, 0n]]);
  assert.deepEqual(errors, []);
});

// Scenarios "Forged standard event" and "Object as detail", and the other
// refused headers: no event, one console error, the result delivered.
test("a refused emit header dispatches nothing and the call still succeeds", async (t) => {
  const nine = JSON.stringify(Array.from({ length: 9 }, () => ["app:toast", ""]));
  const long = JSON.stringify([["app:toast", "x".repeat(257)]]);
  const wide = JSON.stringify([["app:toast", "\u00e9".repeat(129)]]); // 258 bytes
  const big = `[${Array.from({ length: 8 }, () => `["app:toast","${"\\u0001".repeat(100)}"]`).join(",")}]`;
  // Two header lines arrive joined by ", ", which is no JSON.
  const joined = '[["app:toast","a"]], [["app:toast","b"]]';
  for (const header of [joined, '[["click",""]]', '[["Click",""]]', '[["app:toast",{"a":1}]]', '[["app:toast"]]', '[["app:toast",null]]', "not json", '{"app:toast":""}', nine, long, wide, big]) {
    const { errors, requests, log, n, click } = page(t);
    click();
    await settle();
    requests[0].respond(...answer("3", header));
    await settle();
    assert.deepEqual(log, [], header);
    assert.equal(n.get(), 3n, header);
    assert.equal(errors.length, 1, header);
    assert.match(String(errors[0][0]), /the events of its answer were refused/);
  }
  // Exactly at the limits: accepted.
  assert.equal(parseEmitted(JSON.stringify(Array.from({ length: 8 }, () => ["app:toast", "\u00e9".repeat(128)]))).length, 8);
});

// Scenario "Event to a parent", on the element itself (the fake DOM does
// not bubble): the listeners ran before the next statement.
test("rx.Dispatch sends a bubbling event whose listeners run before the next statement", async (t) => {
  const errors = captureErrors(t);
  const seen = [3, "t", ""];
  const button = h("button", {
    ...on("click", "c.2", [[2, "t", ""], seen]),
    "data-ts-c.1": `e todo:saved ${JSON.stringify([seen])}`,
  });
  const events = [];
  button.addEventListener("todo:saved", (e) => events.push([e.detail, e.bubbles, e.cancelable]));
  const { signals } = start(makeDocument(button), table);
  button.dispatch("click");
  await settle();
  assert.deepEqual(events, [["7", true, false]]);
  assert.equal(signals.get("2").get(), "7"); // set after the dispatch
  assert.deepEqual(errors, []);
});

// Requirement "Dispatched details are limited".
test("rx.Dispatch with a detail over the limit fails the handler", async (t) => {
  const errors = captureErrors(t);
  const button = h("button", { ...on("click", "c.3", [[4, "t", "x".repeat(65537)]]) });
  const events = [];
  button.addEventListener("todo:saved", () => events.push(1));
  start(makeDocument(button), table);
  button.dispatch("click");
  await settle();
  assert.deepEqual(events, []);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /a detail over 65536 bytes/);
});

// Scenario "Object detail from another script", and events without one.
test("e.Detail() is a text detail, and empty for any other", async (t) => {
  const errors = captureErrors(t);
  const msg = [5, "t", "start"];
  const el = h("div", { "data-ts-c.1": `e app:toast ${JSON.stringify([msg])}` });
  const { signals } = start(makeDocument(el), table);
  for (const [detail, want] of [
    [{ html: "<b>x</b>" }, ""],
    ["<b>x</b>", "<b>x</b>"],
    [7, ""],
    [null, ""],
    [undefined, ""],
    [["a"], ""],
  ]) {
    el.dispatchEvent(new CustomEvent("app:toast", { detail }));
    await settle();
    assert.equal(signals.get("5").get(), want, JSON.stringify(detail));
  }
  assert.deepEqual(errors, []);
});

// The name rule and the limits are the shared table's (the Go side:
// ui/emit_test.go), and the table holds only keys the tests know.
test("application event names follow the shared table", () => {
  const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  assert.deepEqual(Object.keys(shared).sort(), ["eventLimits", "eventNames", "policies", "restartEntries", "singleFlight", "streamFrames", "streamLimits", "timeLimits"]);
  assert.deepEqual(shared.eventLimits, appEventLimits);
  assert.ok(shared.eventNames.length >= 10);
  for (const c of shared.eventNames) {
    assert.deepEqual(Object.keys(c).sort(), ["valid", "value"]);
    assert.equal(isAppEvent(c.value), c.valid, JSON.stringify(c.value));
  }
});

// Requirement "Dispatching from an Effect": the function of an Effect
// dispatches from the element its marker stands in, with the run the
// translated code passes; a handler of that element gets the detail.
const effectTable = {
  f: [
    [(s) => s.get(), "s"],
    [() => (v, run$) => { $.dispatch(run$, "app:status", v); }, ""],
    [(n) => n.get(), "s"],
    [() => (v, run$) => { $.dispatch(run$, "app:n"); }, ""],
    [(n) => (e) => { n.set($.add(n.get(), 1n)); }, "s"],
  ],
};
const effectMarker = (compute, apply, captures) => comment(`ts! ${compute} ${apply} ${JSON.stringify([captures, []])}`);

test("rx.Dispatch in an Effect function dispatches from the effect's element", async (t) => {
  const errors = captureErrors(t);
  const main = h("main", {}, h("p"), effectMarker("f.0", "f.1", [[0, "t", ""]]));
  const events = [];
  main.addEventListener("app:status", (e) => events.push([e.detail, e.bubbles]));
  const { signals } = start(makeDocument(main), effectTable);
  await settle();
  assert.deepEqual(events, [], "an Effect does not run at start");
  signals.get("0").set("done");
  await settle();
  assert.deepEqual(events, [["done", true]]);
  assert.deepEqual(errors, []);
});

// An Effect whose event leads a handler to change the value it watches
// calls itself again: within one update the run limit stops it.
test("an Effect that feeds itself through a dispatched event is stopped by the run limit", async (t) => {
  const errors = captureErrors(t);
  const n = [0, "i", "0"];
  const main = h("main", { "data-ts-f.4": `e app:n ${JSON.stringify([n])}` }, effectMarker("f.2", "f.3", [n]));
  const { signals } = start(makeDocument(main), effectTable);
  signals.get("0").set(1n);
  await settle();
  assert.equal(signals.get("0").get(), 101n);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /ran 100 times in one update and was stopped/);
});

// A detail is measured in bytes of UTF-8, not in characters: 32768 "é"
// are 65536 bytes and go; 32769 are 65538 and make the handler fail, reported in the
// console with the event's name and the limit, and dispatch nothing.
test("rx.Dispatch measures a non-ASCII detail in UTF-8 bytes, and reports one over the limit", async (t) => {
  const errors = captureErrors(t);
  const events = [];
  const buttons = [32768, 32769].map((n) => h("button", { ...on("click", "c.3", [[4 + n, "t", "é".repeat(n)]]) }));
  for (const button of buttons) button.addEventListener("todo:saved", (e) => events.push(e.detail.length));
  start(makeDocument(...buttons), table);
  for (const button of buttons) button.dispatch("click");
  await settle();
  assert.deepEqual(events, [32768]);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: handler c.3 failed");
  assert.equal(String(errors[0][1]), "Error: rx.Dispatch of todo:saved: a detail over 65536 bytes");
});
