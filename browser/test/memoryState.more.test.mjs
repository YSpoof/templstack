// Memory signals (memory-state-shared-by-a-document), the cases the first
// file leaves out: a struct and a slice as the value, a value over the
// limit, two windows, a Derived over it across a region swap, a signal only
// a page declares, and the development check after a view navigation.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive } from "./testStart.mjs";
import { h, on } from "./fakeDom.mjs";
import { setup as setupRegion, settle, table, text } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import * as viewDerived from "./viewMemoryDerived.mjs";
import { storedBytes } from "../storageState.js";

table.e22 = [
  [(s) => `${s.get().N}:${s.get().T}`, "s"], // e22.0: a struct as text
  [(s) => () => s.set({ N: 3n, T: "x" }), "s"], // e22.1: set the struct
  [(s) => s.get().join(","), "s"], // e22.2: a list as text
  [(s) => () => s.set(["a", "b"]), "s"], // e22.3: set the list
  [(s) => () => s.set(["z".repeat(storedBytes)]), "s"], // e22.4: set a list over the limit
  [(s) => `<${s.get()}>`, "s"], // e22.5: Derived over the track that plays
  [(d) => d.get(), "s"], // e22.6: a derived value as text
  [(s) => () => s.set("t7"), "s"], // e22.7: play t7
  [(s) => String(s.get().length), "s"], // e22.8: a list's length as text
  [(s) => () => s.set("t6"), "s"], // e22.9: play t6
  [(s) => s.get(), "s"], // e22.10: a text as text
];

const track = (id) => [id, "{N:i,T:t}", { N: "0", T: "" }, ["m", "track"]];
const queue = (id) => [id, "[t]", [], ["m", "queue"]];
const playing = (id) => [id, "t", "", ["m", "playing"]];
const label = (id, of) => [id, "=", "e22.5", [of]];

// The layout's and the page's texts of a struct, a list and a Derived value
// of the track that plays, and the buttons that set them.
const extra = () => ({
  layout: [
    h("button", { id: "setTrack", ...on("click", "e22.1", [track(10)]) }),
    h("button", { id: "setQueue", ...on("click", "e22.3", [queue(11)]) }),
    h("button", { id: "setHuge", ...on("click", "e22.4", [queue(11)]) }),
    h("button", { id: "play", ...on("click", "e22.7", [playing(12)]) }),
    h("p", { id: "layoutTrack" }, ...reactive("e22.0", [track(10)], "0:")),
    h("p", { id: "layoutQueue" }, ...reactive("e22.2", [queue(11)], "")),
    h("p", { id: "layoutQueueSize" }, ...reactive("e22.8", [queue(11)], "0")),
    h("p", { id: "layoutLabel" }, ...reactive("e22.6", [label(20, playing(12))], "<>")),
  ],
  region: [
    h("p", { id: "pageTrack" }, ...reactive("e22.0", [track("0:5")], "0:")),
    h("p", { id: "pageQueue" }, ...reactive("e22.2", [queue("0:6")], "")),
    h("p", { id: "pageQueueSize" }, ...reactive("e22.8", [queue("0:6")], "0")),
    h("p", { id: "pageLabel" }, ...reactive("e22.6", [label("0:7", playing("0:8"))], "<>")),
  ],
});

const shown = (doc) => ["layoutTrack", "pageTrack", "layoutQueue", "pageQueue", "layoutLabel", "pageLabel"].map((id) => text(doc, id));

// A struct and a slice are values of a Memory signal as of the storage
// kinds: the layout's handler sets them, the page of the region swap shows
// them at once, the Derived value follows, and so does a body swap's.
test("a struct, a slice and a Derived value over Memory follow a region swap and a body swap", async (t) => {
  const s = await setupRegion(t, { extra });
  assert.deepEqual(shown(s.doc), ["0:", "0:", "", "", "<>", "<>"]);
  for (const id of ["setTrack", "setQueue", "play"]) s.doc.getElementById(id).dispatch("click");
  await settle();
  assert.deepEqual(shown(s.doc), ["3:x", "3:x", "a,b", "a,b", "<t7>", "<t7>"]);
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", () => atSwap.push(shown(s.doc)));
  s.click("to/b");
  await settle();
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"], ["/c", "body"]]);
  assert.deepEqual(atSwap, [["3:x", "3:x", "a,b", "a,b", "<t7>", "<t7>"], ["3:x", "3:x", "a,b", "a,b", "<t7>", "<t7>"]]);
});

