// Keep on an element NESTED in a keyed row of a block (docs/scripts.md, "What a
// block keeps when it renders again"): the table speaks of the row element, the
// rule below it of "an element with a key or an id". These tests pin what a
// nested kept element does when its row is untouched, morphed or rendered with
// the whole region, whole Keep() or the list form, an id or a key, and a
// duplicate id in two rows. The block functions are written by hand in the form
// the generator writes (internal/templgen/blockrows.go), as blockKeepFake.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, Element, h, makeDocument, testToken, Text } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";

const rowType = "{ID:t,Text:t,Inner:t}";
const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);

/**
 * rows returns n rows r0, r1, ...: row text "row i", the nested element's
 * text "inner i".
 */
const rows = (n) => Array.from({ length: n }, (_, i) => ({ ID: `r${i}`, Text: `row ${i}`, Inner: `inner ${i}` }));

/**
 * shapes: what the nested element of a row is. id: the identity it has
 * ("id" or "key"), name: its id or key (a function of the row), tag, names:
 * the Keep list ("" is Keep(), whole).
 */
const shapes = {
  // Keep("data-x") on a span with an id of its own, one per row.
  attr: { identity: "id", name: (r) => `n-${r.ID}`, tag: "span", names: "data-x" },
  // The same with a data-templstack-key.
  key: { identity: "key", name: (r) => `n-${r.ID}`, tag: "span", names: "data-x" },
  // Keep() whole, with an id of its own.
  whole: { identity: "id", name: (r) => `w-${r.ID}`, tag: "div", names: "" },
  // Keep("data-x") with the SAME id in every row.
  dup: { identity: "id", name: () => "dup", tag: "span", names: "data-x" },
  // Keep("data-x") without an id or a key.
  bare: { identity: "none", name: () => "", tag: "span", names: "data-x" },
};

const identityAttribute = (shape, r, esc = (v) => v) => {
  const name = esc(shape.name(r));
  return { id: ` id="${name}"`, key: ` data-templstack-key="${name}"`, none: "" }[shape.identity];
};

/**
 * rowsBlock is the block function of rows <li> in a <ul>: the nested
 * element first, then <em> with the row's text. With the flag set a second
 * list <ol> follows, so the region renders whole.
 */
const rowsBlock = (shape) => (list, flag) => (b) => {
  const one = (o, items) => {
    o += b.list();
    for (const r of items) {
      b.row(o.length, r.ID);
      o += `<li data-templstack-key="${b.esc(r.ID)}" class="row"><${shape.tag}${identityAttribute(shape, r, b.esc)} data-x="render"${b.keep(shape.names)}>${b.esc(r.Inner)}</${shape.tag}><em>${b.esc(r.Text)}</em></li>`;
      b.rowEnd(o.length);
    }
    return o + b.listEnd();
  };
  let o = `${one("<ul>", list.get())}</ul>`;
  if (flag.get()) o = `${one(`${o}<ol>`, [{ ID: "x", Text: "extra", Inner: "extra" }])}</ol>`;
  return o;
};

const nestedServer = (shape, r) => {
  const attrs = {};
  if (shape.identity === "id") attrs.id = shape.name(r);
  if (shape.identity === "key") attrs["data-templstack-key"] = shape.name(r);
  attrs["data-x"] = "render";
  attrs["data-templstack-keep"] = shape.names;
  return h(shape.tag, attrs, r.Inner);
};

/**
 * page binds the server's markup of the block of shape, in development mode
 * (the check of the markup and the reports of Keep). Signal 1 is the rows,
 * 2 the flag.
 */
const page = (t, shapeName, list = rows(3)) => {
  const errors = captureErrors(t);
  const shape = shapes[shapeName];
  const table = { c: [[rowsBlock(shape), [`s[${rowType}]`, "sb"]]] };
  const items = list.map((r) => h("li", { "data-templstack-key": r.ID, class: "row" }, nestedServer(shape, r), h("em", {}, r.Text)));
  const root = h("div", {}, comment(`ts% c.0 [[1,"[${rowType}]",${JSON.stringify(list)}],[2,"b",false]]`), h("ul", {}, anchor(), ...items, anchorEnd()), comment("/ts%"));
  const doc = makeDocument(root);
  const parses = parsing(doc);
  const owner = start(doc, table, { dev: true });
  const elements = (node) => node.childNodes.filter((n) => n.nodeType === 1);
  const lis = () => elements(elements(root)[0]);
  const nested = () => lis().map((li) => elements(li)[0]);
  return { root, errors, parses, owner, rows: owner.signals.get("1"), flag: owner.signals.get("2"), lis, nested, elements };
};

