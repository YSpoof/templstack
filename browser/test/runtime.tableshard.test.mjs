// A shard answer's signal table (add-signal-table): the new content binds
// against it, it never enters the document, also when the morph fails, a
// nested shard's argument resolves in it, the server's value wins and the
// browser's kept value still wins over it, and a form keeps the page's
// state.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { serverUrl } from "../procedure.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { Element, comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { pageTable } from "./markerFake.mjs";
import { pageTableOf } from "../signalTable.js";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const table = {
  a: [
    [(n) => n.get(), ["st"]], // a.0: show a string
    [(n) => n.get(), ["si"]], // a.1: show an int
    [(f) => f.error("Name"), ["F"]], // a.2: a form's error
  ],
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
const shown = (doc) => doc.childNodes.filter((n) => n.nodeType === 3).map((n) => n.data);

// shardPage is a page with the shard "part" (instance 1, argument signal 5
// from the page's table) around content, and a fake fetch.
const shardPage = (content, more = (p) => p) => {
  const { fetch, requests } = fakeFetch();
  const p = pageTable();
  const arg = p.sig(5, "t", "a");
  more(p);
  const doc = makeDocument(comment(`ts# part 1 ${JSON.stringify([arg])}`), ...content(p), comment("/ts#"), p.comment());
  const owner = start(doc, table, { fetch });
  return { doc, requests, signals: owner.signals };
};
// answer answers request with nodes and the answer's own table.
const answer = (request, doc, nodes, html = "again") => {
  doc.fragments.set(html, nodes);
  request.respond(200, "text/html", html);
};

// Stubborn throws when an attribute is removed, which makes a morph fail.
class Stubborn extends Element {
  removeAttribute() {
    throw new DOMException("cannot remove", "InvalidStateError");
  }
  removeAttributeNS() {
    throw new DOMException("cannot remove", "InvalidStateError");
  }
}

test("shard answers: bound against their table, which never enters the document, also after a failed morph", async (t) => {
  const errors = captureErrors(t);
  const stubborn = new Stubborn("p");
  stubborn.setAttribute("data-x", "1");
  const { doc, requests, signals } = shardPage((p) => [h("i", {}), ...reactive("a.0", [p.sig("1:0", "t", "x")], "x")]);
  assert.equal(tableComments(doc).length, 0);
  for (const value of ["one", "two"]) {
    signals.get("5").set(value);
    await settle();
    const p = pageTable();
    const r = p.sig("1:0", "t", value);
    const content = value === "two" ? [stubborn] : [h("i", {})];
    answer(requests.at(-1), doc, () => [...content, ...reactive("a.0", [r], value), p.comment()], value);
    await settle();
    assert.equal(tableComments(doc).length, 0, value);
    assert.deepEqual(shown(doc), [value]);
  }
  // The stubborn element is on the page now; the next morph removes its
  // attribute and fails: the content is replaced from a fresh parse.
  signals.get("5").set("three");
  await settle();
  const p = pageTable();
  const r = p.sig("1:0", "t", "three");
  answer(requests.at(-1), doc, () => [h("p", {}, "new"), ...reactive("a.0", [r], "three"), p.comment()], "three");
  await settle();
  assert.ok(errors.some(([text]) => /could not be updated in place/.test(String(text))), "the morph failed");
  assert.equal(tableComments(doc).length, 0, "no table after the fallback");
  signals.get('"1:0"').set("four");
  await settle();
  assert.deepEqual(shown(doc), ["four"], "the fallback's content is bound against the answer's table");
  assert.ok(errors.every(([text]) => !/signal table/.test(String(text))), "no table error");
});

test("a nested shard's argument resolves in the answer's table; it sends nothing", async () => {
  const { doc, requests, signals } = shardPage((p) => reactive("a.0", [p.sig("1:0", "t", "x")], "x"));
  signals.get("5").set("b");
  await settle();
  const p = pageTable();
  const inner = p.sig("1:0", "t", "x");
  answer(requests[0], doc, () => [comment(`ts# inner 1.1 ${JSON.stringify([inner])}`), ...reactive("a.0", [inner], "x"), comment("/ts#"), p.comment()]);
  await settle();
  assert.deepEqual(
    requests.map((r) => r.url),
    [serverUrl("/_templstack/shard/part")],
  );
  signals.get('"1:0"').set("y");
  await settle();
  assert.equal(requests.at(-1).url, serverUrl("/_templstack/shard/inner"), "the nested shard follows its argument");
});

test("the server's value in the answer's table wins", async () => {
  const { doc, requests, signals } = shardPage((p) => reactive("a.0", [p.sig("1:0", "t", "milk")], "milk"));
  signals.get("5").set("b");
  await settle();
  // The argument placed as [5] goes with the browser's value.
  assert.deepEqual(requests[0].body.args, [[5, "t", "b"]]);
  assert.deepEqual(requests[0].body.signals, { "1:0": ["t", "milk"] });
  const p = pageTable();
  answer(requests[0], doc, () => [...reactive("a.0", [p.sig("1:0", "t", "")], ""), p.comment()]);
  await settle();
  assert.equal(signals.get('"1:0"').get(), "");
});

test("a kept value read through the table: the browser's value shows, one follow-up request", async () => {
  const { doc, requests, signals } = shardPage((p) => reactive("a.1", [p.sig("1:0", "i", "1")], "1"));
  signals.get("5").set("b");
  await settle();
  signals.get('"1:0"').set(5n); // the visitor changes it while the request is under way
  await settle();
  const p = pageTable();
  answer(requests[0], doc, () => [...reactive("a.1", [p.sig("1:0", "i", "1")], "1"), p.comment()]);
  await settle();
  assert.equal(signals.get('"1:0"').get(), 5n);
  assert.deepEqual(shown(doc), ["5"]);
  assert.equal(requests.length, 2, "one follow-up request");
  assert.deepEqual(requests[1].body.signals, { "1:0": ["i", "5"] });
});

test("form state across a shard answer: the page's state stays", async () => {
  const { doc, requests, signals } = shardPage(
    (p) => reactive("a.2", [p.form("shop.order", { Name: "is required" })], "is required"),
  );
  signals.get("5").set("b");
  await settle();
  const p = pageTable();
  answer(requests[0], doc, () => [...reactive("a.2", [p.form("shop.order", {})], ""), p.comment()]);
  await settle();
  assert.deepEqual(shown(doc), ["is required"]);
});

test("an answer without its table binds nothing that refers to it, one report", async (t) => {
  const errors = captureErrors(t);
  const { doc, requests, signals } = shardPage((p) => reactive("a.0", [p.sig("1:0", "t", "x")], "x"));
  signals.get("5").set("b");
  await settle();
  answer(requests[0], doc, () => [...reactive("a.0", [["1:0"]], "x"), ...reactive("a.0", [["1:0"]], "x")]);
  await settle();
  assert.equal(errors.filter(([text]) => /signal table is missing/.test(String(text))).length, 1);
  assert.equal(errors.length, 1);
});

test("the server's value wins also for a two-way binding, the first reference of the identity", async () => {
  const model = (r) => h("input", { type: "text", value: "", "data-ts-model": JSON.stringify([r]) });
  const { doc, requests, signals } = shardPage((p) => [model(p.sig("1:0", "t", "milk"))]);
  signals.get("5").set("b");
  await settle();
  const p = pageTable();
  answer(requests[0], doc, () => [model(p.sig("1:0", "t", "")), p.comment()]);
  await settle();
  assert.equal(signals.get('"1:0"').get(), "");
});

test("a failed morph reads the answer's table once: a malformed one is reported once", async (t) => {
  const errors = captureErrors(t);
  const stubborn = new Stubborn("p");
  stubborn.setAttribute("data-x", "1");
  const { doc, requests, signals } = shardPage(() => [stubborn]);
  signals.get("5").set("b");
  await settle();
  answer(requests[0], doc, () => [h("p", {}, "new"), comment('ts= {"s":[[0,"i","1"],[0,"i","2"]]}')]);
  await settle();
  assert.ok(errors.some(([text]) => /could not be updated in place/.test(String(text))), "the morph failed");
  assert.equal(errors.filter(([text]) => /malformed signal table/.test(String(text))).length, 1);
  assert.equal(tableComments(doc).length, 0);
});

// Requirement "Shard state no marker refers to" (fix-shard-state-travels):
// the server writes every State of a shard scope, captured or not; the
// runtime holds those no marker referred to before it drops the table.
test("a page's shard entry no marker refers to is held and sent; a page entry is not created", async () => {
  const { requests, signals } = shardPage(
    (p) => reactive("a.0", [p.sig("1:0", "t", "x")], "x"),
    (p) => {
      p.sig("1:1", "i", "4"); // no marker refers to it
      p.sig("2:0", "t", "other"); // another shard's
      p.sig(7, "t", "page"); // a page signal no marker refers to
    },
  );
  assert.deepEqual([...signals.keys()].sort(), ['"1:0"', '"1:1"', '"2:0"', "5"]);
  signals.get("5").set("b");
  await settle();
  assert.deepEqual(requests[0].body.signals, { "1:0": ["t", "x"], "1:1": ["i", "4"] });
});

test("an answer's entries no marker refers to: the instance's held, the server's value taken, others not created", async () => {
  const { doc, requests, signals } = shardPage(
    (p) => reactive("a.0", [p.sig("1:0", "t", "x")], "x"),
    (p) => p.sig("1:1", "i", "1"),
  );
  signals.get("5").set("b");
  await settle();
  assert.deepEqual(requests[0].body.signals, { "1:0": ["t", "x"], "1:1": ["i", "1"] });
  const p = pageTable();
  const r = p.sig("1:0", "t", "x");
  p.sig("1:1", "i", "2"); // the render advanced it
  p.sig("1.1:0", "b", true); // a nested shard's
  p.sig("2:0", "t", "other"); // outside the instance
  p.sig(8, "t", "page");
  answer(requests[0], doc, () => [...reactive("a.0", [r], "x"), p.comment()]);
  await settle();
  assert.equal(signals.get('"1:1"').get(), 2n);
  assert.equal(signals.get('"1.1:0"').get(), true);
  assert.ok(!signals.has('"2:0"') && !signals.has("8"));
  signals.get("5").set("c");
  await settle();
  assert.equal(requests.length, 2, "nothing was kept: no follow-up request");
  assert.deepEqual(requests[1].body.signals, { "1:0": ["t", "x"], "1:1": ["i", "2"], "1.1:0": ["b", true] });
});

test("an entry no marker refers to that the visitor changed meanwhile keeps the browser's value and asks again", async () => {
  const { doc, requests, signals } = shardPage(
    () => [],
    (p) => p.sig("1:1", "i", "1"),
  );
  signals.get("5").set("b");
  await settle();
  signals.get('"1:1"').set(9n); // changed while the request is under way
  const p = pageTable();
  p.sig("1:1", "i", "2");
  answer(requests[0], doc, () => [p.comment()]);
  await settle();
  assert.equal(signals.get('"1:1"').get(), 9n);
  assert.equal(requests.length, 2, "one follow-up request");
  assert.deepEqual(requests[1].body.signals, { "1:1": ["i", "9"] });
});

test("held entries: the table is released after the pass, and a later marker finds the same signal", async () => {
  const { doc, requests, signals } = shardPage(
    () => [],
    (p) => p.sig("1:1", "t", "kept"),
  );
  const held = signals.get('"1:1"');
  assert.equal(held.get(), "kept");
  assert.equal(pageTableOf(doc).signals, null, "the page's table is released");
  signals.get("5").set("b");
  await settle();
  const p = pageTable();
  const r = p.sig("1:1", "t", "kept");
  answer(requests[0], doc, () => [...reactive("a.0", [r], "kept"), p.comment()]);
  await settle();
  assert.equal(signals.get('"1:1"'), held, "one signal for the identity");
  held.set("now shown");
  await settle();
  assert.deepEqual(shown(doc), ["now shown"]);
});
