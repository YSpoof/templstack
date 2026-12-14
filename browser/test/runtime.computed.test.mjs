import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { computed, effect, signal } from "../runtime.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";

test("a computed is lazy and cached", async () => {
  const s = signal(1);
  let runs = 0;
  const c = computed(() => (runs++, s.get() * 2));
  assert.equal(runs, 0, "nothing runs before the first read");
  assert.equal(c.get(), 2);
  assert.equal(c.get(), 2);
  assert.equal(runs, 1);
  s.set(5);
  assert.equal(runs, 1, "a change alone does not evaluate it");
  assert.equal(c.get(), 10);
  assert.equal(runs, 2);
  assert.deepEqual(Object.keys(c), ["get"]);
});

test("a computed tracks its own reads, including after a branch change", async () => {
  const flag = signal(true);
  const a = signal("a");
  const b = signal("b");
  let runs = 0;
  const c = computed(() => (runs++, flag.get() ? a.get() : b.get()));
  const seen = [];
  effect(() => seen.push(c.get()));
  b.set("b2");
  await settle();
  assert.equal(runs, 1, "b is not read yet");
  flag.set(false);
  await settle();
  a.set("a2");
  await settle();
  assert.equal(runs, 2, "a is no longer read");
  assert.deepEqual(seen, ["a", "b2"]);
});

test("readers run only when the computed's value changes", async () => {
  const n = signal(2);
  let parityRuns = 0;
  const parity = computed(() => (parityRuns++, n.get() % 2 === 0 ? "even" : "odd"));
  const seen = [];
  effect(() => seen.push(parity.get()));
  n.set(4);
  await settle();
  assert.equal(parityRuns, 2);
  assert.deepEqual(seen, ["even"], "the reader did not run");
  n.set(5);
  await settle();
  assert.deepEqual(seen, ["even", "odd"]);
});

test("a diamond runs its reader once per change", async () => {
  const a = signal(1);
  const b = computed(() => a.get() + 1);
  const c = computed(() => a.get() * 10);
  const seen = [];
  effect(() => seen.push([a.get(), b.get(), c.get()]));
  a.set(2);
  await settle();
  assert.deepEqual(seen, [
    [1, 2, 10],
    [2, 3, 20],
  ]);
});

test("a computed that throws is reported and keeps its last value", async (t) => {
  const errors = captureErrors(t);
  const n = signal(2n);
  const c = computed(() => $.div(10n, n.get()), "computed c.0");
  const seen = [];
  effect(() => seen.push(c.get()));
  n.set(0n);
  await settle();
  assert.equal(c.get(), 5n);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: computed c.0 failed");
  n.set(1n);
  await settle();
  assert.deepEqual(seen, [5n, 10n], "it still tracks what it read before the throw");
});

test("a computed that reads itself is reported", (t) => {
  const errors = captureErrors(t);
  let c;
  c = computed(() => c.get() + 1, "loop");
  effect(() => c.get(), "reader");
  assert.equal(errors.length, 1);
  assert.match(errors[0][1].message, /loop reads itself/);
});

test("an effect stopped by the run limit through a computed runs again after a later change", async (t) => {
  const errors = captureErrors(t);
  const s = signal(0);
  const c = computed(() => s.get());
  let runs = 0;
  effect(() => {
    runs++;
    s.set(c.get() + 1);
  }, "loop");
  await settle();
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /loop ran 100 times/);
  const before = runs;
  s.set(-1000);
  await settle();
  assert.ok(runs > before, "the later change reached the effect");
});

// The wire format: [id, "=", REF, PAYLOAD] in a capture with code s.
const table = {
  c: [
    [(n) => (calls.double++, $.mul(n.get(), 2n)), "s"], // c.0
    [(d) => (calls.plus++, $.add(d.get(), 1n)), "s"], // c.1
    [(x) => x.get(), "s"], // c.2
    [(n) => () => n.set($.add(n.get(), 1n)), "s"], // c.3
    [(n) => (calls.parity++, $.rem(n.get(), 2n) === 0n ? "even" : "odd"), "s"], // c.4
  ],
};
const calls = { double: 0, plus: 0, parity: 0 };
const doubled = [1, "=", "c.0", [[0, "i", "3"]]];

test("a computed read by two bindings evaluates once per change", async () => {
  calls.double = 0;
  const doc = makeDocument(reactive("c.2", [doubled], "6"), "|", reactive("c.2", [doubled], "6"));
  const { signals } = start(doc, table);
  assert.equal(calls.double, 1);
  assert.equal(signals.get("1"), signals.get("1"));
  signals.get("0").set(5n);
  await settle();
  assert.equal(doc.textContent, "10|10");
  assert.equal(calls.double, 2);
});

test("computeds chain", async () => {
  calls.double = 0;
  calls.plus = 0;
  const chained = [2, "=", "c.1", [doubled]];
  const button = h("button", { "data-ts-c.3": `e click ${JSON.stringify([[0, "i", "3"]])}` });
  const doc = makeDocument(button, reactive("c.2", [chained], "7"));
  start(doc, table);
  button.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "9");
  assert.deepEqual([calls.double, calls.plus], [2, 2]);
});

test("a computed whose value stays does not re-run its bindings", async () => {
  calls.parity = 0;
  let shown = 0;
  const t = { ...table, d: undefined, c: [...table.c, [(p) => (shown++, p.get()), "s"]] }; // c.5
  const doc = makeDocument(reactive("c.5", [[1, "=", "c.4", [[0, "i", "2"]]]], "even"));
  const { signals } = start(doc, t);
  signals.get("0").set(4n);
  await settle();
  assert.deepEqual([calls.parity, shown], [2, 1]);
  signals.get("0").set(7n);
  await settle();
  assert.deepEqual([calls.parity, shown], [3, 2]);
  assert.equal(doc.textContent, "odd");
});

test("the first declaration of a computed wins", () => {
  const got = [];
  const t = { c: [...table.c, [(a, b) => (got.push(a, b), ""), "ss"]] }; // c.5
  start(makeDocument(reactive("c.5", [doubled, [1, "=", "c.4", [[0, "i", "3"]]]])), t);
  assert.equal(got[0], got[1]);
  assert.equal(got[1].get(), 6n);
});

test("malformed computeds are reported and skipped", (t) => {
  const errors = captureErrors(t);
  for (const entry of [
    [1, "=", "c.0"], // no payload
    [1, "=", "C.0", [[0, "i", "1"]]], // not a reference
    [1, "=", "c.9", [[0, "i", "1"]]], // unknown
    [1, "=", "c.0", [[0, "i", "1"], [0, "i", "1"]]], // wrong length
    [1, "=", "c.2", [[1, "=", "c.2", [[0, "i", "1"]]]]], // captures itself
    [-1, "=", "c.0", [[0, "i", "1"]]],
  ]) {
    start(makeDocument(reactive("c.2", [entry])), table);
  }
  assert.equal(errors.length, 6);
  for (const [message] of errors) assert.equal(message, "templstack: binding c.2 skipped");
});
