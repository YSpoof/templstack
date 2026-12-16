// When a shard asks the server (add-shard-options): debounce, polling, lazy
// loading, with node's fake timers, a fake IntersectionObserver and the fake
// DOM's visibility.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { reactive, start } from "./testStart.mjs";
import { optionLimits } from "../shardMarker.js";
import { pollLimits } from "../shardTiming.js";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";

const shards = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));

const shard = (name, instance, words, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

const table = {
  a: [
    [(r) => (r.pending() ? "busy" : "idle"), "h"], // a.0: the shard's state as text
    [(list) => () => { list.refresh(); }, "h"], // a.1: a refresh
  ],
};
// withTimers enables fake setTimeout for the test, and a random source
// that gives random (0 by default: no offset of the first poll).
const withTimers = (t, random = 0) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.mock.method(Math, "random", () => random);
  t.after(() => mock.timers.reset());
};

// tick advances the fake clock by ms and lets the answers settle.
const tick = async (ms) => {
  mock.timers.tick(ms);
  await settle();
  await settle();
};

// page binds a document with nodes; every shard request is answered at
// once with "<p>new</p>" unless answer says otherwise.
const page = (nodes, answer = () => [200, "text/html", "<p>new</p>"], options = {}) => {
  const { fetch, requests } = fakeFetch(answer);
  const loads = fakeFetch(answer);
  const doc = makeDocument(...nodes);
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const owner = start(doc, table, { fetch, loadFetch: options.separateLoads ? loads.fetch : fetch, dev: options.dev ?? false });
  return { doc, owner, requests, loads: loads.requests };
};

test("the limits of the option words are the shared table's", () => {
  const { pollMinMs, pollMaxMs, liveFrameMs, liveNames, liveLineBytes, liveRequests, liveQueued, liveStreams, ...options } = shards.limits;
  assert.deepEqual(optionLimits, options);
  assert.deepEqual(pollLimits, { pollMinMs, pollMaxMs });
});

// Scenario "Burst of keystrokes".
test("a debounced shard sends one request after the last change", async (t) => {
  withTimers(t);
  const { owner, requests } = page([shard("search", "1", ["debounce=300"], [[0, "t", ""]])]);
  const q = owner.signals.get("0");
  for (const text of ["g", "go", "gol", "gola", "golan", "golang"]) {
    q.set(text);
    await settle(); // the update that sees the change
    await tick(100);
  }
  assert.equal(requests.length, 0);
  assert.equal(q.get(), "golang", "the signal updates at once");
  await tick(199);
  assert.equal(requests.length, 0);
  await tick(1);
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "t", "golang"]]);
});

// Scenario "Spinner while typing".
test("a debounced shard is pending from the change", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(reactive("a.0", ["search"], "idle"), shard("search", "1", ["debounce=300"], [[0, "t", ""]]));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("g");
  await settle();
  assert.equal(doc.textContent, "busy");
  await tick(300);
  assert.equal(requests.length, 1);
  assert.equal(doc.textContent, "busy");
  requests[0].respond(200, "text/html", "<p>new</p>");
  await settle();
  assert.equal(doc.textContent, "idlenew");
});

// Scenario "Refresh skips the delay".
test("a refresh sends at once and ends a debounced wait", async (t) => {
  withTimers(t);
  const click = h("button", { ...on("click", "a.1", ["search"]) });
  const { owner, requests } = page([click, shard("search", "1", ["debounce=300"], [[0, "t", ""]])]);
  owner.signals.get("0").set("g");
  await tick(100);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "t", "g"]]);
  await tick(1000);
  assert.equal(requests.length, 1, "nothing when the delay would have ended");
});

