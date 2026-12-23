// More of the DOM for the fake of fakeDom.mjs, for the tests that need it:
// isConnected, an element's form, checkVisibility (false for an
// element out of the document, under the hidden attribute or in a closed
// details), and a record
// of the options each listener was added with; and for kept elements
// across a navigation (keepPage.js): scroll offsets that a removal resets,
// blur and createComment; the document's scrolling element; dialogs and
// popovers.
import { Comment, Element, Text, makeDocument } from "./fakeDom.mjs";

const NodeProto = Object.getPrototypeOf(Element.prototype);

Object.defineProperty(NodeProto, "isConnected", {
  configurable: true,
  get() {
    let root = this;
    while (root.parentNode) root = root.parentNode;
    return root.nodeType === 9;
  },
});

// form is the control's form: the one its form attribute names, by id in
// its document, else the nearest form around it.
Object.defineProperty(Element.prototype, "form", {
  configurable: true,
  get() {
    const id = this.getAttribute("form");
    if (id === null) return this.parentNode?.closest?.("form") ?? null;
    let root = this;
    while (root.parentNode) root = root.parentNode;
    return root.nodeType === 9 ? root.getElementById(id) : null;
  },
});

Element.prototype.checkVisibility = function checkVisibility() {
  if (!this.isConnected) return false;
  for (let el = this; el && el.nodeType === 1; el = el.parentNode) {
    if (el.hasAttribute("hidden")) return false;
    // A closed details renders its summary alone.
    const parent = el.parentNode;
    if (parent?.localName === "details" && !parent.hasAttribute("open") && el.localName !== "summary") return false;
  }
  return true;
};

/**
 * listenerOptions records, per node and event type, the options of each
 * addEventListener call.
 */
export const listenerOptions = new WeakMap();
const add = NodeProto.addEventListener;
NodeProto.addEventListener = function addEventListener(type, listener, options) {
  if (!listenerOptions.has(this)) listenerOptions.set(this, new Map());
  const byType = listenerOptions.get(this);
  byType.set(type, [...(byType.get(type) ?? []), options]);
  return add.call(this, type, listener, options);
};

// offsetWidth and offsetHeight read fakeSize, [width, height], set by a
// test; 0 without it.
for (const [name, at] of [["offsetWidth", 0], ["offsetHeight", 1]]) {
  Object.defineProperty(Element.prototype, name, {
    configurable: true,
    get() {
      return this.fakeSize?.[at] ?? 0;
    },
  });
}

/**
 * A document's visibilityState reads fakeVisibility, "visible" without it.
 */
const DocumentProto = Object.getPrototypeOf(makeDocument());
Object.defineProperty(DocumentProto, "visibilityState", {
  configurable: true,
  get() {
    return this.fakeVisibility ?? "visible";
  },
});

/**
 * textContent written replaces the children with one text node, as in
 * browsers.
 */
const textContent = Object.getOwnPropertyDescriptor(NodeProto, "textContent");
Object.defineProperty(NodeProto, "textContent", {
  configurable: true,
  get: textContent.get,
  set(value) {
    while (this.firstChild) this.removeChild(this.firstChild);
    if (value !== "") this.appendChild(new Text(String(value)));
  },
});

/**
 * scrollTop and scrollLeft live in offsets; a removal resets them, as the
 * element's box is gone, while moveBefore (no removal) keeps them.
 */
const offsets = new WeakMap();
for (const name of ["scrollTop", "scrollLeft"]) {
  Object.defineProperty(Element.prototype, name, {
    configurable: true,
    get() {
      return offsets.get(this)?.[name] ?? 0;
    },
    set(n) {
      offsets.set(this, { ...offsets.get(this), [name]: n });
    },
  });
}
// The scrolling element is the html element, as in standards mode; scrollTo
// sets an element's offsets, given as two numbers or as { left, top }, and
// records its arguments in scrolling.calls; with scrolling.refuseOptions it
// throws on the object, as an engine that does not know its behavior.
export const scrolling = { calls: [], refuseOptions: false };

/**
 * dictionary returns options as a browser reads a dictionary argument: a
 * member holding undefined is absent (Web IDL).
 */
export const dictionary = (options) =>
  typeof options === "object" && options !== null ? Object.fromEntries(Object.entries(options).filter(([, value]) => value !== undefined)) : options;
Object.defineProperty(DocumentProto, "scrollingElement", {
  configurable: true,
  get() {
    return this.documentElement;
  },
});
Element.prototype.scrollTo = function scrollTo(left, top) {
  scrolling.calls.push([...arguments].map(dictionary));
  if (scrolling.refuseOptions && typeof left === "object") throw new TypeError("scrollTo: behavior");
  const to = typeof left === "object" ? left : { left, top };
  Object.assign(this, { scrollLeft: to.left, scrollTop: to.top });
};
// A removal also closes the popovers it removes and makes its dialogs
// modal no more, open as they were, as the removing steps of browsers do.
const remove = NodeProto.removeChild;
NodeProto.removeChild = function removeChild(node) {
  offsets.delete(node);
  for (const el of [node, ...(node.querySelectorAll?.("dialog, [popover]") ?? [])]) {
    modal.delete(el);
    popoverOpen.delete(el);
  }
  return remove.call(this, node);
};

