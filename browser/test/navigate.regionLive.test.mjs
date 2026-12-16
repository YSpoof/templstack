// A layout's live shard across a page swap (live-frames): the frame digest
// leaves its generation and content out, so the instance asks again only
// when the destination names another generation than the one it holds, or
// its last request failed; generations are random, so only a difference
// tells. A destination whose instance differs otherwise has another frame
// digest (ui/regionlive_test.go), which replaces the body. Only a page that
// names its visitor leaves them out: the fake's frame is the same whatever
// the menu holds, so the tests of a changed generation name one.
import { test } from "node:test";
import assert from "node:assert/strict";
import { layout, settle, setup, text } from "./navigateRegionFake.mjs";

const shardRequests = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/"));
const menuStart = (s) => s.doc.getElementById("menu").previousSibling;

/**
 * open answers the page's live request with an open frame that keeps the
 * menu.
 */
const open = async (s) => {
  const [request] = s.live;
  request.respond(200);
  request.send(`${JSON.stringify(["open", ["app.menu"], [], 30_000, "k3J9aZ_-0123456789abcd"])}\n`);
  await settle();
  return request;
};

test("a layout live shard whose generation the destination names makes no request", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5 });
  await open(s);
  const shown = s.doc.getElementById("menu");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.doc.getElementById("menu"), shown, "the same node");
  assert.equal(shardRequests(s).length, 0);
});

test("a layout live shard refreshed by a frame makes no request at a swap to its generation", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, visitor: "v1" });
  const live = await open(s);
  Object.assign(layout, { liveGen: 9, menu: "out" }); // an Invalidate: the frame and the next renders
  live.send(`${JSON.stringify(["refresh", "app.menu", 9])}\n`);
  await settle();
  assert.equal(shardRequests(s).length, 1, "the frame's request");
  assert.equal(text(s.doc, "menu"), "signed out");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(shardRequests(s).length, 1, "none at the swap");
  assert.equal(text(s.doc, "menu"), "signed out");
});

test("a layout live shard that missed a frame asks once, in its kept node, and holds the new generation", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, visitor: "v1" });
  await open(s);
  const start = menuStart(s);
  Object.assign(layout, { liveGen: 9, menu: "out" }); // invalidated; the connection missed it
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(shardRequests(s).length, 1, "one request");
  assert.equal(text(s.doc, "menu"), "signed out");
  assert.equal(menuStart(s), start, "the answer lands in the kept instance");
  s.click("to/a");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.equal(shardRequests(s).length, 1, "the generation was adopted: no request more");
});

test("a layout live shard whose last request failed asks again at a swap", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, shardStatus: 500 });
  await open(s);
  const error = console.error;
  console.error = () => {};
  t.after(() => (console.error = error));
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  assert.equal(shardRequests(s).length, 1);
  Object.assign(layout, { shardStatus: 200, menu: "out" });
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(shardRequests(s).length, 2, "one request");
  assert.equal(text(s.doc, "menu"), "signed out");
});

test("a layout live shard's request under way at a swap to its generation is not aborted", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, holdShard: true, visitor: "v1" });
  await open(s);
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  const [request] = shardRequests(s);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(request.aborted, false);
  assert.equal(shardRequests(s).length, 1);
});

// Scenario "Only a page that names its visitor leaves values out": a page
// of no named visitor counts a live shard's placeholder alone in its
// frame, so a deferred live shard asks again at every swap, as any
// deferred shard does; with a named visitor it goes by its generation.
for (const visitor of [null, "?", "v1"]) {
  test(`a deferred layout live shard on a page of visitor ${visitor}`, async (t) => {
    const s = await setup(t, { liveMenu: true, deferMenu: true, liveGen: 5, visitor });
    await open(s);
    await settle();
    assert.equal(text(s.doc, "menu"), "signed in", "loaded");
    const loaded = shardRequests(s).length;
    layout.menu = "out";
    s.click("to/b");
    await settle();
    s.click("to/a");
    await settle();
    assert.deepEqual(s.swaps.map(([, swap]) => swap), ["page", "page"]);
    const named = visitor === "v1";
    assert.equal(shardRequests(s).length, named ? loaded : loaded + 2, named ? "none: same generation" : "one per swap");
    assert.equal(text(s.doc, "menu"), named ? "signed in" : "signed out");
  });
}

// A live shard that a layout shard's refresh brought, which the
// destination's render of that shard does not hold, is no reason to
// replace the body: the layout shard takes the destination's content, which
// releases it.
test("a live shard inside a refreshed layout shard, absent from the destination, leaves the region swap alone", async (t) => {
  const s = await setup(t, { nestedLive: true, visitor: "v1" });
  const errors = [];
  const error = console.error;
  console.error = (...args) => errors.push(args.join(" "));
  t.after(() => (console.error = error));
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "inner"), "inner", "the refresh brought it");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.doc.getElementById("inner"), null, "released with the menu's old content");
  assert.equal(text(s.doc, "menu"), "signed in");
  assert.deepEqual(errors, []);
});

// A page that names no visitor counts a live shard's content in its frame
// as rendered: one whose content was replaced since (a sign-in by a
// procedure that refreshes it, no navigation), at a swap to a page whose
// frame matches the one first rendered (a sign-out by a redirect in
// place), asks again whatever its generation, as any replaced shard does.
test("an unnamed page's layout live shard replaced since its frame asks again at a swap of the same generation", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, menu: "out" });
  await open(s);
  layout.menu = "in"; // signed in: the procedure's answer refreshes the menu
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "menu"), "signed in");
  const before = shardRequests(s).length;
  layout.menu = "out"; // signed out: the anonymous frame, the one on screen
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(shardRequests(s).length, before + 1, "asked again");
  assert.equal(text(s.doc, "menu"), "signed out");
});

test("a named visitor's layout live shard replaced since its frame goes by its generation at a swap", async (t) => {
  const s = await setup(t, { liveMenu: true, liveGen: 5, menu: "out", visitor: "v1" });
  await open(s);
  layout.menu = "in";
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  const before = shardRequests(s).length;
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(shardRequests(s).length, before, "the same generation: nothing asked");
  assert.equal(text(s.doc, "menu"), "signed in");
});
