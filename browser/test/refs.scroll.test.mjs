// ScrollToChild (add-browser-abilities): a ref scrolls its element, and only
// it, so that one of its element children starts where it starts. The fake
// lays children out in a row of 300-pixel slides (or a column of 200-pixel
// rows with data-axis="y"), 200 pixels high, moved by the element's scroll position, before
// anything binds, as dom.js caches the members it finds.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { Element, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { scrolling } from "./fakeDomExtra.mjs";

const slide = 300;
const row = 200;
// The track's box: 40 pixels from the left, 900 pixels down, with a border
// of 2.
const track = { left: 40, top: 900, border: 2 };

// The direction comes from the computed style, as in an engine without
// :dir() (the fake's matches refuses it); getComputedStyle is a member of
// the window itself, as of a browser's global object, not of its prototype.
// A child with the hidden attribute is not rendered: it has no boxes.
const rtl = (el) => el.getAttribute("dir") === "rtl";
Element.prototype.getClientRects = function () {
  return this.getAttribute("hidden") === null ? [this.getBoundingClientRect()] : [];
};
Object.defineProperties(Element.prototype, {
  children: {
    configurable: true,
    get() {
      return this.childNodes.filter((n) => n.nodeType === 1);
    },
  },
  clientLeft: { configurable: true, get: () => track.border },
  clientTop: { configurable: true, get: () => track.border },
  clientWidth: { configurable: true, get: () => slide },
  clientHeight: { configurable: true, get: () => row },
});
Element.prototype.getBoundingClientRect = function () {
  const outer = { left: track.left, top: track.top, right: track.left + slide + 2 * track.border, bottom: track.top + row + 2 * track.border };
  if (this.getAttribute("data-track") !== null) return outer;
  const parent = this.parentNode;
  const i = parent.children.indexOf(this);
  const start = outer.left + track.border;
  const top = outer.top + track.border - parent.scrollTop;
  if (parent.getAttribute("data-axis") === "y") return { left: start, right: start + slide, top: top + i * row, bottom: top + (i + 1) * row };
  const left = rtl(parent) ? start - i * slide - parent.scrollLeft : start + i * slide - parent.scrollLeft;
  return { left, right: left + slide, top, bottom: top + row };
};

const table = { d0: [[(r, i) => () => { r.scrollToChild(i.get()); }, ["r", "si"]]] };

// page returns a document with a track of five slides named by ref 0 and a
// button that scrolls it to child i; attributes go on the track.
const page = (i, attributes = {}, hidden = -1) => {
  const slides = [0, 1, 2, 3, 4].map((n) => h("div", n === hidden ? { hidden: "" } : {}, `slide ${n}`));
  const el = h("div", { "data-ts-ref": "0", "data-track": "", ...attributes }, ...slides);
  const button = h("button", { "data-ts-d0.0": `e click ${JSON.stringify([0, [0, "i", String(i)]])}` });
  const doc = makeDocument(el, button);
  withWindow(doc).getComputedStyle = (node) => ({ direction: rtl(node) ? "rtl" : "ltr" });
  start(doc, table);
  return { el, doc, click: () => button.dispatch("click") };
};

// Scenario "Next slide"; the page's scrolling element is left alone.
test("scrollToChild scrolls the track so that the child starts at its start", (t) => {
  t.after(() => scrolling.calls.splice(0));
  const { el, doc, click } = page(2);
  click();
  assert.deepEqual([el.scrollLeft, el.scrollTop], [600, 0]);
  click();
  assert.deepEqual([el.scrollLeft, el.scrollTop], [600, 0], "a second call stays");
  assert.equal(doc.documentElement.scrollTop, 0);
  // No behavior: the element's CSS scroll-behavior decides.
  assert.deepEqual(scrolling.calls.at(-1), [{ left: 600, top: 0 }]);
});

// Scenario "Right to left": the right edges meet, scrollLeft goes negative.
test("in a right-to-left track the child's right edge meets the track's", () => {
  const { el, click } = page(1, { dir: "rtl" });
  click();
  assert.equal(el.scrollLeft, -300);
});

test("a vertical track scrolls down to the child", () => {
  const { el, click } = page(3, { "data-axis": "y" });
  click();
  assert.deepEqual([el.scrollLeft, el.scrollTop], [0, 600]);
});

// Scenario "Index out of range".
test("an index out of range, or a released element, does nothing", () => {
  for (const i of [5, -1, "9223372036854775807"]) {
    const { el, click } = page(i);
    click();
    assert.deepEqual([el.scrollLeft, el.scrollTop], [0, 0], `index ${i}`);
  }
  const { el, doc, click } = page(2);
  doc.removeChild(el);
  click();
  assert.equal(el.scrollLeft, 0);
});

// A child that is not rendered has no box to scroll to: nothing scrolls.
test("a child that is not rendered does nothing", () => {
  const { el, click } = page(2, {}, 2);
  click();
  assert.deepEqual([el.scrollLeft, el.scrollTop], [0, 0]);
});
