// The browser calls of handlers (add-browser-abilities): browser/device.js
// with fakes of the browser's navigator, each restored after its test.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { timersOf } from "../device.js";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";

// withNavigator makes globalThis.navigator fake for the rest of the test.
const withNavigator = (t, fake) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  Object.defineProperty(globalThis, "navigator", { value: fake, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
};

// live is the run of a handler whose page is shown.
const live = () => ({ timers: { owner: { disposed: false } } });

// Requirement "Copying text in the browser".
test("copyText writes the text and resolves to true", async (t) => {
  const written = [];
  withNavigator(t, { clipboard: { writeText: async (text) => written.push(text) } });
  assert.equal(await $.copyText(live(), "npm i nothing"), true);
  assert.deepEqual(written, ["npm i nothing"]);
});

// Scenario "Refused write".
test("copyText resolves to false when the browser refuses the write", async (t) => {
  withNavigator(t, { clipboard: { writeText: () => Promise.reject(new DOMException("no activation", "NotAllowedError")) } });
  assert.equal(await $.copyText(live(), "x"), false);
});

// Scenario "No clipboard": a page that is not a secure context.
test("copyText resolves to false without a clipboard", async (t) => {
  withNavigator(t, {});
  assert.equal(await $.copyText(live(), "x"), false);
  withNavigator(t, undefined);
  assert.equal(await $.copyText(live(), "x"), false);
});

// owner is a part of the page whose disposal runs what was registered.
const owner = () => {
  const stops = new Set();
  return {
    disposed: false,
    onDispose: (fn) => {
      stops.add(fn);
      return () => stops.delete(fn);
    },
    dispose() {
      this.disposed = true;
      for (const fn of stops) fn();
    },
    held: () => stops.size,
  };
};

// runOf returns a run of one binding of part, as handlers, triggers and
// effects make them: each run of a binding carries the binding's timers.
const runOf = (timers) => ({ timers });

// Requirement "Timers of ui.After belong to their part of the page",
// scenario "Fires once".
test("after runs its function once after the delay", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const part = owner();
  const runs = [];
  $.after(runOf(timersOf(part)), 1, 2500, () => runs.push("ran"));
  t.mock.timers.tick(2499);
  assert.deepEqual(runs, []);
  t.mock.timers.tick(1);
  assert.deepEqual(runs, ["ran"]);
  t.mock.timers.tick(10_000);
  assert.deepEqual(runs, ["ran"]);
});

// A handler's timers belong to the page, which lives long: it holds a
// binding's timers only while one is pending.
test("the owner holds a binding's timers only while one is pending", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = owner();
  const timers = timersOf(page);
  $.after(runOf(timers), 1, 100, () => {});
  $.after(runOf(timers), 2, 200, () => {});
  assert.equal(page.held(), 1);
  t.mock.timers.tick(100);
  assert.equal(page.held(), 1);
  t.mock.timers.tick(100);
  assert.equal(page.held(), 0);
  $.after(runOf(timers), 1, 100, () => {});
  assert.equal(page.held(), 1);
});

// Scenario "Released before the delay".
test("after's timer is cancelled when its part of the page is released", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const part = owner();
  const runs = [];
  const timers = timersOf(part);
  $.after(runOf(timers), 1, 1000, () => runs.push(1));
  $.after(runOf(timers), 2, 1000, () => runs.push(2));
  part.dispose();
  t.mock.timers.tick(5000);
  $.after(runOf(timers), 1, 1000, () => runs.push(3));
  t.mock.timers.tick(5000);
  assert.deepEqual(runs, []);
});

// Requirement "A second timer from the same call site replaces the first":
// scenario "Clicked twice", and two sites of one binding stay apart.
test("a second call from the same site replaces the pending one, other sites stay", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const timers = timersOf(owner());
  const runs = [];
  $.after(runOf(timers), 1, 2500, () => runs.push("first"));
  $.after(runOf(timers), 2, 3000, () => runs.push("other site"));
  t.mock.timers.tick(2000);
  $.after(runOf(timers), 1, 2500, () => runs.push("second"));
  t.mock.timers.tick(1000);
  assert.deepEqual(runs, ["other site"]);
  t.mock.timers.tick(1500);
  assert.deepEqual(runs, ["other site", "second"]);
});

// Scenario "Two buttons of one loop": two bindings of the same code and
// owner keep their own timers.
test("two bindings of one owner keep their timers apart", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const part = owner();
  const runs = [];
  $.after(runOf(timersOf(part)), 1, 1000, () => runs.push("a"));
  $.after(runOf(timersOf(part)), 1, 1000, () => runs.push("b"));
  t.mock.timers.tick(1000);
  assert.deepEqual(runs.sort(), ["a", "b"]);
});

test("a function of after that fails is reported, and nothing is thrown", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => {
    console.error = original;
  });
  $.after(runOf(timersOf(owner())), 1, 100, () => {
    throw new $.Panic("runtime error: index out of range [5] with length 3");
  });
  t.mock.timers.tick(100);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: the function of ui.After failed");
});

