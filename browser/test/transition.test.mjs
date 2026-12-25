// The opt-in rule and the wrapper of view transitions (add-view-transitions),
// with a fake startViewTransition.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { aroundSwap, canAnimate, optedIn, transitionTypes, wholeKept } from "../transition.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { Fragment } from "./fakeNode.mjs";
import { verifyKeep } from "../keep.js";
import { withTransitions } from "./transitionFake.mjs";

const table = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));

test("the transition types are the shared table's", () => {
  assert.deepEqual(transitionTypes, table("protocol.json").transitionTypes);
  assert.ok(table("protocol.json").attributes.includes("data-templstack-transition"));
});

test("the opt-in rule follows the shared table", () => {
  for (const { chain, shard, same = false, on } of table("transitions.json").cases) {
    // chain[0] decides; the last is the html element.
    const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });
    let inner = h(chain.length === 1 ? "html" : "a", attrs(chain[0]));
    const decides = inner;
    for (let i = 1; i < chain.length; i++) inner = h(i === chain.length - 1 ? "html" : "div", attrs(chain[i]), inner);
    makeDocument(inner);
    assert.equal(optedIn(decides, { shard, same }), on, JSON.stringify({ chain, shard, same }));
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

// A link or form taken out of the document since it was followed (its handler
// closed the menu it stood in) has no html element above it: its own marks and
// those left above it count, then the html element decides, as for a
// navigation without a link. Each pair gives what a link in the document
// with those two marks gives.
test("a link no longer in the document leaves the decision to the html element", async () => {
  const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });
  const ran = async (doc, decidedBy, type = "forward") => {
    const calls = withTransitions(doc);
    let swapped = 0;
    await aroundSwap(doc, () => swapped++, { type, decidedBy });
    assert.equal(swapped, 1);
    return calls.length === 1;
  };
  for (const html of [null, "", "off"]) {
    for (const link of [null, "", "off"]) {
      const want = html !== "off" && link !== "off" && (html !== null || link !== null);
      for (const tag of ["a", "form"]) {
        const here = h(tag, attrs(link));
        assert.equal(await ran(makeDocument(h("html", attrs(html), h("div", {}, here))), here), want, `in the document ${JSON.stringify({ html, link, tag })}`);
        const gone = h(tag, attrs(link));
        h("div", {}, gone); // what is left of the menu, in no document
        assert.equal(await ran(makeDocument(h("html", attrs(html), h("p", {}))), gone), want, JSON.stringify({ html, link, tag }));
      }
    }
  }
  // What is left above the removed link counts.
  const under = h("a", {});
  h("div", { "data-templstack-transition": "off" }, under);
  assert.equal(await ran(makeDocument(h("html", attrs(""), h("p", {}))), under), false, "off left above it");
  // A shard's place is in the document; the html element never turns a shard's on.
  assert.equal(await ran(makeDocument(h("html", attrs(""), h("p", {}))), h("div", {}), "shard"), false);
});

// The value paths turns a navigation's transition on, but one within the path
// on screen (same) starts none: on the element followed or any ancestor, as
// off is read. Around a shard it is a value as any other.
test("the value paths starts no transition for a navigation within one path", async () => {
  const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });
  for (const [html, link, same, want] of [
    ["paths", null, false, ["forward"]],
    ["paths", null, true, null],
    [" PATHS ", null, true, null],
    ["", "paths", true, null],
    ["", "paths", false, ["forward"]],
    [null, "paths", false, ["forward"]],
    ["paths", "", true, null],
    ["paths", "off", false, null],
    ["", null, true, ["forward", "same"]],
  ]) {
    const a = h("a", attrs(link));
    const doc = makeDocument(h("html", attrs(html), h("div", {}, a)));
    const calls = withTransitions(doc);
    let swapped = 0;
    await aroundSwap(doc, () => swapped++, { type: "forward", same, decidedBy: a });
    assert.equal(swapped, 1);
    assert.deepEqual(calls.length === 1 ? calls[0].types : null, want, JSON.stringify({ html, link, same }));
    // The same link, taken out of the document: html decides alike.
    const gone = h("a", attrs(link));
    const other = makeDocument(h("html", attrs(html), h("p", {})));
    const later = withTransitions(other);
    await aroundSwap(other, () => {}, { type: "forward", same, decidedBy: gone });
    assert.deepEqual(later.length === 1 ? later[0].types : null, want, `gone ${JSON.stringify({ html, link, same })}`);
  }
  const section = h("section", attrs("paths"), h("p", {}));
  const doc = makeDocument(h("html", {}, section));
  const calls = withTransitions(doc);
  await aroundSwap(doc, () => {}, { type: "shard", decidedBy: section });
  assert.deepEqual(calls.map((c) => c.types), [["shard"]]);
});

// A link in a shadow tree: the marks above its host count, as its other
// attributes do (prefetch.js closestAcross): an off around the host wins over
// a mark on html, and the mark on html reaches the link.
test("the marks above a shadow host count for a link in its tree", async () => {
  const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });
  for (const [around, inside, want] of [
    [null, null, true],
    ["off", null, false],
    [null, "off", false],
    ["off", "", false],
  ]) {
    const link = h("a", attrs(inside));
    const host = h("app-menu", {});
    // A shadow root: a fragment whose host the DOM gives (a prototype's getter, as dom.js reads members).
    const root = new (class extends Fragment {
      get host() {
        return host;
      }
    })();
    root.appendChild(link);
    const doc = makeDocument(h("html", attrs(""), h("div", attrs(around), host)));
    const calls = withTransitions(doc);
    await aroundSwap(doc, () => {}, { type: "forward", decidedBy: link });
    assert.equal(calls.length === 1, want, JSON.stringify({ around, inside }));
  }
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
