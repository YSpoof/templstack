// A block's markup parses in the context of its placement, as a shard's
// answer does (shard-answers-in-foreign-content): a block directly in a
// foreignObject is parsed as the children of a foreignObject, HTML there.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, makeDocument, svg } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import "./fakeForeign.mjs";

const svgNamespace = "http://www.w3.org/2000/svg";

const table = {
  b: [
    // b.0: an int as reactive text.
    [(n) => n.get(), ["si"]],
    // b.1: a panel: if open { <section>{ count }</section> }.
    [(open, count) => (b) => (open.get() ? `<section>${b.text("b.0", [count])}</section>` : ""), ["sb", "si"]],
  ],
};

test("a block directly in a foreignObject parses its markup as the foreignObject's children", async (t) => {
  const errors = captureErrors(t);
  const fo = svg("foreignObject", {}, comment('ts% b.1 [[0,"b",false],[1,"i","7"]]'), comment("/ts%"));
  const doc = makeDocument(svg("svg", {}, fo));
  const contexts = [];
  // The build gets the context element of an element's innerHTML, none of
  // a template's.
  doc.fragments = {
    get: (html) => (context) => {
      contexts.push(context === undefined ? "template" : `${context.namespaceURI} ${context.localName}`);
      return parseFake(html);
    },
  };
  const owner = start(doc, table, { dev: true });
  assert.deepEqual(contexts, [`${svgNamespace} foreignObject`], "the development check");
  owner.signals.get("0").set(true);
  await settle();
  assert.deepEqual(contexts, [`${svgNamespace} foreignObject`, `${svgNamespace} foreignObject`]);
  assert.equal(fo.childNodes[1].localName, "section");
  assert.equal(fo.childNodes[1].textContent, "7");
  owner.signals.get("1").set(8n);
  await settle();
  assert.equal(fo.childNodes[1].textContent, "8");
  assert.deepEqual(errors, []);
});
