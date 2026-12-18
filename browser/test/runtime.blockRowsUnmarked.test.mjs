// Keyed rows a block's function does not mark (no b.list, no b.row): the
// rows of a component of another package, or of one that forwards to the
// row's element, as internal/templgen/testdata/rowkeys/rowkeys.golden shows
// the generator writes them. When the list changes the block renders whole;
// the morph pairs the old and new elements by the key their markup carries
// (morph.js, keep.js keyOf), and state is entered by the key (b.enter), so
// a row keeps its element, typed text, focus and state.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";

const rowType = "{ID:t,Text:t}";

const table = {
  a: [
    // a.0: rows of kit.Card, a component of another package: no b.row.
    [
      (rows) => (b) => {
        let o = "";
        for (const p of rows.get()) o += b.component("a.1", p);
        return o;
      },
      [`s[${rowType}]`],
    ],
    // a.1: kit.Card's form.
    [() => (b, p) => `<li data-templstack-key="${b.esc(p.ID)}"><input type="text">${b.esc(p.Text)}</li>`, []],
    // a.2: rows of a component with state, entered by its key form (a.3).
    [
      (rows) => (b) => {
        let o = "";
        for (const p of rows.get()) {
          b.enter("r" + b.component("a.3", p));
          o += b.component("a.4", p);
          b.leave();
        }
        return o;
      },
      [`s[${rowType}]`],
    ],
    [() => (b, p) => p.ID, []],
    // a.4: the component: its state bound to an input and shown (a.5).
    [
      () => (b, p) => {
        const n = b.state("t", "");
        return `<li data-templstack-key="${b.esc(p.ID)}">${b.esc(p.Text)}<input${b.bind("value", n, null, "")}>${b.text("a.5", [n])}</li>`;
      },
      [],
    ],
    [(n) => n.get(), ["st"]],
  ],
};

const rowsOf = (...ids) => ids.map((id) => ({ ID: id, Text: `row ${id}` }));

/**
 * page binds block ref in a <ul> holding the server's rows server, a list of
 * Card rows, its rows signal 1.
 */
const page = (t, ref, server = []) => {
  const errors = captureErrors(t);
  const li = (r) => h("li", { "data-templstack-key": r.ID }, h("input", { type: "text" }), r.Text);
  const ul = h("ul", {}, comment(`ts% ${ref} [[1,"[${rowType}]",${JSON.stringify(server)}]]`), ...server.map(li), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, ul)));
  const parses = parsing(doc);
  const owner = start(doc, table);
  const lis = () => ul.childNodes.filter((node) => node.nodeType === 1);
  return { doc, errors, parses, rows: owner.signals.get("1"), lis, key: (li) => li.getAttribute("data-templstack-key") };
};

test("unmarked keyed rows from the server's markup: a row inserted before, one removed, the rest reversed; each keeps its element, typed text and focus", async (t) => {
  const p = page(t, "a.0", rowsOf("a", "b", "c"));
  assert.equal(p.parses(), 0, "the first run adopts the server's markup");
  const b = p.lis()[1];
  const input = b.childNodes[0];
  input.value = "typed";
  input.focus();
  p.rows.set(rowsOf("x", "a", "b", "c"));
  await settle();
  assert.deepEqual(p.lis().map(p.key), ["x", "a", "b", "c"]);
  assert.equal(p.lis()[2], b, "row b keeps its element");
  assert.equal(p.lis()[2].childNodes[0].value, "typed");
  assert.equal(p.doc.activeElement, input, "and its focus");
  p.rows.set(rowsOf("c", "b", "x"));
  await settle();
  assert.deepEqual(p.lis().map(p.key), ["c", "b", "x"]);
  assert.equal(p.lis()[1], b);
  assert.equal(input.value, "typed");
  assert.equal(p.doc.activeElement, input);
  assert.deepEqual(p.errors, []);
});

test("unmarked keyed rows with state: the state follows the key through insert, remove and reorder", async (t) => {
  const p = page(t, "a.2");
  p.rows.set(rowsOf("a", "b", "c"));
  await settle();
  const b = p.lis()[1];
  const input = b.childNodes[1];
  input.value = "typed";
  input.dispatch("input");
  await settle();
  assert.equal(b.textContent, "row btyped");
  p.rows.set(rowsOf("x", "a", "b", "c"));
  await settle();
  assert.deepEqual(p.lis().map((li) => li.textContent), ["row x", "row a", "row btyped", "row c"]);
  assert.equal(p.lis()[2], b);
  p.rows.set(rowsOf("c", "b"));
  await settle();
  assert.deepEqual(p.lis().map((li) => li.textContent), ["row c", "row btyped"]);
  assert.equal(p.lis()[1], b);
  assert.equal(input.value, "typed");
  assert.deepEqual(p.errors, []);
});
