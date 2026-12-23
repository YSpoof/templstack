// A write attempted (reactive.js attempt): the code that made it reads it
// back, through computeds too, and once it is taken back nothing has
// changed: no effect runs for it, a real change made meanwhile is not lost.
import { test } from "node:test";
import assert from "node:assert/strict";
import { attempt, beforeBindings, computed, effect, onUpdate, signal, takeBack } from "../reactive.js";
import { settle } from "./taskEnd.mjs";

test("a write attempted is read back, through a computed too, and shown by no effect", async (t) => {
  const s = signal(1);
  const tens = computed(() => s.get() * 10);
  const direct = [];
  const derived = [];
  t.after(effect(() => void direct.push(s.get())));
  t.after(effect(() => void derived.push(tens.get())));
  attempt(s, 2);
  attempt(s, s.get() + 1);
  beforeBindings(() => takeBack(s));
  assert.deepEqual([s.get(), s.value(), tens.get()], [3, 3, 30]);
  await settle();
  assert.deepEqual([s.get(), tens.get(), direct], [1, 10, [1]]);
  assert.ok(derived.every((v) => v === 10), String(derived));
  s.set(4);
  await settle();
  assert.deepEqual([direct, derived.at(-1)], [[1, 4], 40]);
});

test("a change made while a write is attempted reaches the effects", async (t) => {
  const [s, other] = [signal(1), signal(1)];
  const sum = computed(() => s.get() + other.get());
  const seen = [];
  t.after(effect(() => void seen.push(sum.get())));
  attempt(s, 5);
  assert.equal(sum.get(), 6);
  other.set(2);
  beforeBindings(() => takeBack(s));
  await settle();
  assert.equal(seen.at(-1), 3);
});

test("a write attempted by an effect is taken back before the next effect runs, and does not run it again", async (t) => {
  const [go, s] = [signal(0), signal(1)];
  const seen = [];
  let runs = 0;
  t.after(effect(() => {
    runs++;
    if (go.get() === 0) return;
    attempt(s, s.get() + 1);
    beforeBindings(() => takeBack(s));
  }));
  t.after(effect(() => void seen.push([go.get(), s.get()])));
  go.set(1);
  await settle();
  assert.deepEqual([runs, seen], [2, [[0, 1], [1, 1]]]);
});

test("a write made after one attempted stays", async () => {
  const s = signal(1);
  attempt(s, 2);
  s.set(3);
  beforeBindings(() => takeBack(s));
  await settle();
  assert.equal(s.get(), 3);
});

test("onUpdate is told once after each update", async () => {
  const s = signal(1);
  effect(() => s.get());
  let updates = 0;
  onUpdate(() => updates++);
  s.set(2);
  s.set(3);
  await settle();
  assert.equal(updates, 1);
});
