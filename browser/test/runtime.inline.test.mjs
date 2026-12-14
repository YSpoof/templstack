// Inline entries (add-signal-table): a render without a signal table
// (ui.NewContext, static output) writes each capture in its markers, which
// the runtime binds as before, also beside a page's table.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";
import { inline, pageTable } from "./markerFake.mjs";

const runs = { total: 0 };
const table = {
  c: [
    [(n) => () => n.set($.add(n.get(), 1n)), ["si"]], // c.0
    [(n) => n.get(), ["si"]], // c.1
    [(n) => (runs.total++, n.get() + 1n), ["si"]], // c.2: total, derived
    [(t, d) => t.get() + d.get(), ["si", "si"]], // c.3
    [(t) => t.get() * 2n, ["si"]], // c.4: double, derived
  ],
};

test("static output: a counter with inline entries works", async (t) => {
  const errors = captureErrors(t);
  const button = h("button", on("click", "c.0", [inline(0, "i", "0")]));
  const doc = makeDocument(h("body", {}, button, ...reactive("c.1", [inline(0, "i", "0")], "0")));
  const { signals } = start(doc, table);
  button.dispatch("click");
  await settle();
  assert.equal(signals.get("0").get(), 1n);
  assert.deepEqual(errors, [], "no table needed, none reported missing");
});

test("inline entries and references to the page's table bind side by side", async () => {
  const p = pageTable();
  const ref = p.sig(0, "i", "1");
  const button = h("button", on("click", "c.0", [inline(1, "i", "5")]));
  const doc = makeDocument(h("body", {}, ...reactive("c.1", [ref], "1"), button, ...reactive("c.1", [inline(1, "i", "5")], "5"), p.comment()));
  const { signals } = start(doc, table);
  button.dispatch("click");
  await settle();
  assert.equal(signals.get("0").get(), 1n);
  assert.equal(signals.get("1").get(), 6n);
});

test("derived value written once per payload: one computation per change", async () => {
  const n = inline(0, "i", "1");
  const total = [1, "=", "c.2", [n]];
  const double = [2, "=", "c.4", [[1, "="]]];
  const doc = makeDocument(h("body", {}, ...reactive("c.3", [total, double], "6")));
  const { signals } = start(doc, table);
  runs.total = 0;
  signals.get("0").set(2n);
  await settle();
  assert.equal(runs.total, 1);
});
