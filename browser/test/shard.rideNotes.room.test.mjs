// An instance over a call's room (shardRefresh.js rideShards) does not ride:
// it takes over nothing, so what it owes keeps its own schedule and the
// call's answer refreshes it once.
//
// | the instance, before a call that leaves it no room | requests                     |
// |----------------------------------------------------|------------------------------|
// | q changed, waiting for its debounce of 300 ms      | the answer's refresh only    |
// | the same, the answer refreshes nothing             | x at 300 ms                  |
// | its request for q under way                        | that one, the refresh after  |
// | nothing owed                                       | the answer's refresh only    |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { clock, settle } from "./taskEnd.mjs";

const table = {
  e: [[(save, big) => async () => { await save.call(big.get()); }, "ps"]], // e.0: save.Call(big)
};

const q = [0, "t", "a"];
const big = [1, "t", "x".repeat((1 << 20) - 300)]; // leaves the call no room for a ride
const save = ["todos.save", "overlap", ["search"]];
const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

const settled = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

/** page binds the button and the shard "search" over q with words; requests wait for the test. */
const page = (t, words = []) => {
  const { fetch, requests } = fakeFetch(() => null);
  const button = h("button", on("click", "e.0", [save, big]));
  const doc = makeDocument(h("html", {}, button, h("section", {}, comment(`ts# ${["search", "1", ...words].join(" ")} ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"))));
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const shards = () => requests.filter(isShard);
  return {
    q: owner.signals.get("0"),
    shards,
    sent: () => shards().map((r) => r.body.args[0][2]),
    /** click sends the call, which carries no ride, and returns it. */
    click: async () => {
      button.dispatch("click");
      await settled();
      const call = requests.find(isCall);
      assert.ok(Array.isArray(call.body), "no room: the plain array");
      return call;
    },
  };
};

/** answer answers the call, refreshing "search" unless refresh is false. */
const answer = (call, refresh = true) => call.respond(200, "application/json", '["t",""]', "", refresh ? { "X-Templstack-Refresh": "search" } : {});

test("a debounced change over the room keeps its wait; the answer's refresh sends it once", async (t) => {
  clock(t);
  const p = page(t, ["debounce=300"]);
  p.q.set("x");
  await settled();
  const call = await p.click();
  mock.timers.tick(250);
  await settled();
  assert.deepEqual(p.sent(), [], "the wait goes on during the call");
  answer(call);
  await settled();
  mock.timers.tick(300);
  await settled();
  assert.deepEqual(p.sent(), ["x"]);
});

test("a debounced change over the room is sent when its wait ends, the answer refreshing nothing", async (t) => {
  clock(t);
  const p = page(t, ["debounce=300"]);
  p.q.set("x");
  await settled();
  answer(await p.click(), false);
  mock.timers.tick(299);
  await settled();
  assert.deepEqual(p.sent(), []);
  mock.timers.tick(1);
  await settled();
  assert.deepEqual(p.sent(), ["x"]);
});

test("a request under way over the room is not aborted; the answer's refresh follows it", async (t) => {
  const p = page(t);
  p.q.set("x");
  await settled();
  const call = await p.click();
  assert.deepEqual([p.sent(), p.shards()[0].aborted], [["x"], false]);
  answer(call);
  await settled();
  assert.deepEqual(p.sent(), ["x", "x"]);
});

test("an instance over the room that owes nothing is refreshed once after the answer", async (t) => {
  const p = page(t);
  const call = await p.click();
  assert.deepEqual(p.sent(), []);
  answer(call);
  await settled();
  assert.deepEqual(p.sent(), ["a"]);
});
