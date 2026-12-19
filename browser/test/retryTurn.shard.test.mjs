// A read sent again after it got no answer (shardTiming.js reread) meets a
// refresh that covers its turn (shardSend.js covered): what each does when
// the other is under way. The values are the shard's argument q; times in
// milliseconds from the start (fake clock, Math.random at 0, so the retry
// waits are 100, 200, 400, 800, 1600). "x" marks a request failed without
// an answer, "ok" one answered with content of its values.
//
// | sequence                                  | requests (time q)                     | content, state at the end     |
// |-------------------------------------------|---------------------------------------|-------------------------------|
// | A1 change while a retry waits             | 0 go x, 50 gone ok                    | gone, idle                    |
// | A1 change while a retry is under way      | 0 go x, 100 go (aborted), 150 gone ok | gone, idle                    |
// | A2 debounced change while a retry waits   | 2000 go x, 2100 go ok, 4050 gone ok   | gone, idle                    |
// | A2 its retries used up in the debounce    | 5000 go x ×6 (to 8100), 10050 gone ok | gone, idle; network reported  |
// | A3 change and change back while it waits  | 2000 go x, 2100 go ok                 | go, idle                      |
// | A4 Refresh() while a retry waits          | 0 go x, 50 go ok                      | go, idle                      |
// | A4 Refresh() while a retry is under way   | 0 go x, 100 go (aborted), 150 go ok   | go, idle                      |
// | A1 a late answer of an aborted retry      | 0 go x, 100 go (answered late),       | gone, idle; go not covered    |
// |                                           | 150 gone ok, 150 go ok                |                               |
// | B  retries used up, then change and back  | 2000..5100 go x ×6, 7200 go ok        | go, idle; network reported    |
// | C  a debounced request's retry            | 2000 go x, 2100 go ok: no debounce    | go, idle                      |
// | D  poll fails, a change while it retries  | 5000 "" x, 5050 x ok, 10050 x (poll)  | x, polls every 5000           |
// | D  poll's retries used up                 | 5000 "" x ×6 (to 8100), 18100 "" ok   | "", next poll after 5000      |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { flush, shard, tick, withClock } from "./liveFake.mjs";
import { retryWaits } from "./rereadFake.mjs";

const probe = {};
const table = {
  c: [
    [(s) => ((probe.shard = s), ""), "h"], // c.0: keeps the shard's state object
    [(list) => () => { list.refresh(); }, "h"], // c.1: Refresh()
  ],
};

const offline = () => new TypeError("Failed to fetch");

// page binds the shard "search" over q (signal 0) with words, and a button
// that refreshes it. Requests wait for the test; each is stamped with its
// send time (at) and its value of q.
const page = (t, words = [], { ignoreAbort = false } = {}) => {
  withClock(t);
  const errors = captureErrors(t);
  const net = fakeFetch(undefined, { ignoreAbort });
  const fetch = (url, init) => {
    const answer = net.fetch(url, init);
    net.requests.at(-1).at = Date.now();
    return answer;
  };
  const button = h("button", on("click", "c.1", ["search"]));
  const doc = makeDocument(...shard("search", "1", words, [[0, "t", ""]], h("p", {}, "old")), ...reactive("c.0", ["search"], ""), button);
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  const q = owner.signals.get("0");
  return {
    requests: net.requests,
    errors,
    events,
    /** set writes q and lets the update run. */
    set: async (value) => {
      q.set(value);
      await flush();
    },
    refresh: async () => {
      button.dispatch("click");
      await flush();
    },
    /** sent lists the requests as [time, q]. */
    sent: () => net.requests.map((r) => [r.at, r.body.args[0][2]]),
    /** ok answers request i with content of its values. */
    ok: async (i) => {
      net.requests[i].respond(200, "text/html", `<p>${net.requests[i].body.args[0][2]}</p>`);
      await flush();
    },
    /** fail fails request i without an answer. */
    fail: async (i) => {
      net.requests[i].fail(offline());
      await flush();
    },
    shown: () => doc.querySelectorAll("p").map((p) => p.textContent),
    state: () => [probe.shard.pending(), probe.shard.failed()],
  };
};

/**
 * failAll fails the latest request and each of its retries, until the
 * failure is reported.
 */
const failAll = async (s) => {
  for (const wait of [...retryWaits, 0]) {
    await s.fail(s.requests.length - 1);
    await tick(wait);
  }
};

