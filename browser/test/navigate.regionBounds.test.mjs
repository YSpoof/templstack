// Where a page swap stops (layouts-stay-bounds): another visitor, a
// navigation that falls back to a document load, back and forward, URL
// state of a layout, and a region the parser moved.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { createPages } from "../navigatePage.js";
import { regionOf } from "../region.js";
import { Template, h, testBuild } from "./fakeDom.mjs";
import { follow } from "../expr.js";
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

// A declared shadow root (<template shadowrootmode>) is attached by a
// document's own parser only: DOMParser, which parses a fetched page, leaves
// the template as one, its content never shown. A destination that would
// put one on the page loads as a document; one in the layouts that stay
// (attached when their document loaded) changes nothing.
const shadowHost = () => {
  const template = new Template({ fragments: new Map() });
  template.setAttribute("shadowrootmode", "open");
  return h("div", { id: "host" }, template);
};
for (const [where, extra, to, loads, swaps] of [
  ["in its page region", (path) => ({ region: path === "/b" ? [shadowHost()] : [] }), "/b", ["/b"], []],
  ["in layouts that replace those on screen", (path) => ({ layout: path === "/c" ? [shadowHost()] : [] }), "/c", ["/c"], []],
  ["in the layouts that stay", () => ({ layout: [shadowHost()] }), "/b", [], [["/b", "page"]]],
]) {
  test(`a destination that declares a shadow root ${where}: ${loads.length > 0 ? "loads as a document" : "is shown in place"}`, async (t) => {
    const warn = console.warn;
    console.warn = () => {};
    t.after(() => (console.warn = warn));
    const s = await setup(t, { extra });
    s.click(`to${to}`);
    await settle();
    assert.deepEqual([s.window.loads.map(([, url]) => new URL(url).pathname), s.swaps], [loads, swaps]);
  });
}

// A go that drops the fragment of the address on screen loads the document,
// which replaces the layouts: their guard asks before, as the page's.
test("go from a fragment to the same URL without it asks the layout's guard before the document load", async (t) => {
  const s = await setup(t, { guard: true, at: "/a#x", first: "/a" });
  s.window.answer = false;
  assert.equal(await follow("/a", {}), false);
  assert.deepEqual([s.window.confirmed, s.window.loads], [["Leave the layout?"], []]);
});

// A question the visitor refused leaves nothing armed: a redirect, which is
// never asked, replaces the layouts later without their guard's question.
test("a redirect after a refused question asks no layout's guard", async (t) => {
  const guarded = h("form", { "data-ts-e2.4": `g leave ${JSON.stringify([["0:1", "b", true], "Leave the page?"])}` });
  const s = await setup(t, { guard: true, extra: (path) => ({ region: path === "/a" ? [guarded] : [] }) });
  s.window.answer = false;
  s.click("to/b");
  await settle();
  assert.deepEqual([s.window.confirmed, s.doc.querySelector("h1").textContent], [["Leave the page?"], "/a"]);
  await follow("/c", { redirect: true });
  await settle();
  assert.deepEqual([s.window.confirmed, s.doc.querySelector("h1").textContent], [["Leave the page?"], "/c"]);
});

// A link the visitor let go arms the layouts' question for its own answer.
// A navigation that is never asked and takes its place (a redirect, a back
// under the History driver) replaces the layouts without it.
for (const [unasked, takeOver, shown] of [
  ["a redirect", () => follow("/c", { redirect: true }), "/c"],
  ["a back", (s) => s.window.history.back(), "/a"],
]) {
  test(`${unasked} that replaces a link still loading asks no layout's guard`, async (t) => {
    let held = false;
    const s = await setup(t, { guard: true, answer: (path) => (held && path === "/b" ? null : undefined) });
    if (unasked === "a back") {
      s.click("to/c"); // another frame: /a is an entry behind it
      await settle();
      s.window.confirmed.length = 0;
    }
    held = true;
    s.window.answer = false;
    s.click("to/b");
    await settle();
    assert.deepEqual(s.window.confirmed, [], "the page region has no guard: the link goes");
    await takeOver(s);
    await settle();
    assert.deepEqual([s.window.confirmed, s.doc.querySelector("h1").textContent, s.window.loads], [[], shown, []]);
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
    await sleep(400); // the write of the address
    await settle();
    assert.equal(new URL(s.window.location.href).search, "?tab=y");
    s.click(link);
    await settle();
    assert.deepEqual(s.swaps, [["/b", "page"]]);
    assert.equal(text(s.doc, "tab"), want);
    await sleep(400);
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

// A link refused while a back is pending, under the History driver. The
// page's own guard asks before the link starts: the back goes on and shows
// its page. Limit: a layout's guard asks, and a redirect is refused, once the
// link's answer is there, and the link has aborted the back by then: nothing
// loads, and the address (the back's) and the page (the one left) stay apart.
for (const [end, asked, shown] of [
  ["the page's guard refuses lets the back show its page", ["Leave the page?"], "/a"],
  ["a layout's guard refuses, limit: leaves the back's address over the page left", ["Leave the layout?"], "/b"],
  ["is redirected to a refused destination, limit: leaves the back's address over the page left", [], "/b"],
]) {
  test(`history: a link followed during a pending back that ${end}`, async (t) => {
    const own = asked[0] === "Leave the page?";
    const guarded = h("form", { "data-ts-e2.4": `g leave ${JSON.stringify([["0:1", "b", true], "Leave the page?"])}` });
    const extra = (path) => ({ region: own && path === "/b" ? [guarded] : [] });
    let held = false;
    const s = await setup(t, {
      guard: asked[0] === "Leave the layout?",
      extra,
      answer: (path) => {
        if (path === "/c" && asked.length === 0) return [204, "", "", "", { "X-Templstack-Redirect": "//evil.example" }];
        return held && path === "/a" ? null : undefined;
      },
    });
    s.click("to/b");
    await settle();
    held = true;
    s.window.history.back();
    await settle();
    const back = s.requests.at(-1);
    const seen = () => [new URL(s.window.location.href).pathname, s.doc.querySelector("h1").textContent];
    assert.deepEqual([seen(), new URL(back.url).pathname], [["/a", "/b"], "/a"], "the back is pending");
    s.window.answer = false;
    s.click("to/c");
    await settle();
    assert.deepEqual([s.window.confirmed, back.aborted], [asked, !own]);
    back.respond(200, "text/html", "/a", "", { "X-Templstack-Page": testBuild });
    await settle();
    assert.deepEqual([seen(), s.window.loads], [["/a", shown], []]);
  });
}
