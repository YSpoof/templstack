// Streams that stay open (add-lasting-streams): ping frames, and a stream
// declared with ui.Restart, which Each starts again after it ends or fails.
// setTimeout and Date are fake, and the random part of a wait is 0, so the
// waits are exact.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { busyAttribute, busyDelay } from "../busy.js";
import { procedureEntry } from "../policy.js";
import { streamFrames } from "../stream.js";
import { staleFetch, staleText } from "../stale.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, on } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";

const withTimers = (t) => {
  mock.timers.enable({ apis: ["setTimeout", "Date"] });
  t.mock.method(Math, "random", () => 0);
  t.after(() => mock.timers.reset());
};

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

// The translated form of
// `feed.Each(q.Get(), func(r string) { rows.Set(rows.Get() + "|" + r) }); done.Set(true)`,
// and texts of feed.Pending() and feed.Failed().
// bound is the stream's object of the page bound last, which a page keeps.
let bound = null;
const table = {
  c: [
    [(q, rows, done, s) => ((bound = s), async () => { (await s.each(q.get(), (r) => { rows.set(((rows.get() + "|") + r)); })); done.set(true); }), "sssp"],
    [(s) => String(s.pending()), "p"],
    [(s) => s.failed(), "p"],
  ],
};

const text = (data) => [comment(`ts$ ${data}`)];

// page binds, in an html element, a button that reads the stream of entry
// and the texts of its state; rows is signal 1 and done signal 2. events
// are the details of templstack:error. wrap wraps the page's fetch.
const page = (t, entry = ["feed", "latest", "restart"], wrap = (fetch) => fetch) => {
  const errors = captureErrors(t);
  const streams = streamFetch();
  const { requests } = streams;
  const fetch = wrap(streams.fetch);
  const button = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], entry]) });
  const pending = h("span", {}, text(`c.1 ${JSON.stringify([entry])}`), "false", comment("/ts$"));
  const failed = h("span", {}, text(`c.2 ${JSON.stringify([entry])}`), "", comment("/ts$"));
  const html = h("html", {}, h("body", {}, button, pending, failed));
  const doc = makeDocument(html);
  const events = [];
  const failedAtEvents = [];
  doc.addEventListener("templstack:error", (e) => {
    events.push(e.detail);
    failedAtEvents.push(stream.failed());
  });
  const owner = start(doc, table, { fetch });
  const stream = bound;
  return {
    errors,
    events,
    failedAtEvents,
    requests,
    owner,
    doc,
    rows: owner.signals.get("1"),
    done: owner.signals.get("2"),
    pending: () => pending.textContent,
    failed: () => failed.textContent,
    marked: () => html.hasAttribute(busyAttribute),
    click: () => button.dispatch("click"),
  };
};

const value = (v) => `${JSON.stringify(["value", "t", v])}\n`;
const end = '["end"]\n';
const ping = '["ping"]\n';

// fail answers the latest request with status.
const fail = async (p, status) => {
  p.requests.at(-1).respond(status, "text/plain");
  await flush();
};

// open answers the latest request as a stream with the value v.
const open = async (p, v) => {
  p.requests.at(-1).respond(200);
  p.requests.at(-1).send(value(v));
  await flush();
};

// Requirement "Ping frames".
test("ping frames reach no function and are no failure", async (t) => {
  const p = page(t, "feed");
  p.click();
  await flush();
  p.requests[0].respond(200);
  p.requests[0].send(ping + value("r1") + ping + value("r2") + ping + end);
  p.requests[0].close();
  await flush();
  assert.equal(p.rows.get(), "|r1|r2");
  assert.equal(p.done.get(), true);
  assert.deepEqual(p.errors, []);
  const late = page(t, "feed");
  late.click();
  await flush();
  late.requests[0].respond(200);
  late.requests[0].send(end + ping);
  await flush();
  assert.equal(late.failed(), "malformed stream");
});

// The entries and the frames are the shared table's (the Go side:
// ui/streamlasting_test.go).
test("the payload entry of a restarting stream, and the frames, are the shared table's", () => {
  const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  assert.ok(shared.restartEntries.length >= 8);
  for (const { value, valid } of shared.restartEntries) {
    if (valid) assert.deepEqual(procedureEntry(value), { name: value[0], policy: value[1], restart: true, shards: [] }, JSON.stringify(value));
    else assert.throws(() => procedureEntry(value), /procedure expected/, JSON.stringify(value));
  }
  assert.deepEqual(procedureEntry(["feed", "drop"]), { name: "feed", policy: "drop", restart: false, shards: [] });
  assert.deepEqual(procedureEntry("feed"), { name: "feed", policy: "overlap", restart: false, shards: [] });
  assert.deepEqual(shared.streamFrames, streamFrames);
});

