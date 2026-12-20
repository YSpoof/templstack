// Keeping stops at the first position where the old and the new list of
// the region's States differ (regionState.js keptSignals): two instances
// of one component after a condition shift together, so the second never
// takes the first's value. Under both drivers on a page the server
// rendered, and on one its view rendered: Details opened on a pinned
// document stays closed, and History too, on an unpinned one; between two
// unpinned documents Details stays open; back to a pinned one nothing is
// kept, said once in development.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import { api, history } from "./keepStatePages.mjs";
import { prefixView, region, shown } from "./keepStatePrefix.mjs";
import { follow } from "../expr.js";

/** view shows the page its view rendered, of /a?id=1. */
const view = async (t) => {
  const s = await setupView(t, { module: prefixView, dev: true, keepState: true });
  await follow("/a?id=1");
  await settle();
  return { doc: s.doc, go: (id) => s.click(id), renders: s.renders };
};

for (const [name, open] of [
  ["History", (t) => history(t, region)],
  ["Navigation API", (t) => api(t, region)],
  ["a view", view],
]) {
  test(`${name}: two instances of one component after a condition shift together: nothing after the first difference is kept`, async (t) => {
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args.map(String).join(" "));
    t.after(() => (console.error = original));
    const s = await open(t);
    const step = async (act) => {
      await act();
      await settle();
      return shown(s.doc);
    };
    const click = (id) => step(() => s.doc.getElementById(id).dispatch("click"));
    assert.equal(shown(s.doc), "false false false");
    assert.equal(await click("toggleDetails"), "false true false");
    assert.equal(await step(() => s.go("i2")), "- false false", "the pinned panel went: neither Details nor History is open");
    assert.equal(await click("toggleDetails"), "- true false");
    assert.equal(await step(() => s.go("i4")), "- true false", "the same States in the same order: Details kept open");
    assert.equal(await step(() => s.go("i3")), "false false false", "the pinned panel came: nothing kept");
    assert.equal(errors.filter((e) => e.includes("the State 0:1 of the page /a")).length, 1, errors.join("\n"));
    if (s.renders !== undefined) assert.ok(s.renders.every((r) => r === "browser"), String(s.renders));
  });
}
