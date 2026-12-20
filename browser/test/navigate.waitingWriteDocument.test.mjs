// A waiting write (Debounce) of the focused field on a back or forward that
// loads a whole document: the write is made first, so the effects of the
// page left see what was typed (saved), before the document leaves; the
// URL-state write they cause is dropped. Both drivers for an entry the
// runtime loads as a document (one it does not know); the
// Navigation API driver for a traversal to another document too, whose
// navigate event fires before the browser unloads the page. (The History
// driver gets no event for that one: docs/handleroptions.md.)
import { test } from "node:test";
import assert from "node:assert/strict";
import { open, saved } from "./navigate.waitingWriteFake.mjs";

for (const driver of ["history", "api"]) {
  test(`${driver}: forward to an entry loaded as a document with typed text waiting: the effects see it before the load`, async (t) => {
    const d = await open(t, driver);
    // An entry the runtime does not know: pushed past the History driver's
    // wrapper; one the Navigation API fake makes up for an unknown key.
    const history = d.s.window.history;
    if (driver === "history") {
      Object.getPrototypeOf(history).pushState.call(history, null, "", "/x");
      await d.go(-1);
    }
    await d.type("x");
    if (driver === "history") await d.go(1);
    else await d.s.window.go({ url: "/x", navigationType: "traverse", cancelable: false });
    assert.deepEqual([[...saved], d.s.window.loads], [["x"], [["reload", "https://site.test/x"]]], "made before the load");
    await d.wait(3000);
    assert.deepEqual([saved, d.urls()], [["x"], ["/a", "/x"]], "once");
    if (driver === "api") assert.deepEqual(d.s.window.replaced, []);
  });
}

test("api: back to another document with typed text waiting: the effects see it before the page leaves", async (t) => {
  const d = await open(t, "api");
  await d.type("x");
  await d.s.window.go({ url: "https://other.test/", navigationType: "traverse", canIntercept: false, cancelable: false });
  assert.deepEqual(saved, ["x"], "made at the navigate event");
  await d.wait(3000);
  assert.deepEqual([saved, d.s.window.replaced], [["x"], []]);
});