// Loads and polls do not wait for the debounce; a change does, and goes
// through the ordinary fetch.
test("a debounced shard's load and polls go out at once, its changes after the delay", async (t) => {
  withTimers(t);
  const deferred = page([shard("feed", "1", ["defer", "debounce=300"], [])], undefined, { separateLoads: true });
  await settle();
  assert.equal(deferred.loads.length, 1, "the load at once");
  const polled = page([shard("feed", "1", ["debounce=300", "every=5000"], [[0, "t", ""]])], undefined, { separateLoads: true });
  await tick(5000);
  assert.equal(polled.loads.length, 1, "the poll at once");
  polled.owner.signals.get("0").set("x");
  await settle();
  await tick(300);
  assert.equal(polled.loads.length, 1);
  assert.equal(polled.requests.length, 1, "the change through fetch");
});

// Scenario "Live counter".
test("a polled shard renders again at its interval, through loadFetch", async (t) => {
  withTimers(t);
  const { requests, loads } = page([shard("stats", "1", ["every=5000"], [])], undefined, { separateLoads: true });
  await tick(4999);
  assert.equal(loads.length, 0);
  await tick(1);
  assert.equal(loads.length, 1);
  await tick(5000);
  await tick(5000);
  assert.equal(loads.length, 3);
  assert.equal(requests.length, 0, "a poll keeps navigation's prefetched pages");
});

// Instances do not poll in step: the first poll comes up to a tenth of the
// interval later, by chance; the next ones at the interval.
test("the first poll is offset by a random part of a tenth of the interval", async (t) => {
  withTimers(t, 0.5);
  const { requests } = page([shard("stats", "1", ["every=5000"], [])]);
  await tick(5249);
  assert.equal(requests.length, 0);
  await tick(1);
  assert.equal(requests.length, 1);
  await tick(5000);
  assert.equal(requests.length, 2);
});

test("a poll never overlaps a request under way", async (t) => {
  withTimers(t);
  const { owner, requests } = page([shard("stats", "1", ["every=5000"], [[0, "i", "0"]])], () => null);
  await tick(4000);
  owner.signals.get("0").set(1n); // a request that stays under way
  await settle();
  assert.equal(requests.length, 1);
  await tick(20_000);
  assert.equal(requests.length, 1);
  requests[0].respond(200, "text/html", "<p>new</p>");
  await settle();
  await tick(5000);
  assert.equal(requests.length, 2, "the next poll counts from the end");
});

// Scenario "Hidden tab".
test("no poll while the document is hidden; one when it shows", async (t) => {
  withTimers(t);
  const { doc, requests } = page([shard("stats", "1", ["every=5000"], [])]);
  doc.visibilityState = "hidden";
  await tick(60_000);
  assert.equal(requests.length, 0);
  doc.visibilityState = "visible";
  doc.dispatch("visibilitychange");
  await settle();
  assert.equal(requests.length, 1);
});

// Scenario "Failures".
test("failures double the wait up to 8 times the interval; a success resets it", async (t) => {
  withTimers(t);
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  let fail = true;
  const { requests } = page([shard("stats", "1", ["every=5000"], [])], () => (fail ? [500, "text/plain", ""] : [200, "text/html", "<p>new</p>"]));
  const times = [];
  let clock = 0;
  const advance = async (ms) => {
    clock += ms;
    await tick(ms);
  };
  for (let i = 0; i < 200 && times.length < 5; i++) {
    const before = requests.length;
    await advance(1000);
    if (requests.length > before) times.push(clock);
  }
  assert.deepEqual(times, [5000, 15_000, 35_000, 75_000, 115_000]);
  fail = false;
  await advance(40_000);
  assert.equal(requests.length, 6);
  await advance(5000);
  assert.equal(requests.length, 7);
});

