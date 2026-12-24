// The browser's cache of resource results (add-resources, resource.js):
// bound from the signal table, one request per name and update for the sets
// the page misses, batched, debounced, ordered, failures, Pending, the
// page's lifetime and a handler's fetch.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { serverUrl } from "../procedure.js";
import { busyAttribute, busyDelay } from "../busy.js";
import { timersOf } from "../device.js";
import { computed, createOwner, effect } from "../reactive.js";
import { maxSets, resource, resourceCache } from "../resource.js";
import { parseCaptureType } from "../wireValues.js";
import { makeDocument } from "./fakeDom.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, click, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";
import { withTimers } from "./liveFake.mjs";
import { noAnswer } from "./rereadFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const filled = { r: [[posts, ["1"], "t", "first"]] };

// listPage shows posts at page (signal 0), its pending and failed state, and
// a button to the next page.
const listPage = (t, entry = posts, data = filled, options) =>
  resourcePage(t, () => [text("c.0", [entry, page0()], "first"), text("c.1", [entry], "idle"), text("c.2", [entry], ""), button("c.13", [page0()])], data, options);

test("the capture type q is a resource", () => {
  assert.deepEqual(parseCaptureType("q"), { kind: "resource" });
  assert.throws(() => parseCaptureType("[q]"));
});

test("a page whose table carries the result binds with no request", async (t) => {
  const p = listPage(t);
  await flush();
  assert.deepEqual([p.resources().length, p.texts(), p.errors], [0, ["first", "idle", ""], []]);
});

test("an argument that changes sends one request; the text keeps its value and Pending is true until the answer", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  const [request] = p.resources();
  assert.equal(request.url, serverUrl("/_templstack/resource/posts.list"));
  assert.deepEqual(request.init.headers, { "Content-Type": "application/json", "X-Templstack-Request": "1" });
  assert.deepEqual([request.init.method, request.init.redirect, request.body], ["POST", "error", [["2"]]]);
  assert.deepEqual(p.texts(), ["first", "busy", ""]);
  respond(request, item("second"));
  await flush();
  assert.deepEqual([p.texts(), p.resources().length, p.errors], [["second", "idle", ""], 1, []]);
});

test("two changes in one handler make one request, for the last value", async (t) => {
  const p = listPage(t);
  click(p);
  click(p);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["3"]]]);
});

test("three bindings reading one set send it once; a set seen before is read from the cache", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "first"), text("c.0", [posts, p0], "first"), text("c.0", [posts, p0], "first"), button("c.13", [p0])], filled);
  click(p);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]]]);
  respond(p.resources()[0], item("second"));
  await flush();
  assert.deepEqual(p.texts(), ["second", "second", "second"]);
  p.owner.signals.get("0").set(1n);
  await flush();
  assert.deepEqual([p.texts(), p.resources().length], [["first", "first", "first"], 1]);
});

// rows shows price for ids 1..n, none in the table.
const rows = (t, n) => resourcePage(t, () => Array.from({ length: n }, (_, i) => text("c.3", ["price.of", String(i + 1)], "")));

test("twenty rows send one request of twenty sets; forty send 32 and 8", async (t) => {
  const twenty = rows(t, 20);
  await flush();
  assert.deepEqual(twenty.resources().map((r) => r.body.length), [20]);
  assert.deepEqual(twenty.resources()[0].body.slice(0, 2), [["1"], ["2"]]);
  const forty = rows(t, 40);
  await flush();
  assert.deepEqual(forty.resources().map((r) => r.body.length), [maxSets, 8]);
  respond(forty.resources()[1], ...Array.from({ length: 8 }, (_, i) => item(`p${33 + i}`)));
  await flush();
  assert.deepEqual(forty.texts().slice(31, 34), ["", "p33", "p34"]);
});

test("debounce: a burst of changes sends one request with the last set, after the delay", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const p = listPage(t, [posts, "debounce=300"]);
  for (let i = 0; i < 5; i++) {
    click(p);
    await flush();
    mock.timers.tick(100);
  }
  assert.deepEqual([p.resources().length, p.texts()[1]], [0, "busy"]);
  mock.timers.tick(199);
  assert.equal(p.resources().length, 0);
  mock.timers.tick(1);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["6"]]], "the sets nothing shows any more are dropped");
  respond(p.resources()[0], item("sixth"));
  await flush();
  assert.deepEqual(p.texts(), ["sixth", "idle", ""]);
});