// Scenario "Server ends the stream".
test("a restarting stream starts again after its end; the statements after Each do not run", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await open(p, "a");
  p.requests[0].send(end);
  p.requests[0].close();
  await flush();
  await tick(999);
  assert.equal(p.requests.length, 1);
  await tick(1);
  assert.equal(p.requests.length, 2);
  assert.deepEqual(p.requests[1].body, ["a"]);
  await open(p, "b");
  assert.equal(p.rows.get(), "|a|b");
  assert.equal(p.done.get(), false);
  assert.equal(p.pending(), "true");
  assert.deepEqual([p.errors, p.events], [[], []]);
});

// Scenario "Failures in a row".
test("the wait doubles up to 30 seconds while attempts fail", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  for (const wait of [1000, 2000, 4000, 8000, 16000, 30000, 30000]) {
    const before = p.requests.length;
    await fail(p, 500);
    await tick(wait - 1);
    assert.equal(p.requests.length, before, `before ${wait}`);
    await tick(1);
    assert.equal(p.requests.length, before + 1, `after ${wait}`);
  }
});

// The random part of a wait: at most a tenth of it.
test("the wait has a random part of at most a tenth", async (t) => {
  withTimers(t);
  const p = page(t);
  Math.random.mock.mockImplementation(() => 0.99);
  p.click();
  await flush();
  await fail(p, 500);
  await tick(1098);
  assert.equal(p.requests.length, 1);
  await tick(1);
  assert.equal(p.requests.length, 2);
});

// Scenario "Long attempt", and a short one that does not reset the wait.
test("an attempt open for 30 seconds brings the wait back to 1 second", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 500);
  await tick(1000);
  await fail(p, 500);
  await tick(2000);
  await open(p, "a");
  await tick(29_000);
  p.requests.at(-1).failRead();
  await flush();
  await tick(3999);
  assert.equal(p.requests.length, 3, "a short attempt keeps the wait growing");
  await tick(1);
  assert.equal(p.requests.length, 4);
  await open(p, "b");
  await tick(40_000);
  p.requests.at(-1).send(end);
  p.requests.at(-1).close();
  await flush();
  await tick(1000);
  assert.equal(p.requests.length, 5);
});

// Scenario "Hidden document".
test("a wait that ends while the document is hidden lasts until it shows", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 503);
  p.doc.visibilityState = "hidden";
  p.doc.dispatchEvent({ type: "visibilitychange", target: p.doc });
  await tick(60_000);
  assert.equal(p.requests.length, 1);
  p.doc.visibilityState = "visible";
  p.doc.dispatchEvent({ type: "visibilitychange", target: p.doc });
  await flush();
  assert.equal(p.requests.length, 2);
});

// A document shown again before the wait ended waits for the rest of it.
test("a document hidden and shown during the wait does not cut it short", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 503);
  p.doc.visibilityState = "hidden";
  p.doc.dispatchEvent({ type: "visibilitychange", target: p.doc });
  p.doc.visibilityState = "visible";
  p.doc.dispatchEvent({ type: "visibilitychange", target: p.doc });
  await tick(999);
  assert.equal(p.requests.length, 1);
  await tick(1);
  assert.equal(p.requests.length, 2);
});

// Scenario "Released while waiting".
test("no attempt after the page part was released", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 500);
  p.owner.dispose();
  await tick(60_000);
  assert.equal(p.requests.length, 1);
  assert.equal(p.errors.length, 0);
  const held = page(t);
  held.click();
  await flush();
  await open(held, "a");
  held.owner.dispose();
  await tick(60_000);
  assert.deepEqual([held.requests.length, held.requests[0].aborted, held.errors.length], [1, true, 0]);
});

// Scenario "Replaced": only the newer Each goes on.
test("a newer Each of a latest stream ends the restarts of the older", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 500);
  p.click();
  await flush();
  assert.equal(p.requests.length, 2);
  await open(p, "new");
  await tick(60_000);
  assert.equal(p.requests.length, 2);
  assert.equal(p.rows.get(), "|new");
  assert.deepEqual(p.errors, []);
});

