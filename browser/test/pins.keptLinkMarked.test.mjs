// A link to the page on screen inside a wholly kept element (Keep()) is
// marked aria-current="page" on a fresh load, after a body swap, after a
// region swap and after a refresh in place alike (runtime.js markLinks, which
// reaches the links the kept element holds).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { h } from "./fakeDom.mjs";
import { settle, setup } from "./navigateRegionFake.mjs";

const kept = (path) => h("aside", { id: "panel", "data-templstack-keep": "" }, h("a", { href: "/a", id: "inKept" }, path));

const arrange = (t, first) => setup(t, { first, extra: (path) => ({ layout: [kept(path)], region: [] }) });

const mark = (s) => s.doc.getElementById("inKept").getAttribute("aria-current");

test("a link inside a kept element is marked after a fresh load of its page", async (t) => {
  const s = await arrange(t, "/a");
  assert.equal(mark(s), "page");
});

// The fake window stands at /a: the page leaves it and comes back.
for (const [away, swap] of [
  ["/c", "body"],
  ["/b", "page"],
]) {
  test(`a link inside a kept element is unmarked away from its page and marked back after a ${swap} swap`, async (t) => {
    const s = await arrange(t, "/a");
    const panel = s.doc.getElementById("panel");
    assert.equal(mark(s), "page");
    s.click(`to${away}`);
    await settle();
    assert.deepEqual(s.swaps.at(-1), [away, swap]);
    assert.equal(mark(s), null);
    s.click("to/a");
    await settle();
    assert.deepEqual(s.swaps.at(-1), ["/a", swap]);
    assert.equal(s.doc.getElementById("panel"), panel, "the element is kept");
    assert.equal(mark(s), "page");
  });
}

test("a link inside a kept element is marked after a refresh in place of its page", async (t) => {
  const s = await arrange(t, "/a");
  $.refreshPage();
  await settle();
  assert.equal(mark(s), "page");
});
