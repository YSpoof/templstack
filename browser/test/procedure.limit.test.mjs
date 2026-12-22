// The time limit of a procedure call (withTimeLimit in policy.js): a
// request without an answer is aborted once its limit passes, from its send, and
// the call fails with the reason "timeout" as a network failure does. An
// abort by the page's release or by the call's policy stays silent, and no
// timer outlives its request.
//
// | sequence                                         | what the page sees                    |
// |--------------------------------------------------|---------------------------------------|
// | no answer for 30 s                               | Failed() "timeout", one error event   |
// | an answer at 29.9 s                              | the answer, no timer left             |
// | ui.Queue: two calls, neither answered            | the second sent at 30 s, its own 30 s |
// | ui.Drop: no answer, then a click                 | the click's call is sent              |
// | ui.Latest: the first call replaced               | only the second can time out          |
// | an optimistic guess, no answer                   | the value from before the guess       |
// | the page released, before or with the limit     | nothing                               |
// | an entry's limit of 100 ms, of no limit (0)      | fails at 100 ms; never, no timer      |
// | headers answered, the body never ends            | Failed() "timeout"                    |
// | a leave handler's call after its page left       | its request aborted at 30 s, silently |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as $ from "../expr.js";
import { isTimeLimit, noTimeLimit, procedureEntry, timeLimit, withTimeLimit, wordLimit } from "../policy.js";
import { clock } from "./taskEnd.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { flush, realEvents } from "./frameworkEventsFake.mjs";
import { drivers, leaving, settle } from "./leaveFake.mjs";
import { leaveLimit } from "../leave.js";

// The translated forms of `n.Set(p.Call(n.Get())); done.Set(done.Get() + 1)`,
// of the texts of p.Pending() and p.Failed(), and of
// `shown.Optimistic("guess", run); shown.Set(p.Call())`.
const table = {
  c: [
    [(n, done, p) => async () => { n.set(await p.call(n.get())); done.set($.add(done.get(), 1n)); }, "ssp"], // c.0
    [(p) => `${p.pending()}|${p.failed()}`, "p"], // c.1
    [(shown, p) => async (e$, run$) => { shown.optimistic("guess", run$); shown.set(await p.call()); }, "sp"], // c.2
    [(shown) => shown.get(), "s"], // c.3
  ],
};

/**
 * timers turns the mock timers on and counts the timers set and not yet
 * cleared or run: live(ms) those of ms milliseconds, all() every one.
 */
const timers = (t) => {
  clock(t);
  const set = globalThis.setTimeout;
  const clear = globalThis.clearTimeout;
  const live = new Map();
  const counting = (fn, ms, ...rest) => {
    const id = set((...args) => {
      live.delete(id);
      fn(...args);
    }, ms, ...rest);
    live.set(id, ms);
    return id;
  };
  globalThis.setTimeout = counting;
  globalThis.clearTimeout = (id) => {
    live.delete(id);
    clear(id);
  };
  t.after(() => {
    // The mock's reset may have put the real ones back already.
    if (globalThis.setTimeout === counting) {
      globalThis.setTimeout = set;
      globalThis.clearTimeout = clear;
    }
  });
  return { live: (ms) => [...live.values()].filter((v) => v === ms).length, all: () => live.size };
};

const shown = [2, "t", "base"];

// page binds a button that calls the procedure of entry, the text of its
// state, and a button that guesses shown before calling it; it records the
// document's templstack:error events. n is signal 0, done signal 1.
const page = (t, entry, { fetch, requests } = fakeFetch(null)) => {
  const errors = captureErrors(t);
  const button = h("button", on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], entry]));
  const guess = h("button", on("click", "c.2", [shown, entry]));
  const state = h("span", {}, ...reactive("c.1", [entry], "false|"));
  const text = h("p", {}, ...reactive("c.3", [shown], "base"));
  const doc = realEvents(makeDocument(button, guess, state, text));
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  return { errors, requests, owner, events, state, text, guess, click: () => button.dispatch("click"), done: () => owner.signals.get("1").get() };
};

const timedOut = { kind: "procedure", name: "app.save", status: 0, reason: "timeout" };

test("a call without an answer fails with timeout once its limit passes, and its handler stops at the call", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "app.save");
  p.click();
  await flush();
  assert.equal(p.requests.length, 1);
  assert.equal(clockOf.live(timeLimit), 1, "one timer for the request");
  mock.timers.tick(timeLimit - 1);
  await flush();
  assert.deepEqual([p.state.textContent, p.events, p.requests[0].aborted], ["true|", [], false], "nothing before the limit");
  mock.timers.tick(1);
  await flush();
  assert.equal(p.requests[0].aborted, true, "the request is aborted");
  assert.equal(p.state.textContent, "false|timeout");
  assert.deepEqual(p.events, [timedOut]);
  assert.equal(p.done(), 0n, "the statements after the call did not run");
  assert.equal(p.errors.length, 1);
  assert.equal(p.errors[0][0], "templstack: handler c.0 failed");
  assert.equal(clockOf.live(timeLimit), 0);
});

