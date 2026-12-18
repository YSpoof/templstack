// Islands after a view navigation (design-pages-islands.md 1.2): the region
// the view rendered holds the shards' comments, and once it is bound the
// runtime loads them as it loads a server's deferred shards: one shard
// request per Component and Defer placement, none for Lazy until its
// fallback comes near the viewport. A failed load keeps the fallback and
// sets Failed().
import { test } from "node:test";
import assert from "node:assert/strict";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";
import { settle, setup, table, text } from "./navigateViewFake.mjs";
import * as viewIslands from "./viewIslands.mjs";

table.e6 = [[(s) => s.failed(), ["h"]]]; // e6.0: app.cards' Failed()

const shardRequests = (s, from) => s.requests.slice(from).map((r) => new URL(String(r.url)).pathname).filter((path) => path.startsWith("/_templstack/shard/"));

const withObserver = (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  FakeIntersectionObserver.instances = [];
  t.after(() => delete globalThis.IntersectionObserver);
};

test("a view navigation's islands load after the bind: one shard request per Component and Defer, none for Lazy until it is seen", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: viewIslands });
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(text(s.doc, "viewHeading"), "a");
  assert.deepEqual(shardRequests(s, from), ["/_templstack/shard/app.cards", "/_templstack/shard/app.cards"]);
  assert.equal(s.doc.getElementById("deferFallback"), null); // the answer replaced the fallback
  assert.notEqual(s.doc.getElementById("lazyBox"), null);
  const [observer] = FakeIntersectionObserver.instances.filter((o) => o.targets.includes(s.doc.getElementById("lazyBox")));
  observer.intersect();
  await settle();
  assert.deepEqual(shardRequests(s, from), ["/_templstack/shard/app.cards", "/_templstack/shard/app.cards", "/_templstack/shard/app.feed"]);
  assert.equal(s.doc.getElementById("lazyBox"), null);
});

test("an island's request carries the instance the view numbered and its arguments", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: viewIslands });
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  const bodies = s.requests.slice(from).filter((r) => String(r.url).includes("/_templstack/shard/")).map((r) => r.body);
  assert.deepEqual(bodies, [
    { instance: "0.1", args: [["0:0", "i", "1"], "a"], signals: {} },
    { instance: "0.2", args: [["0:0", "i", "1"], "deferred"], signals: {} },
  ]);
});

table.e7 = [[(s) => (s.pending() ? "busy" : "idle"), ["h"]]]; // e7.0: app.cards' Pending()

// The view of viewIslands that shows app.cards' Pending() before its
// islands, as the generator writes a view holding the handle. A binding
// keeps on its first run what was rendered (bind.js), on a server page as
// in a region: a Pending() bound after the island that loads shows the
// change only at the next one, as the server's page does.
const [islands] = viewIslands.default;
const pendingIslands = {
  ...viewIslands,
  default: [(c0, c1) => (b) => `<p id="islandPending">${b.text("e7.0", [c1])}</p>${islands(c0, c1)(b)}`, ["t", "h"]],
};

test("an island the view placed turns the held handle's Pending() while it loads, as a server page's does", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: pendingIslands, holdShard: true });
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(text(s.doc, "islandPending"), "busy");
  const held = s.requests.slice(from).filter((r) => String(r.url).includes("/_templstack/shard/"));
  assert.equal(held.length, 2);
  held[0].respond(500, "text/plain", "failed");
  await settle();
  assert.equal(text(s.doc, "islandPending"), "busy", "one instance still loads");
  held[1].respond(500, "text/plain", "failed");
  await settle();
  assert.equal(text(s.doc, "islandPending"), "idle");
  assert.equal(text(s.doc, "islandFailed"), "status 500");
});

test("a failed island load keeps the fallback and sets Failed()", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: viewIslands, shardStatus: 500 });
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(text(s.doc, "deferFallback"), "Loading");
  assert.equal(text(s.doc, "islandFailed"), "status 500");
});
