// A change covered by the request that carries its values sends nothing
// (shardTiming.js changed, shardSend.js covered), unless something else was
// folded into its debounced wait: a poll or a frame skipped for the wait is
// owed to it, and the change back sends the waiting request after all.
// Times in milliseconds from the start (fake clock, Math.random at 0).
//
// | sequence                                          | requests (time q)                      | end                        |
// |---------------------------------------------------|----------------------------------------|----------------------------|
// | 1 poll due during a wait, change back             | 5000 "" ok, 10100 "" ok, 15100 "" poll | polling goes on            |
// | 1 hidden poll shown during a wait, change back    | 5000 "" ok, 10200 "" ok, 15200 "" poll | polling goes on            |
// | 2 live frame during a wait, change back           | 0 a ok (frame), 200 a ok               | the frame's data shown     |
// | 3 v under way, a value too large, v again         | 0 v (aborted), 0 v ok                  | v shown                    |
// | 4 frame during a try, the try rests, a frame      | 0 x, 50 ok: no request after it        | new shown                  |
// | frame while a retry waits, debounced shard        | 0 x, 50 ok: no debounce, no retry      | new shown                  |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { consoleOf, flush, livePage, opened, shard, tick, withClock } from "./liveFake.mjs";

// page binds the shard "search" over q (signal 0) with words. Requests wait
// for the test; each is stamped with its send time (at).
const page = (t, words) => {
  withClock(t);
  const errors = captureErrors(t);
  const net = fakeFetch();
  const fetch = (url, init) => {
    const answer = net.fetch(url, init);
    net.requests.at(-1).at = Date.now();
    return answer;
  };
  const doc = makeDocument(...shard("search", "1", words, [[0, "t", ""]], h("p", {}, "old")));
  doc.visibilityState = "visible";
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, {}, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  const q = owner.signals.get("0");
  return {
    doc,
    errors,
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
    visibility: async (state) => {
      doc.visibilityState = state;
      doc.dispatch("visibilitychange");
      await flush();
    },
    shown: () => doc.querySelectorAll("p").map((p) => p.textContent),
  };
};

test("1: a poll skipped for a debounced wait is sent when the change is undone", async (t) => {
  const s = page(t, ["debounce=300", "every=5000"]);
  await tick(5000);
  await s.ok(0);
  await tick(4900);
  await s.set("w");
  await tick(100);
  assert.equal(s.requests.length, 1, "the poll waits for the debounce");
  await tick(100);
  await s.set("");
  assert.deepEqual(s.sent(), [[5000, ""], [10_100, ""]], "the owed request goes");
  await s.ok(1);
  await tick(5000);
  assert.deepEqual(s.sent().slice(2), [[15_100, ""]], "polling goes on");
  assert.deepEqual(s.errors, []);
});

test("1: a hidden poll shown during a debounced wait is sent when the change is undone", async (t) => {
  const s = page(t, ["debounce=300", "every=5000"]);
  await tick(5000);
  await s.ok(0);
  await s.visibility("hidden");
  await tick(5000);
  await s.set("w");
  await tick(100);
  await s.visibility("visible");
  assert.equal(s.requests.length, 1, "the due poll waits for the debounce");
  await tick(100);
  await s.set("");
  assert.deepEqual(s.sent(), [[5000, ""], [10_200, ""]], "the owed request goes");
  await s.ok(1);
  await tick(5000);
  assert.deepEqual(s.sent().slice(2), [[15_200, ""]], "polling goes on");
  assert.deepEqual(s.errors, []);
});

test("3: a request aborted by one too large to send no longer covers its values", async (t) => {
  const s = page(t, []);
  await s.set("v");
  await s.set("x".repeat(1 << 20));
  assert.equal(s.requests[0].aborted, true);
  assert.equal(s.errors.length, 1, "too large, reported");
  await s.set("v");
  assert.deepEqual(s.sent(), [[0, "v"], [0, "v"]], "v is asked again");
  await s.ok(1);
  assert.deepEqual(s.shown(), ["v"]);
});

// livePage stamps no times: stamped records the send time of each shard
// request in times.
const stamped = (times) => (fetch) => (url, init) => {
  if (String(url).includes("/_templstack/shard/")) times.push(Date.now());
  return fetch(url, init);
};

// liveShard opens the connection of a page with the live shard "tool.cards"
// over q (signal 0) with words, debounced by default; requests wait for
// the test.
const liveShard = async (t, words = ["debounce=300"]) => {
  withClock(t);
  const console = consoleOf(t);
  const times = [];
  const page = livePage(shard("tool.cards", "1", [...words, "live=7"], [[0, "t", "a"]], h("p", {}, "cards")), { answer: () => undefined, wrap: stamped(times) });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  const q = page.owner.signals.get("0");
  return {
    page,
    console,
    times,
    frame: async (gen) => {
      page.live[0].send(`["refresh","tool.cards",${gen}]\n`);
      await flush();
    },
    set: async (value) => {
      q.set(value);
      await flush();
    },
    values: () => page.requests.map((r) => r.body.args[0][2]),
    shown: () => page.doc.querySelectorAll("p").map((p) => p.textContent),
  };
};

test("2: a live frame skipped for a debounced wait is sent when the change is undone", async (t) => {
  const s = await liveShard(t);
  await s.frame(8);
  s.page.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  await s.set("b");
  await tick(100);
  await s.frame(9);
  assert.equal(s.page.requests.length, 1, "the frame waits for the debounce");
  await tick(100);
  await s.set("a");
  assert.deepEqual([s.times, s.values()], [[0, 200], ["a", "a"]], "the owed request goes");
  s.page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  await tick(10_000);
  assert.deepEqual([s.page.requests.length, s.shown(), s.page.state(), s.console], [2, ["new"], "open", []]);
});

test("4: a frame sent in a resting retry's place takes the follow-up an earlier frame asked for", async (t) => {
  const s = await liveShard(t, []);
  await s.frame(8);
  await tick(10);
  await s.frame(9);
  await tick(10);
  s.page.requests[0].fail(new TypeError("Failed to fetch"));
  await flush();
  await tick(30);
  await s.frame(10);
  assert.deepEqual(s.times, [0, 50]);
  s.page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  await tick(10_000);
  assert.deepEqual([s.times, s.shown(), s.page.state(), s.console], [[0, 50], ["new"], "open", []]);
});

test("a frame while a debounced shard's retry waits is sent at once, without the debounce", async (t) => {
  const s = await liveShard(t);
  await s.frame(8);
  s.page.requests[0].fail(new TypeError("Failed to fetch"));
  await flush();
  await tick(50);
  await s.frame(9);
  assert.deepEqual(s.times, [0, 50]);
  s.page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  await tick(10_000);
  assert.deepEqual([s.times, s.shown(), s.page.state(), s.console], [[0, 50], ["new"], "open", []]);
});