test("an answer just before the limit wins and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const p = page(t, "app.save");
  p.click();
  await flush();
  mock.timers.tick(timeLimit - 100);
  p.requests[0].respond(200, "application/json", JSON.stringify(["i", "5"]));
  await flush();
  assert.equal(p.done(), 1n);
  assert.equal(clockOf.live(timeLimit), 0, "the timer is cleared at the answer");
  mock.timers.tick(1000);
  await flush();
  assert.deepEqual([p.state.textContent, p.events, p.errors], ["false|", [], []]);
});

test("queue: the call behind one that timed out is sent then, with a full limit of its own", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["app.save", "queue"]);
  p.click();
  p.click();
  await flush();
  assert.equal(p.requests.length, 1);
  assert.equal(clockOf.live(timeLimit), 1, "the waiting call has no timer");
  mock.timers.tick(timeLimit);
  await flush();
  assert.equal(p.requests.length, 2, "the second call is sent");
  assert.deepEqual([p.state.textContent, p.events], ["true|timeout", [timedOut]]);
  mock.timers.tick(timeLimit - 1);
  await flush();
  assert.equal(p.events.length, 1);
  mock.timers.tick(1);
  await flush();
  assert.deepEqual([p.state.textContent, p.events], ["false|timeout", [timedOut, timedOut]]);
  assert.equal(clockOf.live(timeLimit), 0);
});

test("drop: a call made after one timed out is sent", async (t) => {
  timers(t);
  const p = page(t, ["app.save", "drop"]);
  p.click();
  await flush();
  p.click();
  await flush();
  assert.equal(p.requests.length, 1, "dropped while the first is under way");
  mock.timers.tick(timeLimit);
  await flush();
  assert.deepEqual(p.events, [timedOut]);
  p.click();
  await flush();
  assert.equal(p.requests.length, 2);
  assert.equal(p.state.textContent, "true|timeout");
});

test("latest: a replaced call's limit never reports", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["app.save", "latest"]);
  p.click();
  await flush();
  mock.timers.tick(timeLimit / 2);
  p.click();
  await flush();
  assert.equal(p.requests[0].aborted, true);
  assert.equal(clockOf.live(timeLimit), 1, "the replaced call's timer is cleared");
  mock.timers.tick(timeLimit / 2);
  await flush();
  assert.deepEqual(p.events, [], "the first call's moment passed");
  p.requests[1].respond(200, "application/json", JSON.stringify(["i", "5"]));
  await flush();
  mock.timers.tick(timeLimit);
  await flush();
  assert.deepEqual([p.done(), p.events, p.errors, clockOf.live(timeLimit)], [1n, [], [], 0]);
});

test("an optimistic value over a call that timed out goes back to the value before the guess", async (t) => {
  timers(t);
  const p = page(t, "app.save");
  p.guess.dispatch("click");
  await flush();
  assert.equal(p.text.textContent, "guess");
  mock.timers.tick(timeLimit);
  await flush();
  assert.equal(p.text.textContent, "base");
  assert.deepEqual(p.events, [timedOut]);
});

test("a call whose page is released before its limit, or in the same moment, tells nothing", async (t) => {
  for (const release of ["before", "with"]) {
    const clockOf = timers(t);
    const p = page(t, "app.save");
    p.click();
    await flush();
    if (release === "before") {
      p.owner.dispose();
      await flush();
      assert.equal(clockOf.live(timeLimit), 0, "the timer is cleared at the abort");
      mock.timers.tick(timeLimit);
    } else {
      mock.timers.tick(timeLimit);
      p.owner.dispose();
    }
    await flush();
    assert.equal(p.requests[0].aborted, true);
    assert.deepEqual([p.events, p.errors], [[], []], release);
    mock.timers.reset();
  }
});

