// listenOwned (browser/handlers.js) with an owner whose registrations can be
// counted.
import { test } from "node:test";
import assert from "node:assert/strict";
import { eventView, listenOwned } from "../handlers.js";
import { h } from "./fakeDom.mjs";

// countingOwner keeps its cleanups in a set, as createOwner does, and
// returns the function that takes one back.
const countingOwner = () => {
  const cleanups = new Set();
  return {
    disposed: false,
    cleanups,
    onDispose(fn) {
      cleanups.add(fn);
      return () => cleanups.delete(fn);
    },
  };
};

// once removes its listener early: the owner no longer holds its remover,
// which would otherwise stay until the part of the page goes.
test("removing a listener early takes its cleanup back from the owner", () => {
  const owner = countingOwner();
  const el = h("button");
  const remove = listenOwned(el, ["click"], () => {}, owner);
  assert.equal(owner.cleanups.size, 1);
  remove();
  assert.equal(owner.cleanups.size, 0);
  assert.equal(el.listenerCount("click"), 0);
});

// element returns an element whose prototype has a getter for each of
// values, as dom.js reads members in a browser.
const element = (values) =>
  Object.create(Object.defineProperties({}, Object.fromEntries(Object.entries(values).map(([name, value]) => [name, { get: () => value }]))));

// e.Open() reads the toggle event's newState; without one, a <details> of an
// engine without ToggleEvent, it reads the element's open property.
test("the event view reads whether a toggled element is open", () => {
  assert.equal(eventView(element({}), { newState: "open" }).open(), true);
  assert.equal(eventView(element({ open: true }), { newState: "closed" }).open(), false);
  assert.equal(eventView(element({ open: true }), {}).open(), true);
  assert.equal(eventView(element({ open: false }), {}).open(), false);
  assert.equal(eventView(element({}), {}).open(), false);
  assert.equal(eventView(null, {}).open(), false);
});

// The scroll and size methods read the element once, at the first call of
// any of them, rounded to an int: a later change does not show, and a
// handler that never asks reads nothing (no forced layout).
test("the event view reads the element's scroll and size once, when first asked", () => {
  const values = { scrollLeft: 600.4, scrollTop: 10.5, scrollWidth: 1500, scrollHeight: 200, clientWidth: 299.6, clientHeight: 200 };
  let reads = 0;
  const proto = {};
  for (const name of Object.keys(values)) {
    Object.defineProperty(proto, name, {
      get() {
        reads++;
        return values[name];
      },
    });
  }
  const view = eventView(Object.create(proto), {});
  assert.equal(reads, 0);
  assert.equal(view.scrollLeft(), 600n);
  assert.equal(reads, 6);
  values.scrollLeft = 900;
  assert.deepEqual(
    [view.scrollLeft(), view.scrollTop(), view.scrollWidth(), view.scrollHeight(), view.clientWidth(), view.clientHeight()],
    [600n, 11n, 1500n, 200n, 300n, 200n],
  );
  assert.equal(reads, 6);
  assert.equal(eventView(element({}), {}).clientWidth(), 0n);
  assert.equal(eventView(null, {}).scrollTop(), 0n);
});

// e.Open() reads the element only when a handler asks: an ordinary click
// handler reads no open property.
test("the event view reads the element's open property only when asked", () => {
  let reads = 0;
  const proto = {};
  Object.defineProperty(proto, "open", {
    get() {
      reads++;
      return true;
    },
  });
  const view = eventView(Object.create(proto), { type: "click" });
  view.value();
  view.key();
  assert.equal(reads, 0);
  assert.equal(view.open(), true);
  view.open();
  assert.equal(reads, 1);
});
