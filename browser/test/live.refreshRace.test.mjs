// A frame that overtakes a render (live-frames): the server renders the
// page, or a shard around a live one, then the state moves and its frame
// reaches the old content before the new one is shown. The new instance
// joins the kept connection with the generation of its render: it asks
// once for the newer one, as no frame will come again. One that joins with
// the latest generation, or with one the connection has not seen yet (an
// answer ahead of its frame), asks nothing, and neither does that late
// frame.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { cards, flush, livePage, opened, shard, swap, withTimers } from "./liveFake.mjs";
import { item, page0, respond, table, text } from "./resourceFake.mjs";

const shown = (page) => page.doc.querySelectorAll("p").map((p) => p.textContent);
const frame = async (page, kind, name, gen) => {
  page.live[0].send(`${JSON.stringify([kind, name, gen])}\n`);
  await flush();
};

const settled = (page) => {
  assert.equal(page.live.length, 1, "the connection is kept");
  assert.equal(page.names.length, 0, "its names stay");
};

test("a refresh rendered before a frame asks once for the frame's generation", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await frame(page, "refresh", "tool.cards", 8); // after the render at 7, before the swap
  assert.equal(page.requests.length, 1, "the old instance's request");
  swap(page, [cards(7)]);
  await flush();
  assert.equal(page.requests[0].aborted, true, "cancelled at the swap");
  assert.equal(page.requests.length, 2, "the new instance asks");
  page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.deepEqual(shown(page), ["new"]);
  assert.equal(page.requests.length, 2, "once");
  settled(page);
});

test("a refresh rendered before a frame whose update the old instance held asks once", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  const swapped = Promise.withResolvers();
  let holding = true;
  page.doc.addEventListener("templstack:beforeshard", (e) => {
    if (holding) e.detail.hold(swapped.promise);
    holding = false;
  });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await frame(page, "refresh", "tool.cards", 8);
  assert.equal(page.requests.length, 1);
  assert.equal(holding, false, "the old instance's update is held");
  swap(page, [cards(7)]);
  swapped.resolve();
  await flush();
  assert.equal(page.requests.length, 2, "the new instance asks");
  assert.deepEqual(shown(page), ["new"]);
  settled(page);
});

test("a live shard in a parent's answer rendered before a frame asks once", async (t) => {
  withTimers(t);
  const inner = (gen) => shard("tool.cards", "1.1", [`live=${gen}`], [], h("p", {}, `inner ${gen}`));
  const page = livePage([shard("tool.list", "1", [], [[0, "i", "0"]], ...inner(7))], { answer: () => undefined });
  page.doc.fragments.set("<i>list</i>", () => inner(7));
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.owner.signals.get("0").set(1n); // the parent's request
  await flush();
  await frame(page, "refresh", "tool.cards", 8); // after the parent's render at 7
  assert.equal(page.requests.length, 2, "the parent's and the old inner instance's");
  page.requests[0].respond(200, "text/html", "<i>list</i>");
  await flush();
  assert.deepEqual(shown(page), ["inner 7"]);
  assert.equal(page.requests.length, 3, "the new inner instance asks");
  assert.equal(page.requests[2].body.instance, "1.1");
  page.requests[2].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.deepEqual(shown(page), ["new"]);
  assert.equal(page.requests.length, 3);
  settled(page);
});

test("an instance that joins with the latest generation asks nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  swap(page, [cards(7)]);
  await flush();
  assert.equal(page.requests.length, 0, "the one listed");
  await frame(page, "refresh", "tool.cards", 8);
  assert.equal(page.requests.length, 1);
  swap(page, [cards(8)]);
  await flush();
  assert.equal(page.requests.length, 1, "the one framed");
  settled(page);
});

test("an instance rendered ahead of its frame asks once, and the late frame nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await frame(page, "refresh", "tool.cards", 8);
  assert.equal(page.requests.length, 1);
  swap(page, [cards(9)]); // rendered after the change its frame tells
  await flush();
  assert.equal(page.requests.length, 2, "not the known generation: asks, needlessly");
  await frame(page, "refresh", "tool.cards", 9);
  assert.equal(page.requests.length, 2, "the instance holds it");
  await frame(page, "refresh", "tool.cards", 10);
  assert.equal(page.requests.length, 3, "a later frame asks");
  swap(page, [cards(8)]); // a render older than the latest frame
  await flush();
  assert.equal(page.requests.length, 4, "an older one asks");
  settled(page);
});

test("a live resource of a refresh rendered before a frame asks once", async (t) => {
  withTimers(t);
  const rows = "queue.rows";
  const nodes = (value, gen) => [text("c.0", [[rows, "live"], page0("1")], value), comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", value]], l: [[rows, gen]] })}`)];
  const page = livePage(nodes("one", 5), { table, answer: () => undefined });
  const resources = () => page.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  await flush();
  page.live[0].respond(200);
  page.live[0].send(`${JSON.stringify(["open", [], [], 30_000, "k3J9aZ_-0123456789abcd", [rows]])}\n`);
  await flush();
  await frame(page, "resource", rows, 6);
  assert.equal(resources().length, 1, "the old page's request");
  swap(page, nodes("one", 5), table);
  await flush();
  assert.equal(resources().length, 2, "the new page asks");
  respond(resources()[1], item("ONE"));
  await flush();
  assert.deepEqual(shown(page), ["ONE"]);
  assert.equal(resources().length, 2, "once");
  settled(page);
});