/**
 * visit marks el as a script would: data-x (kept by the list form), a class
 * and a child span.
 */
const visit = (el) => {
  el.setAttribute("data-x", "visitor");
  el.setAttribute("class", "visited");
  const span = new Element("b");
  span.appendChild(new Text("script"));
  el.appendChild(span);
  return span;
};
const seen = (el) => [el.getAttribute("data-x"), el.getAttribute("class")];

/**
 * changed returns list with a field of row i replaced.
 */
const changed = (list, i, fields) => list.map((r, j) => (j === i ? { ...r, ...fields } : r));

const lists = ["attr", "key"];

for (const shapeName of lists) {
  const label = shapeName === "attr" ? "an id" : "a data-templstack-key";

  test(`(9) nested Keep("data-x") with ${label}: its row untouched (another row changes): every mark stays`, async (t) => {
    const p = page(t, shapeName);
    const [n0, n1] = p.nested();
    visit(n1);
    p.rows.set(changed(p.rows.get(), 0, { Text: "changed" }));
    await settle();
    assert.equal(p.lis()[0].textContent.includes("changed"), true);
    assert.equal(p.nested()[1], n1);
    assert.deepEqual(seen(n1), ["visitor", "visited"]);
    assert.equal(p.nested()[0], n0);
    assert.deepEqual(p.errors, []);
  });

  test(`(9) nested Keep("data-x") with ${label}: its row morphed by a change outside it: kept, the listed attribute stays, the others follow the render`, async (t) => {
    const p = page(t, shapeName);
    const [row1] = [p.lis()[1]];
    const n1 = p.nested()[1];
    visit(n1);
    p.rows.set(changed(p.rows.get(), 1, { Text: "changed" }));
    await settle();
    assert.equal(p.lis()[1], row1, "the row is morphed in place");
    assert.equal(p.nested()[1], n1, "the nested element is the same one");
    assert.equal(row1.childNodes.at(-1).textContent, "changed");
    assert.deepEqual(seen(n1), ["visitor", null], "data-x is kept, the class a script set is not in the render and goes");
    assert.deepEqual(p.errors, []);
  });

  test(`(9) nested Keep("data-x") with ${label}: its own content changes: the text follows, the listed attribute stays`, async (t) => {
    const p = page(t, shapeName);
    const n1 = p.nested()[1];
    visit(n1);
    p.rows.set(changed(p.rows.get(), 1, { Inner: "new inner" }));
    await settle();
    assert.equal(p.nested()[1], n1);
    assert.equal(n1.textContent, "new inner");
    assert.equal(n1.getAttribute("data-x"), "visitor");
    assert.deepEqual(p.errors, []);
  });

  test(`(9) nested Keep("data-x") with ${label}: the whole region renders again: kept in every row`, async (t) => {
    const p = page(t, shapeName);
    const before = p.nested();
    visit(before[1]);
    p.rows.set(changed(p.rows.get(), 2, { Text: "changed" }));
    p.flag.set(true);
    await settle();
    assert.equal(p.elements(p.root).length, 2, "the second list is shown");
    assert.deepEqual(p.nested(), before);
    assert.deepEqual(seen(before[1]), ["visitor", null]);
    p.flag.set(false);
    await settle();
    assert.deepEqual(p.nested(), before);
    assert.equal(before[1].getAttribute("data-x"), "visitor");
    assert.deepEqual(p.errors, []);
  });

  test(`(9) nested Keep("data-x") with ${label}: its row's key changes: a new row, the nested element is new too`, async (t) => {
    const p = page(t, shapeName);
    const n1 = p.nested()[1];
    visit(n1);
    p.rows.set(p.rows.get().map((r) => (r.ID === "r1" ? { ...r, ID: "r1b" } : r)));
    await settle();
    assert.notEqual(p.nested()[1], n1);
    assert.equal(p.nested()[1].getAttribute("data-x"), "render");
  });
}

test("(9) nested Keep(\"data-x\") without an id or a key: not kept, and development mode says so", async (t) => {
  const p = page(t, "bare");
  const n1 = p.nested()[1];
  visit(n1);
  p.rows.set(changed(p.rows.get(), 1, { Text: "changed" }));
  await settle();
  assert.equal(n1.getAttribute("data-x"), "render", "the render's value wins");
  assert.ok(p.errors.some((e) => /has no data-templstack-key or id/.test(String(e[0]))), JSON.stringify(p.errors));
});

