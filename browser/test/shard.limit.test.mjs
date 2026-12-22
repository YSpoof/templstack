// The time limit of a shard's request (shardSend.js): from its first send
// until its body is read whole and the code modules it names are loaded,
// resends of a request without an answer included, 30 s unless its marker's
// word limit=MS says otherwise (limit=0: none). Past it the request is
// aborted and the shard fails with "timeout" as on a network failure; a
// polled shard polls again after the backoff. A newer request and a release
// stay silent, and nothing is sent again by itself.
//
// | sequence                                   | what the page sees                       |
// |--------------------------------------------|------------------------------------------|
// | no answer for 30 s                         | Failed() "timeout", one error event      |
// | an answer at 29.9 s                        | the content, no timer left               |
// | headers answered, the body never ends      | Failed() "timeout"                       |
// | released before the limit                  | nothing, then or later                   |
// | a newer request replaced it                | only the newer can time out              |
// | limit=300, limit=0                         | fails at 300 ms; never, no timer         |
// | polled, no answer                          | timeout, the next poll after the backoff |
// | resends of a network failure               | counted inside the one limit             |
// | 50 requests                                | no abort listener left                   |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { timeLimit } from "../policy.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { abortListeners, hangingBody, timers } from "./limitFake.mjs";

const table = {
  a: [
    [(s) => `${s.pending()}|${s.failed()}`, "h"], // a.0: the shard's state
  ],
};

// page binds the shard stats with words, the text of its state, and
// records the document's templstack:error events.
const page = (t, words, { fetch, requests } = fakeFetch(null), payload = []) => {
  const errors = captureErrors(t);
  const state = h("span", {}, ...reactive("a.0", ["stats"], "false|"));
  const doc = realEvents(makeDocument(state, ...shard("stats", "1", words, payload, h("p", {}, "old"))));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  return { errors, requests, owner, events, state };
};

const timedOut = { kind: "shard", name: "stats", status: 0, reason: "timeout" };

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

test("a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["defer"]);
  await flush();
  assert.equal(p.requests.length, 1);
  assert.equal(clockOf.live(timeLimit), 1, "one timer for the request");
  await tick(timeLimit - 1);
  assert.deepEqual([p.state.textContent, p.events, p.requests[0].aborted], ["true|", [], false], "nothing before the limit");
  await tick(1);
  assert.equal(p.requests[0].aborted, true, "the request is aborted");
  assert.equal(p.state.textContent, "false|timeout");
  assert.deepEqual(p.events, [timedOut]);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(10 * timeLimit);
  assert.equal(p.requests.length, 1, "a timeout is never sent again by itself");
  assert.equal(p.events.length, 1);
});

test("an answer just before the limit wins and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["defer"]);
  await flush();
  await tick(timeLimit - 100);
  p.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(clockOf.live(timeLimit), 0, "the timer is cleared at the answer");
  await tick(1000);
  assert.deepEqual([p.state.textContent, p.events], ["false|", []]);
});

test("an answer whose body never ends times out", async (t) => {
  timers(t);
  const p = page(t, ["defer"], hangingBody("text/html", { "X-Templstack-Token": testToken }));
  await flush();
  await tick(timeLimit - 1);
  assert.equal(p.state.textContent, "true|");
  await tick(1);
  // Status 0 although the headers came: the answer did not arrive whole.
  assert.deepEqual([p.state.textContent, p.events, p.requests[0].signal.aborted], ["false|timeout", [timedOut], true]);
});

test("a release during the wait is silent, also after the limit's moment", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["defer"]);
  await flush();
  await tick(1000);
  p.owner.dispose();
  await flush();
  assert.equal(p.requests[0].aborted, true);
  assert.equal(clockOf.live(timeLimit), 0, "the release clears the timer");
  await tick(timeLimit);
  assert.deepEqual([p.events, p.errors], [[], []]);
});

