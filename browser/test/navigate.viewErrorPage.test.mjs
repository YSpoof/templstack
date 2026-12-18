// A view navigation answered with an error page (ui.ErrorPage in the
// page's middleware, or a layout's ui.Fail): the answer is a page of this
// build with an error status and no X-Templstack-View, the server's full
// page. The runtime shows it in place in the same request, sends no
// further one, and keeps the route's view: only a failed load (no page of
// this build) turns the view off.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle, setup, text } from "./navigateViewFake.mjs";

test("a view navigation answered with a 404 page: shown in place, one request, the view kept", async (t) => {
  for (const status of [404, 403, 500]) {
    const s = await setup(t, { post: (path) => (path === "/a" ? [status, "text/html", path] : undefined) });
    s.click("to/a");
    await settle();
    assert.deepEqual([s.methods(), s.renders.at(-1), s.swaps.at(-1), text(s.doc, "regionText")], [["POST /a"], "server", ["/a", "page"], "/a"]);
    s.click("to/b");
    await settle();
    assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /b"], ["server", "browser"]]);
  }
});
