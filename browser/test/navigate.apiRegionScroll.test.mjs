// The page region's scroll containers under the Navigation API driver
// (live-frames with live-names-in-place's detail.swap): a page swap
// forward puts them at the top, back brings them back to where the entry
// was left, and a change of URL state alone (swap "none") moves nothing,
// as the window does. The pages are those of the region fake.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { withOverflow } from "./fakeOverflow.mjs";
import { back, link, setup } from "./navigateApiFake.mjs";
import { layout, page, settle, table } from "./navigateRegionFake.mjs";

/**
 * open shows /a of the region fake under the API driver, its region in a
 * scroller, bound as the runtime's boot binds it.
 */
const open = async (t) => {
  layout.scroller = "overflow-y:auto";
  t.after(() => (layout.scroller = null));
  const current = { owner: null };
  const s = await setup(t, {
    pageOf: page,
    boot: (doc) => {
      withOverflow(doc.defaultView);
      const token = doc.querySelector("script").getAttribute("data-templstack-token");
      current.owner = startRuntime(doc, table, { token, fetch: globalThis.fetch });
    },
    start: (body, token, refresh, region) => {
      if (region !== null) return startPageRegion(s.doc, region, token);
      current.owner.dispose();
      current.owner = startRuntime(body, table, { token });
    },
  });
  t.after(() => current.owner.dispose());
  return s;
};

const main = (s) => s.doc.getElementById("main");
const go = async (s, url, id) => {
  await s.window.go({ url, sourceElement: link(s.doc, id) });
  await settle();
};

test("API driver: a page swap forward resets the region's scroller, a URL state change moves nothing, back restores", async (t) => {
  const s = await open(t);
  main(s).scrollTop = 300;
  await go(s, "/b", "to/b");
  assert.deepEqual(s.announced.at(-1).swap, "page");
  assert.equal(main(s).scrollTop, 0, "forward: to the top");
  main(s).scrollTop = 120;
  await go(s, "/b?tab=z", "to/bz");
  assert.deepEqual(s.announced.at(-1).swap, "none");
  assert.equal(main(s).scrollTop, 120, "URL state alone: kept");
  back(s.window);
  await settle();
  assert.deepEqual(s.announced.at(-1).swap, "none");
  assert.equal(main(s).scrollTop, 120, "back over URL state alone: kept");
  back(s.window);
  await settle();
  assert.deepEqual([s.path(), s.announced.at(-1).swap], ["/a", "page"]);
  assert.equal(main(s).scrollTop, 300, "back to /a: where it was left");
});