// Two windows are two documents: each has its own memory.
test("two windows of one page do not share a Memory value", async (t) => {
  const first = await setupRegion(t, { extra });
  const second = await setupRegion(t, { extra });
  first.doc.getElementById("setTrack").dispatch("click");
  await settle();
  assert.deepEqual([shown(first.doc)[0], shown(second.doc)[0]], ["3:x", "0:"]);
  second.doc.getElementById("play").dispatch("click");
  second.click("to/c");
  await settle();
  assert.deepEqual([shown(first.doc)[4], shown(second.doc)[4]], ["<>", "<t7>"]);
  first.click("to/c");
  await settle();
  assert.deepEqual([shown(first.doc)[0], shown(first.doc)[4], shown(second.doc)[0]], ["3:x", "<>", "0:"]);
});

// What storage would not hold: a value whose text is over the storage
// kinds' limit. Memory stores nothing, so it has no limit.
test("a value over the storage kinds' limit is kept, reports nothing and survives a body swap", async (t) => {
  const s = await setupRegion(t, { extra });
  const errors = captureErrors(t);
  for (let i = 0; i < 2; i++) {
    s.doc.getElementById("setHuge").dispatch("click");
    await settle();
  }
  assert.equal(text(s.doc, "layoutQueueSize"), "1");
  assert.deepEqual(errors, [], "nothing is reported");
  s.click("to/b");
  await settle();
  assert.deepEqual([text(s.doc, "layoutQueueSize"), text(s.doc, "pageQueueSize")], ["1", "1"], "a region swap");
  s.click("to/c");
  await settle();
  assert.deepEqual([text(s.doc, "layoutQueueSize"), text(s.doc, "pageQueueSize")], ["1", "1"], "a body swap");
});

// A Derived over Memory in a view the browser renders on each navigation.
test("a Derived value in a view follows the Memory signal across view navigations", async (t) => {
  const s = await setupView(t, { module: viewDerived, extra: () => ({ layout: extra().layout }) });
  s.doc.getElementById("play").dispatch("click");
  await settle();
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", () => atSwap.push(text(s.doc, "viewDerived")));
  s.click("to/a");
  await settle();
  s.doc.getElementById("play").dispatch("click");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.renders, ["browser", "browser"]);
  assert.deepEqual(atSwap, ["<t7>", "<t7>"]);
  assert.equal(text(s.doc, "viewDerived"), "<t7>");
});

// The value outlives the page that declared it: a signal only a page
// declares (no layout does) is kept when the browser goes to a page that
// does not declare it, through a region swap and a body swap, and shows
// again on the page that does.
test("a signal only a page declares keeps its value after the browser navigates away and back", async (t) => {
  const solo = (path) => ({
    region: path === "/a" ? [h("button", { id: "play", ...on("click", "e22.7", [playing("0:5")]) }), h("p", { id: "pageSolo" }, ...reactive("e22.10", [playing("0:5")], ""))] : [],
  });
  const s = await setupRegion(t, { extra: solo });
  s.doc.getElementById("play").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "pageSolo"), "t7");
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", ({ detail }) => atSwap.push([new URL(detail.url).pathname, s.doc.getElementById("pageSolo")?.textContent ?? null]));
  for (const id of ["to/b", "to/a", "to/c", "to/a"]) {
    s.click(id);
    await settle();
  }
  assert.deepEqual(s.swaps, [["/b", "page"], ["/a", "page"], ["/c", "body"], ["/a", "body"]]);
  assert.deepEqual(atSwap, [["/b", null], ["/a", "t7"], ["/c", null], ["/a", "t7"]]);
});

// The check compares only a region still as the view rendered it: one that
// reads Memory shows the value the bind wrote, so it is not compared (the
// first file); one that reads none is, whatever the Memory value is, and a
// real difference from the server's render is reported.
test("the development check reports a real difference in a region that reads no Memory, with Memory set", async (t) => {
  const errors = [];
  const quiet = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = quiet));
  const s = await setupView(t, { dev: true, extra: () => ({ layout: extra().layout }) });
  const idles = [];
  s.window.requestIdleCallback = (run) => idles.push(run);
  s.doc.getElementById("play").dispatch("click");
  await settle();
  s.click("to/a");
  await settle();
  for (const run of idles.splice(0)) run();
  await settle();
  assert.equal(text(s.doc, "layoutLabel"), "<t7>");
  assert.deepEqual([s.methods(), errors.filter((line) => line.includes("differently")).length], [["POST /a", "GET /a"], 1]);
});
