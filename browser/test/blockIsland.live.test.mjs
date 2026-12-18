// A live island placed in a view the browser renders (design-pages-islands.md
// 1.2): the placement is written with live=0, the browser holds no
// generation. The page's live connection lists the shard with generation 0,
// the server answers with a refresh frame when its generation differs, and
// the island then makes one request more: no frame, no request more.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle, setup } from "./navigateViewFake.mjs";

// Page(name string): app.cards placed with Component and Live.
const viewLive = {
  default: [(c0, c1) => (b) => `<h1 id="viewHeading">${b.esc(c0)}</h1>` + b.island("component", ["app.cards", "live"], [], null), ["t", "h"]],
  handles: ["app.cards"],
  code: null,
  reads: () => [],
};

const shardRequests = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/app.cards"));

/**
 * shown renders /a's view with the live island, and answers the page's live
 * request with an open frame that keeps the shard.
 */
const shown = async (t) => {
  const s = await setup(t, { module: viewLive });
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  const request = s.live.at(-1);
  request.respond(200);
  request.send(`${JSON.stringify(["open", ["app.cards"], [], 30_000, "k3J9aZ_-0123456789abcd"])}\n`);
  await settle();
  return { s, request };
};

test("a live island of a view the browser rendered is listed with generation 0", async (t) => {
  const s = await setup(t, { module: viewLive });
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(s.live.at(-1).body.shards["app.cards"], 0);
});

test("a refresh frame for the island asks for exactly one shard request", async (t) => {
  const { s, request } = await shown(t);
  const loaded = shardRequests(s).length; // the load after the bind
  assert.equal(loaded, 1);
  request.send(`${JSON.stringify(["refresh", "app.cards", 9])}\n`);
  await settle();
  assert.equal(shardRequests(s).length, loaded + 1);
  request.send(`${JSON.stringify(["ping"])}\n`);
  await settle();
  assert.equal(shardRequests(s).length, loaded + 1, "a ping renders nothing");
});

test("an open frame without a refresh frame makes no request more", async (t) => {
  const { s } = await shown(t);
  assert.equal(shardRequests(s).length, 1); // the load after the bind alone
});