test("(10) nested Keep() whole in a changing row: the children a script added stay, the new text does not show, the row's own text follows", async (t) => {
  const p = page(t, "whole");
  const w1 = p.nested()[1];
  const added = visit(w1);
  p.rows.set(changed(p.rows.get(), 1, { Text: "changed", Inner: "new inner" }));
  await settle();
  assert.equal(p.nested()[1], w1);
  assert.equal(w1.childNodes[0].data, "inner 1", "the render's new text is dropped");
  assert.equal(w1.childNodes[1], added, "the script's child stays");
  assert.deepEqual(seen(w1), ["visitor", "visited"], "a whole kept element keeps every attribute");
  assert.equal(p.lis()[1].childNodes.at(-1).textContent, "changed");
  assert.deepEqual(p.errors, []);
});

test("(10) nested Keep() whole: the whole region rendered again leaves it as it is", async (t) => {
  const p = page(t, "whole");
  const w1 = p.nested()[1];
  const added = visit(w1);
  p.rows.set(changed(p.rows.get(), 1, { Inner: "new inner" }));
  p.flag.set(true);
  await settle();
  assert.equal(p.nested()[1], w1);
  assert.equal(w1.childNodes[1], added);
  assert.equal(w1.childNodes[0].data, "inner 1");
  assert.deepEqual(seen(w1), ["visitor", "visited"]);
  assert.deepEqual(p.errors, []);
});

test("(10) nested Keep() whole: a row that moves takes its kept element along", async (t) => {
  const p = page(t, "whole");
  const [w0, w1, w2] = p.nested();
  const added = visit(w1);
  p.rows.set([...p.rows.get()].reverse());
  await settle();
  assert.deepEqual(p.nested(), [w2, w1, w0]);
  assert.equal(w1.childNodes[1], added);
  assert.deepEqual(p.errors, []);
});

test("(11) the same id on the kept nested element of every row: each row keeps its own, and development mode says nothing", async (t) => {
  const p = page(t, "dup");
  const [d0, d1, d2] = p.nested();
  visit(d1);
  visit(d2);
  p.rows.set(changed(changed(p.rows.get(), 1, { Text: "one" }), 2, { Inner: "two" }));
  await settle();
  assert.deepEqual(p.nested(), [d0, d1, d2]);
  assert.deepEqual(seen(d0), ["render", null]);
  assert.deepEqual([d1.getAttribute("data-x"), d2.getAttribute("data-x")], ["visitor", "visitor"]);
  assert.equal(d2.textContent, "two");
  assert.deepEqual(p.errors, []);
});

test("(11) the same id in every row: the whole region rendered again keeps each row's element by its row", async (t) => {
  const p = page(t, "dup");
  const before = p.nested();
  visit(before[0]);
  visit(before[2]);
  p.flag.set(true);
  await settle();
  assert.deepEqual(p.nested(), before);
  assert.deepEqual(before.map((el) => el.getAttribute("data-x")), ["visitor", "render", "visitor"]);
  assert.deepEqual(p.errors, []);
});

test("(11) the same id in every row: rows reordered, each kept element goes with its row", async (t) => {
  const p = page(t, "dup");
  const [d0, d1, d2] = p.nested();
  visit(d0);
  p.rows.set([...p.rows.get()].reverse());
  await settle();
  assert.deepEqual(p.nested(), [d2, d1, d0]);
  assert.equal(d0.getAttribute("data-x"), "visitor");
  assert.deepEqual(p.errors, []);
});

for (const shapeName of ["attr", "whole"]) {
  test(`(9) nested ${shapeName === "attr" ? 'Keep("data-x")' : "Keep()"}: it is still kept after the row was morphed, after the region rendered whole, and again`, async (t) => {
    const p = page(t, shapeName);
    const n1 = p.nested()[1];
    visit(n1);
    let text = 0;
    const step = async (fields = {}, flag = false) => {
      p.flag.set(flag);
      p.rows.set(changed(p.rows.get(), 1, { Text: `text ${++text}`, ...fields }));
      await settle();
    };
    await step();
    await step({}, true);
    await step({}, false);
    await step();
    assert.equal(p.nested()[1], n1);
    assert.equal(n1.getAttribute("data-x"), "visitor");
    assert.equal(p.lis()[1].childNodes.at(-1).textContent, "text 4");
    assert.deepEqual(p.errors, []);
  });
}
