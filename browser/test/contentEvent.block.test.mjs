// templstack:content of cause block: one event per update of the page that
// lists the elements blocks rendered anew (rows added or changed, the
// region's top-level elements when the markup outside rows or the whole
// region was rendered), in document order, after every block of the update
// ran. The block functions below are written by hand in the form the
// generator writes (internal/templgen/blockrows.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";

const rowType = "{ID:t,Text:t}";

/**
 * rowsOf writes keyed rows <li data-templstack-key=ID>TEXT</li>; a row whose
 * ID is in kept carries Keep("class").
 */
const rowsOf = (b, rows, kept = []) => {
  let o = b.list();
  for (const row of rows) {
    b.row(o.length, row.ID);
    o += `<li data-templstack-key="${b.esc(row.ID)}"${kept.includes(row.ID) ? b.keep("class") : ""}>${b.esc(row.Text)}</li>`;
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

const table = {
  c: [
    // c.0: keyed rows; r9 keeps its class.
    [(rows) => (b) => rowsOf(b, rows.get(), ["r9"]), [`s[${rowType}]`]],
    // c.1: an if without rows: <p>N</p>.
    [(n) => (b) => `<p>${b.esc(String(n.get()))}</p>`, ["si"]],
    // c.2: if open { the rows of c.0 } else { <p>none</p> }.
    [(open, rows) => (b) => (open.get() ? rowsOf(b, rows.get()) : "<p>none</p>"), ["sb", `s[${rowType}]`]],
    // c.3, c.4: an effect that follows n and, at 9, removes the row r3.
    [(n) => n.get(), ["si"]],
    [(rows) => (v) => v === 9n && rows.set(rows.get().filter((r) => r.ID !== "r3")), [`s[${rowType}]`]],
  ],
};

const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const row = (ID, Text = `row ${ID}`) => ({ ID, Text });
const serverRow = (r, attrs = {}) => h("li", { "data-templstack-key": r.ID, ...attrs }, r.Text);

/**
 * page binds the rows of c.0 (signal 1) in a <ul> and the <p> of c.1
 * (signal 2, 7) after it, and with effect the effect c.3 c.4; heard records each templstack:content as [cause,
 * ["tag:text", ...]].
 */
const page = (t, rows = ["r0", "r1", "r2"].map((id) => row(id)), { keep = {}, effect = false } = {}) => {
  const errors = captureErrors(t);
  const enc = JSON.stringify(rows);
  const ul = h("ul", {}, comment(`ts% c.0 [[1,"[${rowType}]",${enc}]]`), anchor(), ...rows.map((r) => serverRow(r, keep[r.ID] ?? {})), anchorEnd(), comment("/ts%"));
  const p = [comment('ts% c.1 [[2,"i","7"]]'), h("p", {}, "7"), comment("/ts%")];
  const follow = effect ? [comment(`ts! c.3 c.4 ${JSON.stringify([[[2, "i", "7"]], [[1, `[${rowType}]`, rows]]])}`)] : [];
  const doc = makeDocument(h("html", {}, h("body", {}, ul, ...p, ...follow)));
  const parses = parsing(doc);
  const heard = [];
  const raw = [];
  doc.addEventListener("templstack:content", (e) => {
    raw.push(e);
    heard.push([e.detail.cause, e.detail.elements.map((el) => `${el.localName}:${el.textContent}`)]);
  });
  const owner = start(doc, table);
  const lis = () => ul.childNodes.filter((n) => n.nodeType === 1);
  return { doc, ul, owner, errors, parses, heard, raw, lis, rows: owner.signals.get("1"), n: owner.signals.get("2") };
};

test("binding the page dispatches no block event: the first run renders nothing anew", async (t) => {
  const p = page(t);
  await settle();
  assert.deepEqual([p.heard, p.errors], [[], []]);
});

test("a row changed and a row added are listed; a removed and an untouched row are not", async (t) => {
  const p = page(t);
  const before = p.lis();
  p.rows.set([row("r0"), row("r1", "one"), row("r3")]);
  await settle();
  assert.deepEqual(p.heard, [["block", ["li:one", "li:row r3"]]]);
  assert.equal(p.lis()[0], before[0], "r0 untouched");
  assert.deepEqual(p.raw[0].detail.elements, [p.lis()[1], p.lis()[2]]);
  assert.deepEqual([p.raw[0].bubbles, p.raw[0].cancelable], [false, false]);
  assert.deepEqual(p.errors, []);
});

test("two blocks rendered in one update make one event listing both, in document order", async (t) => {
  const p = page(t);
  p.n.set(8n);
  p.rows.set([row("r0"), row("r1", "one"), row("r2")]);
  await settle();
  assert.deepEqual(p.heard, [["block", ["li:one", "p:8"]]]);
  assert.deepEqual(p.errors, []);
});

test("writes in one task make one event; updates in three tasks make three", async (t) => {
  const p = page(t);
  p.n.set(8n);
  p.n.set(9n);
  await settle();
  assert.deepEqual(p.heard, [["block", ["p:9"]]]);
  for (const n of [10n, 11n, 12n]) {
    p.n.set(n);
    await settle();
  }
  assert.deepEqual(p.heard.slice(1), [["block", ["p:10"]], ["block", ["p:11"]], ["block", ["p:12"]]]);
});

test("a render that changes nothing in the page dispatches nothing", async (t) => {
  const p = page(t);
  p.rows.set(p.rows.get().map((r) => ({ ...r })));
  await settle();
  assert.deepEqual([p.heard, p.parses()], [[], 0]);
});

test("the markup outside rows rendered again lists the region's top-level elements", async (t) => {
  const p = page(t);
  const el = p.doc.body.childNodes.find((n) => n.localName === "p");
  p.n.set(8n);
  await settle();
  assert.deepEqual(p.heard, [["block", ["p:8"]]]);
  assert.equal(p.raw[0].detail.elements[0], el, "the morphed <p>, kept");
});

test("a block rendered whole lists the region's top-level elements", async (t) => {
  const errors = captureErrors(t);
  const div = h("div", {}, comment(`ts% c.2 [[3,"b",false],[1,"[${rowType}]",[]]]`), h("p", {}, "none"), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, div)));
  parsing(doc);
  const heard = [];
  doc.addEventListener("templstack:content", (e) => heard.push([e.detail.cause, e.detail.elements.map((el) => el.textContent)]));
  const owner = start(doc, table);
  owner.signals.get("1").set([row("a"), row("b")]);
  owner.signals.get("3").set(true);
  await settle();
  assert.deepEqual(heard, [["block", ["row a", "row b"]]]);
  owner.signals.get("3").set(false);
  await settle();
  assert.deepEqual(heard[1], ["block", ["none"]]);
  assert.deepEqual(errors, []);
});

