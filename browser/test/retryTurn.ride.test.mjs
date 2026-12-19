// A read sent again after it got no answer (shardTiming.js reread) meets
// the other ways a shard asks: a frame of the live connection, and a ride in
// a procedure's answer (shardSend.js ride), which records no values sent.
// Times in milliseconds from the start (fake clock, Math.random at 0).
//
// | sequence                                  | requests (time)                          | content, state at the end      |
// |-------------------------------------------|------------------------------------------|--------------------------------|
// | E  a frame while a retry waits            | 0 x, 50 frame's ok; the retry dropped    | new, open, no console line     |
// | E  a frame while a retry is under way     | 0 x, 100 retry ok, then the frame's ok   | new, open, no console line     |
// | F  a ride while a retry waits             | 0 x, 50 call (ride) ok; retry dropped    | the ride's content, idle       |
// | F  a ride while a retry is under way      | 0 x, 100 retry (aborted, answered late), | the ride's content, idle       |
// |                                           | 150 call (ride) ok                       |                                |
// | F  after a ride, change away and back     | one request after the ride: not covered  | that answer                    |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { cards, consoleOf, flush, livePage, opened, shard, tick, withClock } from "./liveFake.mjs";

const offline = () => new TypeError("Failed to fetch");
const html = [200, "text/html", "<p>new</p>"];
const stamp = (requests) => requests.map((r) => r.at);

// stamped records the send time of each shard request in times.
const stamped = (times) => (fetch) => (url, init) => {
  if (String(url).includes("/_templstack/shard/")) times.push(Date.now());
  return fetch(url, init);
};

// refreshed opens the connection of a page with one live shard, sends a
// refresh frame of it at time 0, and fails that request without an answer.
const refreshed = async (t) => {
  withClock(t);
  const console = consoleOf(t);
  const times = [];
  const page = livePage([cards(7)], { answer: () => undefined, wrap: stamped(times) });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["refresh","tool.cards",9]\n');
  await flush();
  page.requests[0].fail(offline());
  await flush();
  const shown = () => page.doc.querySelectorAll("p").map((p) => p.textContent);
  const frame = async (gen) => {
    page.live[0].send(`["refresh","tool.cards",${gen}]\n`);
    await flush();
  };
  return { page, console, shown, frame, times };
};

test("E: a live frame while a retry waits sends at once; the retry is dropped", async (t) => {
  const { page, console, shown, frame, times } = await refreshed(t);
  await tick(50);
  await frame(10);
  assert.deepEqual(times, [0, 50], "the frame's request goes now");
  await tick(10_000);
  assert.equal(page.requests.length, 2, "no retry after it");
  page.requests[1].respond(...html);
  await flush();
  await tick(10_000);
  assert.deepEqual([page.requests.length, shown(), page.state(), console], [2, ["new"], "open", []]);
});

test("E: a live frame while a retry is under way follows it, once", async (t) => {
  const { page, console, shown, frame, times } = await refreshed(t);
  await tick(100);
  await tick(20);
  await frame(10);
  await frame(11);
  assert.deepEqual(times, [0, 100], "the retry under way may carry the change");
  page.requests[1].respond(...html);
  await flush();
  assert.deepEqual(times, [0, 100, 120], "one more after it");
  page.requests[2].respond(...html);
  await flush();
  await tick(10_000);
  assert.deepEqual([page.requests.length, shown(), page.state(), console], [3, ["new"], "open", []]);
});

const probe = {};
const table = {
  a: [
    [(add) => async () => { await add.call(); }, "p"], // a.0
    [(list) => () => { list.refresh(); }, "h"], // a.1
    [(s) => ((probe.list = s), ""), "h"], // a.2
  ],
};
const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");
const add = ["todos.add", "overlap", ["todos.list"]];

// ridePage binds the shard "todos.list" over q (signal 0), a button that
// calls todos.add, which refreshes it, and one that refreshes it. Requests
// wait for the test, stamped with their send time.
const ridePage = (t, { ignoreAbort = false } = {}) => {
  withClock(t);
  const errors = captureErrors(t);
  const net = fakeFetch(null, { ignoreAbort });
  const fetch = (url, init) => {
    const answer = net.fetch(url, init);
    net.requests.at(-1).at = Date.now();
    return answer;
  };
  const call = h("button", on("click", "a.0", [add]));
  const again = h("button", on("click", "a.1", ["todos.list"]));
  const doc = makeDocument(call, again, ...reactive("a.2", ["todos.list"], ""), ...shard("todos.list", "1", [], [[0, "t", "a"]], h("p", {}, "old")));
  doc.fragments.get = (text) => () => [h("p", {}, text.slice(3, -4))];
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const q = owner.signals.get("0");
  const click = async (button) => {
    button.dispatch("click");
    await flush();
  };
  return {
    errors,
    shards: () => net.requests.filter(isShard),
    calls: () => net.requests.filter(isCall),
    call: () => click(call),
    refresh: () => click(again),
    set: async (value) => {
      q.set(value);
      await flush();
    },
    /** land answers call i with the result and the content text for the rider. */
    land: async (i, text) => {
      const request = net.requests.filter(isCall)[i];
      const [rider] = request.body.shards;
      const entry = { name: rider.name, instance: rider.request.instance, html: `<p>${text}</p>`, token: testToken, digest: "D".repeat(22) };
      request.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: [entry] }), "", { "X-Templstack-Refresh": "todos.list" });
      await flush();
    },
    shown: () => doc.querySelectorAll("p").map((p) => p.textContent),
    state: () => [probe.list.pending(), probe.list.failed()],
  };
};

test("F: a ride while a retry waits takes its place; the retry is dropped", async (t) => {
  const p = ridePage(t);
  await p.refresh();
  p.shards()[0].fail(offline());
  await flush();
  await tick(50);
  await p.call();
  assert.deepEqual([stamp(p.shards()), stamp(p.calls())], [[0], [50]]);
  assert.deepEqual(p.calls()[0].body.shards.map((s) => s.request.args[0][2]), ["a"]);
  await p.land(0, "ride");
  assert.deepEqual([p.shown(), p.state()], [["ride"], [false, ""]]);
  await tick(10_000);
  assert.deepEqual([p.shards().length, p.shown(), p.state(), p.errors], [1, ["ride"], [false, ""], []]);
});

test("F: a retry under way when a ride starts is aborted; its late answer is ignored", async (t) => {
  const p = ridePage(t, { ignoreAbort: true });
  await p.refresh();
  p.shards()[0].fail(offline());
  await flush();
  await tick(100);
  await tick(50);
  await p.call();
  assert.deepEqual([stamp(p.shards()), stamp(p.calls()), p.shards()[1].aborted], [[0, 100], [150], true]);
  await p.land(0, "ride");
  p.shards()[1].respond(200, "text/html", "<p>stale</p>");
  await flush();
  await tick(10_000);
  assert.deepEqual([p.shards().length, p.shown(), p.state(), p.errors], [2, ["ride"], [false, ""], []]);
});

test("F: a ride records no values sent: a change away and back after it asks again", async (t) => {
  const p = ridePage(t);
  await p.refresh();
  p.shards()[0].fail(offline());
  await flush();
  await tick(50);
  await p.call();
  await p.land(0, "ride");
  await p.set("b");
  await p.set("a");
  assert.deepEqual(p.shards().map((r) => r.body.args[0][2]), ["a", "b", "a"]);
  p.shards()[2].respond(200, "text/html", "<p>a</p>");
  await flush();
  await tick(10_000);
  assert.deepEqual([p.shards().length, p.shown(), p.state(), p.errors], [3, ["a"], [false, ""], []]);
});