test("an answer for a superseded request is ignored; a later answer never loses to an earlier one", async (t) => {
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "first"), button("c.5", [posts])], filled);
  click(p);
  await flush();
  click(p);
  await flush();
  const [older, newer] = p.resources();
  assert.deepEqual([older.body, newer.body], [[["1"]], [["1"]]]);
  respond(newer, item("new"));
  await flush();
  respond(older, item("old"));
  await flush();
  assert.deepEqual(p.texts(), ["new"]);
  click(p);
  await flush();
  click(p);
  await flush();
  const [, , third, fourth] = p.resources();
  respond(third, item("third"));
  await flush();
  assert.deepEqual(p.texts(), ["new"], "the older answer of a refreshed set");
  respond(fourth, item("fourth"));
  await flush();
  assert.deepEqual([p.texts(), p.errors], [["fourth"], []]);
});

// failing asks for page 2 and returns the page and its request.
const failing = async (t, options) => {
  const p = listPage(t, posts, filled, options);
  click(p);
  await flush();
  return [p, p.resources()[0]];
};

test("a failed set: Failed says why, the text keeps its value, the other sets land, templstack:error is announced", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.3", [posts, "7"], ""), text("c.0", [posts, p0], "first"), text("c.2", [posts], "")]);
  await flush();
  respond(p.resources()[0], [404], item("one"));
  await flush();
  assert.deepEqual(p.texts(), ["", "one", "status 404"]);
  assert.deepEqual(p.failures, [{ kind: "resource", name: posts, status: 404, reason: "status 404" }]);
  assert.deepEqual(p.errors, []);
});

for (const [name, answer, reason, status] of [
  ["a status", (r) => r.respond(500, "text/plain", "x"), "status 500", 500],
  ["a deadline", (r) => r.respond(503, "text/plain", "x"), "status 503", 503],
  ["a stale build", (r) => r.respond(412, "text/plain", "x", "", { "X-Templstack-Page": "build2" }), "stale page", 412],
  ["the network", (r, p) => noAnswer(p.resources), "network", 0],
  ["a malformed body", (r) => r.respond(200, "application/json", "{"), "malformed response", 200],
  ["a wrong count of items", (r) => respond(r, item("a"), item("b")), "malformed response", 200],
  ["a malformed item", (r) => respond(r, ["i", "x"]), "malformed response", 200],
  ["a 204 without a redirect", (r) => r.respond(204, "", ""), "malformed response", 204],
]) {
  test(`a failure of ${name}: Failed, the value kept, announced; a success clears Failed`, async (t) => {
    withTimers(t);
    const [p, request] = await failing(t);
    await answer(request, p);
    await flush();
    assert.deepEqual(p.texts(), ["first", "idle", reason]);
    assert.deepEqual(p.failures, [{ kind: "resource", name: posts, status, reason }]);
    click(p);
    await flush();
    respond(p.resources().at(-1), item("third"));
    await flush();
    assert.deepEqual([p.texts(), p.errors], [["third", "idle", ""], []]);
  });
}

test("a failed set is not asked again by a rerun, only by a refresh or once nothing shows it", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "first"), button("c.13", [p0]), button("c.5", [posts])], filled);
  click(p);
  await flush();
  p.resources()[0].respond(500, "text/plain", "x");
  await flush();
  assert.equal(p.resources().length, 1, "Pending changed, no loop");
  p.owner.signals.get("0").set(1n);
  await flush();
  p.owner.signals.get("0").set(2n);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]], [["2"]]], "left, then read again: asked again");
  p.resources()[1].respond(500, "text/plain", "x");
  await flush();
  click(p, 1);
  await flush();
  assert.deepEqual(p.resources()[2].body, [["2"]], "a refresh asks");
});

test("a redirect answer is followed as a shard's", async (t) => {
  const went = [];
  $.navigateWith({ go: async (to, options) => went.push([to, options]) });
  t.after(() => $.navigateWith(null));
  const [p, request] = await failing(t);
  request.respond(204, "", "", "", { "X-Templstack-Redirect": "/signin" });
  await flush();
  assert.deepEqual(went, [["/signin", { replace: true, external: true, redirect: true }]]);
  assert.deepEqual([p.texts(), p.failures, p.errors], [["first", "idle", ""], [], []]);
});

test("a resource request counts in the page's busy mark", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const [p, request] = await failing(t);
  mock.timers.tick(busyDelay);
  assert.equal(p.html.hasAttribute(busyAttribute), true);
  respond(request, item("second"));
  await flush();
  assert.equal(p.html.hasAttribute(busyAttribute), false);
});

// countTimers counts the timers set and not yet cleared or run.
const countTimers = (t) => {
  // The real timers come back first: the clock's reset, after, finds them.
  const real = { setTimeout: globalThis.setTimeout, clearTimeout: globalThis.clearTimeout };
  t.after(() => Object.assign(globalThis, real));
  clock(t, { apis: ["setTimeout"] });
  const live = new Set();
  const { setTimeout: set, clearTimeout: clear } = globalThis;
  globalThis.setTimeout = (fn, ms) => {
    const id = set(() => {
      live.delete(id);
      fn();
    }, ms);
    live.add(id);
    return id;
  };
  globalThis.clearTimeout = (id) => {
    live.delete(id);
    clear(id);
  };
  return live;
};

