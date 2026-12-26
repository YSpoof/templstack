// What arrives during a debounced wait is owed to it only when nothing under
// way carries it (shardTiming.js owed): with a request really in flight, a
// poll that comes due waits for that request's end, and a frame is followed
// once after it, as without the wait. A change back to the values in flight
// then sends nothing; a wait that ends sends its request, which carries the
// frame: no follow-up after it. Times in milliseconds from the start (fake
// clock, Math.random at 0).
//
// | sequence                                         | requests (time q)                  | end                    |
// |--------------------------------------------------|------------------------------------|------------------------|
// | poll due while a in flight, wait for b, back to a | 5000 "", 9300 a, 15100 a (poll)    | a shown, polling on    |
// | the same, the argument stays b                    | 5000 "", 9300 a (aborted), 10200 b | b shown, polling on    |
// | frame while a in flight, wait for b, back to a    | 0 a, 250 a (the frame's follow-up) | the follow-up's shown  |
// | the same, the argument stays b                    | 0 a (aborted), 300 b               | b's shown, nothing more |
// | poll due, a fails and rests, back to a            | 9300 a, 10100 a (retry), 15100 a   | the retry carries it   |
// | poll due, frame, a cancelled (model)              | 9300, 10200 (the wait's)           | poll after the last end |
// | frame, a fails and rests, the wait ends           | 0 a (aborted), 300 b               | nothing after b's      |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { shardTiming } from "../shardTiming.js";
import { consoleOf, flush, livePage, opened, shard, tick, withClock } from "./liveFake.mjs";

// polled binds the shard "search" over q (signal 0), debounced by 300 and
// polled every 5000; its first poll (5000, "") is answered, then q is set
// to "a" at 9000, whose request (9300) stays in flight. Requests wait for
// the test; each is stamped with its send time (at).
const polled = async (t) => {
  withClock(t);
  const errors = captureErrors(t);
  const net = fakeFetch();
  const fetch = (url, init) => {
    const answer = net.fetch(url, init);
    net.requests.at(-1).at = Date.now();
    return answer;
  };
  const doc = makeDocument(...shard("search", "1", ["debounce=300", "every=5000"], [[0, "t", ""]], h("p", {}, "old")));
  doc.visibilityState = "visible";
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, {}, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  const q = owner.signals.get("0");
  const s = {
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
    fail: async (i) => {
      net.requests[i].fail(new TypeError("Failed to fetch"));
      await flush();
    },
    shown: () => doc.querySelectorAll("p").map((p) => p.textContent),
  };
  await tick(5000);
  await s.ok(0);
  await tick(4000);
  await s.set("a");
  await tick(300);
  return s;
};

test("a poll due while a request is in flight during a wait waits for that request when the change is undone", async (t) => {
  const s = await polled(t);
  await tick(600);
  await s.set("b");
  await tick(100); // 10000: the poll comes due
  await tick(100);
  await s.set("a");
  assert.deepEqual(s.sent(), [[5000, ""], [9300, "a"]], "nothing sent, nothing aborted");
  assert.equal(s.requests[1].aborted, false);
  await s.ok(1);
  await tick(5000);
  assert.deepEqual(s.sent().slice(2), [[15_100, "a"]], "polling goes on from that request's end");
  assert.deepEqual([s.shown(), s.errors], [["a"], []]);
});

test("a poll due while a request is in flight during a wait is carried by the wait's request", async (t) => {
  const s = await polled(t);
  await tick(600);
  await s.set("b");
  await tick(300); // 10000: the poll comes due; 10200: the wait ends
  assert.deepEqual(s.sent(), [[5000, ""], [9300, "a"], [10_200, "b"]]);
  assert.equal(s.requests[1].aborted, true);
  await s.ok(2);
  await tick(5000);
  assert.deepEqual(s.sent().slice(3), [[15_200, "b"]], "polling goes on");
  assert.deepEqual([s.shown(), s.errors], [["b"], []]);
});