test("A1: a change while a retry waits sends the new values; the retry is dropped", async (t) => {
  const s = page(t);
  await s.set("go");
  await s.fail(0);
  await tick(50);
  assert.deepEqual(s.state(), [true, ""]);
  await s.set("gone");
  assert.deepEqual(s.sent(), [[0, "go"], [50, "gone"]]);
  await tick(10_000);
  assert.equal(s.requests.length, 2, "no retry with the old values");
  await s.ok(1);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["gone"], [false, ""], [], []]);
});

test("A1: a change while a retry is under way aborts it and sends the new values", async (t) => {
  const s = page(t);
  await s.set("go");
  await s.fail(0);
  await tick(100);
  await tick(50);
  await s.set("gone");
  assert.deepEqual(s.sent(), [[0, "go"], [100, "go"], [150, "gone"]]);
  assert.equal(s.requests[1].aborted, true);
  await tick(10_000);
  assert.equal(s.requests.length, 3);
  await s.ok(2);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["gone"], [false, ""], [], []]);
});

test("A2: a debounced change while a retry waits sends the new values once, after the debounce", async (t) => {
  const s = page(t, ["debounce=2000"]);
  await s.set("go");
  await tick(2000);
  await s.fail(0);
  await tick(50);
  await s.set("gone");
  assert.deepEqual(s.state(), [true, ""]);
  await tick(50);
  // The retry already armed goes with the values it was built for.
  assert.deepEqual(s.sent(), [[2000, "go"], [2100, "go"]]);
  await s.ok(1);
  assert.deepEqual([s.shown(), s.state()], [["go"], [true, ""]], "still waiting for the new values");
  await tick(1949);
  assert.equal(s.requests.length, 2);
  await tick(1);
  assert.deepEqual(s.sent().slice(2), [[4050, "gone"]]);
  await s.ok(2);
  await tick(10_000);
  assert.equal(s.requests.length, 3, "one request for the new values");
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["gone"], [false, ""], [], []]);
});

test("A2: a debounced change outlasting the retries: the failure is reported, then the new values go", async (t) => {
  const s = page(t, ["debounce=5000"]);
  await s.set("go");
  await tick(5000);
  await s.fail(0);
  await tick(50);
  await s.set("gone");
  await tick(50);
  for (const wait of retryWaits.slice(1)) {
    await s.fail(s.requests.length - 1);
    await tick(wait);
  }
  await s.fail(s.requests.length - 1);
  assert.deepEqual(s.sent(), [[5000, "go"], [5100, "go"], [5300, "go"], [5700, "go"], [6500, "go"], [8100, "go"]]);
  assert.deepEqual([s.state(), s.errors.length, s.events.length], [[true, "network"], 1, 1], "failed, still waiting");
  await tick(10_050 - 8100);
  assert.deepEqual(s.sent().slice(6), [[10_050, "gone"]]);
  await s.ok(6);
  await tick(10_000);
  assert.deepEqual([s.requests.length, s.shown(), s.state(), s.errors.length], [7, ["gone"], [false, ""], 1]);
});

test("A3: a debounced change undone while a retry waits sends nothing more; the retry answers", async (t) => {
  const s = page(t, ["debounce=2000"]);
  await s.set("go");
  await tick(2000);
  await s.fail(0);
  await tick(50);
  await s.set("gone");
  await tick(10);
  await s.set("go");
  assert.deepEqual(s.state(), [true, ""], "pending: the retry");
  await tick(40);
  assert.deepEqual(s.sent(), [[2000, "go"], [2100, "go"]]);
  await s.ok(1);
  await tick(10_000);
  assert.equal(s.requests.length, 2, "one request beyond the failure");
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["go"], [false, ""], [], []]);
});

test("A3: a change and its undoing while a retry waits, not debounced: each sends", async (t) => {
  const s = page(t);
  await s.set("go");
  await s.fail(0);
  await tick(20);
  await s.set("gone");
  await tick(10);
  await s.set("go");
  await tick(10_000);
  assert.deepEqual(s.sent(), [[0, "go"], [20, "gone"], [30, "go"]]);
  await s.ok(2);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["go"], [false, ""], [], []]);
});

test("A4: a Refresh() while a retry waits sends at once; the retry is dropped", async (t) => {
  const s = page(t);
  await s.set("go");
  await s.fail(0);
  await tick(50);
  await s.refresh();
  assert.deepEqual(s.sent(), [[0, "go"], [50, "go"]]);
  await tick(10_000);
  assert.equal(s.requests.length, 2);
  await s.ok(1);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["go"], [false, ""], [], []]);
});

