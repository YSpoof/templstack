// The limits of Keep in a block (docs/reactivity.md, "What a block keeps when
// it renders again"): Keep() whole is never morphed, an element needs a key,
// an element that leaves and returns is a new one, and the development check
// is not upset by the mark.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { Element, Text } from "./fakeDom.mjs";
import { keepPage, marks, play, rowsOf } from "./blockKeepFake.mjs";

/**
 * add puts a span a script made inside el.
 */
const add = (el) => {
  const span = new Element("span");
  span.appendChild(new Text("script"));
  el.appendChild(span);
  return span;
};

test("(f) Keep() on a row: never morphed, what a script added stays and a new text does not show", async (t) => {
  const p = keepPage(t, "c.1");
  const r1 = p.lis()[1];
  const span = add(r1);
  r1.setAttribute("class", "row playing");
  p.rows.set(p.rows.get().map((r) => (r.ID === "r1" ? { ...r, Text: "changed", Cls: "row odd" } : r)));
  await settle();
  assert.equal(p.lis()[1], r1);
  assert.deepEqual(r1.childNodes[1], span);
  assert.equal(r1.childNodes[0].data, "row 1", "the render's new text is dropped");
  assert.equal(r1.getAttribute("class"), "row playing");
  // Every row of this block is marked: none follows its render.
  p.rows.set(p.rows.get().map((r) => (r.ID === "r0" ? { ...r, Text: "zero" } : r)));
  await settle();
  assert.equal(p.lis()[0].textContent, "row 0");
  assert.deepEqual(p.errors, []);
});

test("(f) Keep() on a container: its children a script added stay, a state it shows does not change, the rest of the block does", async (t) => {
  const p = keepPage(t, "c.4");
  const [box, span] = p.root.childNodes.filter((n) => n.nodeType === 1);
  const added = add(box);
  p.label.set("next");
  await settle();
  const [box2, span2] = p.root.childNodes.filter((n) => n.nodeType === 1);
  assert.equal(box2, box);
  assert.equal(span2, span);
  assert.equal(box.childNodes[0].textContent, "L", "the kept content does not follow the state");
  assert.equal(box.childNodes[1], added);
  assert.equal(span.textContent, "next");
  assert.deepEqual(p.errors, []);
});

test("(g) Keep on a row without a key or an id: not kept, morphed like any row, and development mode says so", async (t) => {
  const p = keepPage(t, "c.3");
  const r1 = p.lis()[1];
  play(r1);
  p.rows.set(p.rows.get().map((r) => (r.ID === "r1" ? { ...r, Text: "changed" } : r)));
  await settle();
  const now = p.lis()[1];
  assert.deepEqual(marks(now), { playing: false, progress: null, style: null, other: null });
  assert.equal(now.textContent, "changed");
  const reports = p.errors.map(([m]) => String(m));
  assert.equal(reports.length, 1);
  assert.match(reports[0], /^templstack: block c\.3: an element with data-templstack-keep has no data-templstack-key or id, or an empty one; it is not kept$/);
});

test("(h) rows without a key, by position: the mark stays with the position, not with the data", async (t) => {
  const p = keepPage(t, "c.2");
  const [r0] = p.lis();
  play(r0);
  p.rows.set(p.rows.get().slice(1)); // the data of row 0 leaves; position 0 now shows r1
  await settle();
  assert.equal(p.lis()[0], r0);
  assert.equal(r0.textContent, "row 1");
  assert.deepEqual({ playing: marks(r0).playing, progress: marks(r0).progress }, { playing: true, progress: "42" });
  assert.equal(p.lis().length, 2);
  assert.deepEqual(p.errors, []);
});

test("(h) a row removed and added again is a new element: the marks are lost", async (t) => {
  const p = keepPage(t, "c.0");
  const [, r1] = p.lis();
  play(r1);
  const all = p.rows.get();
  p.rows.set(all.filter((r) => r.ID !== "r1"));
  await settle();
  assert.equal(p.lis().length, 2);
  p.rows.set(all);
  await settle();
  const back = p.lis()[1];
  assert.notEqual(back, r1);
  assert.deepEqual(marks(back), { playing: false, progress: null, style: null, other: null });
  assert.deepEqual(p.errors, []);
});

test("(h) an element in an if branch that leaves and returns is a new one: the marks are lost; while it stays they are kept", async (t) => {
  const p = keepPage(t, "c.5", { flag: true });
  const panel = () => p.root.childNodes.find((n) => n.nodeType === 1 && n.localName === "div");
  const first = panel();
  first.setAttribute("class", "panel open");
  p.label.set("changed");
  await settle();
  assert.equal(panel(), first, "the branch stays: the panel is morphed in place");
  assert.equal(first.textContent, "changed");
  assert.equal(first.getAttribute("class"), "panel open");
  p.flag.set(false);
  await settle();
  assert.equal(panel(), undefined);
  p.flag.set(true);
  await settle();
  assert.notEqual(panel(), first);
  assert.equal(panel().getAttribute("class"), "panel");
  assert.deepEqual(p.errors, []);
});

test("(i) the development check is not upset by data-templstack-keep, on rows, whole or listed, and in an if", async (t) => {
  for (const ref of ["c.0", "c.1", "c.2", "c.4", "c.5"]) {
    const p = keepPage(t, ref, { flag: ref === "c.5" });
    assert.deepEqual(p.errors, [], ref);
    assert.equal(p.parses(), 1, `${ref}: the check parsed the render once`);
  }
});

test("(i) the check still finds a real difference beside the mark", async (t) => {
  const p = keepPage(t, "c.0", { text: "other" });
  assert.equal(p.errors.length, 1);
  assert.match(String(p.errors[0][0]), /block c\.0: the browser renders it differently from the server/);
});
