// The flush survives an exception that escapes it. In a file of its own: a
// flush that never comes again would stop every later test's effects.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { afterBindings, effect, signal } from "../reactive.js";

// catchUncaught takes the process's uncaught exceptions for the rest of the
// test, instead of the test runner, and returns them as they come.
const catchUncaught = (t) => {
  const thrown = [];
  const runners = process.rawListeners("uncaughtException");
  process.removeAllListeners("uncaughtException");
  process.on("uncaughtException", (error) => thrown.push(error));
  t.after(() => {
    process.removeAllListeners("uncaughtException");
    for (const listener of runners) process.on("uncaughtException", listener);
  });
  return thrown;
};

test("a flush whose sort of deferred tasks threw does not stop later flushes", async (t) => {
  const thrown = catchUncaught(t);
  let throws = true;
  const ran = [];
  const task = (name) => ({
    before() {
      if (!throws) return name === "a";
      throws = false;
      throw new Error("sort");
    },
    run: () => ran.push(name),
  });
  afterBindings(task("a"));
  afterBindings(task("b"));
  await settle();
  assert.deepEqual(thrown.map((error) => error.message), ["sort"]);
  const s = signal(1);
  const seen = [];
  effect(() => seen.push(s.get()));
  s.set(2);
  await settle();
  assert.deepEqual(seen, [1, 2]);
  assert.deepEqual(ran, ["a", "b"]);
});
