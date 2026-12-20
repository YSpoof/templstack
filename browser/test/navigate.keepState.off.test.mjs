// Where the page's script element does not say that the server keeps the
// page region's States (data-templstack-keepstate, which no released
// server writes), a navigation that changes a render key keeps nothing, as
// a fresh load: every State starts again from its seed, on a page the
// server rendered, even with member k in its table, and on a page its view
// rendered; no dialog, popover or focus of the region is given back; a
// shard given a State asks nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { settle } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import { api, history, keepView, region, shown } from "./keepStatePages.mjs";

/**
 * extra is region's page with a dialog, a field in it, a popover and the
 * shard app.menu given the counter ("0:1").
 */
const extra = (path) => {
  const own = region(path);
  const parts = [h("dialog", { id: "panel" }, h("input", { id: "field" })), h("div", { id: "tip", popover: "" })];
  const shard = [comment(`ts# app.menu 0.1 ${JSON.stringify([["0:1"]])}`), h("span", {}, "menu"), comment("/ts#")];
  return { ...own, region: [...own.region, ...parts, ...shard] };
};

/** carried returns what the page shows of the dialog, popover and focus. */
const carried = (doc) => [doc.getElementById("panel").matches(":modal"), doc.getElementById("tip").matches(":popover-open"), doc.activeElement === doc.getElementById("field")];

/** shardRequests counts the shard requests of s since from. */
const shardRequests = (s, from) => s.requests.slice(from).filter((r) => String(r.url).includes("/_templstack/shard/")).length;

for (const [name, open] of [
  ["History", (t) => history(t, extra, false)],
  ["Navigation API", (t) => api(t, extra, false)],
]) {
  test(`${name}: without the server's mark a render-key navigation keeps nothing`, async (t) => {
    const s = await open(t);
    s.doc.getElementById("stInc").dispatch("click");
    s.doc.getElementById("stToggle").dispatch("click");
    await settle();
    s.doc.getElementById("panel").showModal();
    s.doc.getElementById("tip").showPopover();
    s.doc.getElementById("field").focus();
    assert.equal(shown(s.doc), "1 true  1");
    assert.deepEqual(carried(s.doc), [true, true, true]);
    const from = s.requests.length;
    s.go("p2");
    await settle();
    assert.equal(shown(s.doc), "0 false  2", "every State at its seed");
    assert.deepEqual(carried(s.doc), [false, false, false], "no dialog, popover or focus given back");
    assert.equal(shardRequests(s, from), 0, "the shard asks nothing");
  });
}

test("View: without the server's mark a render-key navigation keeps nothing", async (t) => {
  const s = await setupView(t, { module: keepView });
  follow("/a?page=1"); // a first render by the view
  await settle();
  s.doc.getElementById("stInc").dispatch("click");
  s.doc.getElementById("stToggle").dispatch("click");
  await settle();
  assert.equal(shown(s.doc), "1 true  1");
  s.click("p2");
  await settle();
  assert.deepEqual(s.renders, ["browser", "browser"]);
  assert.equal(shown(s.doc), "0 false  2", "every State at its seed");
});
