// What a navigation a view renders in the browser tells the server of the page
// on screen (visitor.js): the visitor it is of by now, and its frame, but for a
// page whose layouts are not that one's: the server then answers the whole
// page, and no layout on screen stays around the region.
import { test } from "node:test";
import assert from "node:assert/strict";
import { visitorAnswered, visitorMixed, visitorSent, visitorShown } from "../visitor.js";
import { testBuild } from "./fakeDom.mjs";
import { layout } from "./navigateRegionFake.mjs";
import { pageRequest, settle, setup } from "./navigateViewFake.mjs";

const [ann, ann2] = ["1", "2"].map((digit) => digit.repeat(16));

test("a view navigation from a page with another visitor's content names no frame and replaces the page whole", async (t) => {
  const s = await setup(t, { visitor: ann });
  const go = async (id) => {
    const old = s.doc.body;
    s.click(id);
    await settle();
    return [pageRequest(s).init.headers["X-Templstack-Frame"], s.doc.body !== old, visitorMixed(s.window)];
  };
  visitorShown(s.doc);
  assert.deepEqual(await go("to/b"), ["frame1", false, false]);
  visitorAnswered(s.window, ann, new Response(null), { content: true, moved: false });
  assert.equal(visitorMixed(s.window), true);
  assert.deepEqual(await go("to/a"), ["", true, false]);
  assert.equal(pageRequest(s).init.headers["X-Templstack-Visitor"], "", "a locked page is of no visitor it could name");
});

for (const [what, from, now, want] of [
  ["whose session was renewed names the new tag and keeps its layouts", ann, ann2, [ann2, "frame1", true]],
  ["of no one that became ann's names her, and no frame", null, ann, [ann, "", false]],
]) {
  test(`a view navigation from a page ${what}`, async (t) => {
    const s = await setup(t, { visitor: from });
    visitorAnswered(s.window, from ?? "", new Response(null, { headers: { "X-Templstack-Visitor": now } }), { content: false, moved: true });
    layout.visitor = now;
    const old = s.doc.body;
    s.click("to/b");
    await settle();
    const { headers } = pageRequest(s).init;
    assert.deepEqual([headers["X-Templstack-Visitor"], headers["X-Templstack-Frame"], s.doc.body === old], want);
  });
}

// The frame document was asked for no one's page: its layouts are not hers.
test("a sign-in answered during a view navigation sends that navigation alone to the server: the route stays the view's", async (t) => {
  let held = true;
  const s = await setup(t, {
    post: () => (held ? null : undefined),
    answer: () => void (layout.visitor = ann), // the server's own page, asked for since
  });
  layout.visitor = null;
  visitorShown(s.doc, "");
  s.click("to/a");
  await settle();
  visitorAnswered(s.window, "", new Response(null, { headers: { "X-Templstack-Visitor": ann } }), { content: false, moved: true });
  pageRequest(s).respond(200, "text/html", "view /a", "", { "X-Templstack-Page": testBuild, "X-Templstack-View": "1" });
  await settle();
  assert.deepEqual([s.methods(), s.renders, visitorSent(s.window)], [["POST /a", "GET /a"], ["server"], ann]);
  held = false;
  for (const id of ["to/b", "to/a"]) {
    s.click(id);
    await settle();
  }
  assert.deepEqual([s.methods().slice(2), s.renders.slice(1)], [["POST /b", "POST /a"], ["browser", "browser"]]);
});
