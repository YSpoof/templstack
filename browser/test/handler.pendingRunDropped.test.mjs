// A debounced handler's pending run is dropped when its content is updated,
// whatever the morph keeps: keyed or unkeyed rows, the same captures, a
// field with an id outside any list. No run ever fires for another record,
// and the handler runs as usual for the next event. What must not be lost
// is a value: a waiting write of a bound field survives the update
// (model.handover.test.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors } from "./testStart.mjs";
import { h } from "./fakeDom.mjs";
import { shardPage, typeInto, update } from "./handoverFake.mjs";

// d.0 saves the field's value under a capture, the row's id or index:
// on.Input(func(e ui.Event) { save(id, e.Value()) }, on.Debounce(400*time.Millisecond)).
// d.1 saves it under a signal's value; d.2 is d.0 with an int capture, a
// row's index.
const saved = [];
const table = {
  d: [
    [(id) => (e) => saved.push(`${id}=${e.value()}`), "t"], // d.0
    [(s) => (e) => saved.push(`${s.get()}=${e.value()}`), "s"], // d.1
    [(i) => (e) => saved.push(`${i}=${e.value()}`), "i"], // d.2
  ],
};

const field = (id, attributes = {}) => h("input", { ...attributes, "data-ts-d.0": `e input/debounce:400 ${JSON.stringify([id])}` });
const row = (id, key = null) => h("li", key === null ? {} : { "data-templstack-key": key }, field(id));
const indexed = (i) => h("li", {}, h("input", { "data-ts-d.2": `e input/debounce:400 ["${i}"]` }));
const list = (...rows) => h("ul", {}, ...rows);

// run types into the first field, updates the shard inside the wait, and
// lets every wait end; then types into the first field again.
const run = async (t, before, after) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  saved.length = 0;
  const errors = captureErrors(t);
  const page = shardPage(table, before());
  typeInto(page.doc, page.doc.querySelector("input"), "fooA");
  t.mock.timers.tick(100);
  await update(page, after);
  t.mock.timers.tick(5000);
  await settle();
  const dropped = [...saved];
  typeInto(page.doc, page.doc.querySelector("input"), "next");
  t.mock.timers.tick(400);
  await settle();
  assert.deepEqual(errors, []);
  return { dropped, next: saved.slice(dropped.length) };
};

test("an unkeyed row removed inside the debounce: dropped", async (t) => {
  const { dropped, next } = await run(t, () => [list(row("A"), row("B"))], () => [list(row("B"))]);
  assert.deepEqual([dropped, next], [[], ["B=next"]]);
});

// The review's case: for i, r := range rows, save.Call(i, e.Value()) in an
// unkeyed list. A is removed; B's row keeps A's element with the same
// capture, 0: B's handler must not save A's text under index 0.
test("an index captured in an unkeyed list, the row removed inside the debounce: no run for another record", async (t) => {
  const { dropped, next } = await run(t, () => [list(indexed(0), indexed(1))], () => [list(indexed(0))]);
  assert.deepEqual([dropped, next], [[], ["0=next"]]);
});

test("unkeyed rows reordered inside the debounce: dropped", async (t) => {
  const { dropped } = await run(t, () => [list(row("A"), row("B"))], () => [list(row("B"), row("A"))]);
  assert.deepEqual(dropped, []);
});

test("keyed rows reordered inside the debounce: dropped; the row's handler runs for the next event", async (t) => {
  const { dropped, next } = await run(t, () => [list(row("A", "a"), row("B", "b"))], () => [list(row("B", "b"), row("A", "a"))]);
  assert.deepEqual([dropped, next], [[], ["B=next"]]);
});

test("a field whose handler now captures another record: dropped", async (t) => {
  const { dropped, next } = await run(t, () => [field("A")], () => [field("B")]);
  assert.deepEqual([dropped, next], [[], ["B=next"]]);
});

test("a field with an id outside any list, the same captures: dropped", async (t) => {
  const search = () => [field("q", { id: "search" })];
  const { dropped, next } = await run(t, search, search);
  assert.deepEqual([dropped, next], [[], ["q=next"]]);
});

test("a handler capturing the same signal, rendered with another value: dropped", async (t) => {
  const bound = (value) => () => [h("input", { "data-ts-d.1": `e input/debounce:400 ${JSON.stringify([["1:3", "t", value]])}` })];
  const { dropped, next } = await run(t, bound("A"), bound("A2"));
  assert.deepEqual([dropped, next], [[], ["A2=next"]]);
});