// A tab left open after sign-out: a 4xx other than 408 and 429 (also the
// refusals 400 and 413) stops the polling until the next change or refresh;
// 408, 429 and 5xx back off.
test("a poll answered with a 4xx stops polling until a change; 408, 429 and 500 back off", async (t) => {
  withTimers(t);
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  for (const status of [400, 401, 403, 404, 413]) {
    let answer = [status, "text/plain", ""];
    const { owner, requests } = page([shard("stats", "1", ["every=5000"], [[0, "i", "0"]])], () => answer);
    await tick(5000);
    assert.equal(requests.length, 1);
    await tick(600_000);
    assert.equal(requests.length, 1, `stopped after ${status}`);
    answer = [200, "text/html", "<p>new</p>"]; // signed in again
    owner.signals.get("0").set(1n);
    await settle();
    assert.equal(requests.length, 2, "a change asks again");
    await tick(5000);
    assert.equal(requests.length, 3, "and polling resumes");
  }
  for (const status of [408, 429, 500]) {
    const { requests } = page([shard("stats", "1", ["every=5000"], [])], () => [status, "text/plain", ""]);
    await tick(5000);
    await tick(10_000);
    assert.equal(requests.length, 2, `backs off after ${status}`);
  }
});

// A kept stale page (add-build-check): its poll is answered 412 naming
// another build; the poll stops.
test("a poll of a kept stale page stops after its 412", async (t) => {
  withTimers(t);
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  const { fetch, requests } = fakeFetch(() => [412, "text/plain", "", "", { "X-Templstack-Page": "b2" }]);
  const doc = makeDocument(shard("stats", "1", ["every=5000"], []));
  start(doc, table, { fetch });
  await tick(5000);
  assert.equal(requests.length, 1);
  await tick(600_000);
  assert.equal(requests.length, 1, "no poll after the stale answer");
});

test("a release during a debounce wait sends nothing and ends the pending state", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(reactive("a.0", ["search"], "idle"), shard("search", "1", ["debounce=300"], [[0, "t", ""]]));
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("g");
  await settle();
  assert.equal(doc.textContent, "busy");
  owner.dispose();
  await tick(1000);
  assert.equal(requests.length, 0);
});

test("a polled shard's own render again keeps one poll timer", async (t) => {
  withTimers(t);
  const { owner, requests } = page([shard("stats", "1", ["every=5000"], [[0, "i", "0"]])]);
  await tick(2000);
  owner.signals.get("0").set(1n); // its own render again, answered at once
  await settle();
  await settle();
  assert.equal(requests.length, 1);
  await tick(4999);
  assert.equal(requests.length, 1, "the first timer was replaced");
  await tick(1);
  assert.equal(requests.length, 2);
  await tick(4999);
  assert.equal(requests.length, 2);
});

test("a poll racing a change: the change supersedes it, one timer follows", async (t) => {
  withTimers(t);
  const { owner, requests } = page([shard("stats", "1", ["every=5000"], [[0, "i", "0"]])], () => null);
  await tick(5000);
  assert.equal(requests.length, 1, "the poll is under way");
  owner.signals.get("0").set(1n);
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(requests[0].aborted, true);
  requests[1].respond(200, "text/html", "<p>new</p>");
  await settle();
  await settle();
  await tick(5000);
  assert.equal(requests.length, 3);
  await tick(4999);
  assert.equal(requests.length, 3);
});

test("a poll answered with a redirect follows it", async (t) => {
  withTimers(t);
  const $ = await import("../expr.js");
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  page([shard("stats", "1", ["every=5000"], [])], () => [204, "", "", "", { "X-Templstack-Redirect": "/login" }]);
  await tick(5000);
  await settle();
  assert.deepEqual(followed, ["/login"]);
});

// Scenario "Released" and "Instance replaced".
test("a released instance stops polling and leaves no listener or timer", async (t) => {
  withTimers(t);
  const { owner, requests, doc } = page([shard("stats", "1", ["every=5000"], [])]);
  owner.dispose();
  await tick(60_000);
  doc.dispatch("visibilitychange");
  await settle();
  assert.equal(requests.length, 0);
});

