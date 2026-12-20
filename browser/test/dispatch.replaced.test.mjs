// rx.Dispatch from a handler whose element an update replaced while the
// handler awaited (docs/handlers.md, "Events of the application"): the
// event starts from the nearest node still in the document on the path the
// element had when the handler started; from the element itself while it
// is connected.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { Element, comment, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { install, resize } from "./fakeObservers.mjs";

// The fake DOM does not bubble: here a bubbling event goes on up the
// parents, as in a browser, for every test of this file.
const NodeProto = Object.getPrototypeOf(Element.prototype);
const own = NodeProto.dispatchEvent;
NodeProto.dispatchEvent = function (event) {
  for (let node = this; node; node = event.bubbles ? node.parentNode : null) own.call(node, event);
  return true;
};

// gate holds every handler of the table at its await, as an awaited browser
// call (ui.CopyTextOf) does, until a test resolves it.
let gate = Promise.withResolvers();
const table = {
  c: [
    [() => async (e) => { await gate.promise; $.dispatch(e, "app:copied", "row 1"); }, ""],
    [() => async (w, h, run$) => { await gate.promise; $.dispatch(run$, "app:sized", `${w}`); }, ""],
    [() => async (e$) => { await gate.promise; $.dispatch(e$, "app:mounted"); }, ""],
    [(note) => (e) => { note.set(e.detail()); }, "s"],
    [(s) => s.get(), "s"],
    [() => async (v, run$) => { await gate.promise; $.dispatch(run$, "app:status", v); }, ""],
  ],
};
const marker = (field, ref) => ({ [`data-ts-${ref}`]: `t ${field} []` });

// page is <html><body><main><ul><li><button/></li></ul></main></body></html>
// with the button's click handler, an on.Event handler of app:copied on main
// that keeps the detail in signal 0, and a log of who heard app:copied.
const page = (t, button = h("button", on("click", "c.0", []))) => {
  gate = Promise.withResolvers();
  const errors = captureErrors(t);
  const li = h("li", {}, button);
  const ul = h("ul", {}, li);
  const main = h("main", on("app:copied", "c.3", [[0, "t", ""]]), ul);
  const body = h("body", {}, main);
  const doc = makeDocument(h("html", {}, body));
  const heard = [];
  const listen = (name, node, type = "app:copied") => node.addEventListener(type, (e) => heard.push([name, e.detail]));
  for (const [name, node] of Object.entries({ button, li, ul, main, body, doc })) listen(name, node);
  const { signals } = start(doc, table);
  return { errors, signals, note: signals.get("0"), doc, body, main, ul, li, button, heard, listen };
};

test("an element replaced during the await: its nearest connected ancestor dispatches, and the document hears it", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settle();
  // A live swap replaces the list's content: the old row leaves the document.
  const fresh = h("li", {}, h("button"));
  p.li.replaceWith(fresh);
  p.listen("new row", fresh);
  p.listen("new button", fresh.firstChild);
  gate.resolve();
  await settle();
  assert.deepEqual(p.heard, [
    ["ul", "row 1"],
    ["main", "row 1"],
    ["body", "row 1"],
    ["doc", "row 1"],
  ]);
  assert.equal(p.note.get(), "row 1", "the on.Event handler of main");
  assert.deepEqual(p.errors, []);
});

test("an element still connected dispatches itself", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settle();
  gate.resolve();
  await settle();
  assert.deepEqual(
    p.heard.map(([name]) => name),
    ["button", "li", "ul", "main", "body", "doc"],
  );
  assert.deepEqual(p.errors, []);
});

test("an element moved elsewhere in the document dispatches from its new place", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settle();
  p.main.appendChild(p.button);
  gate.resolve();
  await settle();
  assert.deepEqual(
    p.heard.map(([name]) => name),
    ["button", "main", "body", "doc"],
  );
  assert.deepEqual(p.errors, []);
});

test("the whole chain up to body replaced: the document dispatches", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settle();
  p.body.replaceWith(h("body"));
  gate.resolve();
  await settle();
  assert.deepEqual(p.heard, [["doc", "row 1"]]);
  assert.deepEqual(p.errors, []);
});

test("a window handler dispatches from the window, as before", async (t) => {
  gate = Promise.withResolvers();
  const errors = captureErrors(t);
  const el = h("div", { "data-ts-c.0": "w app:ping []" });
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc);
  const heard = [];
  view.addEventListener("app:copied", (e) => heard.push(e.detail));
  start(doc, table);
  view.dispatch("app:ping", { currentTarget: view });
  await settle();
  el.parentNode.removeChild(el);
  gate.resolve();
  await settle();
  assert.deepEqual(heard, ["row 1"]);
  assert.deepEqual(errors, []);
});

test("a trigger with values whose element was removed during the await dispatches from its old parent", async (t) => {
  install(t);
  const p = page(t, h("button", marker("size", "c.1")));
  p.listen("ul", p.ul, "app:sized");
  p.listen("doc", p.doc, "app:sized");
  resize(p.button, 20, 10);
  await settle();
  p.ul.removeChild(p.li);
  gate.resolve();
  await settle();
  assert.deepEqual(p.heard, [
    ["ul", "20"],
    ["doc", "20"],
  ]);
  assert.deepEqual(p.errors, []);
});

test("a trigger without values whose element was removed during the await dispatches from its old parent", async (t) => {
  const p = page(t, h("button", marker("mount", "c.2")));
  p.listen("main", p.main, "app:mounted");
  await settle();
  p.main.removeChild(p.ul);
  gate.resolve();
  await settle();
  assert.deepEqual(p.heard, [["main", ""]]);
  assert.deepEqual(p.errors, []);
});

// An Effect's function dispatches from the element its marker stands in
// (the span), or from that element's path at the run's start.
const effect = () => h("span", {}, comment(`ts! c.4 c.5 ${JSON.stringify([[[9, "t", ""]], []])}`));
const effectPage = (t) => {
  const p = page(t, effect());
  for (const [name, node] of Object.entries({ span: p.button, ul: p.ul, doc: p.doc })) p.listen(name, node, "app:status");
  return p;
};

test("an Effect whose element was replaced during the await dispatches from its old parent", async (t) => {
  const p = effectPage(t);
  p.signals.get("9").set("done");
  await settle();
  p.li.replaceWith(h("li"));
  gate.resolve();
  await settle();
  assert.deepEqual(p.heard, [
    ["ul", "done"],
    ["doc", "done"],
  ]);
  assert.deepEqual(p.errors, []);
});

test("an Effect whose element is still connected dispatches from it", async (t) => {
  const p = effectPage(t);
  p.signals.get("9").set("done");
  await settle();
  gate.resolve();
  await settle();
  assert.deepEqual(
    p.heard.map(([name]) => name),
    ["span", "ul", "doc"],
  );
  assert.deepEqual(p.errors, []);
});
