// templstack:content around a navigation in place (docs/scripts.md, "Running a
// script when content appears or changes"): a change of URL state alone swaps
// nothing, so it has no navigate event, and the blocks it renders again make
// one block event of their changed rows; a page swap answered by the server,
// a view the browser renders and a body swap are each one navigate event, and
// the first run of the new page's blocks adds no block event.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { regionOf } from "../region.js";
import { between } from "../rerender.js";
import { captureErrors } from "./testStart.mjs";
import { comment, h } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import { setup as regionSetup, table } from "./navigateRegionFake.mjs";
import { setup as viewSetup } from "./navigateViewFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const json = (value) => JSON.stringify(value);

// e9.0: for i, t := range []string{or(tab.Get(), "none"), "same"} { <li>{ t }</li> }, unkeyed: rows over the layout's URL state tab (signal 2)
table.e9 = [
  [
    (tab) => (b) => {
      let o = b.list();
      for (const [i, t] of [tab.get() || "none", "same"].entries()) {
        b.row(o.length, String(i));
        o += `<li>${b.esc(t)}</li>`;
        b.rowEnd(o.length);
      }
      return o + b.listEnd();
    },
    ["st"],
  ],
  // e9.1: if tab != "" { <p>tab: { tab }</p> } else { <p>no tab</p> }: markup outside rows
  [(tab) => (b) => `<p>${tab.get() === "" ? "no tab" : `tab: ${b.esc(tab.get())}`}</p>`, ["st"]],
  // e9.2: for _, t := range posts { <li key=t>{ t }</li> } over a state of its own (signal 9), a list a page brings
  [
    (rows) => (b) => {
      let o = b.list();
      for (const t of rows.get()) {
        b.row(o.length, t);
        o += `<li data-templstack-key="${b.esc(t)}">${b.esc(t)}</li>`;
        b.rowEnd(o.length);
      }
      return o + b.listEnd();
    },
    ["s[t]"],
  ],
];

/**
 * rowsBlock is the server's markup of block e9.0 for the tab served.
 */
const rowsBlock = (served) =>
  h("ul", { id: "tabRows" }, comment(`ts% e9.0 [[2,"t",${json(served)}]]`), comment("ts%r "), h("li", {}, served || "none"), h("li", {}, "same"), comment("/ts%r"), comment("/ts%"));

/**
 * outsideBlock is the server's markup of block e9.1 for the tab served.
 */
const outsideBlock = (served) => h("div", { id: "tabText" }, comment(`ts% e9.1 [[2,"t",${json(served)}]]`), h("p", {}, served === "" ? "no tab" : `tab: ${served}`), comment("/ts%"));

/**
 * listBlock is the server's markup of block e9.2 of the page path: a keyed
 * list the page brings, state "0:5" (a signal of the page region).
 */
const listBlock = (path) => h("ol", { id: "pageList" }, comment(`ts% e9.2 [[${json("0:5")},"[t]",${json([path, "x"])}]]`), comment("ts%r "), h("li", { "data-templstack-key": path }, path), h("li", { "data-templstack-key": "x" }, "x"), comment("/ts%r"), comment("/ts%"));

/**
 * tabLink is a link of the layout to the address on screen with a tab: a
 * change of URL state alone.
 */
const tabLink = h("a", { href: "/a?tab=z", id: "toTab" });

/**
 * heard records on doc each templstack:navigate and templstack:content as
 * [type, cause or swap, texts of the elements].
 */
const heard = (doc) => {
  const log = [];
  const raw = [];
  for (const type of ["templstack:navigate", "templstack:content"]) {
    doc.addEventListener(type, (e) => {
      raw.push(e);
      log.push([e.type, e.detail.cause ?? e.detail.swap, e.detail.elements?.map((el) => el.textContent)]);
    });
  }
  return { log, raw };
};

const regionElements = (doc) => {
  const region = regionOf(doc);
  return between(region.start, region.end).filter((n) => n.nodeType === 1);
};

/**
 * withTabBlocks shows /a with the blocks over the layout's tab in the region.
 */
const withTabBlocks = async (t, served = "") => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const errors = captureErrors(t);
  const s = await regionSetup(t, { extra: () => ({ layout: [tabLink], region: [rowsBlock(served), outsideBlock(served)] }) });
  s.doc.fragments = { get: (html) => (context) => parseFake(html, context), set: () => {} };
  return { ...s, errors };
};

test("A1: a handler that writes URL state: one block event of the changed rows, no navigate event of either kind; the URL follows after the write delay", async (t) => {
  const s = await withTabBlocks(t);
  const ev = heard(s.doc);
  s.doc.getElementById("setTab").dispatch("click");
  await flush();
  assert.deepEqual(ev.log, [["templstack:content", "block", ["y", "tab: y"]]], "the unchanged row \"same\" is not listed");
  assert.equal(new URL(s.window.location.href).search, "", "the address is written later");
  t.mock.timers.tick(400);
  await flush();
  assert.equal(new URL(s.window.location.href).search, "?tab=y");
  assert.deepEqual(ev.log.length, 1, "writing the address is no navigation");
  assert.deepEqual([s.requests.length, s.errors], [0, []]);
});

test("A1: a link to the address with another tab: swap none, no navigate content event, one block event", async (t) => {
  const s = await withTabBlocks(t);
  const ev = heard(s.doc);
  s.click("toTab");
  await flush();
  assert.equal(new URL(s.window.location.href).search, "?tab=z");
  assert.deepEqual(ev.log, [
    ["templstack:navigate", "none", undefined],
    ["templstack:content", "block", ["z", "tab: z"]],
  ]);
  assert.deepEqual([s.requests.length, s.errors], [0, []]);
});