// A handler, a trigger and an Effect function each get the timers of their
// binding on their run: ui.After works in all three, and the release of the
// page cancels what they started.
test("handlers, triggers and effects start timers of their own binding", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const bump = (n) => (e$, run$) => {
    $.after(run$, 1, 100, () => n.set($.add(n.get(), 1n)));
  };
  const table = {
    d1: [
      [bump, "s"], // d1.0: a click handler and a mount trigger
      [(n) => n.get(), "s"], // d1.1: the effect's value
      [(m) => (v, run$) => { $.after(run$, 1, 100, () => m.set(v)); }, "s"], // d1.2: the effect's function
    ],
  };
  const n = JSON.stringify([[0, "i", "0"]]);
  const button = h("button", { "data-ts-d1.0": `e click ${n}` });
  const mounted = h("p", { "data-ts-d1.0": `t mount ${n}` });
  const effect = comment(`ts! d1.1 d1.2 ${JSON.stringify([[[0, "i", "0"]], [[1, "i", "0"]]])}`);
  const owner = start(makeDocument(button, mounted, effect), table);
  const [count, copy] = [owner.signals.get("0"), owner.signals.get("1")];
  await settle();
  t.mock.timers.tick(100);
  assert.equal(count.get(), 1n, "the mount trigger's timer ran");
  button.dispatch("click");
  button.dispatch("click");
  t.mock.timers.tick(100);
  assert.equal(count.get(), 2n, "the second click replaced the first's timer");
  await settle();
  t.mock.timers.tick(100);
  assert.equal(copy.get(), 2n, "the effect's timer ran with its value");
  button.dispatch("click");
  owner.dispose();
  t.mock.timers.tick(100);
  assert.equal(count.get(), 2n, "the release cancelled the pending timer");
});

// Requirement "Vibrating in the browser": navigator.vibrate gets the
// pattern, called on the navigator; without it, or when it throws, nothing
// happens. No real vibration: the navigator is a fake.
test("vibrate passes the pattern to navigator.vibrate, and does nothing without it", (t) => {
  const patterns = [];
  const fake = {
    vibrate(pattern) {
      assert.equal(this, fake);
      patterns.push(pattern);
      return true;
    },
  };
  withNavigator(t, fake);
  $.vibrate([100, 50, 100]);
  assert.deepEqual(patterns, [[100, 50, 100]]);
  withNavigator(t, {});
  $.vibrate([20]);
  withNavigator(t, undefined);
  $.vibrate([20]);
  withNavigator(t, {
    vibrate() {
      throw new TypeError("refused");
    },
  });
  $.vibrate([20]);
});

// Requirement "Posting to the page's service worker": the message goes to
// the active worker of the ready registration, once it is ready; without
// navigator.serviceWorker nothing happens.
test("postToWorker posts to the active worker once the registration is ready", async (t) => {
  const posted = [];
  const ready = Promise.withResolvers();
  withNavigator(t, { serviceWorker: { ready: ready.promise } });
  $.postToWorker("warm:/docs");
  await settle();
  assert.deepEqual(posted, [], "not before the worker is ready");
  ready.resolve({ active: { postMessage: (message) => posted.push(message) } });
  await settle();
  assert.deepEqual(posted, ["warm:/docs"]);
});

// Scenario "No service worker".
test("postToWorker does nothing without service workers", async (t) => {
  withNavigator(t, {});
  $.postToWorker("x");
  withNavigator(t, undefined);
  $.postToWorker("x");
  withNavigator(t, { serviceWorker: { ready: Promise.resolve({ active: null }) } });
  $.postToWorker("x");
  await settle();
});

// Where storage is blocked, reading navigator.serviceWorker throws: the
// handler goes on.
test("postToWorker does nothing where reading the service worker throws", (t) => {
  withNavigator(t, {
    get serviceWorker() {
      throw new DOMException("storage is blocked", "SecurityError");
    },
  });
  $.postToWorker("x");
});

// Scenario "Exit while not in fullscreen", and a refused exit: nothing is
// thrown, and the rejection is handled.
test("exitFullscreen leaves fullscreen only while an element is in it, and swallows a refusal", async (t) => {
  const exits = [];
  let refuse = false;
  let full = null;
  // The members are the prototype's, as a document's: a named element of
  // the page cannot stand in for them.
  const doc = Object.create({
    get fullscreenElement() {
      return full;
    },
    exitFullscreen() {
      exits.push(1);
      return refuse ? Promise.reject(new TypeError("refused")) : Promise.resolve();
    },
  });
  Object.defineProperty(doc, "exitFullscreen", { value: () => exits.push("named element") });
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  t.after(() => process.off("unhandledRejection", onUnhandled));
  const saved = Object.getOwnPropertyDescriptor(globalThis, "document");
  t.after(() => (saved ? Object.defineProperty(globalThis, "document", saved) : delete globalThis.document));
  Object.defineProperty(globalThis, "document", { value: doc, configurable: true, writable: true });
  $.exitFullscreen();
  assert.equal(exits.length, 0);
  full = {};
  $.exitFullscreen();
  refuse = true;
  $.exitFullscreen();
  await settle();
  assert.equal(exits.length, 2);
  assert.deepEqual(unhandled, []);
  delete globalThis.document;
  $.exitFullscreen();
});

// Requirement "A keyed timer", scenario "Three handlers, one timer": runs
// of different bindings of one page share the key; another key, and
// another part of the page, keep their own; leaving cancels them.
test("afterKeyed keeps one timer per key and owner, whatever binding calls it", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = owner();
  const runs = [];
  const wheel = runOf(timersOf(page));
  const key = runOf(timersOf(page));
  $.afterKeyed(wheel, "hold", 3000, () => runs.push("wheel"));
  $.afterKeyed(key, "other", 3000, () => runs.push("other"));
  t.mock.timers.tick(2000);
  $.afterKeyed(key, "hold", 3000, () => runs.push("key"));
  t.mock.timers.tick(1000);
  assert.deepEqual(runs, ["other"]);
  t.mock.timers.tick(2000);
  assert.deepEqual(runs, ["other", "key"]);
  assert.equal(page.held(), 0, "nothing held once no timer is pending");
  const part = owner();
  $.afterKeyed(runOf(timersOf(part)), "hold", 1000, () => runs.push("part"));
  $.afterKeyed(wheel, "hold", 1000, () => runs.push("page"));
  page.dispose();
  t.mock.timers.tick(1000);
  assert.deepEqual(runs, ["other", "key", "part"]);
});
