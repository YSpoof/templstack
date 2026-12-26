// Who holds one of the page's four places for requests caused by frames
// (liveFrames.js, shardTiming.js pushed): a frame's request from its sending
// until it ends or its answer is held (shardHold.js), and no frame that
// arrives meanwhile; the instance asks once more when that request ends.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, on } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { connId, flush, livePage, shard, tick, withClock } from "./liveFake.mjs";
import { page0, table as resourceTable, text } from "./resourceFake.mjs";
import { start } from "./testStart.mjs";

const rows = "queue.rows";
const names = ["x.s1", "x.s2", "x.s3", "x.s4", "x.s5"];
const table = {
  ...resourceTable,
  a: [
    [(q) => () => q.set("clicked"), "s"], // a.0: a click that writes the argument of x.s1
    [(s) => () => s.refresh(), "h"], // a.1: a click that refreshes x.s1
  ],
};

// nodes are four live shards, two buttons, a fifth live shard and a live
// resource; a press on a button holds the answers of the first four.
const nodes = () => {
  const [s1, s2, s3, s4, s5] = names.map((name, i) => shard(name, String(i + 1), ["live=7"], i === 0 ? [[1, "t", ""]] : [], h("p", {}, "old")));
  const write = h("button", on("click", "a.0", [[1, "t", ""]]));
  const refresh = h("button", on("click", "a.1", ["x.s1"]));
  return [...s1, ...s2, ...s3, ...s4, write, refresh, ...s5, text("c.0", [[rows, "live"], page0("1")], "one")];
};
const signals = () => comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] })}`);

// placesPage opens the connection of a page of nodes; every request waits
// for its answer, and each answer differs from the ones before it.
const placesPage = async (t) => {
  withClock(t);
  const page = livePage([h("body", {}, ...nodes()), signals()], { table, answer: () => undefined });
  page.doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const answered = new Set();
  const short = (r) => decodeURIComponent(new URL(r.url).pathname.split("/").at(-1)).replace("x.", "");
  const open = () => page.requests.filter((r) => !answered.has(r) && !r.aborted);
  const p = {
    page,
    // sent are the names of the requests from the i-th on.
    sent: (i = 0) => page.requests.slice(i).map(short),
    open: () => open().map(short),
    connect: async () => {
      page.live.at(-1).respond(200);
      page.live.at(-1).send(`${JSON.stringify(["open", names, [], 30_000, connId, [rows]])}\n`);
      await flush();
    },
    frame: async (gen, ...of) => {
      for (const name of of) page.live.at(-1).send(`${JSON.stringify([name === rows ? "resource" : "refresh", name, gen])}\n`);
      await flush();
    },
    // answer ends the request of name under way with content.
    answer: async (name, content) => {
      const request = open().find((r) => short(r) === name);
      answered.add(request);
      if (name === rows) request.respond(200, "application/json", JSON.stringify(request.body.map(() => ["t", content])));
      else request.respond(200, "text/html", `<p>${content}</p>`);
      await flush();
    },
    button: (i) => page.doc.querySelectorAll("button")[i],
    pointer: (type, i = 0) => page.doc.dispatchEvent({ type, target: p.button(i), pointerId: 1, pointerType: "mouse", button: 0 }),
    // hold has the first four shards each hold an answer, and three more
    // frames arrive for each.
    hold: async () => {
      p.pointer("pointerdown");
      await p.frame(8, ...names.slice(0, 4));
      for (const name of ["s1", "s2", "s3", "s4"]) await p.answer(name, "held");
      assert.deepEqual(p.shown().slice(0, 4), ["old", "old", "old", "old"], "each answer is held");
      for (const gen of [9, 10, 11]) await p.frame(gen, ...names.slice(0, 4));
      assert.equal(page.requests.length, 4, "nothing more while they are held");
    },
    shown: () => page.doc.querySelectorAll("p").map((e) => e.textContent),
  };
  await flush();
  await p.connect();
  return p;
};

test("held answers and the frames behind them hold no place; the release sends one follow-up each, four at a time", async (t) => {
  const p = await placesPage(t);
  await p.hold();
  await p.frame(8, "x.s5");
  await p.frame(9, rows);
  assert.deepEqual(p.sent(4), ["s5", rows], "a shard below the press and a resource ask at once");
  p.pointer("pointerup");
  await flush();
  assert.deepEqual(p.shown().slice(0, 4), ["held", "held", "held", "held"]);
  assert.deepEqual(p.open(), ["s5", rows, "s1", "s2"], "the follow-ups take the two places left");
  await p.answer("s5", "new");
  assert.deepEqual(p.open(), [rows, "s1", "s2", "s3"]);
  await p.answer(rows, "new");
  assert.deepEqual(p.open(), ["s1", "s2", "s3", "s4"]);
  for (const name of ["s1", "s2", "s3", "s4"]) await p.answer(name, `newest ${name}`);
  await tick(1000);
  assert.deepEqual(p.shown(), ["newest s1", "newest s2", "newest s3", "newest s4", "new", "new"]);
  assert.equal(p.page.requests.length, 10, "one follow-up each, whatever the number of frames");
});

test("two requests under way with frames behind them leave two places", async (t) => {
  const p = await placesPage(t);
  await p.frame(8, "x.s1", "x.s2");
  for (const gen of [9, 10, 11]) await p.frame(gen, "x.s1", "x.s2");
  await p.frame(8, "x.s3", "x.s4", "x.s5");
  assert.deepEqual(p.open(), ["s1", "s2", "s3", "s4"], "the fifth waits: four are under way");
  await p.answer("s1", "first");
  assert.deepEqual(p.open(), ["s2", "s3", "s4", "s5"], "the follow-up takes its turn as any other");
  await p.answer("s2", "first");
  assert.deepEqual(p.open(), ["s3", "s4", "s5", "s1"]);
  await p.answer("s3", "first");
  assert.deepEqual(p.open(), ["s4", "s5", "s1", "s2"]);
  for (const name of ["s4", "s5", "s1", "s2"]) await p.answer(name, "last");
  assert.deepEqual([p.page.requests.length, p.shown().slice(0, 5)], [7, ["last", "last", "first", "last", "last"]]);
});

// The instance is both followed (its second frame) and waiting for a turn
// (its third): the place its request gives back sends the one request that
// covers both.
test("an instance that waits for its turn while its request is under way asks once more, not twice", async (t) => {
  const p = await placesPage(t);
  await p.frame(8, "x.s1");
  await p.frame(9, "x.s1");
  await p.frame(8, "x.s2", "x.s3", "x.s4");
  await p.frame(10, "x.s1");
  assert.deepEqual(p.open(), ["s1", "s2", "s3", "s4"]);
  await p.answer("s1", "first");
  assert.deepEqual(p.open(), ["s2", "s3", "s4", "s1"]);
  for (const name of ["s1", "s2", "s3", "s4"]) await p.answer(name, "last");
  assert.deepEqual([p.page.requests.length, p.open()], [5, []]);
});

for (const [what, i, arg] of [
  ["changes an argument", 0, "clicked"],
  ["refreshes the shard", 1, ""],
]) {
  test(`a click that ${what} carries the frames of the held answer: no follow-up, every place free`, async (t) => {
    const p = await placesPage(t);
    p.pointer("pointerdown", i);
    await p.frame(8, "x.s1");
    await p.answer("s1", "held");
    for (const gen of [9, 10, 11]) await p.frame(gen, "x.s1");
    p.pointer("pointerup", i);
    p.button(i).dispatch("click");
    await flush();
    assert.deepEqual([p.sent(1), p.page.requests[1].body.args[0][2], p.shown()[0]], [["s1"], arg, "old"], "the click's request drops the held answer");
    await p.frame(8, ...names.slice(1));
    assert.deepEqual(p.sent(2), ["s2", "s3", "s4", "s5"], "all four places are free");
    await p.answer("s1", "click");
    await tick(1000);
    assert.deepEqual([p.page.requests.length, p.shown()[0]], [6, "click"], "nothing follows it");
  });
}

test("a page released while its answers are held sends no follow-up and leaves every place free", async (t) => {
  const p = await placesPage(t);
  await p.hold();
  p.page.owner.dispose();
  p.pointer("pointerup");
  await flush();
  assert.equal(p.page.requests.length, 4);
  // The next page of the document, as a navigation in place shows it.
  const html = p.page.doc.documentElement;
  for (const node of [...html.childNodes]) html.removeChild(node);
  const body = h("body", {}, ...nodes());
  html.appendChild(body);
  const next = start(body, table, { fetch: p.page.fetch, loadFetch: p.page.fetch });
  t.after(() => next.dispose());
  await flush();
  await p.connect();
  const before = p.page.requests.length;
  await p.frame(12, ...names);
  assert.deepEqual(p.sent(before), ["s1", "s2", "s3", "s4"], "four at once");
});
