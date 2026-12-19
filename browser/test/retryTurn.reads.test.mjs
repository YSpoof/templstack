// A resource read sent again after it got no answer (shardTiming.js reread)
// while the argument it was read for changes: each set of arguments is an
// entry of its own (resource.js), read by what the page shows. The page
// shows posts at page (signal 0), Pending() and Failed(). Times in
// milliseconds from the start (fake clock, Math.random at 0); "x" marks a
// read failed without an answer.
//
// | sequence                                   | reads (time page)                  | shown, state at the end         |
// |--------------------------------------------|------------------------------------|---------------------------------|
// | A1 page changes while a retry waits        | 0 2 x, 50 3 ok; page 2 not shown:  | three, idle, no failure         |
// |                                            | no retry, it leaves the cache      |                                 |
// | A1 then back to page 2 later               | 0 2 x, 50 3 ok, 10050 2 ok         | two, idle, no failure           |
// | A2 the same, debounced 300                 | 300 2 x, 650 3 ok                  | three, idle, no failure         |
// | A3 page changes and back while it waits    | 0 2 x, 50 3 ok, 100 2 (retry) ok   | two, idle, no failure           |
// | A4 Refresh() while a retry waits           | 0 2 x, 50 2 ok                     | two, idle                       |
// | A4 Refresh() while a retry is under way    | 0 2 x, 100 2 (kept, its answer     | two, idle                       |
// |                                            | ignored), 150 2 ok                 |                                 |
// | a handler's read nothing shows             | 0 2 x, 100 2 ok: retried           | the handler gets two            |
// | a forced read nothing shows                | 0 1 x, 100 1 ok: retried           | the handler's next run has it   |
// | B  retries used up, then away and back     | 0..3100 2 x ×6, 3100 3, 3150 2 ok  | two, idle; network reported     |
import { test } from "node:test";
import assert from "node:assert/strict";
import { flush, tick, withClock } from "./liveFake.mjs";
import { button, click, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";
import { retryWaits } from "./rereadFake.mjs";

const offline = () => new TypeError("Failed to fetch");

// listPage shows posts at page (signal 0), read through entry, its pending
// and failed state, a button to the next page and one that refreshes posts.
const listPage = (t, entry = posts) => {
  withClock(t);
  const p0 = page0();
  const times = [];
  const stamped = (fetch) => (url, init) => {
    if (String(url).includes("/_templstack/resource/")) times.push(Date.now());
    return fetch(url, init);
  };
  const p = resourcePage(t, () => [text("c.0", [entry, p0], "first"), text("c.1", [entry], "idle"), text("c.2", [entry], ""), button("c.13", [p0]), button("c.5", [entry])], { r: [[posts, ["1"], "t", "first"]] }, { fetch: stamped });
  t.after(() => p.owner.dispose());
  const page = p.owner.signals.get("0");
  return {
    ...p,
    /** reads lists the reads as [time, pages]. */
    reads: () => p.resources().map((r, i) => [times[i], r.body.map(([n]) => n).join()]),
    go: async (n) => {
      page.set(BigInt(n));
      await flush();
    },
    fail: async (i) => {
      p.resources()[i].fail(offline());
      await flush();
    },
    ok: async (i, value) => {
      respond(p.resources()[i], item(value));
      await flush();
    },
  };
};

test("G A1: a page change while a read's retry waits reads the new page; the retry is dropped", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  await p.fail(0);
  await tick(50);
  assert.deepEqual(p.texts(), ["first", "busy", ""]);
  await p.go(3);
  assert.deepEqual(p.reads(), [[0, "2"], [50, "3"]]);
  await p.ok(1, "three");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures, p.errors], [2, ["three", "idle", ""], [], []]);
  await p.go(2);
  assert.deepEqual(p.reads().slice(2), [[10_050, "2"]], "the page dropped is read anew");
  await p.ok(2, "two");
  assert.deepEqual([p.texts(), p.failures, p.errors], [["two", "idle", ""], [], []]);
});

test("G A1: a read of a page no longer shown that keeps failing reports no failure", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  await p.fail(0);
  await tick(50);
  await p.go(3);
  await p.ok(1, "three");
  for (const wait of [50, ...retryWaits.slice(1), 0]) {
    await tick(wait);
    const last = p.resources().length - 1;
    if (p.reads()[last][1] === "2" && last > 0) await p.fail(last);
  }
  await tick(10_000);
  assert.deepEqual([p.reads().map(([, page]) => page), p.texts(), p.failures, p.errors], [["2", "3"], ["three", "idle", ""], [], []]);
});

