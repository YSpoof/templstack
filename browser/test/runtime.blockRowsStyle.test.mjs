// Style in a block's list of rows (block-rows-rebound-alone with
// style-object-bounds) under a strict policy: a row rendered again alone
// takes its Style through the style object, as its marker carries the
// page's token; the markup around the rows, morphed without them (opaque),
// leaves the rows' styles alone and removes from its own elements only the
// properties the runtime applied from the server's text.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import { blocked } from "./fakeStyle.mjs";

const rowType = "[{ID:t,W:t}]";

const table = {
  c: [
    // c.0: <h2 Style(STATIC, "width", w.Get())>{ len(rows) }</h2>, STATIC
    // with color:red while there are two rows or fewer, then <ul> with a
    // list of rows <li key=ID><p Style("display:block", "width", r.W)>ID</p></li>.
    [
      (rows, w) => (b) => {
        const all = rows.get();
        let o = `<h2${b.styles(all.length > 2 ? "display:block;" : "display:block;color:red;", [["width", "c.1", [w]]])}>${all.length}</h2><ul>${b.list()}`;
        for (const r of all) {
          b.row(o.length, r.ID);
          o += `<li data-templstack-key="${b.esc(r.ID)}"><p${b.styles("display:block;", [["width", "c.2", [r.W]]])}>${b.esc(r.ID)}</p></li>`;
          b.rowEnd(o.length);
        }
        return `${o}${b.listEnd()}</ul>`;
      },
      [`s${rowType}`, "st"],
    ],
    [(w) => w.get(), ["st"]],
    [(width) => width, ["t"]],
  ],
};

/**
 * strictParsing makes the fake template elements of doc parse markup as a
 * browser does under the policy, every style attribute left unapplied, and
 * returns the count of parses.
 */
const strictParsing = (doc) => {
  let count = 0;
  const block = (node) => {
    if (node.nodeType !== 1) return;
    blocked(node);
    node.childNodes.forEach(block);
  };
  doc.fragments = {
    get: (html) => (context) => {
      count++;
      const nodes = parseFake(html, context);
      nodes.forEach(block);
      return nodes;
    },
  };
  return () => count;
};

const row = (id, width) => h("li", { "data-templstack-key": id }, blocked(h("p", { style: `display:block;width:${width};`, "data-ts-c.2": `y width ${JSON.stringify([width])}` }, id)));

// page binds rows a (5px) and b (6px) (signal 0) and w "20px" (signal 1),
// as the server rendered them, under the policy.
const page = (t) => {
  const errors = captureErrors(t);
  const rows = [
    { ID: "a", W: "5px" },
    { ID: "b", W: "6px" },
  ];
  const head = blocked(h("h2", { style: "display:block;color:red;width:20px;", "data-ts-c.1": 'y width [[1,"t","20px"]]' }, "2"));
  const ul = h("ul", {}, comment(`ts%r ${testToken} `), row("a", "5px"), row("b", "6px"), comment(`/ts%r ${testToken}`));
  const div = h("div", {}, comment(`ts% c.0 [[0,"${rowType}",${JSON.stringify(rows)}],[1,"t","20px"]]`), head, ul, comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, div)));
  const parses = strictParsing(doc);
  const owner = start(doc, table);
  const signal = (id) => owner.signals.get(String(id));
  const bars = () => ul.childNodes.filter((n) => n.nodeType === 1).map((li) => li.childNodes[0]);
  return { errors, signal, parses, head, bars, rows };
};

const styleOf = (el) => Object.fromEntries(el.style.properties);

test("a row rendered again alone takes its Style through the style object; the other row is not touched", async (t) => {
  const p = page(t);
  const [a, b] = p.bars();
  assert.deepEqual([styleOf(a), styleOf(b)], [{ display: "block", width: "5px" }, { display: "block", width: "6px" }], "the server's rows, at bind");
  // The fake's style object keeps its properties in a map: one that
  // records its writes tells the element written to.
  const writesTo = (el) => {
    const writes = [];
    const properties = new Map(el.style.properties);
    properties.set = (name, value) => (writes.push(["set", name, value]), Map.prototype.set.call(properties, name, value));
    properties.delete = (name) => (writes.push(["remove", name]), Map.prototype.delete.call(properties, name));
    el.style.properties = properties;
    return writes;
  };
  const [toA, toB] = [writesTo(a), writesTo(b)];
  p.signal(0).set([{ ID: "a", W: "7px" }, p.rows[1]]);
  await settle();
  assert.equal(p.parses(), 1, "row a alone");
  assert.deepEqual(p.bars(), [a, b], "both elements kept");
  assert.deepEqual([styleOf(a), styleOf(b)], [{ display: "block", width: "7px" }, { display: "block", width: "6px" }]);
  assert.ok(toA.some(([write, name, value]) => write === "set" && name === "width" && value === "7px"), "row a's width through the style object");
  assert.deepEqual(toB, [], "row b not touched");
  assert.deepEqual(p.errors, []);
});

test("the markup around the rows, morphed alone, keeps the rows' styles and the application's own properties, and drops what the server's text no longer says", async (t) => {
  const p = page(t);
  const [a] = p.bars();
  assert.deepEqual(styleOf(p.head), { display: "block", color: "red", width: "20px" });
  p.head.style.setProperty("outline", "1px solid");
  a.style.setProperty("outline", "2px dashed");
  p.signal(0).set([...p.rows, { ID: "c", W: "8px" }]);
  await settle();
  assert.equal(p.head.textContent, "3", "the count beside the rows, morphed");
  assert.equal(p.parses(), 2, "the new row, then the markup around the rows");
  assert.equal(p.bars()[0], a);
  assert.deepEqual(styleOf(a), { display: "block", width: "5px", outline: "2px dashed" }, "a row's style: not seen by the morph");
  assert.deepEqual(styleOf(p.bars()[2]), { display: "block", width: "8px" }, "the new row's, through the style object");
  assert.deepEqual(styleOf(p.head), { display: "block", width: "20px", outline: "1px solid" }, "color, from the server's text, goes; the application's outline stays");
  p.signal(1).set("30px");
  await settle();
  assert.deepEqual(styleOf(p.head), { display: "block", width: "30px", outline: "1px solid" });
  assert.deepEqual(p.errors, []);
});
