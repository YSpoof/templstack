// A whole kept element is static for the runtime (add-keep): nothing on or
// inside it is bound, in the first binding and after a shard's update.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

let clicks = 0;
const table = {
  a: [
    [(n) => n.get(), "s"],
    [() => () => { clicks++; }, ""],
  ],
};

// Scenario "Reactive text inside a kept element".
test("nothing inside a kept element is bound; development reports it once", async (t) => {
  const errors = captureErrors(t);
  clicks = 0;
  const button = h("button", { ...on("click", "a.1", []) });
  const kept = h("div", { id: "w", "data-templstack-keep": "" }, reactive("a.0", [[0, "i", "1"]], "1"), button);
  const other = h("div", { id: "v", "data-templstack-keep": "" }, reactive("a.0", [[0, "i", "1"]], "1"));
  const doc = makeDocument(reactive("a.0", [[0, "i", "1"]], "1"), kept, other);
  const { signals } = start(doc, table, { dev: true });
  signals.get("0").set(2n);
  await settle();
  button.dispatch("click");
  assert.equal(doc.textContent, "211");
  assert.equal(clicks, 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /data-templstack-keep are not bound/);
});

// A block, the rows of a keyed loop and the page region are markers too: a
// whole kept element that holds one alone is as static, and says so.
for (const [what, ...nodes] of [
  ["a block", comment('ts% a.0 [[0,"i","1"]]'), "1", comment("/ts%")],
  ["rows", comment("ts%r "), h("p", { "data-templstack-key": "x" }, "x"), comment("/ts%r")],
  ["the page region", comment("ts& page"), h("p", {}, "page"), comment("/ts&")],
]) {
  test(`development reports a kept element that holds ${what} alone`, (t) => {
    const errors = captureErrors(t);
    const doc = makeDocument(h("div", { id: "w", "data-templstack-keep": "" }, ...nodes));
    start(doc, table, { dev: true });
    assert.equal(errors.length, 1);
    assert.match(String(errors[0][0]), /data-templstack-keep are not bound/);
  });
}

// A mark without the page's token (user HTML that writes the attribute
// itself) is ignored: the element is bound as any other, and development
// says to write Keep().
test("a data-templstack-keep without the page's token is ignored and reported once", async (t) => {
  const errors = captureErrors(t);
  const token = "PAGETOKENPAGETOKENPAGETOK2";
  const marker = (ref, payload, ...text) => [comment(`ts$ ${token} ${ref} ${JSON.stringify(payload)}`), ...text, comment(`/ts$ ${token}`)];
  const doc = makeDocument(
    h("div", { id: "w", "data-templstack-keep": "" }, marker("a.0", [[0, "i", "1"]], "1")),
    h("div", { id: "v", "data-templstack-keep": "FORGEDFORGEDFORGEDFORGED26" }, marker("a.0", [[0, "i", "1"]], "1")),
    h("div", { id: "u", "data-templstack-keep": token }, marker("a.0", [[0, "i", "1"]], "1")),
  );
  const { signals } = start(doc, table, { token, dev: true });
  signals.get("0").set(2n);
  await settle();
  assert.equal(doc.textContent, "221", "the planted marks keep nothing; the one with the token is static");
  assert.equal(errors.filter((e) => /write \{ Keep\(\)\.\.\. \}/.test(String(e[0]))).length, 1);
});

test("without development mode nothing is reported, and a list form is bound as usual", async (t) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("div", { id: "w", "data-templstack-keep": "class" }, reactive("a.0", [[0, "i", "1"]], "1")), h("div", { "data-templstack-keep": "" }, reactive("a.0", [[0, "i", "1"]], "1")));
  const { signals } = start(doc, table);
  signals.get("0").set(2n);
  await settle();
  assert.equal(doc.textContent, "21");
  assert.equal(errors.length, 0);
});

// Scenario "Playing video" in a shard: the kept element survives the update
// and its old markers are neither bound nor reported.
test("a kept element inside a shard survives its render again, unbound", async (t) => {
  const errors = captureErrors(t);
  const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
  const kept = h("div", { id: "w", "data-templstack-keep": "" }, "visitor");
  const doc = makeDocument(shard("panel", "1", [[0, "i", "0"]], kept, h("p", {}, "old")));
  doc.fragments.set("<new>", () => [h("div", { id: "w", "data-templstack-keep": "" }, "server"), h("p", {}, "new")]);
  const { signals } = start(doc, table, { fetch });
  signals.get("0").set(1n);
  await settle();
  await settle();
  assert.equal(doc.childNodes[1], kept);
  assert.equal(doc.textContent, "visitornew");
  assert.deepEqual(errors, []);
});

