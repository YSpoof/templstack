// What respects a stop of the page's own listener, and what does not
// (docs/runtimeevents.md, "What is not covered" and the paragraph after it):
// Bind, the page's handlers and the following of links and forms respect it,
// the runtime's bookkeeping does not, but for a capture listener on the
// window registered before its own. stoppedEvents.test.mjs has the rest of
// the bookkeeping.
import { test } from "node:test";
import assert from "node:assert/strict";
import { pressEnds, watchPress } from "../press.js";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { Fragment, Node, setHome } from "./fakeNode.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { start } from "./testStart.mjs";

// The fake DOM does not propagate and keeps no phases: they are noted as the
// listeners are added.
const listeners = new WeakMap(); // node -> [{ type, listener, capture }]
const captures = (options) => options === true || options?.capture === true;
const { addEventListener, removeEventListener } = Node.prototype;
Object.assign(Node.prototype, {
  addEventListener(type, listener, options) {
    listeners.set(this, [...(listeners.get(this) ?? []), { type, listener, capture: captures(options) }]);
    addEventListener.call(this, type, listener, options);
  },
  removeEventListener(type, listener, options) {
    listeners.set(this, (listeners.get(this) ?? []).filter((l) => l.type !== type || l.listener !== listener || l.capture !== captures(options)));
    removeEventListener.call(this, type, listener, options);
  },
});

/**
 * travel hands an event of type at target on as a browser does: the capture
 * listeners from the top of the composed path down, then the others from the
 * target up (the target's alone with bubbles false), until one stops it. It
 * returns the event.
 */
const travel = (target, type, { bubbles = true, ...fields } = {}) => {
  const path = [];
  for (let node = target; node; node = node.parentNode) path.push(node);
  if (path.at(-1).defaultView) path.push(path.at(-1).defaultView);
  let stopped = false;
  let immediately = false;
  const event = {
    type,
    target,
    isTrusted: true,
    defaultPrevented: false,
    composedPath: () => path,
    preventDefault: () => (event.defaultPrevented = true),
    stopPropagation: () => (stopped = true),
    stopImmediatePropagation: () => (stopped = immediately = true),
    ...fields,
  };
  const run = (node, capture) => {
    event.currentTarget = node;
    for (const l of listeners.get(node) ?? []) if (!immediately && l.type === type && l.capture === capture) l.listener(event);
  };
  for (const node of path.toReversed()) if (!stopped) run(node, true);
  for (const node of bubbles ? path : [target]) if (!stopped) run(node, false);
  return event;
};

const stop = (event) => event.stopImmediatePropagation();

const text = [0, "t", "a"];
const count = [1, "i", "0"];
const table = {
  a0: [
    [(s) => s.get(), "s"], // a0.0: a value
    [(n) => () => n.set(n.get() + 1n), "s"], // a0.1: counts
  ],
};

/**
 * opened is a page of nodes in a window, bound. The page's own script stops
 * the events of the types in stops, with a capture listener on the document
 * that it added before the runtime's, until allow() removes it.
 */
const opened = (stops, ...nodes) => {
  const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
  const view = withWindow(doc);
  for (const type of stops) doc.addEventListener(type, stop, true);
  const page = start(doc, table);
  const allow = () => stops.forEach((type) => doc.removeEventListener(type, stop, true));
  return { doc, view, allow, page, signal: (id) => page.signals.get(id).get() };
};

test("Bind does not write text whose input the page stops on the document; the change it lets through does", () => {
  const field = h("input", { "data-ts-model": JSON.stringify([text]) });
  const p = opened(["input"], field);
  field.value = "typed";
  travel(field, "input");
  assert.equal(p.signal("0"), "a");
  travel(field, "change");
  assert.equal(p.signal("0"), "typed");
});

for (const [name, marker] of [
  ["on.Click on an element", on("click", "a0.1", [count])],
  ["on.Document click", { "data-ts-a0.1": `d click ${JSON.stringify([count])}` }],
]) {
  test(`${name}: a click the page stops on the document does not run it`, () => {
    const button = h("button", marker);
    const p = opened(["click"], button);
    travel(button, "click");
    assert.equal(p.signal("1"), 0n);
    p.allow();
    travel(button, "click");
    assert.equal(p.signal("1"), 1n, "one the page leaves alone runs it");
  });
}

// FormData stands for the browser's: the name and value of the form's inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

const drivers = {
  history: (t) => setupHistory(t, "/a"),
  api: (t) => setupApi(t),
};

/**
 * asked returns how many requests the runtime of driver made for an event of
 * type on the node that build adds to the page: one where it follows it. The
 * page's listener on the document calls preventDefault() on it: with capture
 * true before the runtime's listeners, with false after those the runtime
 * has on the document; with null there is none.
 */
const asked = async (t, driver, build, type, capture) => {
  const s = await drivers[driver](t);
  s.window.FormData = FormData;
  const node = s.doc.body.appendChild(build());
  if (capture !== null) s.doc.addEventListener(type, (event) => event.preventDefault(), capture);
  // Without a composed path, as for a link of the light DOM, the drivers read
  // the target alone. The fake's window is no node: it has its own listeners.
  const event = travel(node, type, { button: 0, submitter: null, composedPath: undefined });
  s.window.fire(type, event);
  await settle();
  return s.requests.length;
};

const link = () => h("a", { href: "/b" });
const replacing = () => h("a", { href: "/b", "data-templstack-replace": "" });
const search = () => h("form", { action: "/b" }, h("input", { name: "q", value: "x" }));

