// ScrollToChild with the options of ScrollIntoView (add-browser-calls-three),
// and Smooth for a visitor who prefers reduced motion. The fake lays a
// panel's children out in a column of 100 by 50 pixels (a row with
// data-axis="x"), moved by the panel's scroll position, before anything
// binds, as dom.js caches the members it finds. The panel's client area is
// 300 by 200 pixels, 40 pixels from the left and 900 down, inside a border
// of 2.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { Element, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { dictionary, scrolling } from "./fakeDomExtra.mjs";

const panel = { left: 40, top: 900, border: 2, width: 300, height: 200 };
const child = { width: 100, height: 50 };

const scrolledIntoView = [];
Element.prototype.scrollIntoView = function (options) {
  scrolledIntoView.push(dictionary(options));
};
Element.prototype.getClientRects = function () {
  return [this.getBoundingClientRect()];
};
Object.defineProperties(Element.prototype, {
  children: {
    configurable: true,
    get() {
      return this.childNodes.filter((n) => n.nodeType === 1);
    },
  },
  clientLeft: { configurable: true, get: () => panel.border },
  clientTop: { configurable: true, get: () => panel.border },
  clientWidth: { configurable: true, get: () => panel.width },
  clientHeight: { configurable: true, get: () => panel.height },
});
Element.prototype.getBoundingClientRect = function () {
  if (this.getAttribute("data-panel") !== null) {
    const outer = 2 * panel.border;
    return { left: panel.left, top: panel.top, right: panel.left + panel.width + outer, bottom: panel.top + panel.height + outer };
  }
  const parent = this.parentNode;
  const i = parent.children.indexOf(this);
  const row = parent.getAttribute("data-axis") === "x";
  // data-wide: children wider than the panel.
  const width = parent.getAttribute("data-wide") === null ? child.width : 400;
  const left = panel.left + panel.border + (row ? i * width : 0) - parent.scrollLeft;
  const top = panel.top + panel.border + (row ? 0 : i * child.height) - parent.scrollTop;
  return { left, top, right: left + width, bottom: top + child.height };
};

const table = {
  d0: [
    [(r) => () => { r.scrollToChild(5n, "center"); }, ["r"]],
    [(r) => () => { r.scrollToChild(5n, "end", "smooth"); }, ["r"]],
    [(r) => () => { r.scrollToChild(5n, "nearest"); }, ["r"]],
    [(r) => () => { r.scrollToChild(1n, "nearest"); }, ["r"]],
    [(r) => () => { r.scrollToChild(5n, "start", "smooth"); }, ["r"]],
    [(r) => () => { r.scrollIntoView("center", "smooth"); }, ["r"]],
  ],
};

// page returns a panel of eight children named by ref 0, the attributes on
// the panel, a window whose matchMedia says whether the visitor prefers
// reduced motion, and click(i) to run handler i of the table.
const page = (attributes = {}, reduced = false) => {
  const children = [0, 1, 2, 3, 4, 5, 6, 7].map((n) => h("div", {}, `line ${n}`));
  const el = h("div", { "data-ts-ref": "0", "data-panel": "", ...attributes }, ...children);
  const buttons = table.d0.map((_, i) => h("button", { [`data-ts-d0.${i}`]: "e click [0]" }));
  const doc = makeDocument(h("html", {}, el, ...buttons));
  const queries = [];
  const view = withWindow(doc);
  view.getComputedStyle = () => ({ direction: "ltr" });
  view.matchMedia = (query) => {
    queries.push(query);
    return { matches: reduced && query === "(prefers-reduced-motion: reduce)" };
  };
  start(doc, table);
  return { el, doc, queries, click: (i) => buttons[i].dispatch("click") };
};

// Requirement "Scrolling a container to a child with options": the child
// is centred, its end meets the end, or the panel scrolls as little as
// needed; the page's scrolling element is left alone.
test("scrollToChild centres a child, or meets its end, or scrolls as little as needed", (t) => {
  t.after(() => scrolling.calls.splice(0));
  const centred = page();
  centred.click(0);
  // Child 5 is 250 to 300 down the content; the area's middle is 100 down.
  assert.deepEqual([centred.el.scrollLeft, centred.el.scrollTop], [-100, 175]);
  assert.equal(centred.doc.documentElement.scrollTop, 0);
  assert.deepEqual(scrolling.calls.at(-1), [{ left: -100, top: 175 }]);
  const row = page({ "data-axis": "x" });
  row.click(0);
  assert.deepEqual([row.el.scrollLeft, row.el.scrollTop], [400, -75]);
  const ends = page();
  ends.click(1);
  assert.deepEqual([ends.el.scrollLeft, ends.el.scrollTop], [-200, 100]);
  assert.deepEqual(scrolling.calls.at(-1), [{ left: -200, top: 100, behavior: "smooth" }]);
  const nearest = page();
  nearest.click(2);
  assert.deepEqual([nearest.el.scrollLeft, nearest.el.scrollTop], [0, 100], "below: its end meets the end");
  nearest.click(3);
  assert.deepEqual([nearest.el.scrollLeft, nearest.el.scrollTop], [0, 50], "above: its start meets the start");
  nearest.click(2);
  nearest.click(2);
  assert.deepEqual([nearest.el.scrollLeft, nearest.el.scrollTop], [0, 100], "shown: it stays");
});

// A child wider than the panel that covers its visible area on both sides
// is shown as well as it can be: AlignNearest leaves it.
test("AlignNearest does not move a child that covers the visible area", () => {
  const { el, click } = page({ "data-axis": "x", "data-wide": "" });
  el.scrollLeft = 450;
  click(3);
  assert.deepEqual([el.scrollLeft, el.scrollTop], [450, 0]);
});

// Requirement "Scrolling an element into view with options", scenario
// "Reduced motion": Smooth gives no behavior, read when the call runs.
test("Smooth is instant for a visitor who prefers reduced motion", (t) => {
  t.after(() => scrolling.calls.splice(0));
  const reduced = page({}, true);
  reduced.click(4);
  assert.deepEqual(scrolling.calls.at(-1), [{ left: 0, top: 250 }]);
  reduced.click(5);
  assert.deepEqual(scrolledIntoView.at(-1), { block: "center", inline: "nearest" });
  assert.deepEqual(reduced.queries, ["(prefers-reduced-motion: reduce)", "(prefers-reduced-motion: reduce)"]);
  const plain = page();
  plain.click(5);
  assert.deepEqual(scrolledIntoView.at(-1), { block: "center", inline: "nearest", behavior: "smooth" });
});

// A window without matchMedia, or whose matchMedia throws: smooth.
test("Smooth stays smooth where the window cannot say", () => {
  const { doc, click } = page();
  const view = doc.defaultView;
  delete view.matchMedia;
  click(5);
  assert.deepEqual(scrolledIntoView.at(-1), { block: "center", inline: "nearest", behavior: "smooth" });
  view.matchMedia = () => {
    throw new Error("no");
  };
  click(5);
  assert.deepEqual(scrolledIntoView.at(-1), { block: "center", inline: "nearest", behavior: "smooth" });
});
