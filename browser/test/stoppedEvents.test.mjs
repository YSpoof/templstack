// The runtime's own bookkeeping hears what the page's own capture listener on
// the document stops (dom.js watch): a waiting write before a link or a
// submit leaves, an outside press, a choice being made, text being edited,
// the visitor's acts. The press is press.test.mjs's, the browser's events
// browser/e2e/stoppedEvents_e2e_test.go's.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { watch } from "../dom.js";
import { loopBrake } from "../refreshBrake.js";
import { queryWriteDelay } from "../urlState.js";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected, isContentEditable
import { leaveByPress } from "./fakePress.mjs";
import { setup } from "./navigateRegionFake.mjs";
import { enter, openRecord } from "./renderWriteRecord.mjs";
import { open } from "./renderWriteFake.mjs";
import { clock } from "./taskEnd.mjs";
import { start } from "./testStart.mjs";

/**
 * stopped has the visitor make an event of type on target, in a page whose own
 * capture listener on the document, there before the runtime's, ends it with
 * stopImmediatePropagation: of all listeners only the window's of the capture
 * phase, which comes first, hear it.
 */
const stopped = (target, type, fields = {}) => target.ownerDocument.defaultView.captureEvent({ type, target, isTrusted: true, ...fields });

const text = [0, "t", "a"];
const count = [1, "i", "0"];
const table = {
  a0: [
    [(s) => s.get(), "s"], // a0.0: a value
    [(n) => () => n.set(n.get() + 1n), "s"], // a0.1: counts
  ],
};
const model = (options) => ({ "data-ts-model": `${JSON.stringify([text])} ${options}` });
const value = { "data-ts-a0.0": `b value ${JSON.stringify([text])}` };

/** opened is a page of nodes in a window, bound. */
const opened = (t, ...nodes) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
  const view = withWindow(doc);
  const page = start(doc, table);
  return { doc, view, signal: (id) => page.signals.get(id).get() };
};

test("a stopped click on a link makes the write that waits for the press, before the link is followed", (t) => {
  const [field, link, button] = [h("input", model("lazy")), h("a", { href: "/b" }), h("button", {})];
  const p = opened(t, field, link, button);
  leaveByPress(p.doc, field, "typed", link);
  assert.equal(p.signal("0"), "a", "the write waits");
  stopped(button, "click", { composedPath: () => [button] });
  assert.equal(p.signal("0"), "a", "a click elsewhere leaves nothing");
  stopped(link, "click", { composedPath: () => [link] });
  assert.equal(p.signal("0"), "typed");
});

for (const options of ["lazy", "debounce:300"]) {
  test(`${options}: a stopped submit has the hidden field carry what is typed in the focused field, and what waits for a press`, (t) => {
    for (const parked of [false, true]) {
      const [field, hidden, button] = [h("input", model(options)), h("input", { type: "hidden", value: "a", ...value }), h("button", {})];
      const form = h("form", {}, field, hidden, button);
      const p = opened(t, form);
      if (parked) leaveByPress(p.doc, field, "typed", button);
      else {
        p.doc.activeElement = field;
        field.typeInto("typed", 5, 5, { isTrusted: true });
      }
      assert.equal(hidden.value, "a", "the write waits");
      stopped(form, "submit");
      assert.deepEqual([p.signal("0"), hidden.value], ["typed", "typed"], `parked ${parked}`);
      mock.timers.reset();
    }
  });
}

test("a submit makes the waiting write of the focused field outside its form, also a script's and one the page prevents", (t) => {
  const [field, hidden] = [h("input", model("debounce:300")), h("input", { type: "hidden", value: "a", ...value })];
  const form = h("form", {}, hidden);
  const p = opened(t, field, form);
  p.doc.activeElement = field;
  field.typeInto("typed", 5, 5, { isTrusted: true });
  p.doc.dispatchEvent({ type: "submit", target: form, isTrusted: true, defaultPrevented: true });
  assert.deepEqual([p.signal("0"), hidden.value], ["typed", "typed"]);
});

test("a drag begun inside with a stopped pointerdown and released outside is no click outside", (t) => {
  const field = h("input", {});
  const [menu, elsewhere] = [h("div", on("click/outside", "a0.1", [count]), field), h("p", {})];
  const p = opened(t, menu, elsewhere);
  const click = () => p.doc.dispatchEvent({ type: "click", target: elsewhere });
  stopped(field, "pointerdown");
  click();
  assert.equal(p.signal("1"), 0n);
  stopped(elsewhere, "pointerdown");
  click();
  assert.equal(p.signal("1"), 1n);
  stopped(field, "pointerdown", { target: p.view });
  click();
  assert.equal(p.signal("1"), 2n, "a pointerdown a script dispatches on the window itself");
});

