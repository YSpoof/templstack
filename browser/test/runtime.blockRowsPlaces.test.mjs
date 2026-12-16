// Where a block's lists of rows stand (block-rows-bounds): lists whose
// parents the markup around them puts in another order, and rows that the
// page's parser would place otherwise directly under a <table>, take the
// whole path. The block functions below are written by hand in the form
// the generator writes (internal/templgen/blockrows.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const elementsOf = (node) => node.childNodes.filter((n) => n.nodeType === 1);

/**
 * list writes, after the markup o, <ul id=ID> around a list of rows, one
 * keyed <li> per text.
 */
const list = (b, o, id, texts) => {
  o += `<ul id="${id}">${b.list()}`;
  for (const x of texts) {
    b.row(o.length, x);
    o += `<li data-templstack-key="${b.esc(x)}">${b.esc(x)}</li>`;
    b.rowEnd(o.length);
  }
  return `${o}${b.listEnd()}</ul>`;
};

const table = {
  c: [
    // c.0: if swapped { <ul id="b">ys</ul><ul id="a">xs</ul> } else { <ul id="a">xs</ul><ul id="b">ys</ul> }
    [(swapped, xs, ys) => (b) => (swapped.get() ? list(b, list(b, "", "b", ys.get()), "a", xs.get()) : list(b, list(b, "", "a", xs.get()), "b", ys.get())), ["sb", "s[t]", "s[t]"]],
    // c.1: <table> for _, c := range cols { <col id={ c }> } </table>
    [
      (cols) => (b) => {
        let o = `<table>${b.list()}`;
        for (const c of cols.get()) {
          b.row(o.length, c);
          o += `<col id="${b.esc(c)}">`;
          b.rowEnd(o.length);
        }
        return `${o}${b.listEnd()}</table>`;
      },
      ["s[t]"],
    ],
  ],
};

/**
 * parsing makes doc parse with parseFake and returns the markup of each
 * parse, in order.
 */
const parsing = (doc) => {
  const parsed = [];
  doc.fragments = {
    get: (html) => (context) => {
      parsed.push(html);
      return parseFake(html, context);
    },
  };
  return parsed;
};

test("two lists whose parents change places keep each its own rows", async (t) => {
  const errors = captureErrors(t);
  const ul = (id, texts) => h("ul", { id }, anchor(), ...texts.map((x) => h("li", { "data-templstack-key": x }, x)), anchorEnd());
  const div = h("div", {}, comment('ts% c.0 [[1,"b",false],[2,"[t]",["x1","x2"]],[3,"[t]",["y1"]]]'), ul("a", ["x1", "x2"]), ul("b", ["y1"]), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, div)));
  parsing(doc);
  const owner = start(doc, table);
  const shown = () => elementsOf(div).map((list) => `${list.getAttribute("id")}:${elementsOf(list).map((li) => li.textContent).join(",")}`);
  owner.signals.get("1").set(true);
  await settle();
  assert.deepEqual(shown(), ["b:y1", "a:x1,x2"]);
  owner.signals.get("2").set(["x1", "x2", "x3"]);
  await settle();
  assert.deepEqual(shown(), ["b:y1", "a:x1,x2,x3"]);
  assert.deepEqual(errors, []);
});

test("a row other than a table's section, going directly into a <table>, renders the block whole", async (t) => {
  const errors = captureErrors(t);
  const div = h("div", {}, comment('ts% c.1 [[1,"[t]",[]]]'), h("table", {}, anchor(), anchorEnd()), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, div)));
  const parsed = parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("1").set(["c0"]);
  await settle();
  assert.deepEqual(
    parsed.map((html) => html.slice(0, 6)),
    ["<table"],
    "the whole region's parse, not the row's alone",
  );
  assert.deepEqual(errors, []);
});
