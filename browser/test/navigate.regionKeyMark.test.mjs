// A link of the layouts before the page region whose query holds the
// default of a key of the region (?page=1 on /a) is marked alike on a fresh
// load, after a body swap, after a region swap and after a refresh in
// place: the links are marked once every key of the page is bound, not as
// the walk meets them. The same for a link inside the region, and for a key
// a marker of the region reads as for a render key only the signal table
// carries (rx/ref RenderKey).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { comment, h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { settle, setup } from "./navigateRegionFake.mjs";

// page is the region's URL state page, default 1, a render key.
const entry = ["0:1", "i", "1", ["q", "page", "1", "render"]];

const arrange = (t, first, read) =>
  setup(t, {
    first,
    extra: () => ({
      layout: [comment(`ts= ${JSON.stringify({ s: [entry] })}`), h("a", { href: "/a?page=1", id: "head" })],
      region: [...(read ? [h("p", { id: "page" }, ...reactive("e2.0", [[entry[0]]], "1"))] : []), h("a", { href: "/a?page=1", id: "in" })],
    }),
  });

const marks = (s) => ["head", "in"].map((id) => s.doc.getElementById(id).getAttribute("aria-current"));

for (const [read, what] of [
  [false, "a render key no marker reads"],
  [true, "a key a marker of the region reads"],
]) {
  test(`${what}: a fresh load of /a marks the header's and the region's /a?page=1`, async (t) => {
    const s = await arrange(t, "/a", read);
    assert.deepEqual(marks(s), ["page", "page"]);
  });

  for (const [from, swap] of [
    ["/c", "body"],
    ["/b", "page"],
  ]) {
    test(`${what}: a swap (${swap}) from ${from} to /a marks them as a fresh load`, async (t) => {
      const s = await arrange(t, from, read);
      s.click("to/a");
      await settle();
      assert.deepEqual(s.swaps.at(-1), ["/a", swap]);
      assert.deepEqual(marks(s), ["page", "page"]);
    });
  }

  test(`${what}: a refresh in place of /a marks them as a fresh load`, async (t) => {
    const s = await arrange(t, "/a", read);
    $.refreshPage();
    await settle();
    assert.deepEqual(marks(s), ["page", "page"]);
  });
}
