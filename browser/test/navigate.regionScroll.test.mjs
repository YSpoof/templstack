// The page region's scroll containers (live-frames): the elements around
// the region whose computed overflow scrolls are the page's scroll, as the
// window is: a page swap forward puts them at the top, unless the link
// keeps the position; back and forward bring them back to where they were
// when the entry was left; a refresh of the page keeps them; a layout's
// scroller beside the region and an element of hidden overflow keep their
// position; a body swap reads the style of the region's scrollers alone,
// to keep the positions of the entry it leaves.
import { test } from "node:test";
import assert from "node:assert/strict";
import { refreshPage } from "../expr.js";
import { createRegionScroll } from "../regionScroll.js";
import { h } from "./fakeDom.mjs";
import { computed } from "./fakeOverflow.mjs";
import { settle, setup } from "./navigateRegionFake.mjs";

/**
 * extra is the layout's list beside the region, a link that keeps the
 * position and one to a fragment, and the region's fragment target.
 */
const extra = () => ({
  layout: [h("ul", { id: "side", style: "overflow:auto" }), h("a", { href: "/b", id: "keep/b", "data-templstack-noscroll": "" }), h("a", { href: "/b#deep", id: "frag/b" })],
  region: [h("p", { id: "deep" })],
});

const open = (t, scroller = "overflow-y:auto") => setup(t, { scroller, extra });
const main = (s) => s.doc.getElementById("main");
const scrolled = (s, top, left = 0) => {
  main(s).scrollTop = top;
  main(s).scrollLeft = left;
};

test("a page swap forward scrolls the region's scroller to the top, the list beside it kept", async (t) => {
  const s = await open(t);
  const shown = main(s);
  scrolled(s, 300, 20);
  s.doc.getElementById("side").scrollTop = 150;
  computed.length = 0;
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(main(s), shown, "the same element");
  assert.equal(main(s).scrollTop, 0);
  assert.equal(main(s).scrollLeft, 20, "overflow-x visible: not a scroller that way");
  assert.equal(s.doc.getElementById("side").scrollTop, 150);
  assert.deepEqual(
    computed.map((el) => el.getAttribute("id")),
    ["main"],
    "the ancestors' style read once",
  );
});

test("data-templstack-noscroll keeps the region's scroller where it is", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  s.click("keep/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(main(s).scrollTop, 300);
});

test("a fragment link scrolls the region's scroller to the top, then its target into view", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  s.click("frag/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(main(s).scrollTop, 0);
  assert.equal(s.doc.getElementById("deep").scrolledIntoView, 1);
});

test("back and forward bring the region's scroller back to where each entry left it", async (t) => {
  const s = await open(t, "overflow:auto");
  scrolled(s, 300, 30);
  s.click("to/b");
  await settle();
  scrolled(s, 50, 5);
  s.window.history.back();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.deepEqual([main(s).scrollTop, main(s).scrollLeft], [300, 30]);
  s.window.history.forward();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.deepEqual([main(s).scrollTop, main(s).scrollLeft], [50, 5]);
});

test("a refresh of the page keeps the region's scroller where it is", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  refreshPage();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.equal(main(s).scrollTop, 300);
});

test("an element of hidden overflow around the region keeps its position", async (t) => {
  const s = await open(t, "overflow:hidden");
  scrolled(s, 40);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(main(s).scrollTop, 40);
});

test("a body swap reads the style of the region's own scrollers alone", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  const left = main(s);
  computed.length = 0;
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/c", "body"]);
  assert.equal(computed.length, 1);
  assert.equal(computed[0], left, "kept for the entry left");
});

// An entry left by a body swap keeps the position it had then: a later
// traversal into it from a page of the same frame does not bring back an
// older one.
test("an entry left by a body swap comes back where it was left", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  s.click("to/b");
  await settle();
  s.window.history.back();
  await settle();
  assert.equal(main(s).scrollTop, 300);
  scrolled(s, 100);
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/c", "body"]);
  s.click("to/b");
  await settle();
  s.window.history.go(-2);
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.equal(main(s).scrollTop, 100);
});

// The scrollers noted at a leave are held until the swap's show alone, and
// not at all for a body swap: no old body is kept alive.
test("the region's scroll holds no element after its show, nor after a leave by a body swap", async (t) => {
  const s = await open(t);
  const scroll = createRegionScroll(s.doc);
  scroll.leave("k1", "frame1", true);
  scrolled(s, 300);
  scroll.show("k2", "frame1", false);
  assert.equal(main(s).scrollTop, 0, "the swap's show scrolls it");
  scrolled(s, 300);
  scroll.show("k2", "frame1", false);
  assert.equal(main(s).scrollTop, 300, "a second show holds none");
  scroll.leave("k2", "frame1", false);
  scroll.show("k1", "frame1", true);
  assert.equal(main(s).scrollTop, 300, "a leave by a body swap holds none");
});

// detail.swap "none": a change of URL state alone, by a link or by back,
// moves no scroller, as it moves no window; the page swap back restores.
test("a URL state change moves the region's scroller neither forward nor back", async (t) => {
  const s = await open(t);
  scrolled(s, 300);
  s.click("to/b");
  await settle();
  assert.equal(main(s).scrollTop, 0);
  scrolled(s, 120);
  s.click("to/bz");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "none"]);
  assert.equal(main(s).scrollTop, 120, "URL state alone: kept");
  s.window.history.back();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "none"]);
  assert.equal(main(s).scrollTop, 120, "back over URL state alone: kept");
  s.window.history.back();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.equal(main(s).scrollTop, 300, "back to /a: where it was left");
});