// A dropping stream ignores an Each while it waits to start again.
test("a dropping restarting stream drops an Each during its wait", async (t) => {
  withTimers(t);
  const p = page(t, ["feed", "drop", "restart"]);
  p.click();
  await flush();
  await fail(p, 500);
  p.click();
  await flush();
  assert.equal(p.requests.length, 1);
  await tick(1000);
  assert.equal(p.requests.length, 2);
});

// Scenario "Refused", for a first failure and after a run of failures.
test("a 4xx other than 408 and 429 stops the restarts as a failure", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 403);
  await tick(60_000);
  assert.deepEqual([p.requests.length, p.failed(), p.pending(), p.done.get()], [1, "status 403", "false", false]);
  assert.equal(p.events.length, 1);
  assert.equal(p.errors.length, 1);
  const later = page(t);
  later.click();
  await flush();
  await fail(later, 429);
  await tick(1000);
  await fail(later, 408);
  await tick(2000);
  await fail(later, 404);
  await tick(60_000);
  assert.deepEqual([later.requests.length, later.failed(), later.pending()], [3, "status 404", "false"]);
  assert.deepEqual(later.events.map((e) => e.status), [429], "one event for the run");
});

// The redirect of an attempt is followed and ends the restarts; the
// function's own error ends them too.
test("a redirect or the function's error ends the restarts", async (t) => {
  withTimers(t);
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back() {} });
  t.after(() => $.navigateWith(null));
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 500);
  await tick(1000);
  p.requests[1].respond(204, "", { "X-Templstack-Redirect": "/login" });
  await flush();
  await tick(60_000);
  assert.deepEqual([followed, p.requests.length, p.errors.length], [["/login"], 2, 0]);
  const throwing = { ...table, c: [[(q, rows, done, s) => async () => { (await s.each(q.get(), () => { throw new $.Panic("boom"); })); }, "sssp"], ...table.c.slice(1)] };
  const errors = captureErrors(t);
  const { fetch, requests } = streamFetch();
  const button = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], ["feed", "latest", "restart"]]) });
  start(makeDocument(button), throwing, { fetch });
  button.dispatch("click");
  await flush();
  requests[0].respond(200);
  requests[0].send(value("x"));
  await flush();
  await tick(60_000);
  assert.equal(requests.length, 1);
  assert.match(String(errors.at(-1)?.[1]), /boom/);
});

// Scenario "Failing then open".
test("Pending stays true, Failed shows the last failure until an answer opens, one event per run", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 503);
  assert.deepEqual([p.pending(), p.failed()], ["true", "status 503"]);
  await tick(1000);
  assert.deepEqual([p.pending(), p.failed()], ["true", "status 503"]);
  await fail(p, 503);
  await tick(2000);
  assert.deepEqual([p.pending(), p.failed()], ["true", "status 503"]);
  await open(p, "x");
  assert.deepEqual([p.pending(), p.failed()], ["true", ""]);
  assert.deepEqual(p.events, [{ kind: "stream", name: "feed", status: 503, reason: "status 503" }]);
  // A new run of failures, after the answer opened, is announced again.
  p.requests[2].send('["fail"]\n');
  await flush();
  assert.deepEqual([p.events.length, p.events[1].reason, p.events[1].status], [2, "stream failed", 200]);
  // Failed() was set when each event reached its listener.
  assert.deepEqual(p.failedAtEvents, ["status 503", "stream failed"]);
  assert.deepEqual(p.errors, []);
});

// Requirement "Busy mark of a restarting stream".
test("a restarting stream holds the busy mark only while it connects", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await tick(busyDelay);
  assert.equal(p.marked(), true, "connecting");
  await open(p, "a");
  assert.equal(p.marked(), false, "open");
  await tick(60_000);
  assert.equal(p.marked(), false, "open for a minute");
  p.requests[0].failRead();
  await flush();
  for (let i = 0; i < 5; i++) {
    await tick(1000 * 2 ** i - 1);
    assert.equal(p.marked(), false, "waiting");
    await tick(1);
    await fail(p, 500);
  }
  await tick(30_000 - 1);
  assert.equal(p.marked(), false, "a 30 s wait");
  await tick(1);
  await tick(busyDelay);
  assert.equal(p.marked(), true, "connecting again");
  p.owner.dispose();
  await flush();
  assert.equal(p.marked(), false, "released");
});

