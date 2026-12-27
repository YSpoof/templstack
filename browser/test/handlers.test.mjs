// listenOwned (browser/waitingWrites.js) with an owner whose registrations can be
// counted.
import { test } from "node:test";
import assert from "node:assert/strict";
import { eventView } from "../handlers.js";
import { listenOwned } from "../waitingWrites.js";
import { h } from "./fakeDom.mjs";
import { fakeTree } from "./fakeShadow.mjs";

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
  // A beforetoggle event, fired before the state changes, has the state it goes to.
  assert.equal(eventView(element({ open: false }), { type: "beforetoggle", newState: "open" }).open(), true);
  assert.equal(eventView(element({ open: true }), { type: "beforetoggle", newState: "closed" }).open(), false);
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

// e.ClientX() and the other pointer methods read the event once, at the
// first call of any of them, rounded to an int; 0 for an event without a
// position, and for a handler without an element too.
test("the event view reads the pointer position once, when first asked", () => {
  let reads = 0;
  const values = { clientX: 120.4, clientY: 80.6, pageX: 120.4, pageY: 1580.6 };
  const event = {};
  for (const name of Object.keys(values)) {
    Object.defineProperty(event, name, {
      get() {
        reads++;
        return values[name];
      },
    });
  }
  const view = eventView(null, event);
  assert.equal(reads, 0);
  assert.equal(view.clientX(), 120n);
  assert.equal(reads, 4);
  values.clientX = 500;
  assert.deepEqual([view.clientX(), view.clientY(), view.pageX(), view.pageY()], [120n, 81n, 120n, 1581n]);
  assert.equal(reads, 4);
  assert.equal(eventView(element({}), { key: "a" }).clientX(), 0n);
  assert.equal(eventView(null, { clientY: "12" }).clientY(), 0n);
});

// Requirement "Where the event started": the event's target, a text node's
// element, and its ancestors below the handler's element; for a window
// handler, every ancestor.
test("targetMatches looks from the event's target up to the handler's element", () => {
  const { el, text } = fakeTree();
  const list = el("list");
  const button = el("button", list);
  const span = el("span", button);
  const word = text(span);
  const at = (target, handlerEl = list) => eventView(handlerEl, { target });
  assert.equal(at(word).targetMatches("button, a"), true);
  assert.equal(at(span).targetMatches("a"), false);
  assert.equal(at(span).targetMatches("list"), false, "the handler's element does not count");
  assert.equal(at(list).targetMatches("list"), false);
  assert.equal(at(span, null).targetMatches("list"), true, "a window handler has no boundary");
  assert.equal(eventView(list, {}).targetMatches("button"), false);
  assert.equal(eventView(null, { target: { closest: () => list } }).targetMatches("list"), false, "a target without the members");
  assert.throws(() => at(span).targetMatches("["), SyntaxError);
});

// Requirement "Pointer facts of the event": the pointer's type, "" for an
// event without one; button and buttons as ints, read once, 0 where the
// event has none.
test("the event view reads the pointer type and buttons", () => {
  let reads = 0;
  const event = {
    pointerType: "pen",
    get button() {
      reads++;
      return 2;
    },
    buttons: 1,
  };
  const view = eventView(null, event);
  assert.deepEqual([view.pointerType(), view.button(), view.buttons(), view.button()], ["pen", 2n, 1n, 2n]);
  assert.equal(reads, 1);
  const key = eventView(null, { key: "a" });
  assert.deepEqual([key.pointerType(), key.button(), key.buttons()], ["", 0n, 0n]);
  assert.equal(eventView(null, { pointerType: 3, buttons: NaN }).pointerType(), "");
  assert.equal(eventView(null, { buttons: NaN }).buttons(), 0n);
});

