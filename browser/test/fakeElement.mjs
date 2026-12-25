// The elements of the fake DOM (fakeDom.mjs): attributes, the live state of
// form controls with HTML's dirty flags, the selection, focus, classList and
// a shadow root.

import { focusable } from "./fakeFocus.mjs";
import { Fragment, Node, counters } from "./fakeNode.mjs";
import { StyleDeclaration, parseStyle } from "./fakeStyle.mjs";

const htmlNamespace = "http://www.w3.org/1999/xhtml";
export const svgNamespace = "http://www.w3.org/2000/svg";
export const xlinkNamespace = "http://www.w3.org/1999/xlink";

/**
 * attr builds an attribute: name and value as plain fields, so tests compare
 * attribute lists with { name, value } objects; the namespace and local name
 * as hidden ones.
 */
const attr = (namespaceURI, name, localName, value) =>
  Object.defineProperties({ name, value: String(value) }, { namespaceURI: { value: namespaceURI }, localName: { value: localName } });

export class Element extends Node {
  #attributes = []; // { name, value } in insertion order
  #checked = false;
  #selected = false;
  // The dirty value and checkedness flags of HTML: once the live state was
  // set by a property write or by the visitor, the value and checked
  // attributes, and a textarea's text, no longer change it.
  #dirtyValue = false;
  #dirtyChecked = false;
  #dirtySelected = false; // an option's dirtiness
  #selectionStart = 0; // the cursor
  #selectionEnd = 0;
  #selectionDirection = "none";
  valueWrites = 0; // how often the value property was written
  focusOptions = []; // the options of each focus() call
  #value = "";
  #none = false; // a select given a value no option holds shows none
  #namespace;
  #name;
  #shadow = null; // { mode, root } once attachShadow ran
  #style = new StyleDeclaration();

  constructor(tagName, namespaceURI = htmlNamespace) {
    super(1);
    this.#namespace = namespaceURI;
    this.#name = tagName;
  }

  get attributes() {
    counters.attributes++;
    return this.#attributes;
  }

  get checked() {
    return this.#checked;
  }

  set checked(on) {
    this.#dirtyChecked = true;
    this.#checked = on;
  }

  get selected() {
    return this.#selected;
  }

  set selected(on) {
    this.#dirtySelected = true;
    this.#selected = on;
  }

  /**
   * parserSelects selects an option as the HTML parser's reset of a select
   * without a selected option does: no attribute, and the option not dirty.
   */
  parserSelects() {
    this.#selected = true;
  }

  /**
   * attachShadow gives the element a shadow root; shadowRoot shows an open
   * one only, as in browsers.
   */
  attachShadow({ mode }) {
    this.#shadow = { mode, root: new Fragment() };
    return this.#shadow.root;
  }

  get shadowRoot() {
    return this.#shadow?.mode === "open" ? this.#shadow.root : null;
  }

  get namespaceURI() {
    return this.#namespace;
  }

  /**
   * As in browsers: HTML names are upper case in tagName, others as written.
   */
  get localName() {
    return this.#namespace === htmlNamespace ? this.#name.toLowerCase() : this.#name;
  }

  get tagName() {
    return this.#namespace === htmlNamespace ? this.#name.toUpperCase() : this.#name;
  }

  /**
   * style keeps properties in a map; browsers also reflect them into the
   * style attribute, which the runtime never reads.
   */
  get style() {
    return this.#style;
  }

