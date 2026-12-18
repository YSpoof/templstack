// Memory signals (memory-state-shared-by-a-document): one signal per key
// for the document, shared by the layouts and the page, that survives a
// view navigation, a navigation the server answers in place and a body swap
// after a frame mismatch, starts from initial on a document load, and
// touches neither localStorage nor sessionStorage.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { setup as setupRegion, settle, table, text } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import * as viewMemory from "./viewMemory.mjs";
import { storedOf } from "../storageState.js";

const seen = [];
table.e20 = [
  [(playing) => (seen.push(playing.get()), playing.get()), ["st"]], // e20.0: the track that plays, each value noted
  [(playing) => () => playing.set("t7"), ["st"]], // e20.1: play t7
  // e20.2: for _, t := range tracks { <li>{ t } if playing.Get() == t { playing } </li> }
  [(playing) => (b) => ["t6", "t7"].map((t) => `<li>${t}${playing.get() === t ? " playing" : ""}</li>`).join(""), ["st"]],
  [(playing) => () => playing.set("t6"), ["st"]], // e20.3: play t6
];

/**
 * spied gives window storage areas whose every call of a key of the
 * application's (not the runtime's templstack: keys) is logged in calls.
 */
const spied = (window) => {
  const calls = [];
  for (const area of ["localStorage", "sessionStorage"]) {
    window[area] = Object.fromEntries(["getItem", "setItem", "removeItem", "clear", "key"].map((m) => [m, (...args) => (String(args[0]).startsWith("templstack:") || calls.push([area, m, ...args]), null)]));
  }
  return calls;
};

const playing = (id) => [id, "t", "", ["m", "playing"]];

// The layout's play button and text, and the page's text, of one key.
const extra = () => ({
  layout: [
    h("button", { id: "play", ...on("click", "e20.1", [playing(10)]) }),
    h("button", { id: "playSix", ...on("click", "e20.3", [playing(10)]) }),
    h("p", { id: "layoutPlaying" }, ...reactive("e2.0", [playing(10)], "")),
  ],
  region: [h("p", { id: "pagePlaying" }, ...reactive("e2.0", [playing("0:5")], ""))],
});

/**
 * played shows /a with the layout and page of extra, presses play and
 * returns the handle with the storage calls and the texts at each swap.
 */
const played = async (t, options = {}) => {
  const s = await setupRegion(t, { extra, ...options });
  const calls = spied(s.window);
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", () => atSwap.push([text(s.doc, "layoutPlaying"), text(s.doc, "pagePlaying")]));
  s.doc.getElementById("play").dispatch("click");
  await settle();
  assert.deepEqual([text(s.doc, "layoutPlaying"), text(s.doc, "pagePlaying")], ["t7", "t7"]);
  return { ...s, calls, atSwap };
};

// Requirement "Kept until the document loads again", scenario "Navigation
// answered in place": the new region's first run writes the current value.
test("a region the server answers shows the current value at the swap", async (t) => {
  const s = await played(t);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual(s.atSwap, [["t7", "t7"]], "no moment with the initial value");
  assert.deepEqual(s.calls, []);
});

// Scenario "Body swap after a frame mismatch".
test("a body swap after a frame mismatch shows the current value at the swap", async (t) => {
  const s = await played(t);
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps, [["/c", "body"]]);
  assert.deepEqual(s.atSwap, [["t7", "t7"]]);
  // The new body's signal is the document's still: a set there is shown.
  s.doc.getElementById("play").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "pagePlaying"), "t7");
  assert.deepEqual(s.calls, []);
});

// Scenario "Document load": a new window starts from initial.
test("a document load starts from initial", async (t) => {
  await played(t);
  const s = await setupRegion(t, { extra });
  assert.deepEqual([text(s.doc, "layoutPlaying"), text(s.doc, "pagePlaying")], ["", ""]);
});

