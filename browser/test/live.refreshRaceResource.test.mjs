// A live resource that a kept binding reads, filled by an answer rendered
// before a frame (live-frames): a navigation's region or a shard's answer
// carries the resource's results and generation as its render saw them
// (fillResources), while the binding outside it stays joined. A fill of a
// generation seen before the newest frame asks once for the newest; one of
// the newest, or of one not seen yet, asks nothing, and neither does that
// late frame.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment } from "./fakeDom.mjs";
import { connId, flush, livePage, swap, withTimers } from "./liveFake.mjs";
import { button, item, page0, respond, table, text } from "./resourceFake.mjs";

const rows = "queue.rows";
const tableOf = (value, gen) => comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", value]], l: [[rows, gen]] })}`);

// keptPage shows rows at 1, at generation 5, outside shard "part" (the
// region), whose argument is signal 5, and a button that calls app.save,
// which rides rows; the shard's answer carries rows at 1 as its render saw
// it: value at generation gen (answer).
const keptPage = async (t) => {
  withTimers(t);
  const nodes = [text("c.0", [[rows, "live"], page0("1")], "one"), comment(`ts# part 1 ${JSON.stringify([[5, "t", "a"]])}`), comment("/ts#"), button("c.9", [["app.save", "overlap", [], [rows]]]), tableOf("one", 5)];
  const page = livePage(nodes, { table, answer: () => undefined });
  const p = {
    ...page,
    shown: () => page.doc.querySelectorAll("p").map((el) => el.textContent),
    resources: () => page.requests.filter((r) => String(r.url).includes("/_templstack/resource/")),
    shard: () => page.requests.filter((r) => String(r.url).includes("/_templstack/shard/")).at(-1),
    frame: async (gen) => {
      page.live[0].send(`${JSON.stringify(["resource", rows, gen])}\n`);
      await flush();
    },
    // render sends the shard's request: the server renders it now.
    render: async () => {
      page.owner.signals.get("5").set(String(Math.random()));
      await flush();
    },
    // answer lands the shard's answer, rendered with value at gen.
    answer: async (value, gen) => {
      page.doc.fragments.set(value, () => [tableOf(value, gen)]);
      p.shard().respond(200, "text/html", value);
      await flush();
    },
  };
  await flush();
  page.live[0].respond(200);
  page.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
  await flush();
  return p;
};

test("a fill rendered before a frame, the frame's refresh under way, ends at the frame's", async (t) => {
  const p = await keptPage(t);
  await p.render();
  await p.frame(6);
  assert.equal(p.resources().length, 1, "the frame's request");
  await p.answer("five", 5);
  respond(p.resources()[0], item("six"));
  await flush();
  assert.deepEqual(p.shown(), ["six"]);
  assert.equal(p.resources().length, 1, "once");
});

test("a fill rendered before a frame that followed a refresh under way asks once for the frame's", async (t) => {
  const p = await keptPage(t);
  await p.frame(6);
  assert.equal(p.resources().length, 1, "the first frame's request");
  await p.render(); // rendered at 6
  await p.frame(7); // follows the request under way
  await p.answer("six", 6);
  assert.deepEqual(p.shown(), ["six"]);
  respond(p.resources()[0], item("six"));
  await flush();
  assert.equal(p.resources().length, 2, "the frame's generation asked");
  respond(p.resources()[1], item("seven"));
  await flush();
  assert.deepEqual(p.shown(), ["seven"]);
  assert.equal(p.resources().length, 2, "once");
});

// A frame while a mutation rides the resource waits for its answer
// (liveRefresh held). A fill rendered before that frame must not take its
// place: the mutation's answer of the fill's generation would settle the
// frame held, and nothing would ask for it.
test("a fill rendered before a frame held by a mutation asks once for the frame's", async (t) => {
  const p = await keptPage(t);
  const call = () => p.requests.find((r) => String(r.url).includes("/_templstack/call/"));
  await p.render();
  p.doc.querySelector("button").dispatch("click"); // the mutation rides rows
  await flush();
  await p.frame(6); // another change: held while the mutation rides
  assert.equal(p.resources().length, 0, "held");
  await p.answer("five", 5);
  call().respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: [item("ride")], live: [[rows, 5]] }), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.equal(p.resources().length, 1, "the frame's generation asked");
  respond(p.resources()[0], item("six"));
  await flush();
  assert.deepEqual(p.shown(), ["six"]);
  assert.equal(p.resources().length, 1, "once");
});

// One owner for the ask: the fill and the bindings that join with it
// compare once, in the live connection (catchUp).
test("a fill of another generation, one set shown it did not bring, a binding of its own, asks exactly once", async (t) => {
  const p = await keptPage(t);
  await p.frame(6);
  respond(p.resources()[0], item("six"));
  await flush();
  await p.render();
  // The answer shows rows at 2, which it brings, at generation 5; the kept
  // binding shows rows at 1, which it does not.
  const data = { r: [[rows, ["2"], "t", "two"]], l: [[rows, 5]] };
  p.doc.fragments.set("two", () => [text("c.0", [[rows, "live"], [1, "i", "2"]], "two"), comment(`ts= ${JSON.stringify(data)}`)]);
  p.shard().respond(200, "text/html", "two");
  await flush();
  assert.deepEqual(p.shown(), ["six", "two"]);
  respond(p.resources()[1], item("SIX"), item("TWO"));
  await flush();
  assert.deepEqual(p.shown(), ["SIX", "TWO"]);
  assert.deepEqual(
    p.resources().slice(1).map((r) => r.body),
    [[["1"], ["2"]]],
    "one request, every set shown",
  );
});

test("a new page's fill of another generation that two bindings read asks exactly once", async (t) => {
  withTimers(t);
  const nodes = (gen) => [text("c.0", [[rows, "live"], page0("1")], "one"), text("c.0", [[rows, "live"], page0("1")], "one"), tableOf("one", gen)];
  const page = livePage(nodes(5), { table, answer: () => undefined });
  const resources = () => page.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  await flush();
  page.live[0].respond(200);
  page.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
  await flush();
  page.live[0].send(`${JSON.stringify(["resource", rows, 6])}\n`);
  await flush();
  respond(resources()[0], item("six"));
  await flush();
  swap(page, nodes(5), table);
  await flush();
  assert.equal(resources().length, 2, "one more");
  respond(resources()[1], item("six"));
  await flush();
  assert.equal(resources().length, 2, "once");
});

test("a fill of the newest generation asks nothing", async (t) => {
  const p = await keptPage(t);
  await p.frame(6);
  respond(p.resources()[0], item("six"));
  await flush();
  await p.render();
  await p.answer("six", 6);
  assert.deepEqual(p.shown(), ["six"]);
  assert.equal(p.resources().length, 1);
});

test("a fill ahead of its frame asks once, and the late frame nothing", async (t) => {
  const p = await keptPage(t);
  await p.render();
  await p.answer("nine", 9); // rendered after the change its frame tells
  assert.deepEqual(p.shown(), ["nine"]);
  assert.equal(p.resources().length, 1, "not the known generation: asks, needlessly");
  respond(p.resources()[0], item("nine"));
  await flush();
  await p.frame(9);
  assert.equal(p.resources().length, 1, "the page holds it");
  await p.frame(10);
  assert.equal(p.resources().length, 2, "a later frame asks");
});
