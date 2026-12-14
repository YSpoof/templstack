import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { effect, signal } from "../runtime.js";
import { reactive, start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";

// page builds a counter: a button that adds one and a text that shows the
// count, and counts how often the text's expression runs.
const page = (id = 0) => {
  const calls = { text: 0, click: 0 };
  const table = {
    c: [
      [(n) => () => (calls.click++, n.set(n.get() + 1n)), "s"],
      [(n) => (calls.text++, n.get()), "s"],
    ],
  };
  const button = h("button", { ...on("click", "c.0", [[id, "i", "0"]]) });
  const doc = makeDocument(button, h("p", {}, reactive("c.1", [[id, "i", "0"]], "0")));
  return { calls, table, button, doc };
};

test("effect returns stop", async () => {
  const s = signal(0);
  let runs = 0;
  const stop = effect(() => (runs++, s.get()));
  stop();
  s.set(1);
  await settle();
  assert.equal(runs, 1);
});

test("start returns an owner with the registry", () => {
  const { table, doc } = page();
  const owner = start(doc, table);
  assert.equal(typeof owner.dispose, "function");
  assert.ok(owner.signals instanceof Map);
  assert.equal(owner.signals.get("0").get(), 0n);
});

// Scenario "Navigation releases the old page".
test("a disposed owner's expressions are not evaluated again", async () => {
  const { calls, table, doc } = page();
  const owner = start(doc, table);
  owner.dispose();
  owner.signals.get("0").set(5n);
  await settle();
  assert.equal(calls.text, 1);
  assert.equal(doc.textContent, "0");
});

test("a disposed owner's handlers are removed and do not fire", async () => {
  const { calls, table, button, doc } = page();
  const owner = start(doc, table);
  assert.equal(button.listenerCount("click"), 1);
  owner.dispose();
  assert.equal(button.listenerCount("click"), 0);
  button.dispatch("click");
  assert.equal(calls.click, 0);
});

test("a handler that disposes its owner stops the next handler of the same dispatch", () => {
  let owner;
  const calls = [];
  const table = {
    c: [
      [() => () => (calls.push("first"), owner.dispose()), ""],
      [() => () => calls.push("second"), ""],
    ],
  };
  // Two handlers for one event on one element.
  const button = h("button", { ...on("click", "c.0", []), ...on("click", "c.1", []) });
  owner = start(makeDocument(button), table);
  button.dispatch("click");
  assert.deepEqual(calls, ["first"]);
});

test("dispose keeps the signals and their values", async () => {
  const { table, doc } = page();
  const first = start(doc, table);
  first.signals.get("0").set(4n);
  first.dispose();
  assert.equal(first.signals.get("0").get(), 4n);
  // A later part with the same registry reuses the signal and its value.
  const next = page();
  const second = start(next.doc, next.table, { signals: first.signals });
  assert.equal(second.signals.get("0").get(), 4n);
  next.button.dispatch("click");
  await settle();
  assert.equal(next.doc.textContent, "5");
  first.dispose(); // twice is harmless
});

test("owners of one registry are disposed separately", async () => {
  const a = page();
  const b = page();
  const ownerA = start(a.doc, a.table);
  start(b.doc, b.table, { signals: ownerA.signals });
  ownerA.dispose();
  b.button.dispatch("click");
  await settle();
  assert.equal(b.doc.textContent, "1");
  assert.equal(a.doc.textContent, "0");
  assert.equal(a.calls.text, 1);
});

test("signal ids may be strings, keyed by their JSON text", () => {
  const got = [];
  const table = { c: [[(a, b, c) => (got.push(a, b, c), ""), "sss"]] };
  const doc = makeDocument(reactive("c.0", [["2:0", "i", "3"], [2, "t", "x"], ["2:1", "t", "y"]]));
  const { signals } = start(doc, table);
  assert.deepEqual([...signals.keys()], ['"2:0"', "2", '"2:1"']);
  assert.equal(signals.get('"2:0"').get(), 3n);
  assert.notEqual(got[1], got[2]);
  assert.deepEqual([got[1].get(), got[2].get()], ["x", "y"]);
});

test("empty and negative ids are rejected", (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => {
    console.error = original;
  });
  const table = { c: [[(a) => a.get(), "s"]] };
  for (const id of ["", -1, 1.5, null]) start(makeDocument(reactive("c.0", [[id, "i", "1"]])), table);
  assert.equal(errors.length, 4);
});