// Scenario "View navigation": the view renders initial, as the server does;
// the bind writes the current value in the swap's task, the block too.
test("a page the browser renders shows the current value on its first paint, and its block follows", async (t) => {
  const s = await setupView(t, { module: viewMemory, extra: () => ({ layout: extra().layout }) });
  const calls = spied(s.window);
  s.doc.getElementById("play").dispatch("click");
  await settle();
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", () => atSwap.push([text(s.doc, "viewPlaying"), text(s.doc, "viewRows")]));
  seen.length = 0;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(seen[0], "", "the view's render: initial, as the server's");
  assert.deepEqual(atSwap, [["t7", "t6t7 playing"]]);
  // The layout's handler sets it; the page's block follows.
  s.doc.getElementById("playSix").dispatch("click");
  await settle();
  assert.deepEqual([text(s.doc, "layoutPlaying"), text(s.doc, "viewPlaying"), text(s.doc, "viewRows")], ["t6", "t6", "t6 playingt7"]);
  assert.deepEqual(calls, []);
});

// The development check after a view navigation (navigateCheck.js)
// compares the view's render, made with initial, with the server's only
// while the region on screen is still that render: a Memory value the bind
// wrote changes it, so the check is skipped, nothing reported; with the
// value at initial it runs.
test("the development check reports nothing for a page whose Memory value differs from initial", async (t) => {
  const errors = [];
  const quiet = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = quiet));
  for (const play of [true, false]) {
    errors.length = 0;
    const s = await setupView(t, { dev: true, module: viewMemory, extra: () => ({ layout: extra().layout }) });
    const idles = [];
    s.window.requestIdleCallback = (run) => idles.push(run);
    if (play) s.doc.getElementById("play").dispatch("click");
    await settle();
    s.click("to/a");
    await settle();
    for (const run of idles.splice(0)) run();
    await settle();
    const reports = errors.filter((line) => line.includes("differently"));
    // At initial the check runs: the fake server's region is not the view's.
    assert.deepEqual([s.methods(), reports.length], play ? [["POST /a"], 0] : [["POST /a", "GET /a"], 1], `play ${play}`);
  }
});

/**
 * page binds a document of nodes in a window with spied storage areas.
 */
const page = (t, nodes) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
  const window = withWindow(doc, "https://site.test/");
  const calls = spied(window);
  const owner = start(doc, table);
  const stored = (id) => storedOf.get(owner.signals.get(JSON.stringify(id)));
  return { doc, owner, errors, calls, stored };
};

// Requirement "One signal per key for the document".
test("one signal per key: the layout's and the page's declarations are one, another key and a sessionStorage key of the name are others", async (t) => {
  const p = page(t, [
    h("button", { id: "play", ...on("click", "e20.1", [playing(0)]) }),
    h("p", { id: "other" }, ...reactive("e2.0", [[1, "t", "", ["m", "queue"]]], "")),
    h("p", { id: "session" }, ...reactive("e2.0", [[2, "t", "", ["t", "playing"]]], "")),
    comment("ts& page"),
    h("p", { id: "page" }, ...reactive("e2.0", [playing("0:0")], "")),
    comment("/ts&"),
  ]);
  assert.equal(p.stored(0), p.stored("0:0"));
  assert.notEqual(p.stored(0), p.stored(1));
  assert.notEqual(p.stored(0), p.stored(2));
  p.doc.getElementById("play").dispatch("click");
  await settle();
  assert.deepEqual(["page", "other", "session"].map((id) => text(p.doc, id)), ["t7", "", ""]);
  assert.deepEqual(p.calls, [["sessionStorage", "getItem", "playing"]], "only the sessionStorage key is read");
  assert.deepEqual(p.errors, []);
});

// A key declared with another type on another page reads as initial there.
test("a page that declares the key with another type starts from its initial", async (t) => {
  const first = page(t, [h("button", { id: "play", ...on("click", "e20.1", [playing(0)]) })]);
  first.doc.getElementById("play").dispatch("click");
  await settle();
  first.owner.dispose();
  const window = first.doc.defaultView;
  const doc = makeDocument(h("html", {}, h("body", {}, h("p", { id: "n" }, ...reactive("e2.0", [[0, "i", "3", ["m", "playing"]]], "3")))));
  doc.defaultView = window;
  start(doc, table);
  assert.equal(text(doc, "n"), "3");
  const again = makeDocument(h("html", {}, h("body", {}, h("p", { id: "n" }, ...reactive("e2.0", [playing(0)], "")))));
  again.defaultView = window;
  start(again, table);
  assert.equal(text(again, "n"), "t7", "the text of the key is kept");
});