test("an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer", async (t) => {
  const clockOf = timers(t);
  const limited = page(t, ["app.save", "overlap", 100]);
  limited.click();
  await flush();
  mock.timers.tick(99);
  await flush();
  assert.deepEqual(limited.events, []);
  mock.timers.tick(1);
  await flush();
  assert.deepEqual([limited.state.textContent, limited.events], ["false|timeout", [timedOut]]);
  limited.owner.dispose();

  const free = page(t, ["app.save", "drop", 0]);
  free.click();
  await flush();
  assert.equal(clockOf.live(timeLimit) + clockOf.live(0), 0, "no timer, not an instant one");
  mock.timers.tick(10 * 60_000);
  await flush();
  assert.deepEqual([free.state.textContent, free.events], ["true|", []], "10 minutes: still pending, nothing failed");
  mock.timers.tick(2 ** 31 - 1);
  await flush();
  assert.deepEqual([free.state.textContent, free.events, free.requests[0].aborted], ["true|", [], false]);
});

test("an answer whose body never ends times out", async (t) => {
  timers(t);
  const requests = [];
  const fetch = (url, init) => {
    const body = Promise.withResolvers();
    init.signal.addEventListener("abort", () => body.reject(new DOMException("aborted", "AbortError")));
    requests.push(init);
    return Promise.resolve({ ok: true, status: 200, headers: { get: () => null }, json: () => body.promise });
  };
  const p = page(t, "app.save", { fetch, requests });
  p.click();
  await flush();
  mock.timers.tick(timeLimit - 1);
  await flush();
  assert.equal(p.state.textContent, "true|");
  mock.timers.tick(1);
  await flush();
  assert.deepEqual([p.state.textContent, p.events, requests[0].signal.aborted], ["false|timeout", [timedOut], true]);
});

test("a leave handler's call outlives its page until its limit, then its request is aborted silently", async (t) => {
  const [[, setup, clickB]] = drivers;
  let left;
  const s = await setup(t, { start: () => left.owner.dispose() });
  left = leaving(s.doc);
  const errors = captureErrors(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  clickB(s);
  await settle();
  t.mock.timers.tick(leaveLimit);
  await settle();
  assert.deepEqual([left.owner.disposed, left.calls[0].aborted], [true, false], "the page left, the call goes on");
  t.mock.timers.tick(timeLimit - leaveLimit - 1);
  await settle();
  assert.equal(left.calls[0].aborted, false);
  t.mock.timers.tick(1);
  await settle();
  assert.equal(left.calls[0].aborted, true);
  // The fake destination has no runtime script: that line is the swap's.
  const told = errors.filter((e) => !String(e[0]).includes("did not find its own script element"));
  assert.deepEqual([told, left.save.failed()], [[], ""]);
});

/**
 * abortListeners counts, per signal, the abort listeners added and not
 * removed, through AbortSignal's methods, until the test ends; onRemove,
 * when set, runs before each removal.
 */
const abortListeners = (t) => {
  const listeners = new Map(); // signal -> Set of functions
  const spy = { onRemove: null, of: (signal) => listeners.get(signal)?.size ?? 0, signals: () => [...listeners.keys()] };
  AbortSignal.prototype.addEventListener = function (type, fn, options) {
    if (type === "abort") listeners.set(this, (listeners.get(this) ?? new Set()).add(fn));
    return EventTarget.prototype.addEventListener.call(this, type, fn, options);
  };
  AbortSignal.prototype.removeEventListener = function (type, fn, options) {
    if (type === "abort") {
      spy.onRemove?.();
      listeners.get(this)?.delete(fn);
    }
    return EventTarget.prototype.removeEventListener.call(this, type, fn, options);
  };
  t.after(() => {
    delete AbortSignal.prototype.addEventListener;
    delete AbortSignal.prototype.removeEventListener;
  });
  return spy;
};

// The timeout's failure is built (withTimeLimit's catch, the page still
// there), then the page is released before the run's catch reads it: the
// release wins there too (heard()).
test("a release after the timeout's failure was built, before the handler's catch, tells nothing", async (t) => {
  timers(t);
  const spy = abortListeners(t);
  const p = page(t, "app.save");
  p.click();
  await flush();
  // withTimeLimit's finally removes its listener after its catch ran.
  spy.onRemove = () => {
    spy.onRemove = null;
    p.owner.dispose();
  };
  mock.timers.tick(timeLimit);
  await flush();
  assert.equal(p.owner.disposed, true, "released in between");
  assert.equal(p.requests[0].aborted, true);
  assert.deepEqual([p.events, p.errors], [[], []]);
});

test("a queued call released while it waits never sets a timer, and nothing fires later", async (t) => {
  const clockOf = timers(t);
  const p = page(t, ["app.save", "queue"]);
  p.click();
  p.click();
  await flush();
  assert.equal(clockOf.live(timeLimit), 1, "the first call's only");
  p.owner.dispose();
  await flush();
  assert.equal(clockOf.live(timeLimit), 0);
  mock.timers.tick(timeLimit * 3);
  await flush();
  assert.deepEqual([p.requests.length, p.events, p.errors], [1, [], []]);
});

test("each call removes its listener from the page's signal: 50 calls leave none", async (t) => {
  const spy = abortListeners(t);
  const p = page(t, "app.save", fakeFetch(() => [200, "application/json", JSON.stringify(["i", "1"])]));
  for (let i = 0; i < 50; i++) p.click();
  await flush();
  assert.equal(p.done(), 50n);
  const fetched = new Set(p.requests.map((r) => r.init.signal));
  const own = spy.signals().filter((s) => !fetched.has(s));
  assert.ok(own.length >= 1, "the page's signal was listened to");
  assert.deepEqual(own.map(spy.of), own.map(() => 0));
});

test("withTimeLimit with a signal aborted already reports no timeout and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const spy = abortListeners(t);
  const timeout = () => Object.assign(new Error("timed out"), { short: "timeout" });
  const aborted = AbortSignal.abort();
  const refused = (signal) => (signal.aborted ? Promise.reject(new DOMException("aborted", "AbortError")) : Promise.resolve("sent"));
  await assert.rejects(withTimeLimit(aborted, 50, refused, timeout), { name: "AbortError" });
  assert.equal(await withTimeLimit(aborted, 50, async () => "answer", timeout), "answer");
  assert.deepEqual([clockOf.live(50), spy.of(aborted)], [0, 0]);
  mock.timers.tick(50);
});