test("a polled shard's parent rendering again keeps only the new instance's timer", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", r.body.instance === "1" ? "<outer>" : "<p>new</p>"]);
  const doc = makeDocument(shard("outer", "1", [], [[0, "i", "0"]], shard("stats", "1.1", ["every=5000"], [])));
  doc.fragments.set("<outer>", () => shard("stats", "1.1", ["every=5000"], [], "fresh"));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const owner = start(doc, table, { fetch });
  await tick(2000);
  owner.signals.get("0").set(1n);
  await settle();
  await settle();
  const polls = () => requests.filter((r) => r.body.instance === "1.1").length;
  await tick(3000);
  assert.equal(polls(), 0, "the old instance's timer is gone");
  await tick(2000);
  assert.equal(polls(), 1);
});

// Scenario "Below the fold".
test("a lazy shard loads when its fallback comes near the viewport", async (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  FakeIntersectionObserver.instances = [];
  const placeholder = h("div", { id: "placeholder" }, "...");
  const { requests, loads, doc } = page([shard("comments", "1", ["lazy"], [], placeholder)], undefined, { separateLoads: true });
  await settle();
  assert.equal(loads.length + requests.length, 0);
  const [observer] = FakeIntersectionObserver.instances;
  assert.deepEqual(observer.targets, [placeholder]);
  assert.equal(observer.options.rootMargin, "200px");
  observer.intersect(false);
  await settle();
  assert.equal(loads.length, 0);
  observer.intersect();
  await settle();
  assert.equal(loads.length, 1);
  assert.equal(observer.connected, false);
  assert.equal(doc.textContent, "new");
});

// Scenario "No observer", and a fallback without an element.
test("a lazy shard loads at once without IntersectionObserver or without a fallback element", async (t) => {
  delete globalThis.IntersectionObserver;
  const without = page([shard("comments", "1", ["lazy"], [], h("div", {}, "..."))]);
  await settle();
  assert.equal(without.requests.length, 1);
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  const textOnly = page([shard("comments", "1", ["lazy"], [], "loading")]);
  await settle();
  assert.equal(textOnly.requests.length, 1);
});

test("a lazy shard's observer is released with its owner", async (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  FakeIntersectionObserver.instances = [];
  const released = page([shard("comments", "1", ["lazy"], [], h("div", {}, "..."))]);
  released.owner.dispose();
  assert.equal(FakeIntersectionObserver.instances[0].connected, false);
});

// Before its first load a lazy shard has nothing to render again: a refresh
// and argument changes send nothing; the load carries the values of then.
test("a lazy shard ignores refreshes and changes until it is seen", async (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  FakeIntersectionObserver.instances = [];
  const click = h("button", { ...on("click", "a.1", ["comments"]) });
  const { owner, requests, loads } = page([click, shard("comments", "1", ["lazy"], [[0, "t", ""]], h("div", {}, "..."))], undefined, { separateLoads: true });
  owner.signals.get("0").set("x");
  click.dispatch("click");
  await settle();
  assert.equal(requests.length + loads.length, 0);
  FakeIntersectionObserver.instances[0].intersect();
  await settle();
  assert.equal(loads.length, 1);
  assert.deepEqual(loads[0].body.args, [[0, "t", "x"]]);
});

// Scenario "Out of range": the reader refuses it, no timer starts.
test("an option word out of range skips the shard", async (t) => {
  withTimers(t);
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { requests } = page([shard("stats", "1", ["every=10"], [])]);
  await tick(60_000);
  assert.equal(requests.length, 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /every: 10 outside/);
});


// The poll header (add-live-shards): answer gives the X-Templstack-Poll of
// each answer, undefined for none.
const pollPage = (polls, words = ["every=10000"]) => {
  let n = 0;
  return page([shard("jobs", "1", words, [[0, "i", "0"]])], () => {
    const poll = polls[n++];
    return [200, "text/html", "<p>new</p>", "", poll === undefined ? {} : { "X-Templstack-Poll": poll }];
  });
};

