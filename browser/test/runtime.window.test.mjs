// Handlers on the window and the document (add-window-events): the marker
// stays on the element, the listener goes on the element's window or
// document and belongs to the element's part of the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";
import { comment, fakeFetch, h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";

// handler builds the marker of a handler of kind w (window), d (document) or
// e (element), as an object to spread into h's attributes.
const handler = (kind, event, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${event} ${JSON.stringify(payload)}` });

// ad.0 keeps the key, ad.1 the value and checked state the handler sees,
// ad.2 counts.
const table = {
  ad: [
    [(last) => (e) => { last.set(e.key()); }, "s"],
    [(last) => (e) => { last.set(`${e.value()}|${e.checked()}`); }, "s"],
    [(n) => () => { n.set($.add(n.get(), 1n)); }, "s"],
  ],
};

const last = [0, "t", ""];
const count = [1, "i", "0"];

test("a window handler listens on the window with the event's key", () => {
  const el = h("div", handler("w", "keydown", "ad.0", [last]));
  const doc = makeDocument(el);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  assert.equal(view.listenerCount("keydown"), 1);
  assert.equal(el.listenerCount("keydown"), 0);
  assert.equal(doc.listenerCount("keydown"), 0);
  view.dispatch("keydown", { key: "k" });
  assert.equal(signals.get("0").get(), "k");
});

test("a document handler listens on the document", () => {
  const el = h("p", handler("d", "visibilitychange", "ad.2", [count]));
  const doc = makeDocument(el);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  assert.equal(doc.listenerCount("visibilitychange"), 1);
  assert.equal(view.listenerCount("visibilitychange"), 0);
  doc.dispatch("visibilitychange");
  doc.dispatch("visibilitychange");
  assert.equal(signals.get("1").get(), 2n);
});

// Scenario "Value in a window handler": the generator refuses it; a marker
// written by hand reads no element.
test("a window or document handler reads no element", () => {
  const input = h("input", { value: "typed", type: "checkbox", checked: "", ...handler("w", "keyup", "ad.1", [last]) });
  const doc = makeDocument(input);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  view.dispatch("keyup", { key: "a" });
  assert.equal(signals.get("0").get(), "|false");
});

// Scenario "Navigation in place": the runtime disposes the page, then binds
// the new body, as boot does.
test("navigation in place removes the old page's listeners", () => {
  const body = h("body", {}, h("div", handler("w", "keydown", "ad.0", [last])), h("p", handler("d", "click", "ad.2", [count])));
  const doc = makeDocument(h("html", {}, body));
  const view = withWindow(doc);
  const page = start(doc, table);
  assert.equal(view.listenerCount("keydown"), 1);
  assert.equal(doc.listenerCount("click"), 1);
  page.dispose();
  assert.equal(view.listenerCount("keydown"), 0);
  assert.equal(doc.listenerCount("click"), 0);
  view.dispatch("keydown", { key: "old" });
  assert.equal(page.signals.get("0").get(), "");

  // The page comes back: its markers bind again, with fresh signals.
  const next = h("body", {}, h("div", handler("w", "keydown", "ad.0", [last])));
  body.replaceWith(next);
  const again = start(next, table);
  assert.equal(view.listenerCount("keydown"), 1);
  view.dispatch("keydown", { key: "new" });
  assert.equal(again.signals.get("0").get(), "new");
});

test("a listener removed during a dispatch does not run its handler", () => {
  const doc = makeDocument(h("div", handler("w", "keydown", "ad.2", [count])));
  const view = withWindow(doc);
  let page = null;
  view.addEventListener("keydown", () => page.dispose());
  page = start(doc, table);
  view.dispatch("keydown");
  assert.equal(page.signals.get("1").get(), 0n);
  assert.equal(view.listenerCount("keydown"), 1, "the test's own listener");
});

// Scenario "Shard rendered again": the content's window listener is replaced,
// never added twice.
test("a shard rendered again keeps one window listener, the current content's", async () => {
  const shardTable = {
    be: [[(n) => () => { n.set($.add(n.get(), 1n)); }, "s"], ...table.ad],
  };
  const content = (n) => h("div", handler("w", "keydown", "be.0", [["1:0", "i", n]]));
  const { fetch, requests } = fakeFetch((r) => [200, "text/html; charset=utf-8", `<div>${r.body.args[0][2]}</div>`]);
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), content("0"), comment("/ts#"));
  for (const text of ["a", "b", "c"]) doc.fragments.set(`<div>${text}</div>`, () => [content("10")]);
  const view = withWindow(doc);
  const owner = start(doc, shardTable, { fetch });
  // One more is the press tracker's (press.js), which hears keys on the window.
  assert.equal(view.listenerCount("keydown"), 2);
  for (const text of ["a", "b", "c"]) {
    owner.signals.get("0").set(text);
    await settle();
    assert.equal(view.listenerCount("keydown"), 2, text);
  }
  assert.equal(requests.length, 3);
  const counter = owner.signals.get('"1:0"');
  const before = counter.get();
  view.dispatch("keydown");
  assert.equal(counter.get(), before + 1n, "one handler ran");
});

test("a window marker without the page's token adds no listener", () => {
  const doc = makeDocument(h("div", { "data-ts-ad.0": `w keydown ${JSON.stringify([last])}` }));
  const view = withWindow(doc);
  startRuntime(doc, table, { token: testToken });
  assert.equal(view.listenerCount("keydown"), 0);
});

test("a window marker in a document without a window is reported and skipped", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("div", handler("w", "keydown", "ad.0", [last])));
  start(doc, table);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /binding ad\.0 skipped/);
  assert.match(String(errors[0][1]), /no window/);
});

// A kept element whose handler marker changes its kind or its event across
// renders of its shard: the old listener goes, the new one comes, on the
// new target.
test("a kept element's handler follows a changed kind and event across shard renders", async () => {
  const shardTable = { be: [[(n) => () => { n.set($.add(n.get(), 1n)); }, "s"]] };
  const n = ["1:0", "i", "0"];
  const content = (kind, event) => h("div", { id: "kept", ...handler(kind, event, "be.0", [n]) });
  const renders = { a: content("d", "click"), b: content("e", "input"), c: content("w", "keyup") };
  const { fetch } = fakeFetch((r) => [200, "text/html; charset=utf-8", `<div>${r.body.args[0][2]}</div>`]);
  const first = content("w", "keydown");
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), first, comment("/ts#"));
  for (const [text, el] of Object.entries(renders)) doc.fragments.set(`<div>${text}</div>`, () => [el]);
  const view = withWindow(doc);
  const owner = start(doc, shardTable, { fetch });
  // The press tracker (press.js) hears clicks and keys on the window, there
  // once a shard is bound: counted from it.
  const tracker = doc.listenerCount("click");
  const keys = 1;
  const counts = () => [view.listenerCount("keydown") - keys, doc.listenerCount("click") - tracker, first.listenerCount("input"), view.listenerCount("keyup")];
  assert.deepEqual(counts(), [1, 0, 0, 0]);
  owner.signals.get("0").set("a");
  await settle();
  assert.equal(doc.querySelector("div"), first, "the element is kept");
  assert.deepEqual(counts(), [0, 1, 0, 0]);
  owner.signals.get("0").set("b");
  await settle();
  assert.deepEqual(counts(), [0, 0, 1, 0]);
  owner.signals.get("0").set("c");
  await settle();
  assert.deepEqual(counts(), [0, 0, 0, 1]);
  const counter = owner.signals.get('"1:0"');
  const before = counter.get();
  view.dispatch("keydown");
  doc.dispatch("click");
  first.dispatch("input");
  view.dispatch("keyup");
  assert.equal(counter.get(), before + 1n, "only the current listener runs");
});
