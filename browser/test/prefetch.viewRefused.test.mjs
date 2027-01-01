// A prefetch never decides a route's fate (docs/navigation.md, "Prefetch"):
// a page data request sent ahead that is refused (an answer that is no page
// of this build: a rate limiter's 429, a proxy's 503, a 200 without the
// build) is dropped, and the click sends its own request, which the view
// renders; only a click's refusal sends the route to the server for good.
// A page whose module loaded after the page on screen lost its region is
// not fetched ahead: the click that waited for it goes to the server, in
// place.
import { test } from "node:test";
import assert from "node:assert/strict";
import { hover } from "./navigateHistoryFake.mjs";
import { layout } from "./navigateRegionFake.mjs";
import { settle, setup, text, viewRegion } from "./navigateViewFake.mjs";
import { visitorSent, visitorShown } from "../visitor.js";

const prefetching = (r) => r.init.headers["X-Templstack-Prefetch"] === "1";
const refusals = {
  429: [429, "text/plain", "slow down", "", { "X-Templstack-Page": null }],
  503: [503, "text/html", "unavailable", "", { "X-Templstack-Page": null }],
  "200 without the build": [200, "text/html", "a proxy's page", "", { "X-Templstack-Page": null }],
};

for (const [name, refusal] of Object.entries(refusals)) {
  test(`a prefetch answered ${name} marks nothing: the click sends the page data request, rendered in the browser`, async (t) => {
    const s = await setup(t, { post: (path, r) => (prefetching(r) ? refusal : undefined) });
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    await hover(s.doc, "to/a");
    s.click("to/a");
    await settle();
    assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /a", "POST /a"], ["browser"], "a"]);
    s.click("to/b");
    await settle();
    assert.deepEqual([s.methods().at(-1), s.renders.at(-1)], ["POST /b", "browser"]);
  });

  test(`a click answered ${name} sends the route to the server, as before`, async (t) => {
    const original = console.error;
    console.error = () => {};
    t.after(() => (console.error = original));
    const s = await setup(t, { post: (path) => (path === "/a" ? refusal : undefined) });
    s.click("to/a");
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual([s.methods(), s.renders], [["POST /a", "GET /a", "GET /b"], ["server", "server"]]);
  });
}

test("a prefetch refused by a guard whose chain renewed the session gives the page its tag", async (t) => {
  const [ann, renewed, bob] = ["1".repeat(16), "2".repeat(16), "4".repeat(16)];
  for (const [from, want] of [[ann, renewed], [bob, ann]]) {
    const headers = { "X-Templstack-Page": null, "X-Templstack-Visitor": renewed, "X-Templstack-Visitor-From": from };
    const s = await setup(t, { post: () => [403, "text/plain", "no", "", headers] });
    visitorShown(s.doc, ann);
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    await hover(s.doc, "to/a");
    assert.deepEqual([s.methods(), visitorSent(s.window)], [["POST /a"], want]);
  }
});

test("the region gone while the view's module loads: nothing is fetched ahead, the click goes to the server in place", async (t) => {
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  const held = Promise.withResolvers();
  const s = await setup(t, { loaded: false, module: held.promise });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/b"); // the module's load starts and holds
  layout.tableRegion = true; // the pages served from now on have no region
  s.click("to/c");
  await settle();
  s.click("to/b"); // takes the prefetch, which waits for the module
  await settle();
  held.resolve(viewRegion);
  await settle();
  assert.deepEqual([s.methods(), s.window.loads, s.renders], [["GET /c", "GET /b"], [], ["server", "server"]]);
});
