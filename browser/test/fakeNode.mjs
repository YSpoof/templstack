// The nodes of the fake DOM (fakeDom.mjs): what every node has, and the text,
// comment and fragment nodes. Elements are fakeElement.mjs's, the document
// and its window fakeDom.mjs's.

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
export let setHome;

/**
 * alone holds the document of trees h() builds outside one, made by make
 * when first asked for: fakeDom.mjs, which has the document's class, sets it.
 */
export const alone = { document: null, make: null };

export class Node {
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
    return node.#home ?? (alone.document ??= alone.make());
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
    list.push({ listener, once, capture: captures(options) });
    this.#listeners.set(type, list);
  }

  /** removeEventListener takes off a listener added with the same capture, as browsers do. */
  removeEventListener(type, listener, options) {
    const list = this.#listeners.get(type) ?? [];
    this.#listeners.set(
      type,
      list.filter((l) => l.listener !== listener || l.capture !== captures(options)),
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

  /**
   * dispatchAsUser fires an event of type at this node as a user agent
   * fires its own (a change, a click): it bubbles through the ancestors, and
   * the microtasks one listener queued run before the next listener does
   * (the microtask checkpoint after each callback); timers do not. It
   * resolves with the event once every listener ran.
   */
  async dispatchAsUser(type, fields = {}) {
    let stopped = false;
    const event = { type, target: this, bubbles: true, ...fields, stopPropagation: () => (stopped = true), preventDefault: () => {} };
    for (let node = this; node !== null && !stopped; node = node.#parent) {
      const list = node.#listeners.get(type) ?? [];
      node.#listeners.set(type, list.filter((l) => !l.once));
      event.currentTarget = node;
      for (const { listener } of list) {
        listener(event);
        await checkpoint();
      }
    }
    return event;
  }
}

/** captures reads the capture flag of a listener's options, an object or the flag itself. */
const captures = (options) => options === true || options?.capture === true;

/**
 * checkpoint resolves once the microtasks queued before it, and those they
 * queue, have run, as a user agent's microtask checkpoint; no timer runs
 * meanwhile.
 */
const checkpoint = async () => {
  for (let i = 0; i < 100; i++) await null;
};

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

export class Fragment extends Node {
  constructor() {
    super(11);
  }
}