test("A4: a Refresh() while a retry is under way aborts it and sends at once", async (t) => {
  const s = page(t);
  await s.set("go");
  await s.fail(0);
  await tick(100);
  await tick(50);
  await s.refresh();
  assert.deepEqual([s.sent(), s.requests[1].aborted], [[[0, "go"], [100, "go"], [150, "go"]], true]);
  await tick(10_000);
  assert.equal(s.requests.length, 3);
  await s.ok(2);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["go"], [false, ""], [], []]);
});

test("A1: a retry's answer that arrives after a change aborted it is not shown and covers nothing", async (t) => {
  const s = page(t, [], { ignoreAbort: true });
  await s.set("go");
  await s.fail(0);
  await tick(100);
  await tick(50);
  await s.set("gone");
  assert.equal(s.requests[1].aborted, true);
  await s.ok(1);
  assert.deepEqual([s.shown(), s.state()], [["old"], [true, ""]], "the late answer is ignored");
  await s.ok(2);
  assert.deepEqual([s.shown(), s.state()], [["gone"], [false, ""]]);
  await s.set("go");
  assert.deepEqual(s.sent(), [[0, "go"], [100, "go"], [150, "gone"], [150, "go"]], "go is asked again");
  await s.ok(3);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["go"], [false, ""], [], []]);
});

test("B: retries used up clear the values sent; changing away and back asks again", async (t) => {
  const s = page(t, ["debounce=2000"]);
  await s.set("go");
  await tick(2000);
  await failAll(s);
  assert.deepEqual(s.sent().map(([at]) => at), [2000, 2100, 2300, 2700, 3500, 5100], "C: the retry waits are not the debounce");
  assert.deepEqual([s.state(), s.errors.length, s.events], [[false, "network"], 1, [{ kind: "shard", name: "search", status: 0, reason: "network" }]]);
  await s.set("gone");
  await tick(100);
  await s.set("go");
  assert.deepEqual(s.state(), [true, "network"]);
  await tick(1999);
  assert.equal(s.requests.length, 6);
  await tick(1);
  assert.deepEqual(s.sent().slice(6), [[7200, "go"]]);
  await s.ok(6);
  await tick(10_000);
  assert.deepEqual([s.requests.length, s.shown(), s.state()], [7, ["go"], [false, ""]]);
});

test("C: a debounced request's retry waits the retry's waits, pending without a failure", async (t) => {
  const s = page(t, ["debounce=2000"]);
  await s.set("go");
  await tick(2000);
  await s.fail(0);
  await tick(99);
  assert.deepEqual([s.requests.length, s.state()], [1, [true, ""]]);
  await tick(1);
  assert.deepEqual(s.sent(), [[2000, "go"], [2100, "go"]]);
  await s.ok(1);
  await tick(10_000);
  assert.deepEqual([s.requests.length, s.shown(), s.state(), s.errors, s.events], [2, ["go"], [false, ""], [], []]);
});

test("D: a change while a poll's retry waits sends the new values; the polls go on from its end", async (t) => {
  const s = page(t, ["every=5000"]);
  await tick(5000);
  await s.fail(0);
  await tick(50);
  await s.set("x");
  assert.deepEqual(s.sent(), [[5000, ""], [5050, "x"]]);
  await s.ok(1);
  await tick(4999);
  assert.equal(s.requests.length, 2, "no poll doubled");
  await tick(1);
  assert.deepEqual(s.sent().slice(2), [[10_050, "x"]]);
  await s.ok(2);
  await tick(5000);
  assert.deepEqual(s.sent().slice(3), [[15_050, "x"]]);
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["x"], [true, ""], [], []]);
});

test("D: a poll whose retries are used up polls again, its wait doubled once", async (t) => {
  const s = page(t, ["every=5000"]);
  await tick(5000);
  await failAll(s);
  assert.deepEqual(s.sent().map(([at]) => at), [5000, 5100, 5300, 5700, 6500, 8100]);
  assert.deepEqual(s.state(), [false, "network"]);
  await tick(9999);
  assert.equal(s.requests.length, 6);
  await tick(1);
  assert.deepEqual(s.sent().slice(6), [[18_100, ""]]);
  await s.ok(6);
  await tick(5000);
  assert.deepEqual(s.sent().slice(7), [[23_100, ""]]);
  assert.deepEqual([s.shown(), s.errors.length, s.events.length], [[""], 1, 1]);
});