// Under the Navigation API the browser itself leaves a cancelled click of any
// other link: the runtime starts the navigation of a form and of a replacing
// link alone. Without the page's listener each is followed.
for (const [name, driver, build, type, capture] of [
  ["a link", "history", link, "click", true],
  ["a GET form", "history", search, "submit", false],
  ["a GET form", "api", search, "submit", false],
  ["a replacing link", "api", replacing, "click", false],
]) {
  test(`${driver}: ${name} the page's document listener cancels is not followed`, async (t) => {
    assert.equal(await asked(t, driver, build, type, capture), 0);
  });

  test(`${driver}: ${name} the page leaves alone is followed`, async (t) => {
    assert.equal(await asked(t, driver, build, type, null), 1);
  });
}

for (const [name, build] of [["a link", link], ["a replacing link", replacing]]) {
  test(`history: ${name} cancelled by a document listener registered after the runtime is not followed`, async (t) => {
    assert.equal(await asked(t, "history", build, "click", false), 0);
  });

  test(`history: ${name} cancelled by a window listener registered after the runtime is followed: too late`, async (t) => {
    const s = await setupHistory(t, "/a");
    const node = s.doc.body.appendChild(build());
    let taken = null; // whether the page's listener found the click taken
    s.window.addEventListener("click", (event) => {
      taken = event.defaultPrevented;
      event.preventDefault();
    });
    s.window.fire("click", travel(node, "click", { button: 0, composedPath: undefined }));
    await settle();
    assert.deepEqual([taken, s.requests.length], [true, 1]);
  });
}

// A document listener that stops a plain link's click from propagating, as
// on.Document with on.Stop does, keeps it from the window, where the History
// driver listens; the Navigation API's navigate event comes all the same.
test("history: a link whose click a document listener stops is left to the browser", async (t) => {
  const s = await setupHistory(t, "/a");
  s.doc.addEventListener("click", (event) => event.stopPropagation());
  const event = s.click("to/b");
  await settle();
  assert.deepEqual([event.cancelBubble, event.defaultPrevented, s.requests.length], [true, false, 0]);
});

test("api: a link whose click a document listener stops is followed in place", async (t) => {
  const s = await setupApi(t);
  const node = s.doc.body.appendChild(link());
  s.doc.addEventListener("click", (event) => event.stopPropagation());
  const event = travel(node, "click", { button: 0, composedPath: undefined }); // the fake's window hears nothing of it
  const { intercepted } = await s.window.go({ url: "/b", sourceElement: node });
  await settle();
  assert.deepEqual([event.defaultPrevented, intercepted, s.requests.length], [false, true, 1]);
});

class ShadowRoot extends Fragment {
  constructor(host) {
    super();
    this.host = host;
  }
}

test("a form in a shadow tree makes the waiting write of its own field as it is submitted, which the window is not told of", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const [field, outside] = [h("input", { "data-ts-model": `${JSON.stringify([text])} debounce:300` }), h("input", { "data-ts-model": `${JSON.stringify([[1, "t", "0"]])} debounce:300` })];
  const [form, host] = [h("form", {}, field), h("x-card")];
  const p = opened([], form, host, outside);
  const root = new ShadowRoot(host);
  setHome(root, p.doc); // as in a browser, a shadow tree's nodes belong to the page's document
  root.appendChild(form);
  for (const [input, typed] of [[field, "typed"], [outside, "too"]]) {
    input.value = typed;
    travel(input, "input");
  }
  assert.deepEqual([p.signal("0"), p.signal("1")], ["a", "0"], "both wait");
  // A submit event is not composed: it ends at the shadow root.
  travel(form, "submit");
  assert.deepEqual([p.signal("0"), p.signal("1")], ["typed", "0"], "the window's listener would have made the focused one's too");
});

/**
 * pressed is a page with a button and a press watcher, whose own script
 * stops the events of the types in stops on the window, before the watcher
 * listens. finger makes the events of a finger on the button; held reports
 * whether a press holds something back.
 */
const pressed = (t, stops = []) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const button = h("button", {});
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  const view = withWindow(doc);
  for (const type of stops) view.addEventListener(type, stop, true);
  watchPress(doc);
  const finger = (...types) => types.forEach((type) => travel(button, type, { pointerId: 1, isPrimary: true, pointerType: "touch", button: 0, ctrlKey: false }));
  const held = () => pressEnds(doc, null) !== null;
  /** wait lets ms pass, a millisecond at a time, so that a timer set by one that ran runs too. */
  const wait = (ms) => {
    for (let i = 0; i < ms; i++) t.mock.timers.tick(1);
  };
  return { button, doc, view, finger, held, wait };
};

test("a click the page stops on the window leaves the press to end by its wait for the click", (t) => {
  const p = pressed(t, ["click"]);
  p.finger("pointerdown", "pointerup", "click");
  p.wait(349);
  assert.equal(p.held(), true);
  p.wait(1);
  assert.equal(p.held(), false);
});

test("a click the watcher hears ends the press at once", (t) => {
  const p = pressed(t);
  p.finger("pointerdown", "pointerup", "click");
  p.wait(2);
  assert.equal(p.held(), false);
});

test("a pointerdown the page stops on the window begins no press", (t) => {
  const p = pressed(t, ["pointerdown"]);
  p.finger("pointerdown");
  assert.equal(p.held(), false);
  p.finger("pointerup", "click");
  assert.equal(p.held(), false);
});

test("a blur a script dispatches on the window ends a held press, an element's does not", (t) => {
  const p = pressed(t);
  p.finger("pointerdown");
  travel(p.button, "blur", { bubbles: false, isTrusted: false });
  p.wait(2);
  assert.equal(p.held(), true);
  travel(p.view, "blur", { isTrusted: false });
  p.wait(2);
  assert.equal(p.held(), false);
});