test("development reports a listed name the list does not keep, once per shard", async (t) => {
  const errors = captureErrors(t);
  const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
  const link = h("a", { id: "pay", href: "/pay", "data-templstack-keep": "href class" }, "pay");
  const doc = makeDocument(shard("panel", "1", [[0, "i", "0"]], link));
  doc.fragments.set("<new>", () => [h("a", { id: "pay", href: "/pay2", "data-templstack-keep": "href class" }, "pay")]);
  const { signals } = start(doc, table, { fetch, dev: true });
  signals.get("0").set(1n);
  await settle();
  await settle();
  signals.get("0").set(2n);
  await settle();
  await settle();
  assert.equal(link.getAttribute("href"), "/pay2");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /lists href, which it does not keep/);
});

// A kept element without a key or id is morphed like any other; development
// says so once, as a navigation does (keepPage.js). A keyed one says nothing.
const answerWithKeep = async (t, attributes, options) => {
  const errors = captureErrors(t);
  const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
  const old = h("p", { ...attributes, "data-templstack-keep": "" }, "old");
  const doc = makeDocument(shard("panel", "1", [[0, "i", "0"]], old));
  doc.fragments.set("<new>", () => [h("p", { ...attributes, "data-templstack-keep": "" }, "new")]);
  const { signals } = start(doc, table, { fetch, ...options });
  signals.get("0").set(1n);
  await settle();
  await settle();
  return { errors, doc, old };
};

test("development reports a kept element without a key in a shard's answer", async (t) => {
  const { errors, doc } = await answerWithKeep(t, {}, { dev: true });
  assert.equal(doc.textContent, "new", "the element is morphed like any other");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /has no data-templstack-key or id, or an empty one; it is not kept$/);
});

test("an empty key is reported too", async (t) => {
  const { errors } = await answerWithKeep(t, { id: "" }, { dev: true });
  assert.equal(errors.length, 1);
});

test("without development mode a kept element without a key says nothing", async (t) => {
  const { errors, doc } = await answerWithKeep(t, {}, {});
  assert.equal(errors.length, 0);
  assert.equal(doc.textContent, "new");
});

test("a kept element with a key reports nothing in a shard's answer", async (t) => {
  const { errors, doc, old } = await answerWithKeep(t, { id: "k" }, { dev: true });
  assert.equal(errors.length, 0);
  assert.equal(old.textContent, "old");
  assert.equal(doc.textContent, "old");
});

// Tests the review of add-keep asked for.

test("a bound element that becomes kept whole is static after the update", async () => {
  const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
  const doc = makeDocument(shard("panel", "1", [[0, "i", "0"]], h("div", { id: "w", "data-templstack-keep": "class" }, reactive("a.0", [[5, "i", "1"]], "1"))));
  doc.fragments.set("<new>", () => [h("div", { id: "w", "data-templstack-keep": "" }, reactive("a.0", [[5, "i", "1"]], "1"))]);
  const { signals } = start(doc, table, { fetch });
  signals.get("5").set(2n);
  await settle();
  assert.equal(doc.textContent, "2", "bound while it has a list");
  signals.get("0").set(1n);
  await settle();
  await settle();
  signals.get("5").set(3n);
  await settle();
  assert.equal(doc.textContent, "1", "the answer's markup, never bound again");
});

test("focus and selection inside a kept element moved without moveBefore come back", async (t) => {
  const { useMoveBefore } = await import("./fakeDom.mjs");
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
  const field = h("input", {});
  const kept = h("div", { id: "w", "data-templstack-keep": "" }, field);
  const other = h("p", { id: "o" }, "other");
  const doc = makeDocument(shard("panel", "1", [[0, "i", "0"]], kept, other));
  doc.fragments.set("<new>", () => [h("p", { id: "o" }, "other"), h("div", { id: "w", "data-templstack-keep": "" }, h("input", {}))]);
  const { signals } = start(doc, table, { fetch });
  field.focus();
  field.typeInto("hello", 1, 3);
  signals.get("0").set(1n);
  await settle();
  await settle();
  assert.equal(doc.childNodes[2], kept, "moved after its sibling");
  assert.equal(kept.childNodes[0], field);
  assert.equal(doc.activeElement, field);
  assert.deepEqual([field.selectionStart, field.selectionEnd], [1, 3]);
});

test("a shard, deferred or not, inside a kept element never asks the server", async () => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", ""]);
  const click = h("button", { ...on("click", "a.2", ["inner"]) });
  const doc = makeDocument(click, h("div", { id: "w", "data-templstack-keep": "" }, shard("inner", "1", [[0, "i", "0"]]), [comment('ts# later 2 defer []'), comment("/ts#")]));
  const { signals } = start(doc, { a: [...table.a, [(s) => () => { s.refresh(); }, "h"]] }, { fetch });
  signals.get("0")?.set(1n);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 0);
});