  /**
   * Writing value moves the cursor to the end, as in browsers.
   * A select with option children behaves as a browser's: its value is the
   * selected option's (the first one when none is), and setting it selects
   * the option with that value. Without options it is a plain field.
   */
  #options() {
    return this.#name === "select" ? Node.prototype.querySelectorAll.call(this, "option") : [];
  }

  /** options are a select's options, in document order. */
  get options() {
    return this.#options();
  }

  /**
   * defaultValue, defaultChecked and defaultSelected are what the author
   * wrote: the value attribute (a textarea's text), the checked and the
   * selected attributes.
   */
  get defaultValue() {
    return this.#name === "textarea" ? this.textContent : (this.getAttribute("value") ?? "");
  }

  get defaultChecked() {
    return this.getAttribute("checked") !== null;
  }

  get defaultSelected() {
    return this.getAttribute("selected") !== null;
  }

  /**
   * selectedOptions are a select's selected options, in document order.
   */
  get selectedOptions() {
    return this.#options().filter((o) => o.selected);
  }

  get value() {
    const options = this.#options();
    // An untouched textarea shows its text, its default value.
    if (this.#name === "textarea" && !this.#dirtyValue) return this.textContent;
    // A range and a color input without a value hold one of their own.
    const own = this.#dirtyValue || this.getAttribute("value") !== null ? undefined : { range: "50", color: "#000000" }[this.getAttribute("type")];
    if (options.length === 0) return own ?? this.#value;
    const chosen = options.find((o) => o.selected) ?? (this.#none ? undefined : options[0]);
    return chosen === undefined ? "" : (chosen.getAttribute("value") ?? chosen.textContent);
  }

  set value(v) {
    this.valueWrites++;
    const options = this.#options();
    if (options.length > 0) {
      for (const o of options) o.selected = (o.getAttribute("value") ?? o.textContent) === String(v);
      // A value no option holds selects none, as in browsers: the value is "".
      this.#none = !options.some((o) => o.selected);
      return;
    }
    this.#dirtyValue = true;
    this.#value = String(v);
    this.#selectionStart = this.#selectionEnd = this.#value.length;
  }

  get selectionStart() {
    return this.#selectionStart;
  }

  set selectionStart(n) {
    this.#selectionStart = n;
  }

  get selectionEnd() {
    return this.#selectionEnd;
  }

  get selectionDirection() {
    return this.#selectionDirection;
  }

  setSelectionRange(start, end, direction = "none") {
    this.#selectionStart = start;
    this.#selectionEnd = end;
    this.#selectionDirection = direction;
  }

  /**
   * elements are a form's listed elements, in document order: its controls,
   * buttons, fieldsets and outputs, as in browsers.
   */
  get elements() {
    return Node.prototype.querySelectorAll.call(this, "input,select,textarea,button,fieldset,output,object");
  }

  /**
   * focus makes this element the document's active element, when it can
   * take the focus (fakeFocus.mjs).
   */
  focus(options) {
    this.focusOptions.push(options);
    if (!focusable(this)) return;
    const doc = Object.getOwnPropertyDescriptor(Node.prototype, "ownerDocument").get.call(this);
    if (doc !== null) doc.activeElement = this;
  }

  /**
   * typeInto stands for the user typing: the value and cursor change without
   * a property write, then an input event fires. end, when given, selects
   * from cursor to end; fields are the event's (isTrusted, as a visitor's).
   */
  typeInto(value, cursor, end = cursor, fields = {}) {
    this.#dirtyValue = true;
    this.#value = value;
    this.#selectionStart = cursor;
    this.#selectionEnd = end;
    return this.dispatch("input", fields);
  }

  /**
   * #defaultChanged lets an input's live state follow its value and checked
   * attributes, and an option's its selected attribute, while the flags are
   * clean.
   */
  #defaultChanged(name) {
    if (this.#name === "option" && name === "selected" && !this.#dirtySelected) this.#selected = this.getAttribute("selected") !== null;
    if (this.#name !== "input" || this.namespaceURI !== htmlNamespace) return;
    if (name === "value" && !this.#dirtyValue) {
      this.#value = this.getAttribute("value") ?? "";
      this.#selectionStart = this.#selectionEnd = this.#value.length;
    }
    if (name === "checked" && !this.#dirtyChecked) this.#checked = this.getAttribute("checked") !== null;
  }

  /**
   * fromAttributes sets the live state from the attributes, as the HTML
   * parser does.
   */
  fromAttributes() {
    this.#value = this.getAttribute("value") ?? "";
    this.#checked = this.getAttribute("checked") !== null;
    this.#selected = this.getAttribute("selected") !== null;
  }

  /**
   * reset is a form's: the reset event, then its controls return to their
   * default state, the dirty flags cleared, without an input event, as in
   * browsers.
   */
  reset() {
    this.resets = (this.resets ?? 0) + 1;
    this.dispatch("reset");
    for (const control of Node.prototype.querySelectorAll.call(this, "input,textarea,option")) {
      control.#dirtyValue = control.#dirtyChecked = control.#dirtySelected = false;
      control.fromAttributes();
    }
  }

  /**
   * classList works on the class attribute, as in browsers.
   */
  get classList() {
    const names = () => (this.getAttribute("class") ?? "").split(/\s+/).filter(Boolean);
    return {
      contains: (name) => names().includes(name),
      toggle: (name, force) => {
        const on = force ?? !names().includes(name);
        const rest = names().filter((n) => n !== name);
        this.setAttribute("class", (on ? [...rest, name] : rest).join(" "));
        return on;
      },
    };
  }

  scrollIntoView() {
    this.scrolledIntoView = (this.scrolledIntoView ?? 0) + 1;
  }

  hasAttribute(name) {
    return this.getAttribute(name) !== null;
  }

  getAttributeNames() {
    return this.#attributes.map((a) => a.name);
  }

  getAttribute(name) {
    return this.#attributes.find((a) => a.name === name)?.value ?? null;
  }

  setAttribute(name, value) {
    const attribute = this.#attributes.find((a) => a.name === name);
    if (attribute) attribute.value = String(value);
    else this.#attributes.push(attr(null, name, name, value));
    this.#changed(null, name);
  }

  removeAttribute(name) {
    this.#attributes = this.#attributes.filter((a) => a.name !== name);
    this.#changed(null, name);
  }

  /**
   * The namespaced forms: an attribute is named by its namespace and local
   * name; setAttributeNS takes the qualified name (xlink:href).
   */
  getAttributeNS(namespaceURI, localName) {
    return this.#attributes.find((a) => a.namespaceURI === namespaceURI && a.localName === localName)?.value ?? null;
  }

  setAttributeNS(namespaceURI, name, value) {
    const localName = name.slice(name.indexOf(":") + 1);
    const attribute = this.#attributes.find((a) => a.namespaceURI === namespaceURI && a.localName === localName);
    if (attribute) attribute.value = String(value);
    else this.#attributes.push(attr(namespaceURI, name, localName, value));
    this.#changed(namespaceURI, localName);
  }

  removeAttributeNS(namespaceURI, localName) {
    this.#attributes = this.#attributes.filter((a) => a.namespaceURI !== namespaceURI || a.localName !== localName);
    this.#changed(namespaceURI, localName);
  }

  #changed(namespaceURI, name) {
    if (namespaceURI !== null) return;
    // As in browsers, the style attribute's text replaces every property.
    if (name === "style") this.style.properties = parseStyle(Element.prototype.getAttribute.call(this, "style") ?? "");
    this.#defaultChanged(name);
  }
}
