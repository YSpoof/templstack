// What a block's rows keep when the block renders again (docs/reactivity.md,
// "What a block keeps when it renders again"): the marks a script of the
// application set on a row, with Keep("class", "data-progress") on the row.
// Element identity (===) proves that an element stayed.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { keepPage, marks, play, rowsOf } from "./blockKeepFake.mjs";

const played = { playing: true, progress: "42", style: "color: red", other: "x" };
const clean = { playing: false, progress: null, style: null, other: null };

/**
 * changed returns rows with the Text of row i replaced.
 */
const changed = (rows, i, Text, more = {}) => rows.map((r, j) => (j === i ? { ...r, Text, ...more } : r));

test("(a) another row changes: the marked row is untouched, every mark stays", async (t) => {
  const p = keepPage(t, "c.0");
  const [r0, r1] = p.lis();
  play(r1);
  p.rows.set(changed(p.rows.get(), 0, "changed"));
  await settle();
  assert.equal(p.lis()[0], r0);
  assert.equal(p.lis()[1], r1);
  assert.equal(r0.textContent, "changed");
  assert.deepEqual(marks(r1), played);
  assert.deepEqual(p.errors, []);
});

test("(b) the marked row's own content changes: the listed attributes stay, the others are removed", async (t) => {
  const p = keepPage(t, "c.0");
  const r1 = p.lis()[1];
  play(r1);
  p.rows.set(changed(p.rows.get(), 1, "changed"));
  await settle();
  assert.equal(p.lis()[1], r1, "morphed in place: the same element");
  assert.equal(r1.textContent, "changed");
  assert.deepEqual(marks(r1), { ...played, style: null, other: null });
  assert.deepEqual(p.errors, []);
});

test("(b) Keep(\"class\") keeps the attribute's whole value: a class the render adds does not show", async (t) => {
  const p = keepPage(t, "c.0");
  const r1 = p.lis()[1];
  play(r1);
  p.rows.set(changed(p.rows.get(), 1, "changed", { Cls: "row odd" }));
  await settle();
  assert.equal(p.lis()[1], r1);
  assert.equal(r1.textContent, "changed");
  assert.equal(r1.getAttribute("class"), "row playing", "Keep(\"class\") keeps the attribute's whole value, the render's change to it is not shown");
  assert.deepEqual(p.errors, []);
});

test("(b) a row Keep does not mark follows the render in every attribute", async (t) => {
  const p = keepPage(t, "c.6");
  const r1 = p.lis()[1];
  play(r1);
  p.rows.set(changed(p.rows.get(), 1, "changed", { Cls: "row odd" }));
  await settle();
  assert.equal(p.lis()[1], r1);
  assert.deepEqual(marks(r1), clean);
  assert.equal(r1.getAttribute("class"), "row odd");
});

test("(c) the rows reorder: the marks follow their rows by key", async (t) => {
  const p = keepPage(t, "c.0");
  const [r0, r1, r2] = p.lis();
  play(r1);
  play(r2);
  p.rows.set([...p.rows.get()].reverse());
  await settle();
  assert.deepEqual(p.lis(), [r2, r1, r0]);
  assert.deepEqual([marks(r2), marks(r1), marks(r0)], [played, played, clean]);
  // Moved and changed at once: morphed in place.
  p.rows.set(changed([...p.rows.get()].reverse(), 1, "changed"));
  await settle();
  assert.deepEqual(p.lis(), [r0, r1, r2]);
  assert.deepEqual(marks(r1), { ...played, style: null, other: null });
  assert.equal(r1.textContent, "changed");
  assert.deepEqual(p.errors, []);
});

test("(d) a row's key changes: a new element, the marks are lost", async (t) => {
  const p = keepPage(t, "c.0");
  const r1 = p.lis()[1];
  play(r1);
  p.rows.set(p.rows.get().map((r) => (r.ID === "r1" ? { ...r, ID: "r1b" } : r)));
  await settle();
  const now = p.lis()[1];
  assert.notEqual(now, r1);
  assert.deepEqual(marks(now), clean);
  assert.equal(now.getAttribute("data-templstack-key"), "r1b");
  assert.equal(p.lis().length, 3);
  assert.deepEqual(p.errors, []);
});

test("(e) the whole region renders again: the listed marks survive, the unlisted are removed from every row", async (t) => {
  const p = keepPage(t, "c.0");
  const [r0, r1, r2] = p.lis();
  play(r1);
  p.rows.set(changed(p.rows.get(), 2, "changed"));
  p.flag.set(true); // a second list: the rows are not rendered one by one
  await settle();
  assert.equal(p.root.childNodes.filter((n) => n.nodeType === 1).length, 2, "the second list is shown");
  const rows = p.lis();
  assert.deepEqual(rows, [r0, r1, r2], "the keyed rows are paired with their elements");
  assert.deepEqual(marks(r1), { ...played, style: null, other: null });
  assert.equal(r2.textContent, "changed");
  // The whole path again, back.
  p.flag.set(false);
  await settle();
  assert.deepEqual(p.lis(), [r0, r1, r2]);
  assert.equal(marks(r1).playing, true);
  assert.equal(marks(r1).progress, "42");
  assert.deepEqual(p.errors, []);
});

test("(e) the whole region renders again: an unmarked row loses every attribute a script set", async (t) => {
  const p = keepPage(t, "c.6");
  const r1 = p.lis()[1];
  play(r1);
  p.flag.set(true);
  await settle();
  assert.deepEqual(marks(p.lis()[1]), clean);
});
