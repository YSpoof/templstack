// Optimistic layers on signals (add-optimistic), driven by the shared table
// browser/testdata/optimistic.json: requirements "Optimistic values are a
// layer" and "Overlapping optimistic values".
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { clearLayers, computed, createRun, effect, endRun, signal, whenFlushed } from "../reactive.js";
import { readsUnrendered } from "../reactiveReads.js";

const table = JSON.parse(readFileSync(new URL("../testdata/optimistic.json", import.meta.url), "utf8"));

// keys checks that an object has exactly the keys given, so the table holds
// nothing this reader ignores.
const keys = (object, want) => assert.deepEqual(Object.keys(object).sort(), want.sort(), JSON.stringify(object));

const stepKeys = { layer: ["do", "run", "to"], set: ["do", "to"], end: ["do", "run"], clear: ["do"] };

const settle = () => {
  const { promise, resolve } = Promise.withResolvers();
  whenFlushed(resolve);
  return promise;
};

test("the table names the method and the run's parameter", () => {
  keys(table, ["method", "runParameter", "cases"]);
  assert.equal(typeof signal(0)[table.method], "function");
  assert.equal(table.runParameter, "run$");
  assert.ok(table.cases.length >= 8);
});

for (const c of table.cases) {
  test(`layers: ${c.name}`, async () => {
    keys(c, ["name", "start", "steps"]);
    const s = signal(c.start);
    const runs = new Map();
    const runOf = (n) => runs.get(n) ?? runs.set(n, createRun()).get(n);
    // An effect stands for the page: it sees what the signal shows.
    let seen;
    effect(() => (seen = s.get()));
    for (const [i, step] of c.steps.entries()) {
      keys(step, [...stepKeys[step.do], "shown", "value"]);
      if (step.do === "layer") s[table.method](step.to, runOf(step.run));
      if (step.do === "set") s.set(step.to);
      if (step.do === "end") endRun(runOf(step.run));
      if (step.do === "clear") clearLayers(s);
      await settle();
      const at = `step ${i + 1} (${step.do})`;
      assert.equal(s.get(), step.shown, at);
      assert.equal(seen, step.shown, at);
      assert.equal(s.value(), step.value, at);
    }
  });
}

test("readers of the value do not run for a layer, readers of what shows do not run for a hidden set", async () => {
  const s = signal(1);
  const run = createRun();
  let shownRuns = 0;
  let valueRuns = 0;
  effect(() => (s.get(), shownRuns++));
  effect(() => (s.value(), valueRuns++));
  s.optimistic(2, run);
  await settle();
  assert.deepEqual([shownRuns, valueRuns], [2, 1]);
  s.set(3);
  await settle();
  assert.deepEqual([shownRuns, valueRuns], [2, 2]);
  endRun(run);
  await settle();
  assert.deepEqual([shownRuns, valueRuns], [3, 2]);
});

test("a computed sees the layer", async () => {
  const s = signal(10);
  const double = computed(() => s.get() * 2);
  const run = createRun();
  s.optimistic(11, run);
  assert.equal(double.get(), 22);
  endRun(run);
  assert.equal(double.get(), 20);
});

test("a run ends once over several signals, in one update", async () => {
  const a = signal("a");
  const b = signal("b");
  const run = createRun();
  a.optimistic("A", run);
  b.optimistic("B", run);
  await settle();
  const seen = [];
  effect(() => seen.push(`${a.get()}${b.get()}`));
  endRun(run);
  await settle();
  assert.deepEqual(seen, ["AB", "ab"]);
});

test("a layer needs a run", () => {
  assert.throws(() => signal(0).optimistic(1, undefined), /SetOptimistic works only in an event handler or an Effect function/);
  assert.throws(() => signal(0).optimistic(1, { signals: new Set() }), /SetOptimistic/);
});

test("readsUnrendered sees a layer read directly or through a computed", async () => {
  const s = signal(1);
  const plain = signal(2);
  const through = computed(() => s.get() + 1);
  const run = createRun();
  s.optimistic(5, run);
  const found = {};
  effect(() => {
    plain.get();
    found.plain = readsUnrendered();
  });
  effect(() => {
    through.get();
    found.through = readsUnrendered();
  });
  effect(() => {
    s.value();
    found.value = readsUnrendered();
  });
  assert.deepEqual(found, { plain: false, through: true, value: false });
  endRun(run);
});

test("whenFlushed runs after the update's bindings and deferred tasks", async () => {
  const s = signal(0);
  const order = [];
  effect(() => order.push(`binding ${s.get()}`));
  s.set(1);
  whenFlushed(() => order.push("flushed"));
  await settle();
  assert.deepEqual(order, ["binding 0", "binding 1", "flushed"]);
});
