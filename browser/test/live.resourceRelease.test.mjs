// A frame of a live resource held back while a call that rides it is under
// way (resourceRides.js refreshResources, releaseReads) is released when the
// call's answer lands nothing: a redirect, or a body without riders. The
// page then asks once, quietly, for every set it shows; the cases of an
// answer with riders are in live.resource.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { maxSets } from "../resource.js";
import { comment, h } from "./fakeDom.mjs";
import { cards, connId, consoleOf, flush, livePage, withTimers } from "./liveFake.mjs";
import { button, page0, table, text } from "./resourceFake.mjs";
import { start } from "./testStart.mjs";

const rows = "queue.rows";
const q = [rows, "live"];
const save = ["app.save", "overlap", [], [rows]];

// heldPage shows queue.rows for 1 and 2 at generation 5, its Pending, and
// a button that calls app.save, declared with queue.rows; it clicks the
// button and sends a frame of generation 9 while the call is under way.
const heldPage = async (t) => {
  withTimers(t);
  const data = { r: [[rows, ["1"], "t", "one"], [rows, ["2"], "t", "two"]], l: [[rows, 5]] };
  const nodes = [text("c.0", [q, page0("1")], "one"), text("c.0", [q, [1, "i", "2"]], "two"), text("c.1", [q], "idle"), button("c.9", [save]), comment(`ts= ${JSON.stringify(data)}`)];
  const p = livePage(nodes, { table, answer: () => undefined });
  const html = p.doc.documentElement;
  const resources = () => p.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  const calls = () => p.requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  await flush();
  p.live[0].respond(200);
  p.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
  await flush();
  html.querySelectorAll("button")[0].dispatch("click");
  await flush();
  assert.deepEqual(calls()[0].body, { args: [], resources: [[rows, ["1"]], [rows, ["2"]]] });
  p.live[0].send(`${JSON.stringify(["resource", rows, 9])}\n`);
  await flush();
  assert.equal(resources().length, 0, "held while the call is under way");
  return { call: calls()[0], resources, texts: () => html.querySelectorAll("p").map((e) => e.textContent) };
};

test("a held frame is released by a redirect: one quiet request for the shown sets", async (t) => {
  const logged = consoleOf(t); // the fake page cannot navigate: the runtime says so
  const p = await heldPage(t);
  p.call.respond(204, "", "", "", { "X-Templstack-Redirect": "/elsewhere" });
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"], ["2"]]]);
  assert.equal(p.texts()[2], "idle", "the request is quiet");
  assert.ok(logged.some(([, text]) => text.includes("navigation is not available")), JSON.stringify(logged));
});

test("a held frame is released by an answer without riders: one quiet request for the shown sets", async (t) => {
  const p = await heldPage(t);
  p.call.respond(200, "application/json", JSON.stringify(["t", ""]));
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"], ["2"]]]);
  assert.deepEqual(p.texts(), ["one", "two", "idle"]);
});

// An answer without riders that names the resource stale: the held frame
// joins the mutation's own refresh of the name, one request, which
// Pending() shows as any refresh a mutation names.
test("a held frame joins the refresh of an answer without riders that names the resource", async (t) => {
  const p = await heldPage(t);
  p.call.respond(200, "application/json", JSON.stringify(["t", ""]), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"], ["2"]]]);
  assert.deepEqual(p.texts(), ["one", "two", "busy"]);
});

// A page that shows more sets than one mutation carries (maxSets): the
// name rides all the same, so a frame during the call is held as with
// fewer sets, and the count of its rides ends at zero with the answer.
test("a frame during a mutation that carries the most sets is held too", async (t) => {
  withTimers(t);
  const ids = Array.from({ length: maxSets + 1 }, (_, i) => String(i + 1));
  const data = { r: ids.map((id) => [rows, [id], "t", `v${id}`]), l: [[rows, 5]] };
  const nodes = [...ids.map((id) => text("c.3", [q, id], `v${id}`)), button("c.9", [save]), comment(`ts= ${JSON.stringify(data)}`)];
  const p = livePage(nodes, { table, answer: () => undefined });
  const html = p.doc.documentElement;
  const resources = () => p.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  const calls = () => p.requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  await flush();
  p.live[0].respond(200);
  p.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
  await flush();
  for (const round of [0, 1]) {
    const before = resources().length;
    html.querySelectorAll("button")[0].dispatch("click");
    await flush();
    assert.equal(calls()[round].body.resources.length, maxSets);
    p.live[0].send(`${JSON.stringify(["resource", rows, 9 + round])}\n`);
    await flush();
    assert.equal(resources().length, before, `call ${round + 1}: held while it is under way`);
    calls()[round].respond(200, "application/json", JSON.stringify(["t", ""]));
    await flush();
    // The held frame asks once for every set: two requests of at most maxSets.
    const asked = resources().slice(before);
    assert.deepEqual(asked.map((r) => r.body.length), [maxSets, 1], `call ${round + 1}`);
    for (const r of asked) r.respond(200, "application/json", JSON.stringify(r.body.map(() => ["t", "new"])));
    await flush();
  }
});

// The requests frames cause take turns, liveRequests at a time for the
// document. A live resource whose turn comes while its page is released
// (the shards before it end theirs then) asks nothing and nothing of it
// settles: it gives the turn back, so the next page shown in the document
// has them all.
test("a live resource whose turn comes while its page is released gives it back", async (t) => {
  withTimers(t);
  const four = () => [1, 2, 3, 4].flatMap((i) => cards(7, String(i)));
  const data = { r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] };
  const p = livePage([h("body", {}, ...four(), text("c.0", [q, page0("1")], "one")), comment(`ts= ${JSON.stringify(data)}`)], { table, answer: () => undefined });
  const shards = () => p.requests.filter((r) => String(r.url).includes("/_templstack/shard/")).length;
  const opened = async (...kept) => {
    p.live.at(-1).respond(200);
    p.live.at(-1).send(`${JSON.stringify(["open", ["tool.cards"], [], 30_000, connId, ...kept])}\n`);
    await flush();
    p.live.at(-1).send(`${JSON.stringify(["refresh", "tool.cards", 8])}\n`);
    await flush();
  };
  await flush();
  await opened([rows]);
  p.live[0].send(`${JSON.stringify(["resource", rows, 9])}\n`);
  await flush();
  assert.equal(shards(), 4, "the four instances ask; the resource waits its turn");
  p.owner.dispose();
  await flush();
  // The next page of the document, as a navigation in place shows it.
  const body = h("body", {}, ...four());
  p.doc.documentElement.appendChild(body);
  const next = start(body, table, { fetch: p.fetch, loadFetch: p.fetch });
  t.after(() => next.dispose());
  await flush();
  assert.equal(p.live.length, 2);
  await opened();
  assert.equal(shards(), 8, "every turn is free again");
});
