// A minimal document for the runtime tests: just the DOM surface runtime.js
// uses. Trees are built with h(), comment() and makeDocument(); there is no
// HTML parser on purpose.

import { append, withToken } from "./fakeBuild.mjs";
import { TreeWalker } from "./fakeTreeWalker.mjs";

/**
 * The network fakes live in fakeNet.mjs and the builders in fakeBuild.mjs;
 * tests import them from here too.
 */
export { FakeEventSource, asPage, fakeFetch, testBuild, testToken } from "./fakeNet.mjs";
export { bound, clobber, comment, h, makeDocument, on, serialize, svg, withToken } from "./fakeBuild.mjs";

const htmlNamespace = "http://www.w3.org/1999/xhtml";
export const svgNamespace = "http://www.w3.org/2000/svg";
export const xlinkNamespace = "http://www.w3.org/1999/xlink";

const matches = (el, selector) =>
  selector.split(",").some((part) => {
    if (part.trim() === "*") return true;
    const parsed = /^\s*([a-z0-9]*)((?:\[[^\]]+\])*)\s*$/.exec(part);
    if (!parsed) throw new Error(`fake DOM: selector ${selector} not supported`);
    if (parsed[1] && el.localName !== parsed[1]) return false;
    for (const [, name, op, value] of parsed[2].matchAll(/\[([\w-]+)(?:(~?=)([^\]]*))?\]/g)) {
      const actual = el.getAttribute(name);
      if (actual === null) return false;
      if (op === "=" && actual !== value) return false;
      if (op === "~=" && !actual.split(/\s+/).includes(value)) return false;
    }
    return true;
  });

/**
 * parseStyle reads "color: red; margin: 0" into a map of properties.
 */
const parseStyle = (text) =>
  new Map(
    text
      .split(";")
      .map((part) => part.split(":").map((s) => s.trim()))
      .filter(([name, value]) => name && value !== undefined),
  );

/**
 * Members are accessors on the prototypes, as in browsers, so the runtime's
 * dom.js reaches them the way it does in a browser.
 * counters counts calls of some fake members, for tests that bound work.
 */
export const counters = { compareDocumentPosition: 0, attributes: 0, closest: {} }; // closest: by selector

/**
 * moves counts the calls of moveBefore.
 */
export const moves = { count: 0 };

/**
 * setHome gives the nodes of a tree outside any document the document that
 * owns them, as browsers give a template's content one.
 */
let setHome;
let aloneDocument = null; // the document of trees h() builds outside one

class Node {
  #parent = null;
  #children = [];
  #type;
  #listeners = new Map();
  #home = null; // the owning document of a tree outside one (setHome)

  static {
    setHome = (node, document) => {
      node.#home = document;
    };
  }

  constructor(nodeType) {
    this.#type = nodeType;
  }

  get nodeType() {
    return this.#type;
  }

  get parentNode() {
    return this.#parent;
  }

  get childNodes() {
    return this.#children;
  }

  /**
   * The fake's own code uses its private fields, so that a test may shadow
   * the public members (see clobber) as markup does in a browser.
   */
  get firstChild() {
    return this.#children[0] ?? null;
  }

  get nextSibling() {
    const siblings = this.#parent?.#children ?? [];
    return siblings[siblings.indexOf(this) + 1] ?? null;
  }

