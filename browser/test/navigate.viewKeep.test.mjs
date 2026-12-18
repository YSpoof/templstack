// Kept elements across a navigation the browser rendered (keepPage.js
// holdKept): the server writes a Component island's content into its page,
// the view writes the island empty, and the element the page left keeps
// comes back in the island's first answer. A Defer or Lazy island's
// content is no part of the server's page either: it keeps nothing. The
// page left (/b, a server page) holds the kept #notes, #other and #third
// inside a shard; the view of /a places islands whose answers the tests
// give.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";
import { settle, setup } from "./navigateViewFake.mjs";

const shardToken = "SHARDTOKENSHARDTOKENSHARD2";
const tokened = { "X-Templstack-Token": shardToken };

const notes = `<div id="notes" data-templstack-keep="${shardToken}"><textarea id="note"></textarea></div>`;
const other = `<p id="other" data-templstack-keep="${shardToken}">the answer's</p>`;
const third = `<p id="third" data-templstack-keep="${shardToken}">the answer's</p>`;
const plain = `<p id="plain">plain</p>`;

/**
 * extra puts the kept elements in a shard of every server page's region.
 */
const extra = () => ({
  region: [comment("ts# app.left 0.9 []"), h("div", { id: "notes", "data-templstack-keep": "" }, h("textarea", { id: "note" })), h("p", { id: "other", "data-templstack-keep": "" }, "left"), h("p", { id: "third", "data-templstack-keep": "" }, "left"), comment("/ts#")],
});

/**
 * view is a page view of /{} that writes render's markup after a button
 * that refreshes app.cards (e2.6, navigateRegionFake.mjs), its capture.
 */
const view = (render) => ({ default: [(c0, c1) => (b) => `<button id="refreshCards"${b.on("e", "click", "e2.6", [c1])}></button>${render(b)}`, ["t", "h"]], handles: ["app.cards"], code: null, reads: () => [] });

const withObserver = (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  FakeIntersectionObserver.instances = [];
  t.after(() => delete globalThis.IntersectionObserver);
};

/**
 * go sets the fake up on /b with module as the view, notes the kept
 * elements, follows the link to /a, which the view renders, and returns
 * the fake with answer(name, instance, status, html), which answers the
 * oldest open request of that instance, and the kept nodes.
 */
const go = async (t, module) => {
  withObserver(t);
  const s = await setup(t, { module, holdShard: true, extra });
  const kept = { notes: s.doc.getElementById("notes"), other: s.doc.getElementById("other"), third: s.doc.getElementById("third") };
  const from = s.requests.length;
  const answered = new Set();
  const answer = async (name, instance, status, html = "") => {
    const r = s.requests.slice(from).find((r) => !answered.has(r) && String(r.url).endsWith(`/_templstack/shard/${name}`) && r.body.instance === instance);
    assert.ok(r, `a request of ${name} ${instance}`);
    answered.add(r);
    r.respond(status, status === 200 ? "text/html" : "text/plain", html, "", status === 200 ? tokened : {});
    await settle();
  };
  s.doc.getElementById("note").value = "typed";
  kept.notes.expando = "mine";
  kept.notes.scrollTop = 120;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  return { ...s, kept, answer };
};

const component = view((b) => b.island("component", "app.cards", [], null));

test("a kept element in a Component island's first answer is the page left's node, with its value, state and offsets", async (t) => {
  const s = await go(t, component);
  assert.equal(s.doc.getElementById("notes"), null, "the island waits for its content");
  await s.answer("app.cards", "0.1", 200, notes);
  const el = s.doc.getElementById("notes");
  assert.equal(el, s.kept.notes);
  assert.equal(el.expando, "mine");
  assert.equal(s.doc.getElementById("note").value, "typed");
  assert.equal(el.scrollTop, 120);
});

const two = view((b) => b.island("component", "app.cards", [], null) + b.island("component", "app.cards", [], null));

test("of two Component islands, the one that loads later takes the kept element", async (t) => {
  const s = await go(t, two);
  await s.answer("app.cards", "0.1", 200, plain);
  await s.answer("app.cards", "0.2", 200, notes);
  assert.equal(s.doc.getElementById("notes"), s.kept.notes);
  assert.equal(s.doc.getElementById("note").value, "typed");
});

test("an island whose load fails releases what it held: the other island keeps, then nothing is kept any more", async (t) => {
  const s = await go(t, two);
  await s.answer("app.cards", "0.1", 500, "failed");
  await s.answer("app.cards", "0.2", 200, notes);
  assert.equal(s.doc.getElementById("notes"), s.kept.notes);
  // Both settled: #other, held by none, is released; a refresh that brings
  // it shows the answer's own.
  s.doc.getElementById("refreshCards").dispatch("click");
  await settle();
  await s.answer("app.cards", "0.1", 200, other);
  await s.answer("app.cards", "0.2", 200, notes);
  assert.notEqual(s.doc.getElementById("other"), s.kept.other);
  assert.equal(s.doc.getElementById("other").textContent, "the answer's");
  assert.equal(s.doc.getElementById("notes"), s.kept.notes, "the shard's own Keep keeps it");
});

test("a later refresh is no navigation: it takes nothing of the page left", async (t) => {
  const s = await go(t, component);
  await s.answer("app.cards", "0.1", 200, notes);
  assert.equal(s.doc.getElementById("notes"), s.kept.notes);
  s.doc.getElementById("refreshCards").dispatch("click");
  await settle();
  await s.answer("app.cards", "0.1", 200, notes + other);
  assert.equal(s.doc.getElementById("notes"), s.kept.notes);
  assert.notEqual(s.doc.getElementById("other"), s.kept.other);
  assert.equal(s.doc.getElementById("other").textContent, "the answer's");
});

const others = view((b) => b.island("component", "app.cards", [], null) + b.island("defer", "app.cards", [], () => "<p id=\"fallback\">Loading</p>") + b.island("lazy", "app.feed", [], () => "<div id=\"lazyBox\"></div>"));

test("Defer and Lazy islands hold nothing: their content is the answer's own, as after a server navigation", async (t) => {
  const s = await go(t, others);
  await s.answer("app.cards", "0.2", 200, other);
  assert.notEqual(s.doc.getElementById("other"), s.kept.other);
  assert.equal(s.doc.getElementById("other").textContent, "the answer's");
  await s.answer("app.cards", "0.1", 200, notes);
  assert.equal(s.doc.getElementById("notes"), s.kept.notes);
  const [observer] = FakeIntersectionObserver.instances.filter((o) => o.targets.includes(s.doc.getElementById("lazyBox")));
  observer.intersect();
  await settle();
  await s.answer("app.feed", "0.3", 200, third);
  assert.notEqual(s.doc.getElementById("third"), s.kept.third);
  assert.equal(s.doc.getElementById("third").textContent, "the answer's");
});