// One procedure has one limit on a page, as it has one policy.
test("an entry that gives a procedure a second time limit skips its binding", (t) => {
  const errors = captureErrors(t);
  const { fetch } = fakeFetch(null);
  const first = h("button", on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], ["app.save", "overlap", 100]]));
  const second = h("button", on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], "app.save"]));
  const owner = start(makeDocument(first, second), table, { fetch });
  t.after(() => owner.dispose());
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /time limit 100 on this page, not 30000/);
});

// The limit's member of an entry, and the default, follow the shared table
// (the Go side: ui/timelimit_test.go).
test("call limits follow the shared table", () => {
  const { timeLimits } = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  assert.equal(timeLimit, 30_000);
  assert.equal(procedureEntry("p").limit, timeLimit);
  assert.equal(procedureEntry(["p", "drop"]).limit, timeLimit);
  assert.ok(timeLimits.values.length >= 6 && timeLimits.entries.length >= 8);
  for (const c of timeLimits.values) assert.equal(isTimeLimit(c.value), c.valid, JSON.stringify(c.value));
  for (const c of timeLimits.entries) {
    if (!c.valid) {
      assert.throws(() => procedureEntry(c.value), /procedure expected/, JSON.stringify(c.value));
      continue;
    }
    const read = procedureEntry(c.value);
    assert.equal(read.limit, wordLimit(c.value.at(-1)), JSON.stringify(c.value));
    assert.deepEqual(procedureEntry(c.value.slice(0, -1).length === 2 && c.value[1] === "overlap" ? c.value[0] : c.value.slice(0, -1)), { ...read, limit: timeLimit });
  }
  assert.equal(timeLimits.noLimit, 0);
  assert.equal(procedureEntry(["p", "drop", timeLimits.noLimit]).limit, noTimeLimit);
});

// The helper alone, as other kinds of request will call it: the timer is
// cleared when the request settles or its signal aborts, and only its own
// abort becomes the timeout's error.
test("withTimeLimit bounds one request and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const timeout = (error) => Object.assign(new Error("timed out", { cause: error }), { short: "timeout" });
  const hang = (signal) => {
    const { promise, reject } = Promise.withResolvers();
    signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError")));
    return promise;
  };
  assert.equal(await withTimeLimit(new AbortController().signal, 50, async () => "answer", timeout), "answer");
  assert.equal(clockOf.live(50), 0, "cleared at the answer");

  const owner = new AbortController();
  const released = withTimeLimit(owner.signal, 50, hang, timeout);
  owner.abort();
  await assert.rejects(released, { name: "AbortError" });
  assert.equal(clockOf.live(50), 0, "cleared at the abort");

  const late = withTimeLimit(new AbortController().signal, 50, hang, timeout);
  mock.timers.tick(50);
  await assert.rejects(late, { short: "timeout" });

  const before = clockOf.all();
  const free = withTimeLimit(new AbortController().signal, -1, hang, timeout);
  assert.equal(clockOf.all(), before, "no timer without a limit");
  mock.timers.tick(2 ** 31 - 1);
  assert.equal(await Promise.race([free, Promise.resolve("waiting")]), "waiting");
});
