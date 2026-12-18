// templstack:content of cause block lists no element that is inside another
// listed element: a listener's setUp(root) over each element visits every
// element once. A block whose markup outside rows rendered lists its
// top-level elements alone, not also the rows inside them; across the
// blocks of one update, an element inside another block's listed element
// is dropped.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { blockShown } from "../appEvents.js";

const rowType = "{ID:t,Text:t}";

const table = {
  c: [
    // c.0: <ul data-n=N>, keyed rows <li data-templstack-key=ID>TEXT</li></ul>.
    [
      (n, rows) => (b) => {
        let o = `<ul data-n="${b.esc(String(n.get()))}">` + b.list();
        for (const row of rows.get()) {
          b.row(o.length, row.ID);
          o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)}</li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd() + "</ul>";
      },
      ["si", `s[${rowType}]`],
    ],
  ],
};

const row = (ID, Text = `row ${ID}`) => ({ ID, Text });

/**
 * page binds the block c.0 of signal 2 (7) and the rows of signal 1;
 * heard records each templstack:content as [cause, ["tag:text", ...]].
 */
const page = (t) => {
  const errors = captureErrors(t);
  const rows = ["r0", "r1"].map((id) => row(id));
  const lis = rows.map((r) => h("li", { "data-templstack-key": r.ID }, r.Text));
  const ul = h("ul", { "data-n": "7" }, comment(`ts%r ${testToken} `), ...lis, comment(`/ts%r ${testToken}`));
  const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts% c.0 [[2,"i","7"],[1,"[${rowType}]",${JSON.stringify(rows)}]]`), ul, comment("/ts%"))));
  parsing(doc);
  const heard = [];
  doc.addEventListener("templstack:content", (e) => heard.push([e.detail.cause, e.detail.elements.map((el) => `${el.localName}:${el.textContent}`)]));
  const owner = start(doc, table);
  return { doc, errors, heard, rows: owner.signals.get("1"), n: owner.signals.get("2") };
};

test("a block whose markup outside rows and rows both rendered lists its top-level element alone", async (t) => {
  const p = page(t);
  p.n.set(8n);
  p.rows.set([row("r0"), row("r1", "one")]);
  await settle();
  assert.deepEqual(p.heard, [["block", ["ul:row r0one"]]]);
  assert.deepEqual(p.errors, []);
});

test("a block whose rows alone changed lists the rows", async (t) => {
  const p = page(t);
  assert.deepEqual(p.errors.map((e) => e.map(String).join(" ")), []);
  p.rows.set([row("r0", "zero"), row("r1", "one")]);
  await settle();
  assert.deepEqual(p.heard, [["block", ["li:zero", "li:one"]]]);
  assert.deepEqual(p.errors, []);
});

test("an element inside another listed element of the same update is dropped", async (t) => {
  const inner = h("p", {}, "inner");
  const outer = h("div", {}, inner);
  const after = h("p", {}, "after");
  const doc = makeDocument(h("html", {}, h("body", {}, outer, after)));
  const heard = [];
  doc.addEventListener("templstack:content", (e) => heard.push(e.detail.elements));
  blockShown([after, inner]);
  blockShown([outer]);
  await settle();
  assert.deepEqual(heard, [[outer, after]]);
});