test("leaving the page aborts its requests and stops its timers; their answers change nothing", async (t) => {
  const live = countTimers(t);
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "first"), text("c.0", [["shop.quote", "debounce=300"], p0], "q"), button("c.13", [p0])], filled, { ignoreAbort: true });
  click(p);
  await flush();
  assert.deepEqual([p.resources().length, live.size > 0], [1, true], "a request and a debounce timer");
  p.owner.dispose();
  assert.equal(p.resources()[0].aborted, true);
  respond(p.resources()[0], item("late"));
  await flush();
  mock.timers.tick(1000);
  await flush();
  assert.deepEqual([live.size, p.resources().length, p.texts(), p.errors, p.failures], [0, 1, ["first", "q"], [], []]);
});

test("a navigation's new page starts a new cache, filled from its own table", async (t) => {
  const first = listPage(t);
  click(first);
  await flush();
  respond(first.resources()[0], item("second"));
  await flush();
  first.owner.dispose();
  const second = listPage(t, posts, { r: [[posts, ["1"], "t", "other"]] });
  click(second);
  await flush();
  assert.deepEqual(second.resources().map((r) => r.body), [[["2"]]], "nothing of the old page's cache");
  second.owner.signals.get("0").set(1n);
  await flush();
  assert.deepEqual([second.texts()[0], second.resources().length], ["other", 1]);
});

test("a handler's fetch: the cached value without a request; a miss is sent at once, also when debounced", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const entry = [posts, "debounce=300"];
  const p0 = page0();
  const p = resourcePage(t, () => [button("c.4", [entry, p0]), button("c.13", [p0])], filled);
  click(p);
  await flush();
  assert.deepEqual([seen, p.resources().length], [["first"], 0]);
  click(p, 1);
  click(p);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]]], "no debounce for a handler's read");
  respond(p.resources()[0], item("second"));
  await flush();
  assert.deepEqual([seen, p.errors], [["first", "second"], []]);
});

test("a handler's fetch that fails stops the handler, sets Failed, and is reported as a call's failure", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [button("c.4", [posts, p0]), text("c.2", [posts], ""), button("c.13", [p0])], filled);
  click(p, 1);
  click(p);
  await flush();
  p.resources()[0].respond(404, "text/plain", "x");
  await flush();
  assert.deepEqual([seen, p.texts()], [[], ["status 404"]]);
  assert.deepEqual(p.errors.map(([message, error]) => [message, error.short, error.status]), [["templstack: handler c.4 failed", "status 404", 404]]);
});

test("a handler's fetch passes the run: it stops once the page is left", async (t) => {
  const page = createOwner(new Map());
  const ctx = { resources: resourceCache(page, null, () => new Promise(() => {})) };
  const q = resource(posts, ctx);
  const run = { timers: timersOf(page) };
  const waiting = q.fetch(run, 2n);
  page.dispose();
  await assert.rejects(waiting, (error) => error.disposed === true);
  await assert.rejects(q.fetch(run, 2n), (error) => error.disposed === true);
});

test("a derived value whose set was dropped while nothing showed it asks for it again when read again", async () => {
  const page = createOwner(new Map());
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ body: JSON.parse(init.body), resolve });
    return promise;
  };
  const q = resource(posts, { resources: resourceCache(page, makeDocument(), fetch) });
  const d = computed(() => `${q.get(2n)}!`);
  const shown = [];
  effect(() => shown.push(d.get()))(); // read, then gone before the update ends
  await flush();
  assert.equal(requests.length, 0, "dropped: nothing showed it");
  const stop = effect(() => shown.push(d.get()));
  await flush();
  assert.deepEqual(requests.map((r) => r.body), [[["2"]]]);
  requests[0].resolve({ ok: true, status: 200, headers: { get: () => null }, json: async () => [["t", "two"]] });
  await flush();
  assert.deepEqual(shown, ["two!"]);
  stop();
  page.dispose();
});

test("a second capture of a name with other options is refused", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "first"), text("c.0", [[posts, "debounce=300"], p0], "first")], filled);
  await flush();
  assert.equal(p.errors.length, 1);
  assert.match(p.errors[0][1].message, /resource posts.list has the options "" on this page, not "debounce=300"/);
});

test("malformed captures are refused", () => {
  const ctx = { resources: resourceCache(createOwner(new Map()), null, null) };
  for (const entry of ["", "a b", [posts], [posts, "debounce=0"], [posts, "debounce=10001"], [posts, "every=1000"], [posts, "debounce=5", "x"], 3]) {
    assert.throws(() => resource(entry, ctx), /resource expected/, JSON.stringify(entry));
  }
  assert.equal(typeof resource([posts, "debounce=10000"], ctx).get, "function");
});
