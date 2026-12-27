// The press a pointer holds on the page (press.js): what starts one, what
// ends it, when the wait for its end is over, and its limits. The order of a
// browser's events is browser/e2e/shardpress_e2e_test.go's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { mock } from "node:test";
import { setImmediate } from "node:timers/promises";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { inPart, pressEnds, watchPress } from "../press.js";
import { holdShard } from "../shardHold.js";
import { clock } from "./taskEnd.mjs";

const pressLimit = 10_000; // press.js
const clickWait = 350; // press.js
const types = ["pointerdown", "pointerup", "pointercancel", "pointermove", "contextmenu", "click", "keydown", "input", "change"];

// opened is a page whose part, between two comments, holds a button and a
// field; other stands after it. send dispatches an event of the mouse. stops
// are the types that the page's own capture listener on the document, added
// before the watcher, ends with stopImmediatePropagation: of those only the
// window hears, whose capture phase comes first.
const opened = (t, stops = []) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const [start, end] = [comment("start"), comment("end")];
  const [button, field, other] = [h("button", {}), h("input", {}), h("button", {})];
  const doc = makeDocument(h("html", {}, h("body", {}, start, h("p", {}, button, field), end, other)));
  const view = withWindow(doc);
  watchPress(doc);
  const send = (type, target = button, more = {}) => {
    const event = { type, target, pointerId: 1, isPrimary: true, pointerType: "mouse", button: 0, ctrlKey: false, ...more };
    if (stops.includes(type)) view.captureEvent(event);
    else doc.dispatchEvent(event);
  };
  return { doc, view, part: { start, end }, button, field, other, send };
};

// waits tells whether the press holds the part, and notes in over that the
// wait ended.
const waits = (page, part = page.part) => {
  const ends = pressEnds(page.doc, part);
  const state = { held: ends !== null, over: false };
  ends?.then(() => (state.over = true));
  return state;
};

const pass = async (ms) => {
  mock.timers.tick(ms);
  await setImmediate();
};

test("inPart: a range holds what stands between its comments, null the whole body", (t) => {
  const page = opened(t);
  assert.deepEqual([page.button, page.field, page.other, page.part.start].map((node) => inPart(page.part, node)), [true, true, false, false]);
  assert.equal(inPart(null, page.other), true);
});

test("a primary press holds the part it is in, the body, and no other part", (t) => {
  const page = opened(t);
  assert.equal(waits(page).held, false, "nothing is pressed");
  page.send("pointerdown");
  assert.deepEqual([waits(page).held, waits(page, null).held], [true, true]);
  page.send("pointerdown", page.other);
  assert.deepEqual([waits(page).held, waits(page, null).held], [false, true]);
  assert.equal(pressEnds(makeDocument(), null), null, "a document nothing watches");
});

test("a part without an end holds what it contains and what comes after its start, not what comes before", (t) => {
  const page = opened(t);
  const from = { start: page.part.start, end: null };
  const below = { start: page.part.end, end: null };
  page.send("pointerdown");
  assert.deepEqual([waits(page, from).held, waits(page, below).held], [true, false]);
  page.send("pointerdown", page.other);
  assert.deepEqual([waits(page, from).held, waits(page, below).held, waits(page).held], [true, true, false]);
  page.send("pointerdown", page.doc.body);
  assert.equal(waits(page, from).held, false, "an element around the part");
});

test("the answers of a shard above the press and of its own come after it, as they came; a shard below waits for nothing", async (t) => {
  const page = opened(t);
  const markers = ["above", "own", "below"].map((name) => [name, comment(name)]);
  const [above, own, below] = markers.map(([, start]) => start);
  page.button.parentNode.insertBefore(above, page.button);
  page.button.parentNode.insertBefore(own, page.button);
  page.button.parentNode.appendChild(below);
  const applied = [];
  const answer = (name) => holdShard(new Map(markers).get(name), name, "1", new AbortController().signal, false)?.then(() => applied.push(name)) ?? null;
  page.send("pointerdown");
  assert.equal(answer("below"), null);
  answer("own");
  answer("above");
  await pass(100);
  assert.deepEqual(applied, []);
  page.send("pointerup");
  await pass(0);
  await pass(0);
  assert.deepEqual(applied, ["own", "above"]);
});

for (const [what, more] of [
  ["another button", { button: 2 }],
  ["Ctrl, which opens a menu on macOS", { ctrlKey: true }],
  ["a second finger", { isPrimary: false }],
]) {
  test(`a press with ${what} holds nothing`, (t) => {
    const page = opened(t);
    page.send("pointerdown", page.button, more);
    assert.equal(waits(page).held, false);
  });
}

