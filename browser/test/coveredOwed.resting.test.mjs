// What arrives during a debounced wait is owed to it also when the request
// under way rests (shardTiming.js owed, shardSend.js resting): a request whose
// last try got no answer carries nothing yet, so a poll that comes due during
// the wait is owed to the wait's request, and a change back to the values of
// the resting request sends that waiting request after all, in place of the
// retry (coveredOwed.inFlight.test.mjs has the polls that come due before the
// request rests, or while it is in flight). Times in milliseconds from the
// start (fake clock, Math.random at 0): the shard is debounced by 300 and
// polled every 5000; its first poll (5000) is answered at once, so the next
// is due at 10000. q is set to "a" at 8800: its request goes at 9100 and gets
// no answer, nor do its tries at 9200, 9400 and 9800 (waits of 100, 200 and
// 400); the next would go at 10600.
//
// | sequence, from 9800 (request resting)              | requests (time q)              | end                         |
// |----------------------------------------------------|--------------------------------|-----------------------------|
// | b at 9850, poll due 10000, back to a at 10050      | 10050 a, no retry at 10600     | a shown, polls 15600, 20600 |
// | b at 9850, poll due 10000, the argument stays b    | 10150 b, no retry at 10600     | b shown, polls 15600, 20600 |
// (answered at 10600 in both)
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { flush, shard, tick, withClock } from "./liveFake.mjs";

// grabbed holds the shard object the handler of c.0 saw when bound.
let grabbed = [];
const table = {
  c: [
    [
      (r) => {
        grabbed.push(r);
        return () => {};
      },
      ["h"],
    ],
  ],
};

// resting binds the shard "search" over q (signal 0) and takes it to 9800:
// its request for "a" and the tries after it got no answer, and the last
// rests. Requests wait for the test; each is stamped with its send time (at).
const resting = async (t) => {
  withClock(t);
  grabbed = [];
  const errors = captureErrors(t);
  const net = fakeFetch();
  const fetch = (url, init) => {
    const answer = net.fetch(url, init);
    net.requests.at(-1).at = Date.now();
    return answer;
  };
  const doc = makeDocument(...shard("search", "1", ["debounce=300", "every=5000"], [[0, "t", ""]], h("p", {}, "old")), h("button", { ...on("click", "c.0", ["search"]) }));
  doc.visibilityState = "visible";
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  const [state] = grabbed;
  const q = owner.signals.get("0");
  const s = {
    errors,
    state,
    requests: net.requests,
    set: async (value) => {
      q.set(value);
      await flush();
    },
    sent: () => net.requests.map((r) => [r.at, r.body.args[0][2]]),
    ok: async (i) => {
      net.requests[i].respond(200, "text/html", `<p>${net.requests[i].body.args[0][2]}</p>`);
      await flush();
    },
    fail: async (i) => {
      net.requests[i].fail(new TypeError("Failed to fetch"));
      await flush();
    },
    shown: () => doc.querySelectorAll("p").map((p) => p.textContent),
  };
  await tick(5000);
  await s.ok(0);
  await tick(3800);
  await s.set("a");
  await tick(300); // 9100: the request
  await s.fail(1);
  await tick(100); // 9200: the first retry
  await s.fail(2);
  await tick(200); // 9400
  await s.fail(3);
  await tick(400); // 9800: the fourth try; the next would go at 10600
  await s.fail(4);
  assert.deepEqual(s.sent(), [[5000, ""], [9100, "a"], [9200, "a"], [9400, "a"], [9800, "a"]]);
  assert.equal(s.state.pending(), true, "pending while it rests");
  return s;
};

test("a poll that comes due while a request rests during a wait sends the waiting request in place of the retry when the change is undone", async (t) => {
  const s = await resting(t);
  await tick(50);
  await s.set("b"); // 9850: a wait
  await tick(150); // 10000: the poll comes due, owed to the wait
  assert.equal(s.sent().length, 5, "the poll sends nothing of its own");
  await tick(50);
  await s.set("a"); // 10050: covered by the resting request, but the wait carries the poll
  assert.deepEqual(s.sent().slice(5), [[10_050, "a"]], "the waiting request is sent after all");
  assert.equal(s.requests[4].aborted, true, "the resting request is replaced");
  await tick(550); // 10600: where the retry would go
  assert.equal(s.sent().length, 6, "the retry is dropped");
  assert.equal(s.state.pending(), true);
  await s.ok(5);
  assert.deepEqual([s.shown(), s.state.pending(), s.errors], [["a"], false, []]);
  await tick(5000);
  assert.deepEqual(s.sent().slice(6), [[15_600, "a"]], "polling goes on at the interval");
  await s.ok(6);
  await tick(5000);
  assert.deepEqual(s.sent().slice(7), [[20_600, "a"]]);
  await s.ok(7);
  assert.deepEqual([s.shown(), s.state.pending(), s.errors], [["a"], false, []]);
});

test("a poll that comes due while a request rests during a wait is carried by the wait's request when the argument stays", async (t) => {
  const s = await resting(t);
  await tick(50);
  await s.set("b"); // 9850: a wait
  await tick(150); // 10000: the poll comes due, owed to the wait
  assert.equal(s.sent().length, 5, "the poll sends nothing of its own");
  await tick(150); // 10150: the wait ends
  assert.deepEqual(s.sent().slice(5), [[10_150, "b"]], "one request, for b");
  assert.equal(s.requests[4].aborted, true, "the resting request is replaced");
  await tick(450); // 10600: where the retry would go
  assert.equal(s.sent().length, 6, "the retry is dropped");
  assert.equal(s.state.pending(), true);
  await s.ok(5);
  assert.deepEqual([s.shown(), s.state.pending(), s.errors], [["b"], false, []]);
  await tick(5000);
  assert.deepEqual(s.sent().slice(6), [[15_600, "b"]], "polling goes on at the interval");
  await s.ok(6);
  await tick(5000);
  assert.deepEqual(s.sent().slice(7), [[20_600, "b"]]);
  await s.ok(7);
  assert.deepEqual([s.shown(), s.state.pending(), s.errors], [["b"], false, []]);
});
