// A page's signal table (add-signal-table): references resolve in it, the
// declared type is checked on every reference, the token decides which
// table counts, a page without its table binds nothing that refers to it,
// and the table leaves the document once read.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { scopedSignals } from "../shardRequest.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { bound, comment, h, makeDocument, on, testToken, withToken } from "./fakeDom.mjs";
import { pageTable } from "./markerFake.mjs";
import { pageTableOf } from "../signalTable.js";

const runs = { total: 0 };
const clicked = [];
const table = {
  c: [
    [(n) => () => n.set($.add(n.get(), 1n)), ["si"]], // c.0: add one
    [(n) => n.get(), ["si"]], // c.1: show an int
    [(n) => n.get(), ["st"]], // c.2: show a string
    [(n) => (runs.total++, n.get() + 1n), ["si"]], // c.3: total, derived
    [(t, d) => t.get() + d.get(), ["si", "si"]], // c.4: show two
    [(n) => n.get() * 2n, ["si"]], // c.5: double, derived
    [(f) => f.error("Name"), ["F"]], // c.6: a form's error
    [(f) => () => f.reset(), ["F"]], // c.7: reset a form
    [(v) => v, ["t"]], // c.8: a plain value
    [(n) => String(n.get()), ["si"]], // c.9: an attribute
    [(v) => () => clicked.push(v), ["t"]], // c.10: a handler of a plain value
  ],
};

// texts returns the texts of the page outside its comments, in order.
const texts = (node) => {
  const out = [];
  const visit = (n) => {
    if (n.nodeType === 3) out.push(n.data);
    for (const child of n.childNodes ?? []) visit(child);
  };
  visit(node);
  return out;
};

// tableComments returns the ts= comments under node.
const tableComments = (node) => {
  const out = [];
  const visit = (n) => {
    if (n.nodeType === 8 && n.data.startsWith("ts=")) out.push(n);
    for (const child of n.childNodes ?? []) visit(child);
  };
  visit(node);
  return out;
};

const click = (el) => el.dispatch("click");

test("two markers, one signal", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "3");
  const one = h("button", on("click", "c.0", [n]));
  const two = h("button", on("click", "c.0", [n]));
  const doc = makeDocument(h("body", {}, one, two, ...reactive("c.1", [n], "3"), p.comment()));
  const { signals } = start(doc, table);
  assert.equal(signals.size, 1);
  click(one);
  click(two);
  await settle();
  assert.equal(signals.get("0").get(), 5n);
  assert.deepEqual(texts(doc), ["5"]);
});

test("two expected types: the first binding works, the second is skipped and reported", async (t) => {
  const errors = captureErrors(t);
  const p = pageTable();
  const n = p.sig(0, "i", "3");
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [n], "3"), ...reactive("c.2", [n], "3"), p.comment()));
  const { signals } = start(doc, table);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /binding c\.2 skipped/);
  assert.match(String(errors[0][1]), /another type/);
  signals.get("0").set(4n);
  await settle();
  assert.deepEqual(texts(doc), ["4", "3"]);
});

test("a head marker before the table is bound on load", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "0");
  const meta = h("meta", { name: "x", ...bound("content", "c.9", [n]) });
  const doc = makeDocument(h("html", {}, h("head", {}, meta), h("body", {}, h("p", {}, "x"), p.comment())));
  const { signals } = start(doc, table);
  signals.get("0").set(2n);
  await settle();
  assert.equal(meta.getAttribute("content"), "2");
});

test("navigation in place: the new page's signal holds its own table's value", () => {
  const first = pageTable();
  const old = makeDocument(h("body", {}, ...reactive("c.1", [first.sig(0, "i", "1")], "1"), first.comment()));
  const page = start(old, table);
  assert.equal(page.signals.get("0").get(), 1n);
  page.dispose();
  const next = pageTable();
  const body = h("body", {}, ...reactive("c.1", [next.sig(0, "i", "7")], "7"), next.comment());
  makeDocument(h("html", {}, body));
  const { signals } = start(body, table);
  assert.equal(signals.get("0").get(), 7n);
  assert.equal(tableComments(body).length, 0);
});

test("an identity missing from the table skips that binding alone, naming its reference", async (t) => {
  const errors = captureErrors(t);
  const p = pageTable();
  const n = p.sig(0, "i", "1");
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [[7]], "?"), ...reactive("c.1", [n], "1"), p.comment()));
  const { signals } = start(doc, table);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /binding c\.1 skipped/);
  assert.match(String(errors[0][1]), /identity 7/);
  assert.ok(!signals.has("7"));
  signals.get("0").set(2n);
  await settle();
  assert.deepEqual(texts(doc), ["?", "2"]);
});

test("a page entry that only a whole kept element refers to creates no signal; a shard's entry is held", (t) => {
  captureErrors(t);
  const p = pageTable();
  const n = p.sig(0, "i", "1");
  const hidden = p.sig(4, "i", "9");
  const shard = p.sig("1:5", "i", "9");
  const kept = h("div", { id: "k", "data-templstack-keep": testToken }, ...reactive("c.1", [hidden], "9"), ...reactive("c.1", [shard], "9"));
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [n], "1"), kept, p.comment()));
  const { signals } = start(doc, table);
  assert.deepEqual([...signals.keys()], ["0", '"1:5"']);
  assert.deepEqual(scopedSignals(signals, "1"), { "1:5": ["i", "9"] }, "a shard's state is sent, as every State of a shard");
});