Element.prototype.blur = function blur() {
  const doc = this.ownerDocument;
  if (doc !== null && doc.activeElement === this) doc.activeElement = null;
};

DocumentProto.createComment = (data) => new Comment(data);

// disabled and readOnly reflect their attributes, as a control's do; a
// details element has neither.
for (const [name, attribute] of [["disabled", "disabled"], ["readOnly", "readonly"]]) {
  Object.defineProperty(Element.prototype, name, {
    configurable: true,
    get() {
      return ["input", "select", "textarea", "button"].includes(this.localName) ? this.hasAttribute(attribute) : undefined;
    },
  });
}

// files are the files chosen in a file input (chooseFiles); validity tells
// a field that shows text its type does not take (showUnread), as a number
// field with "1e" does, whose value is "" then.
const chosen = new WeakMap();
const unread = new WeakSet();
export const chooseFiles = (el, files) => chosen.set(el, files);
export const showUnread = (el, on = true) => (on ? unread.add(el) : unread.delete(el));
Object.defineProperty(Element.prototype, "files", { configurable: true, get() { return this.localName === "input" && this.getAttribute("type") === "file" ? (chosen.get(this) ?? []) : null; } });
Object.defineProperty(Element.prototype, "validity", { configurable: true, get() { return { badInput: unread.has(this) }; } });

// isContentEditable is that of the attribute's element; cloneNode of a
// select gives one of its markup, as in browsers (an input's clone would
// take its live value: the fake has none).
Object.defineProperty(Element.prototype, "isContentEditable", { configurable: true, get() { return this.closest("[contenteditable]") !== null; } });
Element.prototype.cloneNode = function cloneNode(deep) {
  if (this.localName !== "select" && this.localName !== "option" && this.localName !== "optgroup") throw new Error(`fake cloneNode of ${this.localName}`);
  const copy = new Element(this.localName);
  for (const { name, value } of this.attributes) copy.setAttribute(name, value);
  if (deep) for (const child of this.childNodes) copy.appendChild(child.nodeType === 1 ? child.cloneNode(true) : new Text(child.data));
  copy.fromAttributes();
  return copy;
};

/**
 * Dialogs and popovers. showModal, show and close set and remove the open
 * attribute, showModal the state :modal matches; showPopover and
 * hidePopover the state :popover-open matches. Removing open ends :modal. As in browsers, showModal
 * throws on an open dialog or one out of the document, show on a modal
 * one, and showPopover without the popover attribute or out of the
 * document.
 */
const modal = new WeakSet();
const popoverOpen = new WeakSet();
const refuse = (name, why) => {
  throw new DOMException(why, name);
};
const removeAttribute = Element.prototype.removeAttribute;
Element.prototype.removeAttribute = function (name) {
  if (name === "open") modal.delete(this);
  return removeAttribute.call(this, name);
};
Element.prototype.showModal = function showModal() {
  if (this.hasAttribute("open") || !this.isConnected) refuse("InvalidStateError", "showModal");
  this.setAttribute("open", "");
  modal.add(this);
};
Element.prototype.show = function show() {
  if (modal.has(this)) refuse("InvalidStateError", "show");
  this.setAttribute("open", "");
};
Element.prototype.close = function close() {
  this.removeAttribute("open");
  modal.delete(this);
};
Element.prototype.showPopover = function showPopover() {
  if (!this.hasAttribute("popover")) refuse("NotSupportedError", "showPopover");
  if (!this.isConnected) refuse("InvalidStateError", "showPopover");
  popoverOpen.add(this);
};
Element.prototype.hidePopover = function hidePopover() {
  popoverOpen.delete(this);
};

/**
 * matches understands three selectors alone: :disabled, a control with the
 * attribute, or one inside a fieldset that has it (the legend's exception
 * is left out); :modal and :popover-open.
 */
const states = new Map([
  [
    ":disabled",
    (el) => {
      if (el.disabled === true) return true;
      for (let node = el.parentNode; node !== null && node !== undefined; node = node.parentNode) {
        if (node.localName === "fieldset" && node.hasAttribute("disabled")) return el.disabled !== undefined;
      }
      return false;
    },
  ],
  [":modal", (el) => modal.has(el)],
  [":popover-open", (el) => popoverOpen.has(el)],
]);
Element.prototype.matches = function matches(selector) {
  if (!states.has(selector)) throw new Error(`fake matches: ${selector}`);
  return states.get(selector)(this);
};
