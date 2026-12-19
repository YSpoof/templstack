// templstack:content is dispatched only when an element it lists is still in
// the page (appEvents.js announceContent): every element removed before the
// event, by a listener of the event before, or text without an element in a
// shard's answer, makes no event at all, while the event before
// (templstack:shard) is dispatched as ever.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { announceContent, blockShown } from "../appEvents.js";
import { captureErrors, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { shard } from "./liveFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

/**
 * shardPage binds the shard "search" (instance 1, signal 0) in a section,
 * records templstack:shard and templstack:content as [type, cause, number
 * of elements], runs onShard, if given, as a listener of templstack:shard
 * after the recording one, and answers the shard's request with nodes.
 */
const shardPage = async (t, nodes, onShard = null) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const doc = makeDocument(h("section", { id: "root" }, shard("search", "1", [], [[0, "t", ""]], h("p", {}, "old"))));
  doc.fragments.set("<new>", () => nodes);
  const heard = [];
  for (const type of ["templstack:shard", "templstack:content"]) doc.addEventListener(type, (e) => heard.push([e.type, e.detail.cause ?? null, e.detail.elements.length]));
  if (onShard !== null) doc.addEventListener("templstack:shard", onShard);
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(200, "text/html; charset=utf-8", "<new>");
  await flush();
  return { doc, heard, errors };
};

test("shard: every element a templstack:shard listener removed: no content event, the shard event as ever", async (t) => {
  const s = await shardPage(t, [h("p", { id: "one" }, "one"), h("p", { id: "two" }, "two")], (e) => {
    for (const el of e.detail.elements) el.parentNode.removeChild(el);
  });
  assert.deepEqual(s.heard, [["templstack:shard", null, 2]]);
  assert.equal(s.doc.getElementById("one"), null);
  assert.deepEqual(s.errors, []);
});

test("shard: one of two elements removed by that listener: the content event lists the other", async (t) => {
  const s = await shardPage(t, [h("p", { id: "one" }, "one"), h("p", { id: "two" }, "two")], (e) => {
    e.detail.elements[0].parentNode.removeChild(e.detail.elements[0]);
  });
  assert.deepEqual(s.heard, [["templstack:shard", null, 2], ["templstack:content", "shard", 1]]);
});

test("shard: an answer of text alone, no element: the shard event lists none, and there is no content event", async (t) => {
  const s = await shardPage(t, ["just text, ", "no element"]);
  assert.deepEqual(s.heard, [["templstack:shard", null, 0]]);
  assert.deepEqual(s.errors, []);
  assert.match(s.doc.getElementById("root").textContent, /just text, no element/, "the text is shown");
});

test("shard: an answer of an element beside text: one content event, of the element", async (t) => {
  const s = await shardPage(t, ["text ", h("p", {}, "x")]);
  assert.deepEqual(s.heard, [["templstack:shard", null, 1], ["templstack:content", "shard", 1]]);
});

test("shard: an empty answer: no content event", async (t) => {
  const s = await shardPage(t, []);
  assert.deepEqual(s.heard, [["templstack:shard", null, 0]]);
});

test("a call whose elements are all out of the page dispatches nothing, for each cause", () => {
  const gone = h("p", {}, "gone");
  const alsoGone = h("div", {}, h("span", {}, "inner"));
  const doc = makeDocument(h("html", {}, h("body", {}, h("p", {}, "here"))));
  const log = [];
  doc.addEventListener("templstack:content", (e) => log.push(e.detail.cause));
  for (const cause of ["ready", "navigate", "shard", "block"]) announceContent(doc, cause, [gone, alsoGone, gone], { name: "x", instance: "1" });
  announceContent(doc, "shard", []);
  announceContent(doc, "shard", new Set());
  assert.deepEqual(log, []);
  // One element in the page and one out: the event lists the one in.
  announceContent(doc, "shard", [gone, doc.body]);
  assert.deepEqual(log, ["shard"]);
});

test("block: every element listed was removed before the update ends: no content event", async () => {
  const body = h("body", {}, h("ul", { id: "list" }, h("li", {}, "a"), h("li", {}, "b")));
  const doc = makeDocument(h("html", {}, body));
  const log = [];
  doc.addEventListener("templstack:content", (e) => log.push([e.detail.cause, e.detail.elements.length]));
  const [a, b] = doc.getElementById("list").childNodes.filter((n) => n.nodeType === 1);
  blockShown([a, b]);
  a.parentNode.removeChild(a);
  b.parentNode.removeChild(b);
  await flush();
  assert.deepEqual(log, [], "nothing is left to list");
  // The next update is announced as ever.
  const c = h("li", {}, "c");
  doc.getElementById("list").appendChild(c);
  blockShown([c]);
  await flush();
  assert.deepEqual(log, [["block", 1]]);
});
