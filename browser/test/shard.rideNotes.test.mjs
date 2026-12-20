// Notes on rides (shardSend.js ride, shardRefresh.js rideShards): what a
// ride that ends without showing its entry schedules.
//
// | sequence                                          | after it                   |
// |---------------------------------------------------|----------------------------|
// | q.Set(x); save.Call(), the owner is released, the | no timer, no task, no      |
// | call fails                                        | request                    |
// | a deferred load under way, save.Call(), the call  | the load again, through    |
// | fails                                             | loadFetch                  |
// | the same with a poll under way                    | the same                   |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { clock, settle } from "./taskEnd.mjs";

const table = {
  e: [
    [(q, save) => async () => { q.set("x"); await save.call(); }, "sp"], // e.0: q.Set(x); save.Call()
    [(save) => async () => { await save.call(); }, "p"], // e.1: save.Call()
  ],
};

const q = [0, "t", "a"];
const save = ["todos.save", "overlap", ["search"]];
const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

const settled = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

/**
 * scheduled counts, until the test ends, the timers and microtasks the
 * shard's own code (shardSend.js, shardTiming.js) asks for while counting
 * is on.
 */
const scheduled = (t) => {
  const counts = { on: false, timers: 0, tasks: 0 };
  const ours = () => /shard(Send|Timing)\.js/.test(new Error().stack);
  const { setTimeout: realTimeout, queueMicrotask: realMicrotask } = globalThis;
  globalThis.setTimeout = (...args) => {
    if (counts.on && ours()) counts.timers++;
    return realTimeout(...args);
  };
  globalThis.queueMicrotask = (fn) => {
    if (counts.on && ours()) counts.tasks++;
    return realMicrotask(fn);
  };
  t.after(() => Object.assign(globalThis, { setTimeout: realTimeout, queueMicrotask: realMicrotask }));
  return counts;
};

test("a covering ride of a released owner schedules nothing when it ends", async (t) => {
  const { fetch, requests } = fakeFetch(() => null);
  const button = h("button", on("click", "e.0", [q, save]));
  const doc = makeDocument(h("html", {}, button, h("section", {}, comment(`ts# search 1 ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"))));
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const counts = scheduled(t);
  button.dispatch("click");
  await settled();
  const call = requests.find(isCall);
  assert.deepEqual([call.body.shards.length, requests.filter(isShard).length], [1, 0], "the change rides the call");
  counts.on = true;
  owner.dispose();
  if (!call.aborted) call.respond(500, "text/plain", "500");
  await settled();
  assert.deepEqual([counts.timers, counts.tasks, requests.filter(isShard).length], [0, 0, 0]);
});

for (const [what, words, begin] of [
  ["a deferred load", ["defer"], async () => {}],
  ["a poll", ["every=1000"], async () => mock.timers.tick(1100)],
]) {
  test(`${what} a ride took over and did not show goes out again as a load`, async (t) => {
    clock(t);
    const plain = fakeFetch(() => null);
    const load = fakeFetch(() => null);
    const button = h("button", on("click", "e.1", [save]));
    const doc = makeDocument(h("html", {}, button, h("section", {}, comment(`ts# ${["search", "1", ...words].join(" ")} ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"))));
    const owner = start(doc, table, { fetch: plain.fetch, loadFetch: load.fetch });
    t.after(() => owner.dispose());
    await begin();
    await settled();
    assert.deepEqual(load.requests.filter(isShard).length, 1, `${what} under way`);
    button.dispatch("click");
    await settled();
    const call = plain.requests.find(isCall);
    assert.deepEqual([call.body.shards.length, load.requests[0].aborted], [1, true], "the ride takes it over");
    call.respond(500, "text/plain", "500");
    await settled();
    assert.deepEqual([load.requests.filter(isShard).length, plain.requests.filter(isShard).length], [2, 0]);
  });
}