test("G A2: a debounced page change while a read's retry waits reads the new page after the debounce", async (t) => {
  const p = listPage(t, [posts, "debounce=300"]);
  click(p);
  await flush();
  await tick(300);
  await p.fail(0);
  await tick(50);
  await p.go(3);
  await tick(50);
  assert.deepEqual(p.reads(), [[300, "2"]], "no retry of a page not shown");
  await tick(250);
  assert.deepEqual(p.reads(), [[300, "2"], [650, "3"]]);
  await p.ok(1, "three");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures, p.errors], [2, ["three", "idle", ""], [], []]);
});

test("G A3: a page changed and back while a read's retry waits: the retry answers it", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  await p.fail(0);
  await tick(50);
  await p.go(3);
  await p.ok(1, "three");
  await p.go(2);
  assert.deepEqual(p.texts(), ["three", "busy", ""]);
  await tick(50);
  assert.deepEqual(p.reads(), [[0, "2"], [50, "3"], [100, "2"]]);
  await p.ok(2, "two");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures, p.errors], [3, ["two", "idle", ""], [], []]);
});

test("G A4: a Refresh() while a read's retry waits reads at once; the retry is dropped", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  await p.fail(0);
  await tick(50);
  click(p, 1);
  await flush();
  assert.deepEqual(p.reads(), [[0, "2"], [50, "2"]]);
  await p.ok(1, "two");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures, p.errors], [2, ["two", "idle", ""], [], []]);
});

test("G A4: a Refresh() while a read's retry is under way reads at once; the retry's answer is ignored", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  await p.fail(0);
  await tick(100);
  await tick(50);
  click(p, 1);
  await flush();
  assert.deepEqual([p.reads(), p.resources()[1].aborted], [[[0, "2"], [100, "2"], [150, "2"]], false]);
  await p.ok(2, "two");
  await p.ok(1, "stale");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures, p.errors], [3, ["two", "idle", ""], [], []]);
});

/** stampedPage is resourcePage with the send time of each read in times. */
const stampedPage = (t, build) => {
  withClock(t);
  const times = [];
  const fetch = (f) => (url, init) => {
    if (String(url).includes("/_templstack/resource/")) times.push(Date.now());
    return f(url, init);
  };
  const p = resourcePage(t, build, {}, { fetch });
  t.after(() => p.owner.dispose());
  return { ...p, times };
};

test("G: a handler's read that nothing shows keeps its retry", async (t) => {
  const p0 = page0("2");
  const p = stampedPage(t, () => [button("c.4", [posts, p0])]);
  click(p);
  await flush();
  p.resources()[0].fail(offline());
  await flush();
  await tick(100);
  assert.deepEqual(p.times, [0, 100]);
  respond(p.resources()[1], item("two"));
  await flush();
  assert.deepEqual([seen, p.failures, p.errors], [["two"], [], []]);
});

test("G: a forced read that nothing shows keeps its retry", async (t) => {
  const warnings = [];
  t.mock.method(console, "warn", (...args) => warnings.push(args));
  const derived = [1, "=", "c.8", [posts, page0()]];
  const p = stampedPage(t, () => [button("c.10", [derived])]);
  click(p);
  await flush();
  p.resources()[0].fail(offline());
  await flush();
  await tick(100);
  assert.deepEqual(p.times, [0, 100]);
  respond(p.resources()[1], item("one"));
  await flush();
  click(p);
  await flush();
  assert.deepEqual([seen, p.resources().length, p.failures, p.errors, warnings.length], [["one!"], 2, [], [], 1]);
});

test("G B: a read whose retries are used up is read again when its page comes back", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  for (const wait of [...retryWaits, 0]) {
    await p.fail(p.resources().length - 1);
    await tick(wait);
  }
  assert.deepEqual(p.reads().map(([at]) => at), [0, 100, 300, 700, 1500, 3100]);
  assert.deepEqual([p.texts(), p.failures.map((f) => f.reason)], [["first", "idle", "network"], ["network"]]);
  await p.go(3);
  await tick(50);
  await p.go(2);
  assert.deepEqual(p.reads().slice(6), [[3100, "3"], [3150, "2"]]);
  await p.ok(7, "two");
  await p.ok(6, "three");
  await tick(10_000);
  assert.deepEqual([p.reads().length, p.texts(), p.failures.length], [8, ["two", "idle", ""], 1]);
});