test("A1: a URL-state change that no block reads makes no event of content at all", async (t) => {
  const errors = captureErrors(t);
  const s = await regionSetup(t, { extra: () => ({ layout: [tabLink] }) });
  const ev = heard(s.doc);
  s.click("toTab");
  await flush();
  assert.deepEqual(ev.log, [["templstack:navigate", "none", undefined]]);
  assert.deepEqual(errors, []);
});

test("A2: a page swap the server answered is one navigate event of the region's elements, none for the first run of its blocks", async (t) => {
  const s = await regionSetup(t, { extra: (path) => ({ region: [listBlock(path)] }) });
  s.doc.fragments = { get: (html) => (context) => parseFake(html, context), set: () => {} };
  const errors = captureErrors(t);
  const ev = heard(s.doc);
  s.click("to/b");
  await flush();
  assert.deepEqual(
    ev.log.map(([type, cause]) => [type, cause]),
    [
      ["templstack:navigate", "page"],
      ["templstack:content", "navigate"],
    ],
  );
  assert.deepEqual(ev.raw[1].detail.elements, regionElements(s.doc));
  assert.ok(ev.raw[1].detail.elements.some((el) => el.getAttribute("id") === "pageList"), "the new page's list is among them");
  assert.equal(s.doc.getElementById("pageList").childNodes.filter((n) => n.nodeType === 1)[0].textContent, "/b");
  assert.deepEqual(errors, []);
  // Later the block renders again: its own block event.
  s.current.owner.signals.get('"0:5"').set(["q"]);
  await flush();
  assert.deepEqual(ev.log.slice(2), [["templstack:content", "block", ["q"]]]);
});

// Looks wrong: the swap's own event already lists these elements, and the
// block's first run in the new region reads the layout's tab at the address
// left (the server rendered the page for the new one), so the tab's change
// that follows renders the rows once more: a block event for what the
// navigate event listed (blocks, navigate.regionRows.test.mjs). A script's
// idempotent setUp (docs/scripts.md) is the cost; nothing is lost.
test("A2: a region block over the layout's URL state: the swap's tab change after it makes a block event listing the same elements again", async (t) => {
  let served = "";
  const errors = captureErrors(t);
  const s = await regionSetup(t, { extra: () => ({ layout: [tabLink], region: [rowsBlock(served), outsideBlock(served)] }) });
  s.doc.fragments = { get: (html) => (context) => parseFake(html, context), set: () => {} };
  const ev = heard(s.doc);
  served = "z";
  s.click("to/bz");
  await flush();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.deepEqual(
    s.doc.getElementById("tabRows").childNodes.filter((n) => n.nodeType === 1).map((li) => li.textContent),
    ["z", "same"],
  );
  assert.deepEqual(ev.log, [
    ["templstack:navigate", "page", undefined],
    ["templstack:content", "navigate", ["/b", "/b", "", "zsame", "tab: z"]],
    ["templstack:content", "block", ["z", "tab: z"]],
  ]);
  assert.deepEqual(errors, []);
});

test("A2: a view the browser renders: one navigate event of the region's elements, none for its blocks' first run", async (t) => {
  const errors = captureErrors(t);
  const s = await viewSetup(t);
  const ev = heard(s.doc);
  s.click("to/a");
  await flush();
  await flush();
  assert.equal(s.renders.at(-1), "browser");
  assert.deepEqual(
    ev.log.map(([type, cause]) => [type, cause]),
    [
      ["templstack:navigate", "page"],
      ["templstack:content", "navigate"],
    ],
  );
  assert.deepEqual(ev.raw[1].detail.elements, regionElements(s.doc));
  const items = s.doc.getElementById("viewList").childNodes.filter((n) => n.nodeType === 1);
  assert.deepEqual(items.map((li) => li.textContent), ["a1", "a2"], "the view's list block is shown");
  assert.ok(ev.raw[1].detail.elements.some((el) => el.getAttribute("id") === "viewList"));
  assert.deepEqual(errors, []);
});

test("A3: a body swap is one event listing the body, a block of the new body adds none", async (t) => {
  const errors = captureErrors(t);
  const s = await regionSetup(t, { extra: () => ({ layout: [rowsBlock("")] }) });
  s.doc.fragments = { get: (html) => (context) => parseFake(html, context), set: () => {} };
  const ev = heard(s.doc);
  s.click("to/c");
  await flush();
  assert.deepEqual(
    ev.log.map(([type, cause]) => [type, cause]),
    [
      ["templstack:navigate", "body"],
      ["templstack:content", "navigate"],
    ],
  );
  assert.deepEqual(ev.raw[1].detail.elements, [s.doc.body]);
  assert.deepEqual(errors, []);
});

test("A6: elements the listener of templstack:navigate removed from the page are not listed: the region is read after the listener", async (t) => {
  const errors = captureErrors(t);
  const s = await regionSetup(t);
  const ev = heard(s.doc);
  s.doc.addEventListener("templstack:navigate", () => {
    const form = s.doc.getElementById("region");
    form.parentNode.removeChild(form);
  });
  s.click("to/b");
  await flush();
  const listed = ev.raw.find((e) => e.type === "templstack:content").detail.elements;
  assert.deepEqual(listed.map((el) => el.localName), ["h1", "p"], "the form the listener removed is not listed");
  assert.deepEqual(listed, regionElements(s.doc));
  assert.deepEqual(errors, []);
});
