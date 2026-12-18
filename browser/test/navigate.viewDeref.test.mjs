// A view whose optional string parameter is dereferenced while nil (*p of a
// *string, expr.js deref) panics as Go does: the browser cannot render the
// page, so the navigation falls back to the server, whose answer is its own
// (a 500 where it panics too), and the route is marked.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { settle, setup, text } from "./navigateViewFake.mjs";

test("deref of a nil optional string panics with Go's message, of a string gives it", () => {
  assert.throws(() => $.deref(null), (error) => error instanceof $.Panic && error.message === "runtime error: invalid memory address or nil pointer dereference");
  assert.equal($.deref(""), "");
  assert.equal($.deref("x"), "x");
});

/** derefView returns a view module whose render dereferences a nil optional string and records the error in caught. */
const derefView = (caught) => {
  // func(p *string) { ... *p ... } for a page without its segment: p is nil.
  const entry = [
    (c0, c1) => () => {
      c1.get(c0); // the read its reads list
      try {
        return $.deref(null);
      } catch (error) {
        caught.error = error;
        throw error;
      }
    },
    ["?t", "q"],
  ];
  return { default: entry, handles: ["posts.list"], code: null, reads: (c0) => [[1, [c0]]] };
};

test("a view that dereferences a nil optional string: one server navigation of the same URL, the route marked", async (t) => {
  const quiet = console.error;
  console.error = () => {};
  t.after(() => (console.error = quiet));
  const caught = { error: null };
  const s = await setup(t, { module: derefView(caught) });
  s.click("to/a");
  await settle();
  assert.ok(caught.error instanceof $.Panic, "the render did not panic");
  assert.deepEqual([s.swaps.at(-1), s.renders.at(-1), text(s.doc, "regionText"), s.doc.getElementById("viewHeading")], [["/a", "page"], "server", "/a", null]);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "GET /a", "GET /b"], ["server", "server"]]);
});

test("the server's answer of that navigation, a 500 where it panics too, is the answer the browser shows: a document load of the URL", async (t) => {
  const quiet = console.error;
  const warn = console.warn;
  console.error = () => {};
  console.warn = () => {};
  t.after(() => {
    console.error = quiet;
    console.warn = warn;
  });
  const caught = { error: null };
  const answer = (path) => (path === "/a" ? [500, "text/plain", "500 internal server error", "", { "X-Templstack-Page": null }] : undefined);
  const s = await setup(t, { module: derefView(caught), answer });
  s.click("to/a");
  await settle();
  assert.ok(caught.error instanceof $.Panic, "the render did not panic");
  assert.deepEqual([s.methods(), s.window.loads.map(([how, url]) => [how, new URL(url).pathname])], [["POST /a", "GET /a"], [["assign", "/a"]]]);
});
