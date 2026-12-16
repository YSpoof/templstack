// FocusFirst and FocusLast (add-focus-first): a ref focuses the first, or the
// last, element inside its own element that matches a selector and can take
// the focus when the call runs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";

// c9.0 and c9.1 focus the first and the last "[role=menuitem]" of the ref;
// c9.2 asks for a selector the browser cannot parse.
const table = {
  c9: [
    [(menu) => () => { menu.focusFirst("[role=menuitem]"); }, ["r"]],
    [(menu) => () => { menu.focusLast("[role=menuitem]"); }, ["r"]],
    [(menu) => () => { menu.focusFirst("[[["); }, ["r"]],
  ],
};
const click = (index) => ({ [`data-ts-c9.${index}`]: `e click ${JSON.stringify([0])}` });
const item = (attributes = {}) => h("button", { role: "menuitem", ...attributes });

/**
 * page binds a menu with items, a menu item outside it, and a button for
 * each call; it returns what a test needs.
 */
const page = (items, options = {}) => {
  const menu = h("menu", { "data-ts-ref": "0" }, ...items);
  const outside = item();
  const buttons = [0, 1, 2].map((i) => h("button", click(i)));
  const doc = makeDocument(outside, menu, ...buttons);
  start(doc, table, options);
  return { doc, menu, outside, buttons };
};

test("focusFirst focuses the first match in document order", () => {
  const items = [item(), item(), item()];
  const { doc, buttons } = page(items);
  buttons[0].dispatch("click");
  assert.equal(doc.activeElement, items[0]);
});

test("focusFirst skips what is hidden, around it too, and what is disabled or inert", () => {
  const hidden = item({ hidden: "" });
  const inHidden = h("div", { hidden: "" }, item());
  const inClosedDetails = h("details", {}, h("summary"), item());
  const disabled = item({ disabled: "" });
  const inert = h("div", { inert: "" }, item());
  const wanted = item();
  const { doc, buttons } = page([hidden, inHidden, inClosedDetails, disabled, inert, wanted, item()]);
  buttons[0].dispatch("click");
  assert.equal(doc.activeElement, wanted);
});

test("a match that cannot take the focus is skipped for the next one, first or last", () => {
  const plain = h("li", { role: "menuitem" });
  const wanted = item();
  const roving = h("li", { role: "menuitem", tabindex: "-1" });
  const { doc, buttons } = page([plain, wanted, h("li", { role: "menuitem" })]);
  buttons[0].dispatch("click");
  assert.equal(doc.activeElement, wanted);
  doc.activeElement = null;
  buttons[1].dispatch("click");
  assert.equal(doc.activeElement, wanted);
  const second = page([h("div", { role: "menuitem" }), roving]);
  second.buttons[0].dispatch("click");
  assert.equal(second.doc.activeElement, roving, "a tabindex of -1 takes script focus");
});

test("a match inside an open details can take the focus", () => {
  const inside = item();
  const { doc, buttons } = page([h("details", { open: "" }, h("summary"), inside)]);
  buttons[0].dispatch("click");
  assert.equal(doc.activeElement, inside);
});

test("focusLast focuses the last match that can take the focus", () => {
  const items = [item(), item(), item({ hidden: "" })];
  const { doc, buttons } = page(items);
  buttons[1].dispatch("click");
  assert.equal(doc.activeElement, items[1]);
});

test("nothing happens when no match can take the focus, and a match outside the element is not focused", () => {
  const { doc, outside, menu, buttons } = page([item({ hidden: "" }), item({ disabled: "" })]);
  assert.notEqual(outside, null);
  doc.activeElement = buttons[2];
  buttons[0].dispatch("click");
  buttons[1].dispatch("click");
  assert.equal(doc.activeElement, buttons[2]);
  assert.equal(menu.querySelectorAll("[role=menuitem]").length, 2);
});

test("the matches are those of the call, not of the render: a hidden item shown since is found", () => {
  const items = [item({ hidden: "" }), item()];
  const { doc, buttons } = page(items);
  items[0].removeAttribute("hidden");
  buttons[0].dispatch("click");
  assert.equal(doc.activeElement, items[0]);
});

test("a selector the browser cannot parse fails the call, logged once in development mode", (t) => {
  const errors = captureErrors(t);
  const { doc, buttons } = page([item()], { dev: true });
  buttons[2].dispatch("click");
  buttons[2].dispatch("click");
  assert.equal(doc.activeElement, null);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /^templstack: ref 0: focusFirst failed:/);
});
