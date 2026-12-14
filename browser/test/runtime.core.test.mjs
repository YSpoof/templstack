// The reactive core: signals and effects, their scheduling and their run
// limit.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { effect, runLimit, signal } from "../runtime.js";
import { captureErrors } from "./testStart.mjs";

test("effect re-runs when a signal it read changes", async () => {
  const s = signal(1);
  const seen = [];
  effect(() => seen.push(s.get()));
  s.set(2);
  await settle();
  assert.deepEqual(seen, [1, 2]);
});

test("effect re-tracks its reads after a branch change", async () => {
  const flag = signal(true);
  const a = signal("a");
  const b = signal("b");
  let runs = 0;
  effect(() => {
    runs++;
    return flag.get() ? a.get() : b.get();
  });
  b.set("b2");
  await settle();
  assert.equal(runs, 1, "b is not read yet");
  flag.set(false);
  await settle();
  assert.equal(runs, 2);
  a.set("a2");
  await settle();
  assert.equal(runs, 2, "a is no longer read");
  b.set("b3");
  await settle();
  assert.equal(runs, 3);
});

test("two writes lead to one run with the last value", async () => {
  const s = signal(0);
  const seen = [];
  effect(() => seen.push(s.get()));
  s.set(1);
  s.set(2);
  assert.deepEqual(seen, [0], "nothing runs before the microtask");
  await settle();
  assert.deepEqual(seen, [0, 2]);
});

test("setting an identical value does nothing", async () => {
  const s = signal(NaN);
  let runs = 0;
  effect(() => (runs++, s.get()));
  s.set(NaN);
  await settle();
  assert.equal(runs, 1);
  s.set(0);
  s.set(-0); // Object.is tells them apart
  await settle();
  assert.equal(runs, 2);
});

test("scheduled effects run once each in creation order", async () => {
  const s = signal(0);
  const order = [];
  effect(() => (s.get(), order.push("first")));
  effect(() => (s.get(), s.get(), order.push("second")));
  order.length = 0;
  s.set(1);
  s.set(2);
  await settle();
  assert.deepEqual(order, ["first", "second"]);
});

test("an effect scheduled again during the flush runs again", async () => {
  const source = signal(0);
  const derived = signal(0);
  const seen = [];
  effect(() => seen.push([source.get(), derived.get()])); // created first, runs first
  effect(() => derived.set(source.get() * 10));
  seen.length = 0;
  source.set(1);
  await settle();
  assert.deepEqual(seen, [
    [1, 0],
    [1, 10],
  ]);
});

test("an effect that keeps triggering itself is stopped and reported", async (t) => {
  const errors = captureErrors(t);
  const s = signal(0);
  let runs = 0;
  effect(() => {
    runs++;
    s.set(s.get() + 1);
  }, "loop");
  await settle();
  assert.equal(runs, 1 + runLimit);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /loop ran 100 times/);
});

test("two effects that trigger each other are stopped, and run again in a later flush", async (t) => {
  const errors = captureErrors(t);
  const a = signal(0);
  const b = signal(0);
  const runs = { ping: 0, pong: 0 };
  effect(() => {
    runs.ping++;
    b.set(a.get() + 1);
  }, "ping");
  effect(() => {
    runs.pong++;
    a.set(b.get() + 1);
  }, "pong");
  await settle();
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /(ping|pong) ran 100 times/);
  const stopped = errors[0][0].includes("ping") ? "ping" : "pong";
  assert.equal(runs[stopped], 1 + runLimit);
  const before = runs[stopped];
  (stopped === "ping" ? a : b).set(-100);
  await settle();
  assert.ok(runs[stopped] > before, "the stopped effect runs again in a later flush");
});

test("an effect that throws before reading a signal is reported once", async (t) => {
  const errors = captureErrors(t);
  const s = signal(0);
  let runs = 0;
  effect(() => {
    runs++;
    throw new Error("early");
  }, "early");
  const seen = [];
  effect(() => seen.push(s.get()));
  s.set(1);
  await settle();
  assert.equal(runs, 1, "it read nothing, so nothing runs it again");
  assert.deepEqual(seen, [0, 1]);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /early failed/);
});

test("a throwing effect is reported and the others still run", async (t) => {
  const errors = captureErrors(t);
  const s = signal(0);
  const seen = [];
  effect(() => {
    if (s.get() > 0) throw new Error("boom");
  }, "thrower");
  effect(() => seen.push(s.get()));
  s.set(1);
  await settle();
  assert.deepEqual(seen, [0, 1]);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /thrower failed/);
  assert.equal(errors[0][1].message, "boom");
});
