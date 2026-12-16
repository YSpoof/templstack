// The handler option notEditable (add-browser-calls-two): a window or
// document shortcut leaves alone a key typed in a text field, a textarea, a
// select or editable content.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { start } from "./testStart.mjs";
import { Element, h, makeDocument, withWindow } from "./fakeDom.mjs";

// The fake elements get type and isContentEditable from their prototype, as
// browsers' do: type, of an HTML input only (field), from the attribute,
// lower case, "text" without one; isContentEditable from the nearest
// contenteditable attribute.
const inputPrototype = Object.create(Element.prototype, {
  type: {
    get() {
      return (this.getAttribute("type") ?? "text").toLowerCase();
    },
  },
});
const field = (attributes) => Object.setPrototypeOf(h("input", attributes), inputPrototype);
Object.defineProperties(Element.prototype, {
  isContentEditable: {
    get() {
      for (let el = this; el !== null && el.nodeType === 1; el = el.parentNode) {
        const value = el.getAttribute("contenteditable");
        if (value !== null) return value !== "false";
      }
      return false;
    },
    configurable: true,
  },
});

const marker = (kind, field, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${field} ${JSON.stringify(payload)}` });

// a0.0 counts.
const table = { a0: [[(n) => () => { n.set($.add(n.get(), 1n)); }, "s"]] };
const count = [0, "i", "0"];

// space is a keydown of the space key at target, with a composed path when
// path is given, that records preventDefault.
const space = (target, path) => ({
  key: " ",
  target,
  ...(path === undefined ? {} : { composedPath: () => path }),
  preventDefault() {
    this.defaultPrevented = true;
  },
});

// page starts a page whose window has the shortcut of the scenarios and
// the given elements; it returns the window and the count.
const page = (...elements) => {
  const shortcut = h("p", marker("w", "keydown/prevent,keys:space,notEditable", "a0.0", [count]));
  const doc = makeDocument(shortcut, ...elements);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  return { view, runs: () => signals.get("0").get() };
};

// Scenarios "Space typed in a field" and "Space on the page".
test("a space typed in a text field is left alone; on the page it runs and is prevented", () => {
  const input = field();
  const text = h("p");
  const { view, runs } = page(input, text);
  const typed = view.dispatch("keydown", space(input));
  assert.equal(typed.defaultPrevented, undefined);
  assert.equal(runs(), 0n);
  const body = view.dispatch("keydown", space(text));
  assert.equal(body.defaultPrevented, true);
  assert.equal(runs(), 1n);
});

// Scenario "Checkbox", and the other controls that take no text.
test("controls that take no text do not hold the shortcut back", () => {
  const types = ["checkbox", "radio", "button", "submit", "reset", "range", "color", "file", "image"];
  const controls = types.map((type) => field({ type }));
  const { view, runs } = page(...controls);
  for (const control of controls) view.dispatch("keydown", space(control));
  assert.equal(runs(), BigInt(types.length));
});

test("text inputs of any type, textarea, select and editable content are typing", () => {
  const editor = h("div", { contenteditable: "" }, h("b"));
  const off = h("div", { contenteditable: "false" });
  const fields = [field({ type: "search" }), field({ type: "EMAIL" }), field({ type: "number" }), h("textarea"), h("select")];
  const { view, runs } = page(...fields, editor, off);
  for (const field of fields) view.dispatch("keydown", space(field));
  view.dispatch("keydown", space(editor.firstChild));
  assert.equal(runs(), 0n);
  view.dispatch("keydown", space(off));
  assert.equal(runs(), 1n);
});

// A field inside a shadow root: the window sees its host as target, the
// composed path names the field.
test("the first node of the composed path decides, not the retargeted target", () => {
  const host = h("div");
  const input = field();
  const { view, runs } = page(host);
  view.dispatch("keydown", space(host, [input, host]));
  assert.equal(runs(), 0n);
  view.dispatch("keydown", space(input, [host]));
  assert.equal(runs(), 1n);
});

// Markup cannot pass for a field: a form control named isContentEditable
// is a property of its form, not the form's member.
test("members are read from the prototypes", () => {
  const form = h("form");
  Object.defineProperty(form, "isContentEditable", { value: true });
  Object.defineProperty(form, "localName", { value: "textarea" });
  const { view, runs } = page(form);
  view.dispatch("keydown", space(form));
  assert.equal(runs(), 1n);
});

// An event of the window itself, or one without a target, is no typing.
test("a target that is not an element is no typing", () => {
  const { view, runs } = page();
  view.dispatch("keydown", space(view));
  view.dispatch("keydown", space(null, []));
  assert.equal(runs(), 2n);
});

// An element of another namespace named input (<math><input>) has no type:
// it is no field, and reading it throws nothing.
test("an input of another namespace is no typing", () => {
  const math = new Element("input", "http://www.w3.org/1998/Math/MathML");
  const { view, runs } = page();
  view.dispatch("keydown", space(math));
  assert.equal(runs(), 1n);
});
