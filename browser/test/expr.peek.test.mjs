// Peek translated ($.peek, expr.js): the value Get reads, without
// subscribing what runs it.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { computed, createRun, effect, endRun, signal, whenFlushed } from "../reactive.js";

const settle = () => {
  const { promise, resolve } = Promise.withResolvers();
  whenFlushed(resolve);
  return promise;
};

test("an effect that peeks does not run again for the peeked signal", async () => {
  const followed = signal(1);
  const peeked = signal("a");
  const seen = [];
  effect(() => seen.push(`${followed.get()}${$.peek(peeked)}`));
  peeked.set("b");
  await settle();
  assert.deepEqual(seen, ["1a"]);
  followed.set(2);
  await settle();
  assert.deepEqual(seen, ["1a", "2b"]);
});

test("a computed is peeked as it is read, without subscribing", async () => {
  const s = signal(2);
  const twice = computed(() => s.get() * 2);
  const seen = [];
  effect(() => seen.push($.peek(twice)));
  s.set(3);
  await settle();
  assert.deepEqual(seen, [4]);
  assert.equal($.peek(twice), 6);
});

test("peek reads what get reads under an optimistic layer", () => {
  const s = signal(false);
  const run = createRun();
  s.optimistic(true, run);
  assert.equal($.peek(s), s.get());
  assert.equal($.peek(s), true);
  endRun(run);
});
