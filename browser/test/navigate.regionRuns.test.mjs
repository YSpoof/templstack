// What a page region's swap does to a handler's run that waits (keep-layouts-
// on-navigation with handler-run-page-bounds): a handler in the region has
// the region as its page, so a ui.After timer or an awaited browser call
// (ui.CopyText) that lands after the swap writes nothing, not even to the
// new region's signal of the same identity "0:1"; the same handlers in a
// layout go on across the swap.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { h, on } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { settle, setup, table, text } from "./navigateRegionFake.mjs";

table.e4 = [
  [(s) => async (e$, run$) => { $.after(run$, 1, 1000, () => { s.set("after"); }); }, "s"], // e4.0: ui.After(time.Second, func() { s.Set("after") })
  [(s) => async (e$, run$) => { await $.copyText(run$, "x"); s.set("copied"); }, "s"], // e4.1: ui.CopyText("x"); s.Set("copied")
];

const layoutSignal = [3, "t", ""];

/**
 * extra puts into the layout a text of the signal 3 and the two handlers
 * writing to it, and into the region the same around the signal "0:1",
 * which every page of the frame renders with its own path.
 */
const extra = (path) => {
  const regionSignal = ["0:1", "t", path];
  return {
    layout: [h("p", { id: "lText" }, ...reactive("e2.0", [layoutSignal], "")), h("button", { id: "lAfter", ...on("click", "e4.0", [layoutSignal]) }), h("button", { id: "lCopy", ...on("click", "e4.1", [layoutSignal]) })],
    region: [h("p", { id: "rText" }, ...reactive("e2.0", [regionSignal], path)), h("button", { id: "rAfter", ...on("click", "e4.0", [regionSignal]) }), h("button", { id: "rCopy", ...on("click", "e4.1", [regionSignal]) })],
  };
};

// withClipboard makes navigator.clipboard.writeText wait for the test.
const withClipboard = (t) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  const clipboard = Promise.withResolvers();
  Object.defineProperty(globalThis, "navigator", { value: { clipboard: { writeText: () => clipboard.promise } }, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
  return clipboard;
};

// swapped starts the handler of button, shows /b by a region swap, then
// lets the wait end by finish.
const swapped = async (t, button, finish) => {
  const s = await setup(t, { extra });
  s.doc.getElementById(button).dispatch("click");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  await finish();
  await settle();
  return s;
};

test("a region's ui.After timer does not fire after the region swap; a layout's does", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const tick = () => t.mock.timers.tick(1000);
  const inRegion = await swapped(t, "rAfter", tick);
  assert.equal(text(inRegion.doc, "rText"), "/b", "the new region's signal was not written");
  const inLayout = await swapped(t, "lAfter", tick);
  assert.equal(text(inLayout.doc, "lText"), "after", "the layout's handler went on");
});

test("a region's awaited ui.CopyText stops after the region swap; a layout's goes on", async (t) => {
  const regionClipboard = withClipboard(t);
  const inRegion = await swapped(t, "rCopy", () => regionClipboard.resolve());
  assert.equal(text(inRegion.doc, "rText"), "/b", "the new region's signal was not written");
  const layoutClipboard = withClipboard(t);
  const inLayout = await swapped(t, "lCopy", () => layoutClipboard.resolve());
  assert.equal(text(inLayout.doc, "lText"), "copied", "the layout's handler went on");
});
