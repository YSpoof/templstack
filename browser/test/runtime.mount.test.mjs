// The mount trigger (add-mount-trigger): its handler runs once per element,
// in a microtask after the binding pass that first bound it; a pass that
// binds a kept element anew does not run it again.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { Element, comment, fakeFetch, h, makeDocument, useMoveBefore } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { install, intersect } from "./fakeObservers.mjs";

// ran lists the label of each run of b0.0, b0.1 and b0.3; b0.2 focuses a
// ref.
let ran = [];
const table = {
  b0: [
    [(label) => () => { ran.push(label); }, ["t"]],
    [(label) => () => { ran.push(`${label} again`); }, ["t"]],
    [(r) => () => { r.focus(); }, ["r"]],
    [(label) => () => { ran.push(`visible ${label}`); }, ["t"]],
  ],
};
const mount = (label, index = 0) => ({ [`data-ts-b0.${index}`]: `t mount ${JSON.stringify([label])}` });
const row = (key, ...more) => h("li", { "data-templstack-key": key, ...mount(key), ...Object.assign({}, ...more) });

// shardPage holds the shard "list" (instance 1, argument: the text signal 0)
// around rows, inside <ul>. render(build) renders the shard again, answered
// by the nodes build returns (called again for a fallback).
const shardPage = (rows) => {
  const { fetch, requests } = fakeFetch();
  const ul = h("ul", {}, comment('ts# list 1 [[0,"t",""]]'), ...rows, comment("/ts#"));
  const doc = makeDocument(ul);
  const owner = start(doc, table, { fetch });
  let round = 0;
  const render = async (build) => {
    owner.signals.get("0").set(`round ${++round}`);
    await settle();
    doc.fragments.set("again", build);
    requests.at(-1).respond(200, "text/html", "again");
    await settle();
  };
  return { doc, ul, owner, render, rows: () => ul.childNodes.slice(1, -1) };
};

test("a first bind runs the handler once, after the binding pass", async () => {
  ran = [];
  start(makeDocument(row("a"), row("b")), table);
  assert.deepEqual(ran, [], "not during the pass");
  await settle();
  assert.deepEqual(ran, ["a", "b"]);
  await settle();
  assert.deepEqual(ran, ["a", "b"], "once");
});

test("a shard rendered again runs it for new rows only, not for kept ones", async () => {
  ran = [];
  const a = row("a");
  const { render, rows } = shardPage([a]);
  await settle();
  assert.deepEqual(ran, ["a"]);
  await render(() => [row("a"), row("b")]);
  assert.equal(rows()[0], a, "the row is kept");
  assert.deepEqual(ran, ["a", "b"], "the kept row, bound anew, does not run it again");
  await render(() => [row("b"), row("a")]);
  await render(() => [row("a"), row("b"), row("c")]);
  assert.deepEqual(ran, ["a", "b", "c"]);
});

test("each mount handler of an element runs once", async () => {
  ran = [];
  const { render } = shardPage([row("a", mount("a", 1))]);
  await settle();
  assert.deepEqual(ran, ["a", "a again"]);
  await render(() => [row("a", mount("a", 1))]);
  assert.deepEqual(ran, ["a", "a again"]);
});

test("an element removed, or a part released, before the run runs nothing", async () => {
  ran = [];
  const gone = row("gone");
  const doc = makeDocument(gone, row("stays"));
  start(doc, table);
  doc.removeChild(gone);
  await settle();
  assert.deepEqual(ran, ["stays"]);
  ran = [];
  const page = start(makeDocument(row("released")), table);
  page.dispose();
  await settle();
  assert.deepEqual(ran, []);
});

test("content replaced after a failed update runs it again: its elements are new", async (t) => {
  captureErrors(t);
  ran = [];
  // An element that throws when an attribute is removed, as a browser may
  // for a node it cannot handle.
  class Stubborn extends Element {
    removeAttribute() {
      throw new DOMException("cannot remove", "InvalidStateError");
    }
    removeAttributeNS() {
      throw new DOMException("cannot remove", "InvalidStateError");
    }
  }
  const old = new Stubborn("li");
  old.setAttribute("data-templstack-key", "a");
  old.setAttribute("data-x", "1");
  for (const [name, value] of Object.entries(mount("a"))) old.setAttribute(name, value);
  const { render, rows } = shardPage([old]);
  await settle();
  assert.deepEqual(ran, ["a"]);
  await render(() => [row("a")]);
  assert.notEqual(rows()[0], old, "replaced");
  assert.deepEqual(ran, ["a", "a"]);
});