test("form errors from the table: both fields show them, one form state", async () => {
  const p = pageTable();
  const f = p.form("shop.order", { Name: "is required" });
  const reset = h("button", on("click", "c.7", [f]));
  const doc = makeDocument(h("body", {}, ...reactive("c.6", [f], "is required"), ...reactive("c.6", [f], "is required"), reset, p.comment()));
  start(doc, table);
  click(reset);
  await settle();
  assert.deepEqual(texts(doc), ["", ""], "a reset through one capture clears what both show: one state");
});

test("the table is removed from the document once read, and the page works", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "0");
  const button = h("button", on("click", "c.0", [n]));
  const doc = makeDocument(h("body", {}, button, ...reactive("c.1", [n], "0"), p.comment()));
  start(doc, table);
  assert.equal(tableComments(doc).length, 0);
  click(button);
  await settle();
  assert.deepEqual(texts(doc), ["1"]);
});

test("a forged table in user HTML, after the real one, is ignored", async (t) => {
  captureErrors(t);
  const p = pageTable();
  const n = p.sig(0, "i", "3");
  const forged = '{"s":[[0,"i","99"]]}';
  const body = withToken(h("body", {}, ...reactive("c.1", [n], "3"), p.comment()));
  // The user's comments, after the page's own table, keep what they hold.
  body.appendChild(h("div", { class: "comment" }, comment(`ts= AAAAAAAAAAAAAAAAAAAAAAAAAA ${forged}`), comment(`ts= ${forged}`), comment(`ts=  ${forged}`)));
  const doc = makeDocument(body);
  const { signals } = start(doc, table, { token: testToken });
  assert.equal(signals.get("0").get(), 3n);
  assert.equal(tableComments(doc).length, 3, "the forged comments stay, as data");
});

test("identity twice: nothing that refers to the table binds, one report", (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(
    h("body", {}, ...reactive("c.1", [[0]], "3"), h("button", on("click", "c.0", [[0]])), ...reactive("c.8", ["plain"], "plain"), comment('ts= {"s":[[0,"i","3"],[0,"i","4"]]}')),
  );
  const { signals } = start(doc, table);
  assert.equal(signals.size, 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /malformed signal table/);
});

test("a page cut in transit: none of forty bind, one error, the rest binds", async (t) => {
  const errors = captureErrors(t);
  const markers = [];
  for (let i = 0; i < 40; i++) markers.push(...reactive("c.1", [[i % 3]], "x"));
  const n = [0];
  const button = h("button", on("click", "c.0", [n]));
  const plain = h("button", on("click", "c.10", ["plain"]));
  const doc = makeDocument(h("body", {}, ...markers, button, plain));
  const { signals } = start(doc, table);
  assert.equal(signals.size, 0, "no signal is created");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /signal table is missing/);
  click(button); // not bound: nothing happens
  clicked.length = 0;
  click(plain);
  await settle();
  assert.equal(signals.size, 0);
  assert.deepEqual(clicked, ["plain"], "a marker that captures no signal binds");
});

test("a table the browser received as text binds nothing and reports once", (t) => {
  const errors = captureErrors(t);
  const p = pageTable();
  const n = p.sig(0, "i", "1");
  // An author's plaintext element made the table text.
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [n], "1"), h("plaintext", {}, `<!--ts= ${testToken} ${p.data()}-->`)));
  const { signals } = start(doc, table);
  assert.equal(signals.size, 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /signal table is missing/);
});

test("derived value captured twice on a page: one computation per change", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "1");
  const total = p.derived(1, "c.3", [n]);
  const double = p.derived(2, "c.5", [total]);
  const doc = makeDocument(h("body", {}, ...reactive("c.4", [total, double], "6"), ...reactive("c.1", [total], "2"), p.comment()));
  const { signals } = start(doc, table);
  runs.total = 0;
  signals.get("0").set(2n);
  await settle();
  assert.equal(runs.total, 1);
  assert.deepEqual(texts(doc), ["9", "3"]);
});

test("chain of derived values: both texts follow the signal", async () => {
  const p = pageTable();
  const a = p.sig(0, "i", "1");
  const b = p.derived(1, "c.5", [a]);
  const c = p.derived(2, "c.5", [b]);
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [c], "4"), ...reactive("c.4", [c, b], "6"), p.comment()));
  const { signals } = start(doc, table);
  signals.get("0").set(3n);
  await settle();
  assert.deepEqual(texts(doc), ["12", "18"]);
});

test("a derived value that captures itself is skipped and reported, without a loop", (t) => {
  const errors = captureErrors(t);
  const p = pageTable();
  p.derived(1, "c.5", [[2]]);
  p.derived(2, "c.5", [[1]]);
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [[1]], "?"), p.comment()));
  start(doc, table);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /captures itself/);
});

test("a value set during the render: the browser starts from the table's first value, the texts stay", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "1");
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [n], "1"), ...reactive("c.1", [n], "2"), p.comment()));
  const { signals } = start(doc, table);
  assert.equal(signals.get("0").get(), 1n);
  assert.deepEqual(texts(doc), ["1", "2"], "the first run writes nothing");
  signals.get("0").set(3n);
  await settle();
  assert.deepEqual(texts(doc), ["3", "3"]);
});

test("the parsed table is dropped once the binding pass ends", async () => {
  const p = pageTable();
  const n = p.sig(0, "i", "0");
  const button = h("button", on("click", "c.0", [n]));
  const doc = makeDocument(h("body", {}, button, p.comment()));
  const { signals } = start(doc, table);
  const state = pageTableOf(doc);
  assert.equal(state.problem, "released");
  assert.equal(state.signals, null);
  assert.equal(state.forms, null);
  click(button);
  await settle();
  assert.equal(signals.get("0").get(), 1n, "the bound handler works without the table");
});
