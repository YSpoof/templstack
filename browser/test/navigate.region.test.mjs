// A navigation within a frame keeps the layouts (keep-layouts-on-navigation)
// under the History driver: the page region alone is replaced and bound
// again when the destination announces the frame on screen; the layouts'
// state, handlers and mounts stay, their links are marked anew, their leave
// work and guards wait for a body swap.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start as startRuntime } from "../runtime.js";
import { regionOf } from "../region.js";
import { h, withToken } from "./fakeDom.mjs";
import { follow, refreshPage } from "../expr.js";
import { log, settle, setup, table, text } from "./navigateRegionFake.mjs";

// Scenarios "Layout state survives" and "Another frame", "Nav link marked".
test("a destination of the same frame replaces the region alone; another frame replaces the body", async (t) => {
  const s = await setup(t);
  const body = s.doc.body;
  const nav = s.doc.querySelector("nav");
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "count"), "1");
  assert.equal(s.doc.getElementById("to/a").getAttribute("aria-current"), "page");
  const region = regionOf(s.doc).owner;
  s.click("to/b");
  await settle();
  assert.equal(s.doc.body, body, "the body stays");
  assert.equal(s.doc.querySelector("nav"), nav, "the layout's nodes stay");
  assert.equal(text(s.doc, "count"), "1", "the layout's signal keeps its value");
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
  assert.equal(text(s.doc, "regionText"), "/b", "the region's identity is declared anew");
  assert.ok(region.disposed, "the old region is released");
  assert.equal(s.doc.getElementById("to/b").getAttribute("aria-current"), "page");
  assert.equal(s.doc.getElementById("to/a").getAttribute("aria-current"), null);
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "count"), "2", "the layout's handler still runs");
  s.click("to/c");
  await settle();
  assert.notEqual(s.doc.body, body);
  assert.equal(text(s.doc, "count"), "0", "the layout starts from the server's values");
  assert.deepEqual(s.swaps, [
    ["/b", "page"],
    ["/c", "body"],
  ]);
});

// Scenarios "Layout mount", "Region swap" and "Body swap" of the leave work.
test("the layout's mount runs once; its leave handler only when the layout is replaced", async (t) => {
  const s = await setup(t);
  await settle();
  assert.deepEqual(log, ["mount layout"]);
  log.length = 0;
  s.click("to/b");
  await settle();
  assert.deepEqual(log, ["leave region"]);
  log.length = 0;
  s.click("to/c");
  await settle();
  assert.deepEqual(log.sort(), ["leave layout", "leave region", "mount layout"]);
});

// Scenarios "Layout guard on a page swap" and "Layout guard on a body swap".
test("a layout's guard asks only once a body swap is known, and a refusal keeps the page", async (t) => {
  const s = await setup(t, { guard: true });
  s.click("to/b");
  await settle();
  assert.deepEqual(s.window.confirmed, [], "a page swap asks nothing");
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
  s.window.answer = false;
  const body = s.doc.body;
  s.click("to/c");
  await settle();
  assert.deepEqual(s.window.confirmed, ["Leave the layout?"]);
  assert.equal(s.doc.body, body, "kept");
  assert.equal(new URL(s.window.location.href).pathname, "/b");
  assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false);
  s.window.answer = true;
  s.click("to/c");
  await settle();
  assert.notEqual(s.doc.body, body);
});

// Requirement "Every page replacement takes the frame rule": a go and a
// back are region swaps too.
test("ui.Go and back within the frame replace the region alone", async (t) => {
  const s = await setup(t);
  const body = s.doc.body;
  await follow("/b", {});
  await settle();
  s.window.history.back();
  await settle();
  assert.equal(s.doc.body, body);
  assert.deepEqual(s.swaps, [
    ["/b", "page"],
    ["/a", "page"],
  ]);
  assert.equal(s.doc.querySelector("h1").textContent, "/a");
});

// Scenario "Refresh of the page": a refresh whose layouts render the same
// replaces the region alone, and says so.
test("a refresh of the page replaces the region alone", async (t) => {
  const s = await setup(t);
  const body = s.doc.body;
  s.doc.getElementById("inc").dispatch("click");
  await settle();
  refreshPage();
  await settle();
  assert.equal(s.doc.body, body);
  assert.equal(text(s.doc, "count"), "1", "the layout's state survives a refresh");
  assert.deepEqual(s.swaps, [["/a", "page"]]);
});

// A change of URL state alone, after a region swap, replaces nothing: swap
// is none, not what the last navigation did; the next navigation says its own.
test("a change of URL state alone says none after a region swap", async (t) => {
  const s = await setup(t);
  s.click("to/b");
  await settle();
  s.click("to/bz");
  await settle();
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps, [
    ["/b", "page"],
    ["/b", "none"],
    ["/c", "body"],
  ]);
});

// A kept element inside the region is carried as a body swap carries it;
// one of the same key in the layout is not the region's.
test("a kept element of the region is carried into the new region", async (t) => {
  const s = await setup(t);
  const kept = h("video", { id: "player", "data-templstack-keep": "" });
  const keepIn = (doc) => {
    const old = doc.querySelector("h1");
    old.parentNode.insertBefore(withToken(h("video", { id: "player", "data-templstack-keep": "" }), doc.querySelector("script").getAttribute("data-templstack-token")), old);
  };
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const next = new DOMParser().parseFromString(text);
      keepIn(next);
      return next;
    }
  };
  // The page on screen holds a verified one too, bound as the runtime binds.
  const live = s.doc.querySelector("h1");
  live.parentNode.insertBefore(withToken(kept, s.doc.querySelector("script").getAttribute("data-templstack-token")), live);
  s.current.owner.dispose();
  s.current.owner = startRuntime(s.doc, table, { token: s.doc.querySelector("script").getAttribute("data-templstack-token") });
  s.click("to/b");
  await settle();
  assert.equal(s.doc.getElementById("player"), kept, "the same node");
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
});

// A layout's call whose redirect is shown by a region swap: the events are
// the destination's, as when the page is replaced.
test("a layout's call that redirects within the frame dispatches its events", async (t) => {
  const s = await setup(t);
  const emitted = [];
  Object.setPrototypeOf(s.window, { dispatchEvent: (event) => emitted.push(event.type) });
  s.doc.getElementById("save").dispatch("click");
  await settle();
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual(emitted, ["app:saved"]);
});