test("an element a later run of the same update removed is not listed", async (t) => {
  const p = page(t, [row("r0")], { effect: true });
  // r3 is added, then the effect that follows n removes it in the same
  // update: the block runs twice, the event comes once, without r3.
  p.rows.set([row("r0"), row("r3")]);
  p.n.set(9n);
  await settle();
  assert.deepEqual([p.heard, p.lis().map((li) => li.textContent)], [[["block", ["p:9"]]], ["row r0"]]);
  assert.deepEqual(p.errors, []);
});

test("a listener's marks stay on untouched rows and the next update works; a morphed row loses them unless Keep lists them", async (t) => {
  const p = page(t, [row("r0"), row("r1"), row("r9")], { keep: { r9: { "data-templstack-keep": "class" } } });
  let marking = true;
  p.doc.addEventListener("templstack:content", (e) => {
    if (!marking) return;
    for (const el of e.detail.elements) {
      el.setAttribute("class", "seen");
      el.setAttribute("data-mark", "1");
    }
  });
  p.rows.set([row("r0", "zero"), row("r1"), row("r9", "nine")]);
  await settle();
  const marks = () => p.lis().map((li) => [li.getAttribute("class"), li.getAttribute("data-mark")]);
  assert.deepEqual(marks(), [["seen", "1"], [null, null], ["seen", "1"]]);
  marking = false;
  p.rows.set([row("r0", "zero"), row("r1", "one"), row("r9", "nine")]);
  await settle();
  assert.deepEqual(marks(), [["seen", "1"], [null, null], ["seen", "1"]], "r0 and r9 untouched keep their marks");
  p.rows.set([row("r0", "ZERO"), row("r1", "one"), row("r9", "NINE")]);
  await settle();
  // The morph gives a changed row the render's attributes; Keep("class")
  // keeps r9's class.
  assert.deepEqual(marks(), [[null, null], [null, null], ["seen", null]]);
  assert.deepEqual(p.heard.map(([, els]) => els), [["li:zero", "li:nine"], ["li:one"], ["li:ZERO", "li:NINE"]]);
  assert.deepEqual(p.errors, []);
});

test("a listener that throws is reported and the next updates still render and announce", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:content", () => {
    throw new Error("listener");
  });
  p.n.set(8n);
  await settle();
  p.n.set(9n);
  await settle();
  assert.deepEqual(p.heard, [["block", ["p:8"]], ["block", ["p:9"]]]);
  assert.equal(p.doc.body.childNodes.find((n) => n.localName === "p").textContent, "9");
  assert.deepEqual(p.errors.map((e) => e[0]), ["fake DOM: a listener threw", "fake DOM: a listener threw"]);
});
