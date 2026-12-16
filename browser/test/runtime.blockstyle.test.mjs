// Style inside a block (add-reactive-structure, style-object-bounds) under a
// strict policy: the rows a block renders in the browser carry Style
// markers of the page's token (blockRender.js), so their styles go through
// the style object, at bind and in the block's morph; a style attribute
// written in the block's markup without a Style marker is written as an
// attribute, which such a policy blocks.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import { blocked, styleWrites } from "./fakeStyle.mjs";

const table = {
  c: [
    // c.0: a row per id, a paragraph with Style("display:block", "width",
    // w.Get()) and an <i> with a style attribute of its own, which alt
    // picks.
    [
      (ids, w, alt) => (b) => {
        let o = "";
        for (const id of ids.get()) {
          const color = alt.get() ? "color:blue;" : "color:red;";
          o += `<li data-templstack-key="${b.esc(id)}"><p${b.styles("display:block;", [["width", "c.1", [w]]])}>${b.esc(id)}</p><i style="${b.esc(color)}">x</i></li>`;
        }
        return o;
      },
      ["s[t]", "st", "sb"],
    ],
    [(w) => w.get(), ["st"]],
  ],
};

/**
 * strictParsing makes the fake template elements of doc parse the block's
 * markup as a browser does under the policy: every style attribute parsed
 * is left unapplied.
 */
const strictParsing = (doc) => {
  const block = (node) => {
    if (node.nodeType !== 1) return;
    blocked(node);
    node.childNodes.forEach(block);
  };
  doc.fragments = {
    get: (html) => () => {
      const nodes = parseFake(html);
      nodes.forEach(block);
      return nodes;
    },
  };
};

const row = (id) =>
  h(
    "li",
    { "data-templstack-key": id },
    blocked(h("p", { style: "display:block;width:20px;", "data-ts-c.1": 'y width [[1,"t","20px"]]' }, id)),
    blocked(h("i", { style: "color:red;" }, "x")),
  );

// page binds the rows of ids ["a"] (signal 0), w "20px" (signal 1) and alt
// false (signal 2), as the server rendered them, under the policy.
const page = (t) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% c.0 [[0,"[t]",["a"]],[1,"t","20px"],[2,"b",false]]'), row("a"), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, ul)));
  strictParsing(doc);
  const owner = start(doc, table);
  const signal = (id) => owner.signals.get(String(id));
  const rows = () => ul.childNodes.filter((n) => n.nodeType === 1);
  return { errors, signal, rows };
};

const styleOf = (el) => Object.fromEntries(el.style.properties);
const colorWrites = () => styleWrites.filter(([, name]) => name === "color");

test("a row the block renders gets its Style through the style object; its own style attribute stays blocked", async (t) => {
  styleWrites.length = 0;
  const p = page(t);
  const [a] = p.rows();
  assert.deepEqual(styleOf(a.childNodes[0]), { display: "block", width: "20px" }, "the server's row, at bind");
  p.signal(0).set(["a", "b"]);
  await settle();
  const [keptA, b] = p.rows();
  assert.equal(keptA, a, "the kept row is the same element");
  assert.deepEqual(styleOf(b.childNodes[0]), { display: "block", width: "20px" }, "the browser's row, at bind");
  p.signal(1).set("30px");
  await settle();
  for (const li of p.rows()) assert.deepEqual(styleOf(li.childNodes[0]), { display: "block", width: "30px" });
  for (const li of p.rows()) assert.deepEqual(styleOf(li.childNodes[1]), {}, "no Style marker: never through the style object");
  assert.deepEqual(colorWrites(), []);
  assert.deepEqual(p.errors, []);
});

test("a kept element's own style attribute changed by the block's render is written as an attribute", async (t) => {
  styleWrites.length = 0;
  const p = page(t);
  const [a] = p.rows();
  const i = a.childNodes[1];
  p.signal(2).set(true);
  await settle();
  assert.equal(p.rows()[0].childNodes[1], i, "kept");
  assert.equal(i.getAttribute("style"), "color:blue;", "written as an attribute, which the policy blocks");
  assert.deepEqual(colorWrites(), [], "not through the style object");
  assert.deepEqual(styleOf(a.childNodes[0]), { display: "block", width: "20px" }, "the Style element is unchanged");
  assert.deepEqual(p.errors, []);
});

// The runtime answers only for the properties it set (style-object-bounds):
// one the application's own script set on a row's Style element stays when
// the block renders the row again with a new style text.
test("a property the application set stays when the block renders a row's Style element again", async (t) => {
  const p = page(t);
  const [a] = p.rows();
  const bar = a.childNodes[0];
  bar.style.setProperty("outline", "1px solid");
  p.signal(1).set("30px");
  p.signal(0).set(["a", "b"]); // the kept row's markup now says width:30px
  await settle();
  assert.equal(p.rows()[0].childNodes[0], bar, "kept");
  assert.deepEqual(styleOf(bar), { display: "block", width: "30px", outline: "1px solid" });
  assert.deepEqual(p.errors, []);
});
