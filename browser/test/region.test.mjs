// The page region (region.js): bound under an owner of its own, a child of
// the page's, which ctx.page names inside it; its identities are of the
// scope "0"; a page without exactly one well-formed region has none.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { flush, realEvents } from "./frameworkEventsFake.mjs";
import { regionOf } from "../region.js";
import { within } from "../reactive.js";
import { storedOf } from "../storageState.js";

const seen = [];
const table = {
  e1: [
    [(s) => String(s.get()), "s"], // e1.0: a signal as text
    [(p) => async () => { await p.call(); seen.push("region after"); }, "p"], // e1.1
    [(p) => async () => { await p.call(); seen.push("layout after"); }, "p"], // e1.2
    [(s) => () => s.set("set"), "s"], // e1.3
  ],
};

/**
 * region returns the nodes of a page region holding nodes.
 */
const region = (...nodes) => [comment("ts& page"), ...nodes, comment("/ts&")];

/**
 * page binds a document of the layout's nodes around the region's, with
 * storage areas in its window.
 */
const page = (t, nodes) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const doc = realEvents(makeDocument(h("html", {}, h("body", {}, ...nodes))));
  const window = withWindow(doc, "https://site.test/");
  const items = new Map();
  window.localStorage = { getItem: (k) => items.get(k) ?? null, setItem: (k, v) => items.set(k, String(v)), removeItem: (k) => items.delete(k) };
  const owner = start(doc, table, { fetch });
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  return { doc, owner, errors, calls };
};

const layoutSignal = [0, "t", "layout"];
const regionSignal = ["0:0", "t", "page"];

// Scenario "Region bound under its own owner".
test("the region binds under a child owner of the page, with identities of its scope", (t) => {
  const p = page(t, [h("nav", {}, ...reactive("e1.0", [layoutSignal], "layout")), ...region(h("p", {}, ...reactive("e1.0", [regionSignal], "page")))]);
  const shown = regionOf(p.doc);
  assert.notEqual(shown, null);
  assert.notEqual(shown.owner, p.owner);
  assert.ok(within(shown.owner, p.owner), "a child of the page's owner");
  assert.ok(p.owner.signals.has('"0:0"') && p.owner.signals.has("0"), "one registry for both");
  p.owner.dispose();
  assert.ok(shown.owner.disposed, "the page's release releases the region");
  assert.equal(regionOf(p.doc), null);
  assert.deepEqual(p.errors, []);
});

// Scenario "No region swap without exactly one region".
test("a page with two regions, or one without its end, has none; the content is bound all the same", (t) => {
  const two = page(t, [...region(h("p", {}, "a")), ...region(h("p", {}, "b"))]);
  assert.equal(regionOf(two.doc), null);
  const open = page(t, [comment("ts& page"), h("p", {}, ...reactive("e1.0", [regionSignal], "page"))]);
  assert.equal(regionOf(open.doc), null);
  assert.ok(open.owner.signals.has('"0:0"'), "bound as the page's content");
  assert.match(String(open.errors[0]?.[0]), /page region skipped/);
  const forged = page(t, [comment("ts& FORGED page"), h("p", {}, "x"), comment("/ts& FORGED")]);
  assert.equal(regionOf(forged.doc), null, "comments without the page's token are none");
});

// Requirement "A handler's run belongs to its part of the page": in the
// region, to the region; in a layout, to the page.
test("a handler's run in the region ends with the region, one in the layout goes on", async (t) => {
  const p = page(t, [h("button", { class: "layout", ...on("click", "e1.2", ["app.save"]) }), ...region(h("button", { class: "region", ...on("click", "e1.1", ["app.save"]) }))]);
  p.doc.querySelector("button[class=region]").dispatch("click");
  p.doc.querySelector("button[class=layout]").dispatch("click");
  await flush();
  assert.equal(p.calls().length, 2);
  regionOf(p.doc).owner.dispose(); // the region replaced
  for (const call of p.calls()) call.respond(200, "application/json", JSON.stringify(["t", "ok"]));
  await flush();
  assert.deepEqual(seen, ["layout after"]);
});

// Storage signals: one per area and key for the whole page, also when a
// layout and the region declare it.
test("a storage signal declared in the layout and in the region is one", async (t) => {
  const p = page(t, [h("button", on("click", "e1.3", [[0, "t", "", ["l", "k"]]])), ...region(h("p", {}, ...reactive("e1.0", [["0:0", "t", "", ["l", "k"]]], "")))]);
  assert.equal(storedOf.get(p.owner.signals.get("0")), storedOf.get(p.owner.signals.get('"0:0"')));
  p.doc.querySelector("button").dispatch("click");
  await flush();
  assert.equal(p.doc.querySelector("p").textContent, "set");
  assert.deepEqual(p.errors, []);
});
