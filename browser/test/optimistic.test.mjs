// Runs and the end of their layers (add-optimistic): requirements "How long
// an optimistic value shows" and "Optimistic values end with their page",
// with request lives driven by hand. The runtime's own shards are in
// runtime.optimistic.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { createOwner, signal } from "../reactive.js";
import { restoredFrom, requestLife, withRun } from "../optimistic.js";

// later returns a promise and its resolve, for an answer that comes when the
// test says.
const later = () => Promise.withResolvers();

test("a handler that returns at once ends its layers after the update", async () => {
  const done = signal(false);
  withRun((run) => done.optimistic(true, run));
  assert.equal(done.get(), true);
  await settle();
  assert.equal(done.get(), false);
});

test("an awaiting handler keeps its layer until it has ended, then shows what it wrote", async () => {
  const done = signal(false);
  const answer = later();
  const seen = [];
  withRun(async (run) => {
    done.optimistic(true, run);
    done.set(await answer.promise);
  });
  seen.push(done.get());
  await settle();
  seen.push(done.get());
  answer.resolve(true);
  await settle();
  seen.push(done.get(), done.value());
  assert.deepEqual(seen, [true, true, true, true]);
});

test("a handler stopped by a failed call shows the old value again", async () => {
  const done = signal(false);
  const answer = later();
  const result = withRun(async (run) => {
    done.optimistic(true, run);
    done.set(await answer.promise);
  }).catch(() => {});
  answer.reject(new Error("status 500"));
  await result;
  await settle();
  assert.equal(done.get(), false);
});

test("a handler that throws at once ends its layers and throws on", async () => {
  const done = signal(false);
  assert.throws(() =>
    withRun((run) => {
      done.optimistic(true, run);
      throw new Error("bad");
    }),
  );
  await settle();
  assert.equal(done.get(), false);
});

test("the layers wait for the shard requests pending when the run ended, not later ones", async () => {
  const owner = createOwner(new Map());
  const first = requestLife(owner);
  const second = requestLife(owner);
  const done = signal(false);
  first.queued();
  withRun((run) => done.optimistic(true, run));
  // Pending at the end of the run: queued, then sent.
  const firstAnswer = later();
  first.sent(firstAnswer.promise);
  await settle();
  // Queued after that moment: not waited for.
  second.queued();
  await settle();
  assert.equal(done.get(), true);
  firstAnswer.resolve();
  await settle();
  assert.equal(done.get(), false);
  owner.dispose();
});

test("a request superseded by a newer one has ended; the newer one is not waited for", async () => {
  const owner = createOwner(new Map());
  const requests = requestLife(owner);
  const done = signal(false);
  const old = later();
  requests.queued();
  requests.sent(old.promise);
  withRun((run) => done.optimistic(true, run));
  await settle();
  requests.queued();
  const newer = later();
  requests.sent(newer.promise);
  // The newer request aborts the old one, which then settles.
  old.resolve();
  await settle();
  assert.equal(done.get(), false);
  newer.resolve();
  owner.dispose();
});

test("a pending request of a released instance has ended", async () => {
  const owner = createOwner(new Map());
  const requests = requestLife(owner);
  const done = signal(false);
  requests.queued();
  withRun((run) => done.optimistic(true, run));
  await settle();
  assert.equal(done.get(), true);
  owner.dispose();
  await settle();
  assert.equal(done.get(), false);
});

test("a request that fails has ended", async () => {
  const owner = createOwner(new Map());
  const requests = requestLife(owner);
  const done = signal(false);
  const answer = later();
  requests.queued();
  requests.sent(answer.promise).catch(() => {});
  withRun((run) => done.optimistic(true, run));
  answer.reject(new Error("status 500"));
  await settle();
  assert.equal(done.get(), false);
  owner.dispose();
});

test("a run without a layer waits for nothing", async () => {
  const owner = createOwner(new Map());
  requestLife(owner).queued();
  const count = signal(1);
  const other = signal("a");
  const answer = later();
  withRun(async (run) => {
    other.optimistic("b", run);
    await answer.promise;
  });
  withRun(() => count.set(2));
  await settle();
  assert.deepEqual([count.get(), other.get()], [2, "b"]);
  answer.resolve();
  owner.dispose();
  await settle();
  assert.equal(other.get(), "a");
});

test("two overlapping runs: each ends its own layer", async () => {
  const count = signal(10);
  const one = later();
  const two = later();
  withRun(async (run) => {
    count.optimistic(count.get() + 1, run);
    await one.promise;
  }).catch(() => {});
  withRun(async (run) => {
    count.optimistic(count.get() + 1, run);
    count.set(await two.promise);
  });
  assert.equal(count.get(), 12);
  one.reject(new Error("failed"));
  await settle();
  assert.equal(count.get(), 12);
  two.resolve(12);
  await settle();
  assert.equal(count.get(), 12);
  assert.equal(count.value(), 12);
});

test("a page shown again from the back-forward cache shows no layer", async () => {
  const view = new EventTarget();
  restoredFrom(view);
  const done = signal(false);
  const answer = later();
  withRun(async (run) => {
    done.optimistic(true, run);
    await answer.promise;
  });
  view.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: false }));
  await settle();
  assert.equal(done.get(), true);
  view.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: true }));
  await settle();
  assert.equal(done.get(), false);
  answer.resolve();
});

// A shard request that never answers holds a layer at most 30 seconds.
test("the wait for shard requests ends after 30 seconds", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const owner = createOwner(new Map());
  const requests = requestLife(owner);
  requests.queued();
  requests.sent(new Promise(() => {}));
  const done = signal(false);
  withRun((run) => done.optimistic(true, run));
  await settle();
  t.mock.timers.tick(29_999);
  await settle();
  assert.equal(done.get(), true);
  t.mock.timers.tick(1);
  await settle();
  assert.equal(done.get(), false);
  owner.dispose();
});

// A run that set no layer ends at once: no update is queued for it.
test("a run without a layer queues nothing at its end", async (t) => {
  await settle();
  let queued = 0;
  const original = globalThis.queueMicrotask;
  globalThis.queueMicrotask = (fn) => {
    queued++;
    original(fn);
  };
  t.after(() => (globalThis.queueMicrotask = original));
  withRun(() => {});
  await withRun(async () => {});
  await settle();
  assert.equal(queued, 0);
});
