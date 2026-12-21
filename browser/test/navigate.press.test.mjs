// Fetching ahead on press: a primary press of a mouse or a pen on a link
// followed in place fetches its page as a prefetch, which the click that
// follows uses; under the History driver's fake (navigateHistoryFake.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { forgetPages } from "../navigate.js";
import { h } from "./fakeDom.mjs";
import { hover, listed, paths, setup } from "./navigateHistoryFake.mjs";
import * as views from "./navigateViewFake.mjs";

const prefetching = (r) => r.init.headers["X-Templstack-Prefetch"] === "1";

/**
 * press sends the pointerdown of a primary press on the element id: a
 * mouse's unless fields say otherwise.
 */
const press = (doc, id, fields = {}) => doc.dispatchEvent({ type: "pointerdown", target: doc.getElementById(id), button: 0, pointerType: "mouse", ...fields });

test("a press fetches the page once, as a prefetch, and the click uses it", async (t) => {
  const { doc, click, requests, navigated } = await setup(t);
  press(doc, "to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
  assert.ok(prefetching(requests[0]), "it counts as a prefetch on the server");
  press(doc, "to/b");
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"], "no second request");
  assert.deepEqual(navigated, ["/b"]);
});

test("a pen's press fetches ahead too", async (t) => {
  const { doc, requests } = await setup(t);
  press(doc, "to/b", { pointerType: "pen" });
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
});

test("a press without a click leaves one page fetched ahead, which a later click uses", async (t) => {
  const { doc, click, requests, navigated } = await setup(t);
  press(doc, "to/b");
  await settle();
  press(doc, "to/b");
  await settle();
  assert.equal(requests.length, 1, "one fetched or under way is not asked again");
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
  assert.deepEqual(navigated, ["/b"]);
});

test("a press with a modifier key or another button, a touch, and links not followed in place fetch nothing", async (t) => {
  const { doc, requests } = await setup(t, "/a", { patterns: listed });
  for (const key of ["ctrlKey", "metaKey", "shiftKey", "altKey"]) press(doc, "to/b", { [key]: true });
  press(doc, "to/b", { button: 1 });
  press(doc, "to/b", { button: 2 });
  press(doc, "to/b", { pointerType: "touch" });
  press(doc, "to/other/c");
  doc.body.appendChild(h("a", { href: "https://elsewhere.example/b", id: "far" }));
  press(doc, "far");
  doc.getElementById("to/c").setAttribute("download", "");
  press(doc, "to/c");
  doc.getElementById("to/docs/b").setAttribute("target", "_blank");
  press(doc, "to/docs/b");
  press(doc, "to/a");
  await settle();
  assert.deepEqual(requests, [], "the current page's link: its click gets a fresh page");
});

test("data-templstack-preload off and data-templstack-reload on the link or an ancestor: a press fetches nothing", async (t) => {
  const { doc, requests } = await setup(t);
  doc.getElementById("to/b").setAttribute("data-templstack-preload", "off");
  press(doc, "to/b");
  doc.getElementById("to/c").setAttribute("data-templstack-reload", "");
  press(doc, "to/c");
  doc.body.setAttribute("data-templstack-preload", "off");
  press(doc, "to/docs/b");
  await settle();
  assert.deepEqual(requests, []);
});

test("a press fetches nothing when the visitor asked to save data", async (t) => {
  const { doc, requests } = await setup(t, "/a", { before: (window) => (window.navigator.connection = { saveData: true }) });
  press(doc, "to/b");
  await settle();
  assert.deepEqual(requests, []);
});

// The touch decision: a touch start cannot tell a tap from the start of a
// scroll, so only links that opted in with hover or visible fetch on it.
test("a touch start fetches ahead only for a link marked hover or visible", async (t) => {
  const { doc, requests } = await setup(t);
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/b") });
  await settle();
  assert.deepEqual(requests, [], "an unmarked link");
  doc.getElementById("to/c").setAttribute("data-templstack-preload", "hover");
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/c") });
  await settle();
  assert.deepEqual(paths(requests), ["/c"]);
});

test("a press on a link fetched ahead by hover fetches nothing new", async (t) => {
  const { doc, click, requests, navigated } = await setup(t);
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  press(doc, "to/b");
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
  assert.deepEqual(navigated, ["/b"]);
});

test("a mutation between press and click: the click fetches again", async (t) => {
  const { doc, click, requests, navigated } = await setup(t);
  press(doc, "to/b");
  await settle();
  forgetPages(doc);
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(requests.map(prefetching), [true, false]);
  assert.deepEqual(navigated, ["/b"]);
});

test("a press the server declines: the click fetches the page", async (t) => {
  const declined = [204, "", "", "", { "Cache-Control": "no-store", "X-Templstack-Page": null }];
  const { window, doc, click, requests, navigated } = await setup(t, "/a", {
    answer: (r) => (prefetching(r) ? declined : [200, "text/html", new URL(r.url).pathname]),
  });
  press(doc, "to/b");
  await settle();
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(requests.map(prefetching), [true, false]);
  assert.deepEqual(navigated, ["/b"]);
  assert.deepEqual(window.loads, []);
});

test("a press on a link whose route has a view sends the page data request ahead: the click takes it", async (t) => {
  const s = await views.setup(t);
  s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById("to/a"), button: 0, pointerType: "mouse" });
  await views.settle();
  assert.deepEqual(s.methods(), ["POST /a"]);
  s.click("to/a");
  await views.settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a"], ["browser"]]);
});

test("a pen's press on a link marked hover whose route has a view, not hovered yet, sends the page data request ahead: the click takes it", async (t) => {
  const s = await views.setup(t);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById("to/a"), button: 0, pointerType: "pen" });
  await views.settle();
  assert.deepEqual(s.methods(), ["POST /a"]);
  s.click("to/a");
  await views.settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a"], ["browser"]]);
});

// What the author marked is fetched ahead also on a route with a view, as
// its click asks for it: the click takes that answer, the browser's render.
for (const value of ["hover", "visible"]) {
  test(`a link marked ${value} whose route has a view is fetched once on hover, and the click uses it`, async (t) => {
    const s = await views.setup(t);
    s.doc.body.setAttribute("data-templstack-preload", value);
    await hover(s.doc, "to/a");
    assert.deepEqual(s.methods(), ["POST /a"]);
    s.click("to/a");
    await views.settle();
    assert.deepEqual([s.methods(), s.renders], [["POST /a"], ["browser"]], "asked again");
  });
}
