// The development check after a view navigation compares the head region
// too (navigateCheck.js): the region on screen, the frame document's merged
// with the view's head blocks (viewHead.js), against the server's render of
// the same URL; one report where they differ, nothing where they are equal.
import { test } from "node:test";
import assert from "node:assert/strict";
import { headMarker } from "../navigateSwap.js";
import { comment, h } from "./fakeDom.mjs";
import { settle, setup, viewRegion } from "./navigateViewFake.mjs";

const tokenOf = (doc) => doc.head.querySelector("script").getAttribute("data-templstack-token");

/** withRegion puts nodes in a head region of doc, between the comments of its token. */
const withRegion = (doc, nodes) => {
  const token = tokenOf(doc);
  for (const node of [comment(`${headMarker} ${token}`), ...nodes, comment(`/${headMarker} ${token}`)]) doc.head.appendChild(node);
  return doc;
};

/** titled is viewRegion's view, its ui.Head writing the title "Post a" through the builder. */
const titled = (() => {
  const [fn, types] = viewRegion.default;
  return { ...viewRegion, default: [(...captures) => (b) => b.headBlock([["title", "<title>Post a</title>"]]) + fn(...captures)(b), types] };
})();

/**
 * checked navigates to /b through the server and to /a by the view in
 * development mode, the server's pages holding the title server in their
 * head region, the frame document only the separator; then runs the check
 * and returns the head's reports.
 */
const checked = async (t, server) => {
  const errors = [];
  const quiet = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = quiet));
  const s = await setup(t, { module: titled, loaded: false, dev: true });
  const idles = [];
  s.window.requestIdleCallback = (run) => idles.push(run);
  withRegion(s.doc, [h("title", {}, "A")]);
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new DOMParser().parseFromString(text);
      if (!text.startsWith("view ")) return withRegion(doc, [h("title", {}, server)]);
      return withRegion(doc, [comment(`${headMarker} ${tokenOf(doc)} page`)]);
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["server", "browser"]);
  for (const run of idles.splice(0)) run();
  await settle();
  assert.deepEqual(s.methods(), ["GET /b", "POST /a", "GET /a"]);
  return errors.filter((line) => line.includes("the head of page"));
};

test("a view's head that differs from the server's: one report", async (t) => {
  const reports = await checked(t, "Other");
  assert.equal(reports.length, 1);
  assert.match(reports[0], /^templstack: the head of page \/a, merged with its view's on a navigation: the browser renders it differently from the server: /);
});

test("a view's head equal to the server's: no report", async (t) => {
  assert.deepEqual(await checked(t, "Post a"), []);
});