// liveShard opens the connection of a page with the live shard "tool.cards"
// over q (signal 0, "a"), debounced by 300; a frame at 0 sends its request
// for "a", which stays in flight. Requests wait for the test.
const liveShard = async (t) => {
  withClock(t);
  const console = consoleOf(t);
  const times = [];
  const stamped = (fetch) => (url, init) => {
    if (String(url).includes("/_templstack/shard/")) times.push(Date.now());
    return fetch(url, init);
  };
  const page = livePage(shard("tool.cards", "1", ["debounce=300", "live=7"], [[0, "t", "a"]], h("p", {}, "cards")), { answer: () => undefined, wrap: stamped });
  page.doc.fragments.set("<p>later</p>", () => [h("p", {}, "later")]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  const q = page.owner.signals.get("0");
  const s = {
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
    answer: async (i, html) => {
      page.requests[i].respond(200, "text/html", html);
      await flush();
    },
    values: () => page.requests.map((r) => r.body.args[0][2]),
    shown: () => page.doc.querySelectorAll("p").map((p) => p.textContent),
  };
  await s.frame(8);
  return s;
};

test("a frame while a request is in flight during a wait is followed once after it when the change is undone", async (t) => {
  const s = await liveShard(t);
  await s.set("b");
  await tick(100);
  await s.frame(9);
  await tick(100);
  await s.set("a");
  assert.deepEqual([s.times, s.page.requests[0].aborted], [[0], false], "nothing sent, nothing aborted");
  await tick(50);
  await s.answer(0, "<p>new</p>");
  assert.deepEqual([s.times, s.values()], [[0, 250], ["a", "a"]], "the frame's follow-up");
  await s.answer(1, "<p>later</p>");
  await tick(10_000);
  assert.deepEqual([s.page.requests.length, s.shown(), s.page.state(), s.console], [2, ["later"], "open", []]);
});

test("a frame while a request is in flight during a wait is carried by the wait's request", async (t) => {
  const s = await liveShard(t);
  await s.set("b");
  await tick(100);
  await s.frame(9);
  await tick(200);
  assert.deepEqual([s.times, s.values(), s.page.requests[0].aborted], [[0, 300], ["a", "b"], true]);
  await s.answer(1, "<p>later</p>");
  await tick(10_000);
  assert.deepEqual([s.page.requests.length, s.shown(), s.page.state(), s.console], [2, ["later"], "open", []], "no follow-up after the wait's request");
});

test("a poll due while a request is in flight during a wait is carried by its retry when it rests and the change is undone", async (t) => {
  const s = await polled(t);
  await tick(600);
  await s.set("b");
  await tick(100); // 10000: the poll comes due
  await s.fail(1); // no answer: the request rests
  await s.set("a");
  assert.deepEqual(s.sent(), [[5000, ""], [9300, "a"]], "nothing sent by the change");
  await tick(100);
  assert.deepEqual(s.sent().slice(2), [[10_100, "a"]], "the retry");
  await s.ok(2);
  await tick(5000);
  assert.deepEqual(s.sent().slice(3), [[15_100, "a"]], "polling goes on from the retry's end");
  assert.deepEqual([s.shown(), s.errors], [["a"], []]);
});

test("a frame while a request is in flight during a wait moves to the wait's request when that one rests", async (t) => {
  const s = await liveShard(t);
  await s.set("b");
  await tick(100);
  await s.frame(9);
  await tick(160);
  s.page.requests[0].fail(new TypeError("Failed to fetch")); // 260: it rests
  await flush();
  await tick(40);
  assert.deepEqual([s.times, s.values(), s.page.requests[0].aborted], [[0, 300], ["a", "b"], true]);
  await s.answer(1, "<p>later</p>");
  await tick(10_000);
  assert.deepEqual([s.page.requests.length, s.shown(), s.page.state(), s.console], [2, ["later"], "open", []], "nothing after the wait's request");
});

// model binds a shardTiming over a model of shardSend.js's requests, with
// words: queue and quiet send after the current task, aborting the request
// under way, whose end then never comes; end() ends the one under way, as
// its answer or its cancel does (shardSend.js cancel: ended, no failure).
// sent holds the send times; push(done) is a frame whose turn came, and
// asks again at once when one more is to follow (liveFrames.js, places free).
const model = (t, words) => {
  withClock(t);
  const owner = { disposed: false, onDispose: () => {} };
  const doc = makeDocument(comment("start"), comment("end"));
  const [start, end] = doc.childNodes;
  let queued = false;
  let flight = null;
  const sent = [];
  const send = () => {
    if (!queued) return;
    queued = false;
    flight = Date.now();
    sent.push(flight);
  };
  const queue = () => {
    queued = true;
    queueMicrotask(send);
  };
  const timing = shardTiming({
    ctx: { owner, dev: false },
    label: "shard x",
    start,
    end,
    words: new Map(words),
    queue,
    quiet: queue,
    wait: () => {},
    idle: () => !queued && flight === null,
    underWay: () => !queued && flight !== null,
    covered: () => queued,
  });
  const push = (done) => timing.pushed(done, () => push(done));
  return {
    timing,
    sent,
    push,
    end: async () => {
      flight = null;
      timing.ended(true);
      await flush();
    },
  };
};

test("a cancel during a wait with a poll due and a frame pending reschedules the poll and leaves the frame to the wait's request", async (t) => {
  const m = model(t, [["debounce", 300], ["every", 5000]]);
  m.timing.bound();
  await tick(5000);
  await m.end(); // the next poll comes due at 10000
  await tick(4000);
  m.timing.changed();
  await tick(300); // 9300: a request
  await tick(600);
  m.timing.changed(); // 9900: a wait
  await tick(100); // 10000: the poll comes due
  await tick(100);
  const done = [];
  m.push(() => done.push(Date.now())); // 10100: a frame
  await tick(50);
  await m.end(); // 10150: cancelled
  assert.deepEqual([m.sent, done], [[5000, 9300], [10_100, 10_150]], "the wait owes the frame, which holds no place");
  await tick(50);
  assert.deepEqual(m.sent.slice(2), [10_200], "the wait's request");
  await tick(100);
  await m.end();
  await tick(5000);
  assert.deepEqual(m.sent.slice(3), [15_300], "the poll, at the interval after it");
});

// A frame's request holds one place among the live connection's requests
// until its done (liveFrames.js pump); a frame that arrives while it is under
// way holds none. The wait's request that replaces it keeps its place.
test("a frame's follow-up moved to a wait's request leaves one place held with it", async (t) => {
  const m = model(t, [["debounce", 300]]);
  const done = [];
  m.push(() => done.push(["F0", Date.now()])); // 0: its request
  await flush();
  m.timing.changed(); // a wait
  await tick(100);
  m.push(() => done.push(["F1", Date.now()])); // 100: one more after it
  await tick(200); // 300: the wait's request replaces it
  assert.deepEqual([m.sent, done.length], [[0, 300], 1], "one place held");
  await tick(100);
  await m.end();
  assert.deepEqual(done.map(([frame]) => frame).sort(), ["F0", "F1"], "both done, each once");
  assert.equal(done.at(-1)[1], 400, "the other at the end");
});