test("a page bound after a navigation runs it for its elements; a kept element, never bound, never runs it", async () => {
  ran = [];
  const kept = h("div", { id: "player", "data-templstack-keep": "" }, row("inside"));
  const old = h("main", {}, row("first"), kept);
  const doc = makeDocument(old);
  const page = start(doc, table);
  await settle();
  assert.deepEqual(ran, ["first"]);
  // A navigation in place: the old page is released and its body replaced
  // by the new one, into which the kept node moves; the new body is bound.
  page.dispose();
  const body = h("main", {}, row("second"));
  doc.appendChild(body);
  body.appendChild(kept);
  doc.removeChild(old);
  start(body, table);
  await settle();
  assert.deepEqual(ran, ["first", "second"]);
});

test("an element bound again by a later pass, as the same node, does not run it again", async () => {
  ran = [];
  const el = row("same");
  const doc = makeDocument(el);
  start(doc, table).dispose();
  await settle();
  assert.deepEqual(ran, [], "released before its run");
  start(doc, table);
  start(doc, table);
  await settle();
  assert.deepEqual(ran, ["same"], "one run for two live passes");
  start(doc, table);
  await settle();
  assert.deepEqual(ran, ["same"]);
});

test("a mount handler focuses an element a later binding of its pass names", async () => {
  ran = [];
  const heading = h("h2", { "data-ts-ref": "1:0", tabindex: "-1" });
  const { doc, render } = shardPage([]);
  await render(() => [h("li", { "data-templstack-key": "a", "data-ts-b0.2": `t mount ${JSON.stringify(["1:0"])}` }, heading)]);
  await settle();
  assert.equal(doc.activeElement?.localName, "h2");
});

// Review finding 1: the mount follows the node, not the item. Unique keys
// pair an added row with a new node; without keys, or with a repeated key,
// rows match by position and the node at the end is the new one.
test("an added row runs it with unique keys; without them the mount follows the node", async () => {
  ran = [];
  const keyed = shardPage([row("a")]);
  await keyed.render(() => [row("n"), row("a")]);
  assert.deepEqual(ran, ["a", "n"], "unique keys: the added row");
  ran = [];
  const plain = (label) => h("li", mount(label));
  const unkeyed = shardPage([plain("a")]);
  await settle();
  await unkeyed.render(() => [plain("n"), plain("a")]);
  assert.deepEqual(ran, ["a", "a"], "no keys: the old node shows n, the last node is new and shows a");
  ran = [];
  const repeated = shardPage([row("a")]);
  await settle();
  await repeated.render(() => [row("n"), row("a"), row("a")]);
  assert.deepEqual(ran, ["a", "a", "a"], "a repeated key: by position");
});

// Scenario "Unlike a once-trigger".
test("on a kept element a once-trigger runs again after a render, the mount does not", async (t) => {
  install(t);
  ran = [];
  const el = row("a", { "data-ts-b0.3": `t visible/once ${JSON.stringify(["a"])}` });
  const { render, rows } = shardPage([el]);
  await settle();
  intersect(el, true);
  assert.deepEqual(ran, ["a", "visible a"]);
  await render(() => [row("a", { "data-ts-b0.3": `t visible/once ${JSON.stringify(["a"])}` })]);
  assert.equal(rows()[0], el, "kept");
  intersect(el, true);
  assert.deepEqual(ran, ["a", "visible a", "visible a"]);
});

// The mount runs after the update restored the focus of a field it moved
// (a browser without moveBefore), so the focus it moves stands.
test("a new row's mount takes focus after the moved field's focus is restored", async (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  ran = [];
  const field = h("input", {});
  const b = h("li", { "data-templstack-key": "b" }, field);
  const { doc, render, rows } = shardPage([h("li", { "data-templstack-key": "a" }), b]);
  field.focus();
  const heading = h("h2", { "data-ts-ref": "1:0", tabindex: "-1" });
  await render(() => [
    h("li", { "data-templstack-key": "b" }, h("input", {})),
    h("li", { "data-templstack-key": "a" }),
    h("li", { "data-templstack-key": "n", "data-ts-b0.2": `t mount ${JSON.stringify(["1:0"])}` }, heading),
  ]);
  assert.equal(rows()[0], b, "the focused row moved");
  assert.equal(doc.activeElement, heading);
});
