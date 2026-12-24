// The opt-in rule and the wrapper of view transitions (add-view-transitions),
// with a fake startViewTransition.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { aroundSwap, canAnimate, optedIn, transitionTypes, wholeKept } from "../transition.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { verifyKeep } from "../keep.js";
import { withTransitions } from "./transitionFake.mjs";

const table = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));

test("the transition types are the shared table's", () => {
  assert.deepEqual(transitionTypes, table("protocol.json").transitionTypes);
  assert.ok(table("protocol.json").attributes.includes("data-templstack-transition"));
});

test("the opt-in rule follows the shared table", () => {
  for (const { chain, shard, on } of table("transitions.json").cases) {
    // chain[0] decides; the last is the html element.
    const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });
    let inner = h(chain.length === 1 ? "html" : "a", attrs(chain[0]));
    const decides = inner;
    for (let i = 1; i < chain.length; i++) inner = h(i === chain.length - 1 ? "html" : "div", attrs(chain[i]), inner);
    makeDocument(inner);
    assert.equal(optedIn(decides, { shard }), on, JSON.stringify({ chain, shard }));
  }
});

test("canAnimate: the API, a shown document, no preference for reduced motion", () => {
  const doc = makeDocument(h("html", {}));
  assert.equal(canAnimate(doc), false, "no API");
  withTransitions(doc);
  assert.equal(canAnimate(doc), true);
  doc.visibilityState = "hidden";
  assert.equal(canAnimate(doc), false, "hidden");
  doc.visibilityState = "visible";
  doc.defaultView = { matchMedia: (query) => ({ matches: query === "(prefers-reduced-motion: reduce)" }) };
  assert.equal(canAnimate(doc), false, "reduced motion");
});

test("aroundSwap runs the swap at once unless opted in, else inside a transition of its type", async () => {
  const section = h("section", { "data-templstack-transition": "" }, h("p", {}));
  const plain = h("div", {});
  const doc = makeDocument(h("html", {}, section, plain));
  const calls = withTransitions(doc);
  let swapped = 0;
  await aroundSwap(doc, () => swapped++, { type: "shard", decidedBy: plain });
  assert.equal(swapped, 1);
  assert.equal(calls.length, 0);
  const done = aroundSwap(doc, () => swapped++, { type: "shard", decidedBy: section });
  assert.equal(swapped, 1, "the swap waits for the old state's capture");
  await done;
  assert.equal(swapped, 2);
  assert.deepEqual(calls[0].types, ["shard"]);
  await aroundSwap(doc, () => swapped++, { type: "shard", decidedBy: section, skip: true });
  assert.equal(calls.length, 1, "skipped");
});

test("aroundSwap without types passes the update alone; a failing swap rejects", async () => {
  const section = h("section", { "data-templstack-transition": "" });
  const doc = makeDocument(h("html", {}, section));
  const calls = withTransitions(doc, { objects: false });
  let swapped = false;
  await aroundSwap(doc, () => (swapped = true), { type: "forward", decidedBy: section });
  assert.equal(swapped, true);
  assert.equal(calls.at(-1).types, null);
  await assert.rejects(aroundSwap(doc, () => { throw new Error("moved"); }, { type: "shard", decidedBy: section }), /moved/);
  // Without a transition the swap runs at once: its error is thrown.
  assert.throws(() => aroundSwap(doc, () => { throw new Error("plain"); }, { type: "shard", decidedBy: null }), /plain/);
});

test("aroundSwap adds the type same to a navigation's; untyped without types", async () => {
  const section = h("section", { "data-templstack-transition": "" });
  const doc = makeDocument(h("html", {}, section));
  const calls = withTransitions(doc);
  await aroundSwap(doc, () => {}, { type: "back", same: true, decidedBy: section });
  await aroundSwap(doc, () => {}, { type: "back", same: false, decidedBy: section });
  assert.deepEqual(calls.map((c) => c.types), [["back", "same"], ["back"]]);
  const untyped = withTransitions(doc, { objects: false });
  await aroundSwap(doc, () => {}, { type: "forward", same: true, decidedBy: section });
  assert.equal(untyped.at(-1).types, null);
});

