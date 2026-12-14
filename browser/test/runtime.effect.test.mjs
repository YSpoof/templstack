import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";

// effectComment writes <!--ts! COMPUTE APPLY [[...], [...]]-->.
const effectComment = (compute, apply, computeCaptures, applyCaptures) =>
  comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);

// page has a signal n (id 0) and an effect whose compute expression is
// compute(n) and whose apply records each value it gets.
const page = (compute, apply = (seen) => (v) => seen.push(v)) => {
  const seen = [];
  const table = {
    e: [
      [compute, "s"], // e.0
      [() => apply(seen), ""], // e.1
      [(n) => () => { n.set(1n); n.set(2n); }, "s"], // e.2
    ],
  };
  const button = h("button", { "data-ts-e.2": `e click ${JSON.stringify([[0, "i", "0"]])}` });
  const doc = makeDocument(button, effectComment("e.0", "e.1", [[0, "i", "0"]], []));
  const owner = start(doc, table);
  return { seen, owner, n: owner.signals.get("0"), button };
};

test("apply is not called at start", async () => {
  const { seen } = page((n) => n.get());
  await settle();
  assert.deepEqual(seen, []);
});

test("two writes in one handler lead to one call with the last value", async () => {
  const { seen, button } = page((n) => n.get());
  button.dispatch("click");
  await settle();
  assert.deepEqual(seen, [2n]);
});

test("apply is not called when the computed value is unchanged", async () => {
  const { seen, n } = page((n) => $.rem(n.get(), 2n) === 0n);
  n.set(2n);
  await settle();
  assert.deepEqual(seen, [], "still even, as at start");
  n.set(3n);
  await settle();
  n.set(5n);
  await settle();
  assert.deepEqual(seen, [false]);
});

test("a change and back within one update calls nothing", async () => {
  const { seen, n } = page((n) => n.get());
  n.set(7n);
  n.set(0n);
  await settle();
  assert.deepEqual(seen, []);
});

test("apply calls never overlap; changes meanwhile collapse into one call", async () => {
  const waits = [];
  let active = 0;
  let most = 0;
  const { seen, n } = page(
    (n) => n.get(),
    (seen) => async (v) => {
      active++;
      most = Math.max(most, active);
      seen.push(v);
      const { promise, resolve } = Promise.withResolvers();
      waits.push(resolve);
      await promise;
      active--;
    },
  );
  n.set(1n);
  await settle();
  for (const v of [2n, 3n, 4n]) {
    n.set(v);
    await settle();
  }
  assert.deepEqual(seen, [1n], "the first call is still under way");
  waits[0]();
  await settle();
  assert.deepEqual(seen, [1n, 4n], "one more call, with the latest value");
  waits[1]();
  await settle();
  assert.equal(most, 1);
  n.set(4n); // what apply last saw
  await settle();
  assert.deepEqual(seen, [1n, 4n]);
});

test("apply runs untracked", async () => {
  const seen = [];
  const table = {
    e: [
      [(n) => n.get(), "s"],
      [(m) => (v) => seen.push([v, m.get()]), "s"],
    ],
  };
  const doc = makeDocument(effectComment("e.0", "e.1", [[0, "i", "0"]], [[1, "t", "a"]]));
  const { signals } = start(doc, table);
  signals.get("0").set(1n);
  await settle();
  signals.get("1").set("b");
  await settle();
  assert.deepEqual(seen, [[1n, "a"]], "reading m inside apply did not subscribe");
});

test("apply failures are reported like a handler's, and later changes still call", async (t) => {
  const errors = captureErrors(t);
  const { seen, n } = page(
    (n) => n.get(),
    (seen) => async (v) => {
      seen.push(v);
      if (v === 1n) throw new $.Panic("boom");
    },
  );
  n.set(1n);
  await settle();
  n.set(2n);
  await settle();
  assert.deepEqual(seen, [1n, 2n]);
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: handler e.1 failed");
});

test("a disposed effect calls nothing", async () => {
  const { seen, n, owner } = page((n) => n.get());
  owner.dispose();
  n.set(1n);
  await settle();
  assert.deepEqual(seen, []);
});

test("malformed effects are reported and skipped", (t) => {
  const errors = captureErrors(t);
  const table = { e: [[(n) => n.get(), "s"], [() => 5, ""]] };
  const doc = makeDocument(
    comment("ts! e.0"), // one reference
    comment('ts! e.0 e.1 [[[0,"i","0"]]]'), // one capture array
    comment('ts! e.0 e.1 [[[0,"i","0"]],[]'), // bad JSON
    comment('ts! e.0 e.1 [[[0,"i","0"]],[]]'), // apply gives no function
    comment('ts! e.0 e.9 [[[0,"i","0"]],[]]'), // unknown reference
  );
  start(doc, table);
  assert.deepEqual(
    errors.map(([message]) => message),
    Array(5).fill("templstack: binding e.0 skipped"),
  );
});

test("a start evaluation that throws leaves no start value: the first value that computes calls", async (t) => {
  const errors = captureErrors(t);
  const { seen, n } = page((n) => {
    if (n.get() === 0n) throw new $.Panic("index out of range");
    return n.get();
  });
  assert.deepEqual(seen, []);
  assert.equal(errors.length, 1, "the start failure is reported");
  n.set(1n);
  await settle();
  assert.deepEqual(seen, [1n], "the first value that computed is a change");
  n.set(1n);
  await settle();
  assert.deepEqual(seen, [1n]);
});

test("an evaluation that throws later calls nothing; the last good value stays the comparison", async (t) => {
  const errors = captureErrors(t);
  const { seen, n } = page((n) => {
    if (n.get() < 0n) throw new $.Panic("index out of range");
    return n.get();
  });
  assert.deepEqual(errors, [], "a start that computes reports nothing");
  n.set(-1n);
  await settle();
  assert.deepEqual(seen, [], "the failure calls nothing");
  assert.equal(errors.length, 1, "reported once");
  n.set(-2n);
  await settle();
  assert.equal(errors.length, 2, "once per failure");
  n.set(0n); // the value apply last saw (the start value)
  await settle();
  assert.deepEqual(seen, [], "back to the last good value: no change");
  n.set(3n);
  await settle();
  assert.deepEqual(seen, [3n]);
  assert.equal(errors.length, 2);
});