test("a second finger leaves the first one's press", (t) => {
  const page = opened(t);
  page.send("pointerdown");
  page.send("pointerdown", page.other, { isPrimary: false, pointerId: 2 });
  page.send("pointerup", page.other, { isPrimary: false, pointerId: 2 });
  assert.equal(waits(page).held, true);
});

// Two tasks after the release: a click in the release's own task runs its
// handlers first, and then the timer it set (model.js afterClick).
for (const [type, send] of [
  ["pointerup", (page) => page.send("pointerup")],
  ["pointerup elsewhere", (page) => page.send("pointerup", page.other)],
  ["pointercancel", (page) => page.send("pointercancel")],
  ["contextmenu", (page) => page.send("contextmenu", page.other, { pointerId: undefined })],
  ["the window's blur", (page) => page.view.dispatchEvent({ type: "blur", target: page.view })],
  ...["Tab", "CapsLock", "Process"].map((key) => [`the key ${key}`, (page) => page.send("keydown", page.other, { key })]),
  ["the pressed field's input", (page) => page.send("input", page.field)],
  ["the pressed field's change", (page) => page.send("change", page.field)],
]) {
  test(`${type} ends a press, after the timers its handlers set`, async (t) => {
    const page = opened(t);
    page.send("pointerdown", type.startsWith("the pressed") ? page.field : page.button);
    const wait = waits(page);
    await pass(100);
    assert.equal(wait.over, false);
    let timer = "";
    send(page);
    setTimeout(() => (timer = `over ${wait.over}`), 0);
    await setImmediate();
    assert.deepEqual([wait.over, waits(page).held], [false, true], "not in a microtask of the release");
    await pass(0);
    await pass(0);
    assert.deepEqual([wait.over, timer, waits(page).held], [true, "over false", false]);
  });
}

for (const [what, send] of [
  ["the change of a field that lost the focus", (page) => page.send("change", page.field)],
  ["a script's click", (page) => page.send("click", page.other)],
  ["the pointerup of another pointer", (page) => page.send("pointerup", page.button, { pointerId: 7 })],
  ...["Shift", "Control", "Alt", "AltGraph", "Meta"].map((key) => [`${key} alone`, (page) => page.send("keydown", page.button, { key })]),
  ["the repeat of a key held down", (page) => page.send("keydown", page.other, { key: "a", repeat: true })],
  ["a move with the button down", (page) => page.send("pointermove", page.other, { buttons: 1 })],
  ["a move of another pointer", (page) => page.send("pointermove", page.other, { buttons: 0, pointerId: 7 })],
]) {
  test(`${what} leaves the press`, async (t) => {
    const page = opened(t);
    page.send("pointerdown");
    const wait = waits(page);
    send(page);
    await pass(1000);
    assert.deepEqual([wait.over, waits(page).held], [false, true]);
  });
}

test("a move of the pressed pointer without a button ends the press at once: its release was not told", async (t) => {
  const page = opened(t);
  page.send("pointerdown");
  const wait = waits(page);
  page.send("pointermove", page.other, { buttons: 0 });
  await setImmediate();
  assert.deepEqual([wait.over, waits(page).held], [true, false]);
});

test("a key or a move while a finger's click is waited for does not end the wait", async (t) => {
  const page = opened(t);
  page.send("pointerdown", page.button, { pointerType: "touch" });
  const wait = waits(page);
  page.send("pointerup", page.button, { pointerType: "touch" });
  page.send("keydown", page.other, { key: "a" });
  page.send("pointermove", page.button, { pointerType: "touch", buttons: 0 });
  await pass(0);
  await pass(0);
  assert.equal(wait.over, false);
});

test("a move without a press reads nothing of its event", (t) => {
  const page = opened(t);
  const read = [];
  const move = () => {
    const event = { type: "pointermove", target: page.button };
    for (const name of ["buttons", "pointerId"]) Object.defineProperty(event, name, { get: () => read.push(name) });
    page.doc.dispatchEvent(event);
  };
  move();
  page.send("pointerdown");
  page.send("pointerup");
  move();
  assert.deepEqual(read, []);
  page.send("pointerdown");
  move();
  assert.notDeepEqual(read, [], "with one it does");
});

test("a click's own input and change do not end the wait earlier", async (t) => {
  const page = opened(t);
  page.send("pointerdown", page.field, { pointerType: "touch" });
  const wait = waits(page);
  page.send("pointerup", page.field, { pointerType: "touch" });
  for (const type of ["input", "change"]) page.send(type, page.field);
  await pass(0);
  await pass(0);
  assert.equal(wait.over, false, "the click is still to come");
});