// Scenario "Playing video in a shard".
test("kept elements get a temporary name during the transition, the author's own name stays", async () => {
  // Marks as Keep() writes them, verified as the walk does; a plain
  // attribute is no mark.
  const video = h("video", { id: "intro", "data-templstack-keep": "T" });
  const named = h("div", { id: "map", "data-templstack-keep": "T" });
  const plain = h("div", { id: "planted", "data-templstack-keep": "" });
  for (const el of [video, named, plain]) verifyKeep(el, "T");
  const start = comment("start");
  const end = comment("end");
  const section = h("section", { "data-templstack-transition": "" }, start, h("div", {}, video), named, plain, end);
  const doc = makeDocument(h("html", {}, section));
  doc.defaultView = { getComputedStyle: (el) => ({ viewTransitionName: el === named ? "map" : "none" }) };
  const calls = withTransitions(doc, { hold: true });
  const kept = wholeKept(start, end);
  assert.deepEqual(kept, [video, named]);
  let during = null;
  const done = aroundSwap(doc, () => (during = video.style.getPropertyValue("view-transition-name")), { type: "shard", decidedBy: section, kept });
  calls[0].release();
  calls[0].finish();
  await done;
  await settle();
  assert.match(during, /^templstack-keep-\d+$/);
  assert.equal(video.style.getPropertyValue("view-transition-name"), "");
  assert.equal(named.style.getPropertyValue("view-transition-name"), "");
});

// A new transition while the previous one still animates the kept element:
// the runtime's own name is taken again, and the older transition's end
// leaves the newer name in place.
test("a kept element stays named when a new transition skips the one that named it", async () => {
  const video = h("video", { id: "intro", "data-templstack-keep": "T" });
  verifyKeep(video, "T");
  const section = h("section", { "data-templstack-transition": "" }, video);
  const doc = makeDocument(h("html", {}, section));
  // The computed name includes the inline one, as in a browser.
  doc.defaultView = { getComputedStyle: (el) => ({ viewTransitionName: el.style.getPropertyValue("view-transition-name") || "none" }) };
  const name = () => video.style.getPropertyValue("view-transition-name");
  const calls = withTransitions(doc, { hold: true });
  aroundSwap(doc, () => {}, { type: "shard", decidedBy: section, kept: [video] });
  calls[0].release();
  const first = name();
  assert.match(first, /^templstack-keep-\d+$/);
  aroundSwap(doc, () => {}, { type: "shard", decidedBy: section, kept: [video] });
  await calls[0].finished;
  await settle();
  assert.match(name(), /^templstack-keep-\d+$/, "named for the second capture");
  assert.notEqual(name(), first);
  calls[1].release();
  calls[1].finish();
  await calls[1].finished;
  await settle();
  assert.equal(name(), "");
});

// Both forms of startViewTransition throw: the page is still updated, at
// once as without a transition, and no temporary name stays.
test("aroundSwap swaps without a transition when the browser refuses one", () => {
  const video = h("video", { id: "intro", "data-templstack-keep": "T" });
  verifyKeep(video, "T");
  const section = h("section", { "data-templstack-transition": "" }, video);
  const doc = makeDocument(h("html", {}, section));
  withTransitions(doc, { throws: true });
  let swapped = false;
  const result = aroundSwap(doc, () => (swapped = true), { type: "shard", decidedBy: section, kept: [video] });
  assert.equal(result, undefined);
  assert.equal(swapped, true);
  assert.equal(video.style.getPropertyValue("view-transition-name"), "");
});

// A browser that renders no frame never captures the old page, so never
// calls the update by itself: after updateWait (500 ms) the transition is
// skipped, which makes a standard browser call it; one that does not even
// then gets the swap directly 100 ms later. The swap runs once, also when the
// browser's call comes late, and the temporary names go.
test("aroundSwap gives up a transition whose update the browser does not call in time", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  for (const stall of ["untilSkip", "never"]) {
    const video = h("video", { id: "intro", "data-templstack-keep": "T" });
    verifyKeep(video, "T");
    const section = h("section", { "data-templstack-transition": "" }, video);
    const doc = makeDocument(h("html", {}, section));
    const calls = withTransitions(doc, { stall });
    let swaps = 0;
    const done = aroundSwap(doc, () => swaps++, { type: "shard", decidedBy: section, kept: [video] });
    await settle();
    t.mock.timers.tick(499);
    await settle();
    assert.equal(swaps, 0, `${stall}: the browser may still call it`);
    assert.equal(calls[0].skipCalls, undefined);
    t.mock.timers.tick(1);
    await settle();
    assert.equal(calls[0].skipCalls, 1, stall);
    t.mock.timers.tick(100);
    await settle();
    await done;
    assert.equal(swaps, 1, stall);
    calls[0].release(); // the browser's call, late
    await settle();
    assert.equal(swaps, 1, `${stall}: once`);
    assert.equal(video.style.getPropertyValue("view-transition-name"), "", stall);
  }
});

// The swap's error still reaches the caller when the runtime ran it.
test("aroundSwap rejects with the error of a swap it ran itself", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const section = h("section", { "data-templstack-transition": "" });
  const doc = makeDocument(h("html", {}, section));
  withTransitions(doc, { stall: "never" });
  const done = aroundSwap(doc, () => { throw new Error("moved"); }, { type: "shard", decidedBy: section });
  t.mock.timers.tick(500);
  t.mock.timers.tick(100);
  await assert.rejects(done, /moved/);
});
