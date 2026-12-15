// More of the DOM for the fake of fakeDom.mjs, which is near its size
// limit: isConnected, an element's form, checkVisibility (false for an
// element out of the document or under the hidden attribute), and a record
// of the options each listener was added with; and for kept elements
// across a navigation (keepPage.js): scroll offsets that a removal resets,
// blur and createComment.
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
  for (let el = this; el && el.nodeType === 1; el = el.parentNode) if (el.hasAttribute("hidden")) return false;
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
const remove = NodeProto.removeChild;
NodeProto.removeChild = function removeChild(node) {
  offsets.delete(node);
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

// matches understands :disabled alone: a control with the attribute, or one
// inside a fieldset that has it (the legend's exception is left out).
Element.prototype.matches = function matches(selector) {
  if (selector !== ":disabled") throw new Error(`fake matches: ${selector}`);
  if (this.disabled === true) return true;
  for (let node = this.parentNode; node !== null && node !== undefined; node = node.parentNode) {
    if (node.localName === "fieldset" && node.hasAttribute("disabled")) return this.disabled !== undefined;
  }
  return false;
};
