// The time limit of a resource request (resource.js, resourceAnswer.js):
// from its send until its answer is read whole, resends of a request
// without an answer included, 30 s unless the entry's word limit=MS says
// otherwise (limit=0: none). Past it every set of the request still the
// latest of its entry fails with "timeout" as on a network failure, and
// handlers awaiting a read reject. A superseded request and a release stay
// silent, and nothing is sent again by itself.
//
// | sequence                                   | what the page sees                       |
// |--------------------------------------------|------------------------------------------|
// | no answer for 30 s                         | Failed() "timeout", one error event      |
// | an answer at 29.9 s                        | the value, no timer left                 |
// | headers answered, the body never ends      | Failed() "timeout"                       |
// | released before the limit                  | nothing, then or later                   |
// | released with two requests under way       | no timer left, late answers set nothing  |
// | a newer request superseded it              | nothing at the older one's limit         |
// | limit=300, limit=0                         | fails at 300 ms; never, no timer         |
// | a handler awaits the read                  | the handler rejects with "timeout"       |
// | resends of a network failure               | counted inside the one limit             |
// | 50 requests                                | no abort listener left                   |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { timeLimit } from "../policy.js";
import { flush } from "./frameworkEventsFake.mjs";
import { button, click, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";
import { abortListeners, hangingBody, timers } from "./limitFake.mjs";

const filled = { r: [[posts, ["1"], "t", "first"]] };

// listPage shows the resource of entry at page (signal 0), its pending and
// failed state, and a button to the next page.
const listPage = (t, entry = posts, options) =>
  resourcePage(t, () => [text("c.0", [entry, page0()], "first"), text("c.1", [entry], "idle"), text("c.2", [entry], ""), button("c.13", [page0()])], filled, options);

const timedOut = { kind: "resource", name: posts, status: 0, reason: "timeout" };

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

test("a request without an answer fails with timeout at 30 s, once, and is not sent again", async (t) => {
  const clockOf = timers(t);
  const p = listPage(t);
  click(p);
  await flush();
  assert.equal(clockOf.live(timeLimit), 1);
  await tick(timeLimit - 1);
  assert.deepEqual([p.texts(), p.failures, p.resources()[0].aborted], [["first", "busy", ""], [], false], "nothing before the limit");
  await tick(1);
  assert.equal(p.resources()[0].aborted, true);
  assert.deepEqual([p.texts(), p.failures], [["first", "idle", "timeout"], [timedOut]]);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(10 * timeLimit);
  assert.deepEqual([p.resources().length, p.failures.length], [1, 1], "never sent again by itself");
});

test("an answer just before the limit wins and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const p = listPage(t);
  click(p);
  await flush();
  await tick(timeLimit - 100);
  respond(p.resources()[0], item("second"));
  await flush();
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(1000);
  assert.deepEqual([p.texts(), p.failures], [["second", "idle", ""], []]);
});

test("an answer whose body never ends times out", async (t) => {
  timers(t);
  const hanging = hangingBody("application/json");
  const p = listPage(t, posts, { fetch: () => hanging.fetch });
  click(p);
  await flush();
  await tick(timeLimit - 1);
  assert.deepEqual(p.failures, []);
  await tick(1);
  assert.deepEqual([p.texts(), p.failures, hanging.requests[0].signal.aborted], [["first", "idle", "timeout"], [timedOut], true], "status 0 although the headers came");
});

test("a release during the wait is silent, also after the limit's moment", async (t) => {
  const clockOf = timers(t);
  const p = listPage(t);
  click(p);
  await flush();
  p.owner.dispose();
  await flush();
  assert.equal(p.resources()[0].aborted, true);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(timeLimit);
  assert.deepEqual([p.failures, p.errors], [[], []]);
});

test("a request superseded when its limit passes reports nothing", async (t) => {
  timers(t);
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "first"), text("c.2", [posts], ""), button("c.5", [posts])], filled);
  click(p);
  await flush();
  await tick(1000);
  click(p);
  await flush();
  const [older, newer] = p.resources();
  respond(newer, item("new"));
  await flush();
  await tick(timeLimit);
  assert.equal(older.aborted, true, "the older request is aborted at its limit");
  assert.deepEqual([p.texts(), p.failures], [["new", ""], []]);
});

