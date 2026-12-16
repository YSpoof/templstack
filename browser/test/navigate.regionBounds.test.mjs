// Where a page swap stops (layouts-stay-bounds): another visitor, a
// navigation that falls back to a document load, back and forward, URL
// state of a layout, and a region the parser moved.
import { test } from "node:test";
import assert from "node:assert/strict";
import { createPages } from "../navigatePage.js";
import { regionOf } from "../region.js";
import { layout, log, settle, setup, text } from "./navigateRegionFake.mjs";

// Scenario "Another visitor": the layouts of one visitor never stay for
// another's page.
test("a destination of another visitor replaces the body", async (t) => {
  const s = await setup(t, { visitor: "aaaaaaaaaaaaaaaa" });
  const body = s.doc.body;
  layout.visitor = "bbbbbbbbbbbbbbbb"; // signed in as someone else meanwhile
  s.click("to/b");
  await settle();
  assert.notEqual(s.doc.body, body);
  assert.deepEqual(s.swaps, [["/b", "body"]]);
});

/**
 * fallbacks are the answers to /b that load it as a document: an HTTP
 * redirect, another head, another build, a network failure.
 */
const fallbacks = {
  "an HTTP redirect": () => (path) => (path === "/b" ? [302, "text/html", "", "https://site.test/elsewhere"] : undefined),
  "another head": () => {
    layout.head = "head2";
  },
  "another build": () => (path) => (path === "/b" ? [200, "text/html", "/b", "", { "X-Templstack-Page": "build2" }] : undefined),
  "a network failure": () => (path, request) => {
    if (path === "/b") request.fail(new TypeError("network"));
  },
};

// Scenario "Layout guard before a document load": a navigation in place
// that falls back to a document load replaces the layouts too: their
// guard asks, a refusal keeps the page, an acceptance runs their leave
// work before the load.
for (const [cause, make] of Object.entries(fallbacks)) {
  test(`${cause}: the layout's guard asks and its leave work runs before the document load`, async (t) => {
    let answer;
    const s = await setup(t, { guard: true, answer: (path, request) => answer?.(path, request) });
    answer = make();
    s.window.answer = false;
    const warn = console.warn;
    console.warn = () => {};
    t.after(() => (console.warn = warn));
    s.click("to/b");
    await settle();
    assert.deepEqual(s.window.confirmed, ["Leave the layout?"], "asked");
    assert.deepEqual(s.window.loads, [], "kept: nothing loads");
    s.window.answer = true;
    s.window.confirmed.length = 0;
    log.length = 0;
    s.click("to/b");
    await settle();
    assert.deepEqual(s.window.confirmed, ["Leave the layout?"]);
    assert.ok(log.includes("leave layout"), "the layout's leave work ran");
    assert.equal(s.window.loads.length, 1, "then the document loads");
  });
}

// Scenario "Back or forward with a layout guard": the browser cannot wait
// for the answer before it decides a traversal, so every guard asks up
// front, the layouts' too.
test("a back or forward under the Navigation API asks the layouts' guards up front", async (t) => {
  const s = await setup(t, { guard: true });
  const pages = createPages(s.doc, () => {}, "api", Promise.resolve(["/", "/{}"]));
  s.window.answer = false;
  assert.equal(pages.mayGo(new URL("https://site.test/b"), false, "traverse"), false, "kept");
  assert.deepEqual(s.window.confirmed, ["Leave the layout?"]);
});

// Scenarios "Layout URL state after a page swap": the address is the truth
// for URL state, also for a layout's kept signal, and no later write puts
// the old value back.
for (const [link, want, address] of [
  ["to/b", "", "/b"],
  ["to/bz", "z", "/b?tab=z"],
]) {
  test(`a layout's URL state takes the address of ${address} after a page swap`, async (t) => {
    const s = await setup(t);
    s.doc.getElementById("setTab").dispatch("click");
    await new Promise((resolve) => setTimeout(resolve, 400)); // the write of the address
    await settle();
    assert.equal(new URL(s.window.location.href).search, "?tab=y");
    s.click(link);
    await settle();
    assert.deepEqual(s.swaps, [["/b", "page"]]);
    assert.equal(text(s.doc, "tab"), want);
    await new Promise((resolve) => setTimeout(resolve, 400));
    await settle();
    const shown = new URL(s.window.location.href);
    assert.equal(shown.pathname + shown.search, address, "no stale write");
  });
}

// Scenario "Region in a table": the parser moved the page's content out of
// the region, whose comments stayed in the table: there is no region, on
// either side, and the body is swapped.
test("a region whose comments stand in a table is none", async (t) => {
  const errors = [];
  const error = console.error;
  console.error = (...args) => errors.push(String(args[1]?.message));
  t.after(() => (console.error = error));
  const s = await setup(t);
  const body = s.doc.body;
  layout.tableRegion = true;
  s.click("to/b");
  await settle();
  assert.notEqual(s.doc.body, body, "the destination's region is none");
  assert.deepEqual(s.swaps, [["/b", "body"]]);
  assert.equal(regionOf(s.doc), null, "nor is the one on screen now");
  assert.ok(errors.some((e) => e.includes("in a table or select")));
});

// Scenario "Second click during the layouts' leave work": the layouts'
// guard, accepted once, does not ask again.
test("a second navigation while the layouts' leave work holds the first asks their guard no more", async (t) => {
  const s = await setup(t, { guard: true, holdLeave: true });
  s.click("to/c");
  await settle();
  assert.deepEqual(s.window.confirmed, ["Leave the layout?"]);
  s.click("to/c");
  await settle();
  assert.deepEqual(s.window.confirmed, ["Leave the layout?"], "asked once");
});