// Requirement "Modifier keys of the event": ctrlKey, shiftKey, altKey and
// metaKey as booleans, read once, false where the event has none or a
// value that is not the boolean true.
test("the event view reads the modifier keys", () => {
  let reads = 0;
  const event = {
    get ctrlKey() {
      reads++;
      return true;
    },
    shiftKey: true,
    altKey: false,
  };
  const view = eventView(null, event);
  assert.equal(reads, 0);
  assert.deepEqual([view.ctrlKey(), view.shiftKey(), view.altKey(), view.metaKey(), view.ctrlKey()], [true, true, false, false, true]);
  assert.equal(reads, 1);
  const key = eventView(element({}), { key: "a", shiftKey: true });
  assert.deepEqual([key.ctrlKey(), key.shiftKey(), key.altKey(), key.metaKey()], [false, true, false, false]);
  const change = eventView(null, { type: "change" });
  assert.deepEqual([change.ctrlKey(), change.shiftKey(), change.altKey(), change.metaKey()], [false, false, false, false]);
  const forged = eventView(null, { ctrlKey: "yes", shiftKey: 1, altKey: {}, metaKey: [true] });
  assert.deepEqual([forged.ctrlKey(), forged.shiftKey(), forged.altKey(), forged.metaKey()], [false, false, false, false]);
});

// A getter that throws is not caught, as the other members of the event.
test("the event view lets a modifier getter that throws throw", () => {
  const view = eventView(null, {
    get ctrlKey() {
      throw new Error("hostile");
    },
  });
  assert.throws(() => view.ctrlKey(), /hostile/);
});

// Requirement "Data of the matched element": the data attribute of the
// element targetMatches matches, "" without a match or the attribute.
test("targetData reads a data attribute of the element targetMatches matches", () => {
  const { el, text } = fakeTree();
  const list = el("list", null, { "data-key": "list" });
  const row = el("li", list, { "data-key": "7", "data-track-id": "a b" });
  const button = el("button", row);
  const at = (target, handlerEl = list) => eventView(handlerEl, { target });
  assert.equal(at(text(button)).targetData("li", "key"), "7");
  assert.equal(at(button).targetData("li", "track-id"), "a b");
  assert.equal(at(button).targetData("li", "none"), "", "no such attribute");
  assert.equal(at(button).targetData("a", "key"), "", "no match");
  assert.equal(at(button).targetData("list", "key"), "", "the handler's element does not count");
  assert.equal(at(button, null).targetData("list", "key"), "list", "a window handler has no boundary");
  assert.throws(() => at(button).targetData("[", "key"), SyntaxError);
});

// Scenario "Inside a custom element": a click inside an open shadow root
// below the list reaches the list's handler with the host as its target
// (the browser retargets it); the composed path starts inside the shadow
// root, where closest cannot reach the host.
test("targetMatches counts a click inside a custom element's shadow root as one on the element", () => {
  const { el, shadow } = fakeTree();
  const list = el("list");
  const item = el("my-item", list);
  const button = el("button", shadow(item));
  const view = eventView(list, { target: item, composedPath: () => [button, button.parent, item, list] });
  assert.equal(view.targetMatches("my-item"), true);
  assert.equal(view.targetMatches("button"), false, "the shadow root's content is not the page's");
});

// A page element can hold a property of the name of a member: the
// prototype's is read.
test("targetMatches reads closest from the prototype", () => {
  const { el } = fakeTree();
  const list = el("list");
  const span = el("span", list);
  Object.defineProperty(span, "closest", { value: () => list });
  assert.equal(eventView(list, { target: span }).targetMatches("button"), false);
});

// A position that is not finite (a script's event) reads as 0, as one that
// is not a number does.
test("the event view reads a position that is not finite as 0", () => {
  const view = eventView(null, { clientX: Infinity, clientY: -Infinity, pageX: NaN, pageY: 2.5 });
  assert.deepEqual([view.clientX(), view.clientY(), view.pageX(), view.pageY()], [0n, 0n, 0n, 3n]);
});