test("a declared limit of 300 ms fails then; limit=0 sets no timer", async (t) => {
  const clockOf = timers(t);
  const short = listPage(t, [posts, "limit=300"]);
  click(short);
  await flush();
  assert.equal(clockOf.live(300), 1);
  await tick(299);
  assert.deepEqual(short.failures, []);
  await tick(1);
  assert.deepEqual(short.failures, [timedOut]);
  short.owner.dispose();
  const free = listPage(t, [posts, "limit=0"]);
  click(free);
  await flush();
  assert.equal(clockOf.live(timeLimit) + clockOf.live(300), 0, "no timer without a limit");
  assert.equal(clockOf.live(0), 0, "limit=0 is no limit, never a 0 ms timer");
  await tick(2 ** 31 - 1);
  assert.deepEqual([free.texts(), free.failures, free.resources()[0].aborted], [["first", "busy", ""], [], false]);
});

test("a handler awaiting the read rejects with timeout, as with a network failure", async (t) => {
  timers(t);
  const p0 = page0();
  const p = resourcePage(t, () => [button("c.4", [posts, p0]), text("c.2", [posts], ""), button("c.13", [p0])], filled);
  click(p, 1);
  click(p);
  await flush();
  await tick(timeLimit);
  assert.deepEqual([seen, p.texts()], [[], ["timeout"]]);
  assert.deepEqual(p.errors.map(([message, error]) => [message, error.short]), [["templstack: handler c.4 failed", "timeout"]]);
});

test("resends of a request without an answer count inside its one limit", async (t) => {
  timers(t);
  t.mock.method(Math, "random", () => 0);
  const p = listPage(t, [posts, "limit=1000"]);
  click(p);
  await flush();
  p.resources()[0].fail(new TypeError("network changed"));
  await flush();
  await tick(100);
  assert.equal(p.resources().length, 2, "sent again after 100 ms");
  await tick(899);
  assert.deepEqual(p.failures, []);
  await tick(1);
  assert.deepEqual([p.failures, p.resources().length], [[timedOut], 2], "1000 ms from the first send");
});

test("no abort listener is left after 50 requests", async (t) => {
  timers(t);
  const spy = abortListeners(t);
  // Answered at once, adding no listener of its own.
  const fetch = () => async (url, init) => ({ url: "", ok: true, status: 200, redirected: false, headers: { get: (name) => (name.toLowerCase() === "content-type" ? "application/json" : null) }, json: async () => [JSON.parse(init.body).length === 1 ? item("x") : null] });
  const p = listPage(t, posts, { fetch });
  click(p);
  await flush();
  const after = spy.total();
  for (let i = 0; i < 50; i++) {
    click(p);
    await flush();
  }
  assert.equal(spy.total(), after);
  assert.deepEqual(p.failures, []);
});

test("no timer outlives its page, also when the fetch ignores the abort", async (t) => {
  const clockOf = timers(t);
  const p = listPage(t, posts, { ignoreAbort: true });
  click(p);
  await flush();
  assert.equal(clockOf.live(timeLimit), 1);
  p.owner.dispose();
  await flush();
  assert.equal(clockOf.live(timeLimit), 0, "the release clears the request's timer");
});

test("a release with several requests under way clears every timer; their late answers report nothing", async (t) => {
  const clockOf = timers(t);
  const p0 = page0();
  const other = "posts.other";
  const data = { r: [[posts, ["1"], "t", "first"], [other, ["1"], "t", "one"]] };
  // Two entries of one page signal, of different limits: two requests at once.
  const build = () => [text("c.0", [posts, p0], "first"), text("c.0", [[other, "limit=5000"], p0], "one"), button("c.13", [p0])];
  const p = resourcePage(t, build, data, { ignoreAbort: true });
  click(p);
  await flush();
  assert.deepEqual([p.resources().length, clockOf.live(timeLimit), clockOf.live(5000)], [2, 1, 1]);
  await tick(1000);
  p.owner.dispose();
  await flush();
  assert.deepEqual([p.resources().map((r) => r.aborted), clockOf.all()], [[true, true], 0], "every request aborted, no timer left");
  for (const request of p.resources()) respond(request, item("late"));
  await flush();
  await tick(timeLimit);
  assert.deepEqual([p.texts(), p.failures, p.errors], [["first", "one"], [], []]);
});