for (const pointerType of ["touch", "pen"]) {
  test(`a ${pointerType}'s click may come in a later task: it is waited for, for ${clickWait} ms`, async (t) => {
    const page = opened(t);
    const tap = () => {
      page.send("pointerdown", page.button, { pointerType });
      const wait = waits(page);
      page.send("pointerup", page.button, { pointerType });
      return wait;
    };
    const clicked = tap();
    await pass(100);
    assert.equal(clicked.over, false);
    page.send("click");
    await setImmediate();
    assert.equal(clicked.over, false);
    await pass(0);
    await pass(0);
    assert.equal(clicked.over, true);
    const none = tap();
    await pass(clickWait - 1);
    assert.equal(none.over, false);
    await pass(1);
    assert.equal(none.over, true);
  });
}

for (const stops of [[], ["click"], ["pointerup"], types]) {
  test(`a finger's click has the held answer applied, whatever the page's own listener stops: ${stops.join(", ") || "nothing"}`, async (t) => {
    const page = opened(t, stops);
    let applied = false;
    page.send("pointerdown", page.button, { pointerType: "touch" });
    holdShard(page.part.start, "list", "1", new AbortController().signal, false).then(() => (applied = true));
    page.send("pointerup", page.button, { pointerType: "touch" });
    await pass(20);
    assert.equal(applied, false, "the click is still to come");
    page.send("click");
    await pass(0);
    await pass(0);
    assert.equal(applied, true);
  });
}

test("what a script dispatches on the window itself is no press and ends none", async (t) => {
  const page = opened(t);
  page.send("pointerdown", page.view);
  assert.equal(waits(page, null).held, false);
  page.send("pointerdown");
  const wait = waits(page);
  page.send("keydown", page.view, { key: "a" });
  await pass(1000);
  assert.equal(wait.over, false);
});

test("the presses of a document without a window are followed on the document", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const button = h("button", {});
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  watchPress(doc);
  const send = (type) => doc.dispatchEvent({ type, target: button, pointerId: 1, pointerType: "mouse", button: 0 });
  send("pointerdown");
  assert.notEqual(pressEnds(doc, null), null);
  send("pointerup");
  await pass(0);
  await pass(0);
  assert.equal(pressEnds(doc, null), null);
});

test("a script's click while a finger's is waited for does not end the wait", async (t) => {
  const page = opened(t);
  page.send("pointerdown", page.button, { pointerType: "touch" });
  const wait = waits(page);
  page.send("pointerup", page.button, { pointerType: "touch" });
  page.send("click", page.other, { isTrusted: false });
  await pass(0);
  await pass(0);
  assert.equal(wait.over, false);
  page.send("click", page.button, { isTrusted: true });
  await pass(0);
  await pass(0);
  assert.equal(wait.over, true);
});

test("a press is over 10 seconds after it began, whoever waits", async (t) => {
  const page = opened(t);
  page.send("pointerdown");
  await pass(4000);
  const wait = waits(page);
  await pass(pressLimit - 4001);
  assert.deepEqual([wait.over, waits(page).held], [false, true]);
  await pass(1);
  assert.deepEqual([wait.over, waits(page).held], [true, false]);
  page.send("pointerdown");
  await pass(pressLimit);
  assert.equal(waits(page).held, false, "nobody waited");
});

test("a pressed element that left the page holds nothing", (t) => {
  const page = opened(t);
  page.send("pointerdown");
  page.button.parentNode.removeChild(page.button);
  assert.deepEqual([waits(page).held, waits(page, null).held], [false, false]);
});

test("a new press ends the wait for one whose end was never told, and holds in its turn", async (t) => {
  const page = opened(t);
  page.send("pointerdown");
  const first = waits(page);
  page.send("pointerdown");
  await setImmediate();
  const second = waits(page);
  assert.deepEqual([first.over, second.held], [true, true]);
});

test("a document's window is listened to once, and a press adds no listener", async (t) => {
  const page = opened(t);
  const counts = () => [...types, "blur"].map((type) => page.view.listenerCount(type));
  const once = [...types, "blur"].map(() => 1);
  assert.deepEqual(counts(), once);
  watchPress(page.doc);
  for (let i = 0; i < 3; i++) {
    page.send("pointerdown");
    waits(page);
    page.send("pointerup");
    await pass(0);
    await pass(0);
  }
  assert.deepEqual(counts(), once);
});
