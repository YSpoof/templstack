// Element references (add-refs): data-ts-ref names an element, a capture of
// type r acts on it from a handler.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";
import { Element, comment, fakeFetch, h, makeDocument, testToken } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";

// d0.0 focuses the ref, d0.1 opens it as a modal, d0.2 scrolls to it, d0.3
// submits it. dom.js caches the members it found, so a test that stubs a
// method (withMethod) must be the only one to call it.
const table = {
  d0: [
    [(r) => () => { r.focus(); }, ["r"]],
    [(r) => () => { r.showModal(); }, ["r"]],
    [(r) => () => { r.scrollIntoView(); }, ["r"]],
    [(r) => () => { r.requestSubmit(); }, ["r"]],
    [(r, n) => () => { r.hidePopover(); n.set(n.get() + 1n); }, ["r", "si"]],
  ],
};
const click = (index, id) => ({ [`data-ts-d0.${index}`]: `e click ${JSON.stringify([id])}` });

// withMethod gives fake elements the DOM method name for the test, which
// records its calls.
const withMethod = (t, name) => {
  const calls = [];
  Element.prototype[name] = function (...args) {
    calls.push([this, ...args]);
  };
  t.after(() => {
    delete Element.prototype[name];
  });
  return calls;
};

// Scenario "Focus a field".
test("a handler focuses the element its ref names", () => {
  const input = h("input", { "data-ts-ref": "0" });
  const button = h("button", click(0, 0));
  const doc = makeDocument(input, button);
  start(doc, table);
  button.dispatch("click");
  assert.equal(doc.activeElement, input);
});

// Scenario "Modal dialog"; scrollIntoView gets its constant argument.
test("methods call one DOM method with their constant arguments", (t) => {
  const shown = withMethod(t, "showModal");
  const scrolled = withMethod(t, "scrollIntoView");
  const dialog = h("dialog", { "data-ts-ref": "3" });
  const open = h("button", click(1, 3));
  const scroll = h("button", click(2, 3));
  start(makeDocument(dialog, open, scroll), table);
  open.dispatch("click");
  scroll.dispatch("click");
  assert.deepEqual(shown, [[dialog]]);
  assert.deepEqual(scrolled, [[dialog, { block: "nearest", inline: "nearest" }]]);
});

// Scenario "Element gone".
test("a method does nothing when the element is not in the page", (t) => {
  const errors = captureErrors(t);
  const input = h("input", { "data-ts-ref": "0" });
  const button = h("button", click(0, 0));
  const doc = makeDocument(input, button);
  start(doc, table);
  doc.removeChild(input);
  button.dispatch("click");
  assert.equal(doc.activeElement, null);
  assert.equal(errors.length, 0);
});

test("a method the element lacks does nothing, logged once in development mode only", (t) => {
  const errors = captureErrors(t);
  for (const dev of [false, true]) {
    const p = h("p", { "data-ts-ref": "0" });
    const button = h("button", click(3, 0));
    start(makeDocument(p, button), table, { dev });
    button.dispatch("click");
    button.dispatch("click");
  }
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: ref 0: <p> has no method requestSubmit");
});

// Scenario "Shard rendered again": the ref names the element of the new
// content.
test("in a shard rendered again the ref names the new content's element", async () => {
  const content = (tag) => [h(tag, { "data-ts-ref": "1:0" }), h("button", click(0, "1:0"))];
  const { fetch } = fakeFetch(() => [200, "text/html; charset=utf-8", "<p>new</p>"]);
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), ...content("input"), comment("/ts#"));
  doc.fragments.set("<p>new</p>", () => content("textarea"));
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("again");
  await settle();
  const field = doc.querySelector("textarea");
  assert.ok(field, "the new content is in the page");
  doc.querySelector("button").dispatch("click");
  assert.equal(doc.activeElement, field);
});

// Scenario "Forged ref marker".
test("a ref marker without the page's token, or malformed, names nothing", (t) => {
  const errors = captureErrors(t);
  const input = h("input", { "data-ts-ref": `${testToken} 0` });
  const forged = h("input", { "data-ts-ref": "0" });
  const bad = h("input", { "data-ts-ref": `${testToken} x` });
  const button = h("button", { "data-ts-d0.0": `${testToken} e click [0]` });
  const doc = makeDocument(input, forged, bad, button);
  startRuntime(doc, table, { token: testToken });
  button.dispatch("click");
  assert.equal(doc.activeElement, input);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: binding data-ts-ref skipped");
});

test("a payload whose ref is not an identity binds nothing", (t) => {
  const errors = captureErrors(t);
  const button = h("button", { "data-ts-d0.0": `e click ${JSON.stringify([-1])}` });
  start(makeDocument(button), table);
  assert.equal(button.listenerCount("click"), 0);
  assert.match(String(errors[0][0]), /binding d0\.0 skipped/);
});

// hidePopover throws without the popover attribute, showModal on an open
// dialog: the method does nothing, the handler goes on, and development
// mode says so once per ref and method.
test("a method that throws does nothing, and development mode logs it once", (t) => {
  const errors = captureErrors(t);
  Element.prototype.hidePopover = function () {
    throw Object.assign(new Error("not a popover"), { name: "NotSupportedError" });
  };
  t.after(() => {
    delete Element.prototype.hidePopover;
  });
  for (const dev of [false, true]) {
    const p = h("p", { "data-ts-ref": "0" });
    const button = h("button", { "data-ts-d0.4": `e click ${JSON.stringify([0, [1, "i", "0"]])}` });
    const { signals } = start(makeDocument(p, button), table, { dev });
    button.dispatch("click");
    button.dispatch("click");
    assert.equal(signals.get("1").get(), 2n, `the handler went on, dev ${dev}`);
  }
  assert.deepEqual(errors, [["templstack: ref 0: hidePopover failed: NotSupportedError"]]);
});

// shardPage starts a page whose shard holds what content(variant) builds,
// with a button outside the shard that focuses ref "1:0"; render(variant)
// renders the shard again with that variant.
const shardPage = (content) => {
  const button = h("button", click(0, "1:0"));
  const { fetch } = fakeFetch((r) => [200, "text/html; charset=utf-8", `<p>${r.body.args[0][2]}</p>`]);
  const doc = makeDocument(button, comment(`ts# panel 1 ${JSON.stringify([[0, "t", "first"]])}`), ...content("first"), comment("/ts#"));
  for (const variant of ["kept", "unnamed", "gone"]) doc.fragments.set(`<p>${variant}</p>`, () => content(variant));
  const owner = start(doc, table, { fetch });
  const render = async (variant) => {
    owner.signals.get("0").set(variant);
    await settle();
  };
  return { doc, button, render };
};

test("a kept element bound again keeps its ref; an element the new content no longer names loses it", async () => {
  const content = (variant) => {
    if (variant === "gone") return [h("p", {}, "no field")];
    return [h("input", variant === "unnamed" ? {} : { "data-ts-ref": "1:0" })];
  };
  const { doc, button, render } = shardPage(content);
  const field = doc.querySelector("input");
  await render("kept");
  assert.equal(doc.querySelector("input"), field, "the morph keeps the element");
  button.dispatch("click");
  assert.equal(doc.activeElement, field, "bound again, the ref names it");
  button.focus();
  await render("unnamed");
  assert.equal(doc.querySelector("input"), field, "kept, without its marker");
  button.dispatch("click");
  assert.notEqual(doc.activeElement, field, "its owner was disposed: the entry is gone");
  await render("gone");
  button.dispatch("click");
  assert.equal(doc.querySelector("input"), null);
});