// An attempt the server has not answered yet (its fetch unresolved, as for
// a function that waits before its first value: the server sends headers
// with the first frame) is still connecting: the busy mark and the last
// failure stay until its answer comes.
test("an attempt without an answer yet keeps the busy mark and the last failure", async (t) => {
  withTimers(t);
  const p = page(t);
  p.click();
  await flush();
  await fail(p, 503);
  await tick(1000);
  assert.equal(p.requests.length, 2);
  await tick(busyDelay);
  assert.deepEqual([p.marked(), p.pending(), p.failed()], [true, "true", "status 503"]);
  await tick(14_000);
  assert.deepEqual([p.marked(), p.failed()], [true, "status 503"]);
  await open(p, "a");
  assert.deepEqual([p.marked(), p.failed(), p.rows.get()], [false, "", "|a"]);
});

const ended = '["shutdown"]\n';

// A ["shutdown"] frame restarts a restarting stream quietly, after a wait
// spread over 0 to 5 seconds; a failure after it is announced as usual,
// with the wait back to 1 second.
test("the server's end restarts a restarting stream quietly, after a spread wait", async (t) => {
  withTimers(t);
  const p = page(t);
  Math.random.mock.mockImplementation(() => 0.5);
  p.click();
  await flush();
  await open(p, "a");
  p.requests[0].send(ended);
  await flush();
  assert.deepEqual([p.failed(), p.pending(), p.events, p.errors], ["", "true", [], []]);
  await tick(2499);
  assert.equal(p.requests.length, 1);
  await tick(1);
  assert.equal(p.requests.length, 2);
  await fail(p, 502);
  assert.deepEqual([p.failed(), p.events.length], ["status 502", 1]);
  // 1 second and its random part, a tenth at most.
  await tick(1049);
  assert.equal(p.requests.length, 2);
  await tick(1);
  assert.equal(p.requests.length, 3);
});

// A stream without Restart reads ["shutdown"] as a failure, as before.
test("a stream without Restart fails at the server's end", async (t) => {
  const p = page(t, "feed");
  p.click();
  await flush();
  await open(p, "a");
  p.requests[0].send(ended);
  await flush();
  assert.deepEqual([p.failed(), p.pending(), p.done.get(), p.events.length, p.errors.length], ["stream failed", "false", false, 1, 1]);
});

const storage = () => {
  const items = new Map();
  return { getItem: (k) => items.get(k) ?? null, setItem: (k, v) => items.set(k, String(v)) };
};

// A restart attempt answered 412 by a server of another build reloads the
// page once, and its request never settles: no retry loop. A page the
// visitor kept stops the restarts as a stale page.
test("a 412 of another build reloads the page, without restarts", async (t) => {
  withTimers(t);
  for (const goes of [true, false]) {
    let reloads = 0;
    const view = { sessionStorage: storage() };
    const p = page(t, undefined, (fetch) =>
      staleFetch(fetch, "b1", view, async () => {
        reloads++;
        return goes;
      }),
    );
    p.click();
    await flush();
    await fail(p, 500);
    await tick(1000);
    p.requests[1].respond(412, "text/plain", { "X-Templstack-Page": "b2" });
    await flush();
    await tick(60_000);
    assert.equal(p.requests.length, 2, `goes ${goes}`);
    assert.equal(reloads, 1);
    assert.deepEqual([p.failed(), p.pending()], goes ? ["status 500", "true"] : [staleText, "false"]);
  }
});

// A fetch that rejects (no answer, no status) is a failure that restarts.
test("a rejected fetch starts the stream again", async (t) => {
  withTimers(t);
  let rejects = 1;
  const p = page(t, undefined, (fetch) => (url, init) => (rejects-- > 0 ? Promise.reject(new TypeError("Failed to fetch")) : fetch(url, init)));
  p.click();
  await flush();
  assert.deepEqual([p.failed(), p.events.map((e) => e.status)], ["network", [0]]);
  await tick(1000);
  assert.equal(p.requests.length, 1);
  await open(p, "a");
  assert.deepEqual([p.failed(), p.rows.get()], ["", "|a"]);
});

// Two entries of one stream that differ in Restart only: the message names
// the option.
test("an entry that gives a stream another restart skips its binding, naming ui.Restart", async (t) => {
  const errors = captureErrors(t);
  const { fetch } = streamFetch();
  const first = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], ["feed", "latest"]]) });
  const second = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], ["feed", "latest", "restart"]]) });
  start(makeDocument(first, second), table, { fetch });
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /policy latest on this page, not latest with ui.Restart/);
});