test("a drag begun inside whose pointerdown and click are both stopped leaves the next click outside, a script's or a key's, one", (t) => {
  const field = h("input", {});
  const [menu, elsewhere] = [h("div", on("click/outside", "a0.1", [count]), field), h("p", {})];
  const p = opened(t, menu, elsewhere);
  stopped(field, "pointerdown");
  stopped(elsewhere, "click");
  p.doc.dispatchEvent({ type: "click", target: elsewhere });
  assert.equal(p.signal("1"), 1n);
});

test("a stopped change of a select finishes the choice, and its move starts", async (t) => {
  const s = await openRecord(t, "history", { draft: "", guarded: false, page: { nodes: () => [h("select", { id: "pick", "data-ts-model": '[["0:5"]]' }, h("option", { value: "" }), h("option", { value: "a" }))] } });
  enter(s.at("pick"), "a");
  await s.wait(0);
  assert.deepEqual(s.paths(), [], "the choice is being made");
  stopped(s.at("pick"), "change");
  await s.wait(0);
  assert.deepEqual([s.paths(), s.now()], [["/a?q=a"], ["/a?q=a", "1", "1"]]);
});

test("a stopped input in editable content counts as edited: a render does not drop it", async (t) => {
  const s = await open(t, "history", { box: "layout", more: () => ({ nodes: [h("div", { id: "free", contenteditable: "" }, "text")] }) });
  const heading = s.doc.querySelector("h1");
  stopped(s.doc.getElementById("free"), "input");
  s.typed("q", "a");
  await s.wait(5000);
  assert.deepEqual([s.address(), s.doc.querySelector("h1") === heading], ["/a?q=a", true]);
});

test("a stopped end of a composition has the render that waited for it made at once", async (t) => {
  const s = await open(t, "history", { box: "id" });
  s.type("a");
  stopped(s.box(), "compositionstart");
  await s.wait(queryWriteDelay);
  assert.deepEqual(s.paths(), [], "waits for the composition");
  stopped(s.box(), "compositionend");
  await s.wait(0);
  assert.deepEqual(s.paths(), ["/a?q=a"]);
});

test("the brake counts a stopped act of the visitor's", (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  t.mock.method(console, "error", () => {});
  const button = h("button", {});
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  withWindow(doc);
  let resumed = 0;
  const brake = loopBrake(doc, () => resumed++);
  const render = () => {
    const may = brake.passes(true, Date.now(), ["q"], "/a");
    brake.ended();
    return may;
  };
  const six = () => Array.from({ length: 6 }, render);
  assert.deepEqual(six(), [true, true, true, true, true, false]);
  stopped(button, "keydown", { isTrusted: false });
  assert.deepEqual([resumed, render()], [0, false], "a script's event is none");
  stopped(button, "keydown", { key: "a" });
  assert.deepEqual([resumed, render()], [1, true]);
});

// The order of the window's listeners is that of their registration: the
// press is noted first, and a control's choice (picker.js) before the move it
// makes (navigateMove.js).
test("the window's listeners run in order: the press, what holds a render, the brake, the choice, its move", async (t) => {
  const order = new Map(); // type -> the modules that listen for it, in order
  const depth = Error.stackTraceLimit;
  Error.stackTraceLimit = 30;
  t.after(() => (Error.stackTraceLimit = depth));
  const before = (window) => {
    const { addEventListener } = window;
    window.addEventListener = (type, listener, options) => {
      const [, module] = /browser\/(press|renderHold|refreshBrake|picker|navigateMove)\.js/.exec(new Error().stack) ?? [];
      if (options?.capture === true && module !== undefined) order.set(type, [...(order.get(type) ?? []), module]);
      addEventListener(type, listener, options);
    };
  };
  await setup(t, { before });
  const all = ["press", "renderHold", "refreshBrake", "picker", "navigateMove"];
  const heard = (type) => [...new Set(order.get(type))];
  assert.deepEqual([heard("change"), heard("input"), heard("keydown")], [all, all, all]);
  assert.deepEqual([heard("focusout"), heard("pointerdown")], [["renderHold", "picker", "navigateMove"], ["press", "refreshBrake", "picker"]]);
});

test("watch listens on the window, not to what is dispatched on it, until its remover runs; on a document without one", () => {
  const button = h("button", {});
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  const heard = [];
  const note = (event) => heard.push(event.type);
  const send = (type, target = button) => doc.dispatchEvent({ type, target });
  const alone = watch(doc, ["click", "input"], note);
  send("click");
  send("input");
  alone();
  send("click");
  assert.deepEqual(heard.splice(0), ["click", "input"]);
  const view = withWindow(doc);
  const stop = watch(doc, ["click", "input"], note, { passive: true });
  assert.deepEqual([view.listenerCount("click"), doc.listenerCount("click")], [1, 0]);
  send("click");
  send("input", view);
  stop();
  send("click");
  assert.deepEqual([heard, view.listenerCount("click"), view.listenerCount("input")], [["click"], 0, 0]);
});
