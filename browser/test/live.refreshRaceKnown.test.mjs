// What a joining live instance compares (live-frames): the generation the
// connection knows current of its name, the one listed at connect (the
// server compared it) or the latest framed. Generations are random and the
// server sends one frame per name with the generation current when it
// writes, so a generation never seen may be older or newer: any other asks
// once. One rendered ahead of its frame asks once needlessly, and the late
// frame asks nothing of it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { cards, flush, livePage, opened, shard, swap, tick, withTimers } from "./liveFake.mjs";

const frame = async (page, name, gen) => {
  page.live[0].send(`${JSON.stringify(["refresh", name, gen])}\n`);
  await flush();
};

test("a page load, a navigation to other names and a join at the known generation ask nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  assert.equal(page.requests.length, 0, "the load");
  swap(page, [cards(7), shard("tool.log", "2", ["live=3"], [], h("p", {}, "log"))]);
  await flush();
  assert.equal(page.names.length, 1, "the names update");
  assert.deepEqual(page.names[0].body.shards, { "tool.cards": 7, "tool.log": 3 });
  assert.equal(page.requests.length, 0, "a name new to the connection: the server compares it");
  await frame(page, "tool.cards", 8);
  assert.equal(page.requests.length, 1);
  swap(page, [cards(8), shard("tool.log", "2", ["live=3"], [], h("p", {}, "log"))]);
  await flush();
  assert.equal(page.requests.length, 1, "the known generations");
});

// The server merges a name's frames while the connection is busy: the
// generation the page was rendered at is never framed.
test("a render at a generation whose frame the server merged into a later one asks once", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await frame(page, "tool.cards", 9); // 8 made, then 9: one frame
  assert.equal(page.requests.length, 1);
  swap(page, [cards(8)]);
  await flush();
  assert.equal(page.requests.length, 2, "asks");
  page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(page.requests.length, 2, "once");
});

test("a page fetched ahead and shown after 600 frames of its name asks once", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  for (let gen = 1000; gen < 1600; gen++) page.live[0].send(`${JSON.stringify(["refresh", "tool.cards", gen])}\n`);
  await flush();
  await tick(25_000);
  const before = page.requests.length;
  swap(page, [cards(7)]); // fetched ahead at 7
  await flush();
  assert.equal(page.requests.length, before + 1);
});

test("a refresh whose answer beat its frame asks once per instance; the frame asks nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards(7, "1"), cards(7, "2")]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  swap(page, [cards(8, "1"), cards(8, "2")]);
  await flush();
  assert.equal(page.requests.length, 2, "one per instance");
  await frame(page, "tool.cards", 8);
  assert.equal(page.requests.length, 2, "the instances hold it");
  await frame(page, "tool.cards", 9);
  assert.equal(page.requests.length, 4, "a later frame asks");
});

test("a refresh whose frame beat its answer, the answer current, asks nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards(7, "1"), cards(7, "2")], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await frame(page, "tool.cards", 8);
  assert.equal(page.requests.length, 2, "the old instances' requests");
  swap(page, [cards(8, "1"), cards(8, "2")]);
  await flush();
  assert.equal(page.requests.length, 2, "none more");
});

// The request a join asks for replaces the instance's content, never the
// instance: no join follows it. A live shard inside it joins anew, asks
// once, and its own answer brings no other.
test("asks that joins cause end: a live parent and a live shard inside it", async (t) => {
  withTimers(t);
  const inner = (gen) => shard("tool.cards", "1.1", [`live=${gen}`], [], h("p", {}, `inner ${gen}`));
  const parent = (gen) => shard("tool.list", "1", [`live=${gen}`], [], ...inner(8));
  const page = livePage([shard("tool.list", "1", ["live=5"], [], ...inner(7))], {
    answer: (r) => [200, "text/html", r.body.instance === "1" ? "<i>list</i>" : "<p>new</p>"],
  });
  page.doc.fragments.set("<i>list</i>", () => inner(8));
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.list"]);
  swap(page, parent(6));
  await flush();
  await tick(30_000);
  assert.deepEqual(
    page.requests.map((r) => r.body.instance),
    ["1", "1.1", "1.1"],
    "each once; the inner one again in its parent's answer",
  );
  await frame(page, "tool.list", 6);
  await frame(page, "tool.cards", 8);
  assert.equal(page.requests.length, 3, "the late frames ask nothing");
});