test("a request replaced by a newer one is silent; the newer has its own limit", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["defer"], fakeFetch(null), [[0, "t", "a"]]);
  await flush();
  await tick(10_000);
  p.owner.signals.get("0").set("b");
  await tick(0);
  assert.equal(p.requests.length, 2);
  assert.equal(p.requests[0].aborted, true, "the older request is aborted");
  assert.equal(clockOf.live(timeLimit), 1, "the older one's timer is cleared");
  await tick(timeLimit - 1);
  assert.deepEqual(p.events, [], "nothing at the older one's limit");
  await tick(1);
  assert.deepEqual(p.events, [timedOut]);
});

test("a declared limit of 300 ms fails then; limit=0 sets no timer", async (t) => {
  const clockOf = timers(t);
  const short = page(t, ["defer", "limit=300"]);
  await flush();
  assert.equal(clockOf.live(300), 1);
  await tick(299);
  assert.equal(short.events.length, 0);
  await tick(1);
  assert.deepEqual(short.events, [timedOut]);
  short.owner.dispose();
  const free = page(t, ["defer", "limit=0"]);
  await flush();
  assert.equal(clockOf.live(timeLimit) + clockOf.live(300), 0, "no timer without a limit");
  assert.equal(clockOf.live(0), 0, "limit=0 is no limit, never a 0 ms timer");
  await tick(2 ** 31 - 1);
  assert.deepEqual([free.state.textContent, free.events, free.requests[0].aborted], ["true|", [], false]);
});

test("a polled shard whose poll hangs times out and polls again after the backoff", async (t) => {
  timers(t);
  t.mock.method(Math, "random", () => 0);
  const p = page(t, ["every=5000", "limit=1000"]);
  await tick(5000);
  assert.equal(p.requests.length, 1, "the first poll");
  await tick(1000);
  assert.deepEqual(p.events, [timedOut]);
  await tick(2 * 5000 - 1);
  assert.equal(p.requests.length, 1, "the backoff: twice the interval after a failure");
  await tick(1);
  assert.equal(p.requests.length, 2, "polling goes on");
  await tick(1000);
  assert.equal(p.events.length, 2);
  await tick(4 * 5000);
  assert.equal(p.requests.length, 3, "and backs off further");
});

test("resends of a request without an answer count inside its one limit", async (t) => {
  timers(t);
  t.mock.method(Math, "random", () => 0);
  const p = page(t, ["defer", "limit=1000"]);
  await flush();
  p.requests[0].fail(new TypeError("network changed"));
  await flush();
  await tick(100);
  assert.equal(p.requests.length, 2, "sent again after 100 ms");
  p.requests[1].fail(new TypeError("network changed"));
  await flush();
  await tick(200);
  assert.equal(p.requests.length, 3);
  await tick(699);
  assert.deepEqual(p.events, []);
  await tick(1);
  assert.deepEqual([p.events, p.requests.length], [[timedOut], 3], "1000 ms from the first send, not from the last");
});

test("no abort listener is left after 50 requests", async (t) => {
  timers(t);
  const spy = abortListeners(t);
  const headers = { "content-type": "text/html", "x-templstack-token": testToken };
  const signals = [];
  // Answered at once, adding no listener of its own.
  const fetch = (url, init) => {
    signals.push(init.signal);
    return Promise.resolve({ url: "", ok: true, status: 200, headers: { get: (name) => headers[name.toLowerCase()] ?? null }, text: async () => "<p>new</p>" });
  };
  const p = page(t, ["every=1000"], { fetch, requests: [] });
  for (let i = 0; i < 50; i++) await tick(1000);
  assert.ok(signals.length >= 49, `${signals.length} requests`);
  assert.equal(signals.reduce((n, s) => n + spy.of(s), 0), 0);
  assert.deepEqual(p.events, []);
});

test("a request over the server's limits, not sent, leaves no timer and no listener", async (t) => {
  const clockOf = timers(t);
  const spy = abortListeners(t);
  const p = page(t, ["defer"], fakeFetch(null), [[0, "t", "x".repeat(1 << 20)]]);
  await flush();
  assert.deepEqual([p.requests.length, p.state.textContent], [0, "false|too large"]);
  assert.equal(clockOf.live(timeLimit), 0);
  assert.equal(spy.total(), 0);
});