  /**
   * The document at the root of the tree, or the one that owns a tree
   * outside any: a template's content its inert one, a tree h() built
   * alone the document of trees built so, as in browsers every node has
   * one.
   */
  get ownerDocument() {
    let node = this;
    while (node.#parent) node = node.#parent;
    if (node.#type === 9) return node !== this ? node : null;
    return node.#home ?? (aloneDocument ??= new Document());
  }

  get textContent() {
    if (this.#type === 3) return this.data;
    if (this.#type === 8) return "";
    return this.#children.map((n) => n.textContent).join("");
  }

  insertBefore(node, ref) {
    if (node.#parent) Node.prototype.removeChild.call(node.#parent, node);
    const index = ref === null ? this.#children.length : this.#children.indexOf(ref);
    if (index < 0) throw new Error("reference is not a child");
    this.#children.splice(index, 0, node);
    node.#parent = this;
    return node;
  }

  replaceWith(node) {
    const parent = this.#parent;
    Node.prototype.insertBefore.call(parent, node, this);
    Node.prototype.removeChild.call(parent, this);
  }

  appendChild(node) {
    return this.insertBefore(node, null);
  }

  removeChild(node) {
    const index = this.#children.indexOf(node);
    if (index < 0) throw new Error("not a child");
    // As in browsers, a focused element taken out of the document loses
    // focus, also when insertBefore takes it out to move it.
    const doc = Object.getOwnPropertyDescriptor(Node.prototype, "ownerDocument").get.call(node);
    if (doc !== null && doc.activeElement !== null && Node.prototype.contains.call(node, doc.activeElement)) doc.activeElement = null;
    this.#children.splice(index, 1);
    node.#parent = null;
    return node;
  }

  /**
   * move is moveBefore, called with the parent as this: it moves node
   * within its tree keeping focus, as browsers that have it do, and refuses
   * a node of another tree (so one of a connected and a disconnected tree). useMoveBefore puts it on the prototype or removes
   * it.
   */
  static move(node, ref) {
    const root = (n) => {
      while (n.#parent) n = n.#parent;
      return n;
    };
    if (root(node) !== root(this)) throw new DOMException("not in the same tree", "HierarchyRequestError");
    node.#parent.#children.splice(node.#parent.#children.indexOf(node), 1);
    const index = ref === null ? this.#children.length : this.#children.indexOf(ref);
    if (index < 0) throw new Error("reference is not a child");
    this.#children.splice(index, 0, node);
    node.#parent = this;
    moves.count++;
    return node;
  }

  addEventListener(type, listener, options) {
    const once = options?.once === true;
    const list = this.#listeners.get(type) ?? [];
    list.push({ listener, once });
    this.#listeners.set(type, list);
  }

  removeEventListener(type, listener) {
    const list = this.#listeners.get(type) ?? [];
    this.#listeners.set(
      type,
      list.filter((l) => l.listener !== listener),
    );
  }

  listenerCount(type) {
    return (this.#listeners.get(type) ?? []).length;
  }

  /**
   * dispatchEvent hands an event object to this node's listeners only;
   * there is no bubbling. A listener that throws is reported, as browsers
   * do, and the others still run.
   */
  dispatchEvent(event) {
    for (const { listener } of this.#listeners.get(event.type) ?? []) {
      try {
        listener(event);
      } catch (error) {
        console.error("fake DOM: a listener threw", error);
      }
    }
    return true;
  }

  /**
   * closest and querySelectorAll understand selectors of the form
   * tag[attr][attr~=word][attr=value], separated by commas.
   */
  closest(selector) {
    counters.closest[selector] = (counters.closest[selector] ?? 0) + 1;
    for (let node = this; node; node = node.#parent) {
      if (node.#type === 1 && matches(node, selector)) return node;
    }
    return null;
  }

  querySelector(selector) {
    return Node.prototype.querySelectorAll.call(this, selector)[0] ?? null;
  }

  querySelectorAll(selector) {
    const found = [];
    const visit = (node) => {
      for (const child of node.#children) {
        if (child.#type === 1 && matches(child, selector)) found.push(child);
        visit(child);
      }
    };
    visit(this);
    return found;
  }

  /**
   * compareDocumentPosition gives FOLLOWING (4) or PRECEDING (2) for nodes
   * of one tree, by their paths from the root; DISCONNECTED (1) otherwise.
   */
  compareDocumentPosition(other) {
    counters.compareDocumentPosition++;
    const path = (node) => {
      const steps = [];
      for (let n = node; n.#parent; n = n.#parent) steps.unshift(n.#parent.#children.indexOf(n));
      let root = node;
      while (root.#parent) root = root.#parent;
      return { steps, root };
    };
    const a = path(this);
    const b = path(other);
    if (a.root !== b.root) return 1;
    for (let i = 0; i < Math.min(a.steps.length, b.steps.length); i++) {
      if (a.steps[i] !== b.steps[i]) return a.steps[i] < b.steps[i] ? 4 : 2;
    }
    if (a.steps.length < b.steps.length) return 4 + 16; // other is inside this
    if (a.steps.length > b.steps.length) return 2 + 8; // this is inside other
    return 0;
  }

  contains(node) {
    for (let n = node; n; n = n.#parent) if (n === this) return true;
    return false;
  }

  /**
   * dispatch fires an event of type at this node with extra event fields,
   * such as { key: "Enter" }, and returns the event.
   */
  dispatch(type, fields = {}) {
    const event = { type, target: this, ...fields };
    const list = this.#listeners.get(type) ?? [];
    this.#listeners.set(type, list.filter((l) => !l.once));
    for (const { listener } of list) listener(event);
    return event;
  }
}

/**
 * useMoveBefore(false) makes the fake a browser without moveBefore; true, the
 * default, gives it back.
 */
export const useMoveBefore = (on) => {
  if (!on) {
    delete Node.prototype.moveBefore;
    return;
  }
  Object.defineProperty(Node.prototype, "moveBefore", {
    value: function moveBefore(node, ref) {
      return Node.move.call(this, node, ref);
    },
    configurable: true,
    writable: true,
  });
};
useMoveBefore(true);

export class Text extends Node {
  constructor(data) {
    super(3);
    this.data = data;
  }
}

export class Comment extends Node {
  constructor(data) {
    super(8);
    this.data = data;
  }
}

/**
 * attr builds an attribute: name and value as plain fields, so tests compare
 * attribute lists with { name, value } objects; the namespace and local name
 * as hidden ones.
 */
const attr = (namespaceURI, name, localName, value) =>
  Object.defineProperties({ name, value: String(value) }, { namespaceURI: { value: namespaceURI }, localName: { value: localName } });

/**
 * StyleDeclaration stands for an element's style, with its methods on the
 * prototype, where the runtime reaches them (dom.js).
 */
class StyleDeclaration {
  properties = new Map();

  setProperty(name, value) {
    this.properties.set(name, String(value));
  }

  removeProperty(name) {
    this.properties.delete(name);
  }

  getPropertyValue(name) {
    return this.properties.get(name) ?? "";
  }
}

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
    if (options.length === 0) return this.#value;
    const chosen = options.find((o) => o.selected) ?? options[0];
    return chosen.getAttribute("value") ?? chosen.textContent;
  }

  set value(v) {
    this.valueWrites++;
    const options = this.#options();
    if (options.length > 0) {
      for (const o of options) o.selected = (o.getAttribute("value") ?? o.textContent) === String(v);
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
   * focus makes this element the document's active element.
   */
  focus(options) {
    this.focusOptions.push(options);
    const doc = Object.getOwnPropertyDescriptor(Node.prototype, "ownerDocument").get.call(this);
    if (doc !== null) doc.activeElement = this;
  }

  /**
   * typeInto stands for the user typing: the value and cursor change without
   * a property write, then an input event fires. end, when given, selects
   * from cursor to end.
   */
  typeInto(value, cursor, end = cursor) {
    this.#dirtyValue = true;
    this.#value = value;
    this.#selectionStart = cursor;
    this.#selectionEnd = end;
    return this.dispatch("input");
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

export class Fragment extends Node {
  constructor() {
    super(11);
  }
}

/**
 * Template stands for a template element; its content is in an inert
 * document sharing the page's fragments and token. innerHTML does not parse:
 * it calls the build a test set in fragments for the HTML, or fails.
 */
export class Template extends Element {
  #content = new Fragment();
  #document;

  get content() {
    return this.#content;
  }

  constructor(document) {
    super("template");
    this.#document = Object.assign(new Document(), { fragments: document.fragments, markerToken: document.markerToken });
    setHome(this.#content, this.#document);
  }

  set innerHTML(html) {
    const build = this.#document.fragments.get(html);
    if (!build) throw new Error(`fake template: no fragment for ${JSON.stringify(html)}`);
    this.#content = append(new Fragment(), [build()]);
    setHome(this.#content, this.#document);
    // A test page in token form gets its shard content in token form too.
    if (this.#document.markerToken) withToken(this.#content, this.#document.markerToken);
  }
}

export class Document extends Node {
  fragments = new Map(); // HTML text -> function returning its nodes
  #ready = "complete";
  #title = "";
  #view = null;
  #active = null;
  #visibility = "visible";

  constructor() {
    super(9);
  }

  get visibilityState() {
    return this.#visibility;
  }

  set visibilityState(state) {
    this.#visibility = state;
  }

  get readyState() {
    return this.#ready;
  }

  set readyState(state) {
    this.#ready = state;
  }

  get title() {
    return this.#title;
  }

  set title(title) {
    this.#title = title;
  }

  get defaultView() {
    return this.#view;
  }

  set defaultView(view) {
    this.#view = view;
  }

  /**
   * The focused element; tests set it.
   */
  get activeElement() {
    return this.#active;
  }

  set activeElement(el) {
    this.#active = el;
  }

  /**
   * The document's own address; a base element does not change it.
   */
  get URL() {
    return this.#view?.location.href ?? "about:blank";
  }

  /**
   * The base URL: the first base element's href, wherever it is, resolved
   * against the document's address; that address without one.
   */
  get baseURI() {
    const own = Object.getOwnPropertyDescriptor(Document.prototype, "URL").get.call(this);
    const base = Node.prototype.querySelector.call(this, "base[href]");
    return base === null ? own : (URL.parse(base.getAttribute("href"), own)?.href ?? own);
  }

  getElementById(id) {
    return Node.prototype.querySelector.call(this, `[id=${id}]`);
  }

  get documentElement() {
    return this.childNodes.find((n) => n.nodeType === 1) ?? null;
  }

  get head() {
    return this.documentElement?.childNodes.find((n) => n.localName === "head") ?? null;
  }

  get body() {
    return this.documentElement?.childNodes.find((n) => n.localName === "body") ?? null;
  }

  /**
   * adoptNode takes node out of its document, as browsers do.
   */
  adoptNode(node) {
    node.parentNode?.removeChild(node);
    return node;
  }

  createTreeWalker(root, whatToShow) {
    return new TreeWalker(root, whatToShow);
  }

  createTextNode(data) {
    return new Text(data);
  }

  createElement(tagName) {
    return tagName === "template" ? new Template(this) : new Element(tagName);
  }
}

/**
 * Window stands for a document's window: an event target outside the tree,
 * with an address. withWindow gives doc a window and returns it.
 */
export class Window extends Node {
  location;

  constructor(href = "http://localhost/") {
    super(0);
    this.location = new URL(href);
  }
}

export const withWindow = (doc, href) => {
  const view = new Window(href);
  doc.defaultView = view;
  return view;
};