// pollTimes advances the clock a second at a time for up to limit ms and
// returns when each request went out.
const pollTimes = async (requests, limit) => {
  const times = [];
  for (let clock = 1000; clock <= limit; clock += 1000) {
    const before = requests.length;
    await tick(1000);
    if (requests.length > before) times.push(clock);
  }
  return times;
};

// Scenario "Fast while a job runs".
test("a poll answered with X-Templstack-Poll: 1000 polls again a second later", async (t) => {
  withTimers(t);
  const { requests } = pollPage(["1000", "1000", "1000"]);
  assert.deepEqual(await pollTimes(requests, 13_000), [10_000, 11_000, 12_000, 13_000]);
});

// Scenario "Answer without the header".
test("an answer without the header goes back to the interval of Every", async (t) => {
  withTimers(t);
  const { requests } = pollPage(["1000", undefined]);
  assert.deepEqual(await pollTimes(requests, 31_000), [10_000, 11_000, 21_000, 31_000]);
});

// Scenario "Malformed value", reported once per instance in development.
test("a malformed X-Templstack-Poll is ignored and reported once", async (t) => {
  withTimers(t);
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  t.after(() => (console.error = original));
  let n = 0;
  const { requests } = page([shard("jobs", "1", ["every=10000"], [])], () => [200, "text/html", "<p>new</p>", "", { "X-Templstack-Poll": ["1e3", "999", "86400001", "01"][n++] ?? "-1" }], { dev: true });
  assert.deepEqual(await pollTimes(requests, 50_000), [10_000, 20_000, 30_000, 40_000, 50_000]);
  assert.equal(errors.length, 1);
  assert.match(errors[0], /jobs.*1e3/);
});

// Scenario "Stopped until refreshed".
test("X-Templstack-Poll: 0 stops polling until a refresh, which takes its answer's interval", async (t) => {
  withTimers(t);
  const { owner, requests } = pollPage(["0", "2000", "2000"]);
  assert.deepEqual(await pollTimes(requests, 60_000), [10_000]);
  owner.signals.get("0").set(1n); // a change asks again
  await settle();
  assert.equal(requests.length, 2);
  assert.deepEqual(await pollTimes(requests, 4000), [2000, 4000]);
});

// Scenario "Stopped shard fails a refresh": zero stays zero after a failure.
test("a stopped shard whose refresh fails schedules no poll", async (t) => {
  withTimers(t);
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  let n = 0;
  const { owner, requests } = page([shard("jobs", "1", ["every=10000"], [[0, "i", "0"]])], () => (n++ === 0 ? [200, "text/html", "<p>new</p>", "", { "X-Templstack-Poll": "0" }] : [500, "text/plain", ""]));
  await tick(10_000);
  owner.signals.get("0").set(1n);
  await settle();
  assert.equal(requests.length, 2);
  assert.deepEqual(await pollTimes(requests, 600_000), []);
});

// The backoff of a failure uses the current interval.
test("failures double the current interval", async (t) => {
  withTimers(t);
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  let n = 0;
  const { requests } = page([shard("jobs", "1", ["every=10000"], [])], () => (n++ === 0 ? [200, "text/html", "<p>new</p>", "", { "X-Templstack-Poll": "1000" }] : [500, "text/plain", ""]));
  assert.deepEqual(await pollTimes(requests, 18_000), [10_000, 11_000, 13_000, 17_000]);
});

// A shard without Every ignores the header.
test("the poll header of a shard without Every starts no poll", async (t) => {
  withTimers(t);
  const { owner, requests } = pollPage(["1000"], []);
  owner.signals.get("0").set(1n);
  await settle();
  assert.deepEqual(await pollTimes(requests, 30_000), []);
});

// Scenario "Live without a generation": the marker is malformed.
test("live without a generation skips the shard", async (t) => {
  withTimers(t);
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { requests } = page([shard("cards", "1", ["every=5000", "live"], [])]);
  await tick(60_000);
  assert.equal(requests.length, 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /live/);
});
