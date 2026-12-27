// Reaching the DOM through its prototypes.
//
// Markup can shadow the DOM members of the nodes the runtime touches. A
// form's controls are reachable as properties of the form, so
// <input name="nextSibling"> makes form.nextSibling that input, also from
// elsewhere with form="id"; the document's named elements override its
// members, so <img name="querySelector"> replaces document.querySelector.
// Such markup can come from data the application shows. So every member of
// a node that may come from page content is taken here from the node's
// prototype chain (Node.prototype, Element.prototype, Document.prototype,
// EventTarget.prototype and the classes between), which markup cannot reach:
// the shadowing properties live on the node itself. The exception is the
// value, checked and open of the form controls that bindings follow:
// model.js and bind.js read and write them directly on the control
// (el.value, el.checked, el.open), not through the prototype.

/** The node types the runtime tells apart, and the namespace of HTML elements. */
export const elementNode = 1;
export const textNode = 3;
export const commentNode = 8;
export const htmlNamespace = "http://www.w3.org/1999/xhtml";

const cache = new WeakMap(); // prototype -> name -> property descriptor

/**
 * lookup returns the descriptor of name on node's prototype chain, starting
 * above the node itself, or undefined.
 */
const lookup = (node, name) => {
  let found;
  for (let proto = Object.getPrototypeOf(node); proto !== null && found === undefined; proto = Object.getPrototypeOf(proto)) {
    found = Object.getOwnPropertyDescriptor(proto, name);
  }
  return found;
};

/**
 * member returns lookup's descriptor, cached, and throws when there is none.
 */
const member = (node, name) => {
  const first = Object.getPrototypeOf(node);
  let byName = cache.get(first);
  if (byName === undefined) cache.set(first, (byName = new Map()));
  if (!byName.has(name)) {
    const found = lookup(node, name);
    if (found === undefined) throw new Error(`no DOM member ${name}`);
    byName.set(name, found);
  }
  return byName.get(name);
};

/**
 * get reads a property, set writes one, call calls a method.
 */
export const get = (node, name) => member(node, name).get.call(node);
export const set = (node, name, value) => member(node, name).set.call(node, value);
export const call = (node, name, ...args) => member(node, name).value.apply(node, args);

/**
 * has reports whether node's prototypes have name, for members that only
 * some elements have (value, checked).
 */
export const has = (node, name) => {
  try {
    member(node, name);
    return true;
  } catch {
    return false;
  }
};

/**
 * The members the walk reads for every node. Each lives on one prototype
 * that every node it is read on shares: Node.prototype, or Element.prototype
 * for those read on elements only. So the getter or method is looked up
 * once, above the first node it is read on, and called on every other: no
 * lookup per read, and markup still cannot shadow it. It is the native
 * member, also on a custom element whose class defines its own. The nodes
 * of a document DOMParser made have this window's prototypes; a getter of
 * one window accepts the nodes of another (an iframe's) too.
 */
const onceGetter = (name) => {
  let getter = null;
  return (node) => (getter ??= member(node, name).get).call(node);
};
const onceMethod = (name) => {
  let method = null;
  return (node, arg) => (method ??= member(node, name).value).call(node, arg);
};
export const firstChild = onceGetter("firstChild");
export const nextSibling = onceGetter("nextSibling");
export const parentNode = onceGetter("parentNode");
export const nodeType = onceGetter("nodeType");
export const ownerDocument = onceGetter("ownerDocument");
export const localName = onceGetter("localName");
export const shadowRoot = onceGetter("shadowRoot"); // null for a closed one
export const getAttribute = onceMethod("getAttribute");
export const hasAttribute = onceMethod("hasAttribute");
export const getAttributeNames = onceMethod("getAttributeNames");

/**
 * attributeList returns an element's attributes as { name, value,
 * namespaceURI, localName }, a copy, because a binding may change the list.
 * An attribute of SVG or MathML may have a namespace (xlink:href). An
 * attribute's own members are read directly: no markup can shadow them.
 */
export const attributeList = (el) => Array.from(get(el, "attributes"), (a) => ({ name: a.name, value: a.value, namespaceURI: a.namespaceURI, localName: a.localName }));
export const getAttributeNS = (el, namespace, name) => call(el, "getAttributeNS", namespace, name);
export const setAttributeNS = (el, namespace, name, value) => call(el, "setAttributeNS", namespace, name, value);
export const removeAttributeNS = (el, namespace, name) => call(el, "removeAttributeNS", namespace, name);
export const setAttribute = (el, name, value) => call(el, "setAttribute", name, value);
export const removeAttribute = (el, name) => call(el, "removeAttribute", name);

/** formOf returns the form of the field el, or null: an element without one, or one that is no field. */
export const formOf = (el) => (has(el, "form") ? get(el, "form") : null);

export const insertBefore = (parent, node, ref) => call(parent, "insertBefore", node, ref);
export const removeChild = (parent, node) => call(parent, "removeChild", node);

/**
 * repaintControls works around a Chrome defect (no report found): the native
 * controls of an audio or video element moved with moveBefore stay blank
 * until clicked. Removing and setting the controls attribute again in the
 * same task repaints them, for node and the media elements inside it.
 * Playback goes on and no media event fires; a MutationObserver sees two
 * attribute records per element. These lines can go once browsers repaint
 * by themselves.
 */
const repaintControls = (node) => {
  if (nodeType(node) !== elementNode) return;
  const media = Array.from(call(node, "querySelectorAll", "audio[controls], video[controls]"));
  if (["audio", "video"].includes(localName(node)) && hasAttribute(node, "controls")) media.push(node);
  for (const el of media) {
    const value = getAttribute(el, "controls");
    removeAttribute(el, "controls");
    setAttribute(el, "controls", value);
  }
};

/**
 * moveBefore moves node, a child of parent's tree, before ref keeping its
 * state (focus, selection, scroll, a loaded iframe), where the browser has
 * moveBefore; elsewhere it inserts, which loses that state. Looked up on
 * every call, not cached: a test removes it to be a browser without it.
 * Returns whether the state was kept: false when it inserted, also after a
 * moveBefore that threw.
 */
export const moveBefore = (parent, node, ref) => {
  const move = lookup(parent, "moveBefore")?.value;
  if (typeof move === "function") {
    try {
      move.call(parent, node, ref);
      repaintControls(node);
      return true;
    } catch {
      // Inserting below does what can be done.
    }
  }
  const outer = moving;
  moving = true;
  try {
    insertBefore(parent, node, ref);
  } finally {
    moving = outer;
  }
  return false;
};
let moving = false;

/**
 * isMoving reports whether moveBefore is inserting. A focused field in the
 * node loses the focus and may tell change and blur then, though the visitor
 * did not leave it.
 */
export const isMoving = () => moving;

export const listen = (target, type, listener, options) => call(target, "addEventListener", type, listener, options);
/** unlisten undoes listen: options with the same capture, or the listener stays. */
export const unlisten = (target, type, listener, options) => call(target, "removeEventListener", type, listener, options);

const listenAll = (target, types, run, options) => {
  for (const type of types) listen(target, type, run, options);
  return () => types.forEach((type) => unlisten(target, type, run, options));
};

/**
 * watch adds run, bookkeeping of the runtime's own, for the events of types
 * on document, and returns the function that removes it. It listens on the
 * window, whose capture phase comes before the document's: a listener of the
 * page on the document that stops an event hides it from nothing here. A
 * document without a window is listened to itself. What a script dispatches on
 * the window itself, which is on no element, is not heard. add adds the
 * listener and returns what removes it (waitingWrites.js watchOwned).
 */
export const watch = (document, types, run, options = {}, add = listenAll) => {
  const view = get(document, "defaultView");
  const target = has(view, "addEventListener") ? view : document;
  return add(target, types, (event) => event.target !== view && run(event), { ...options, capture: true });
};

/**
 * pathOf returns the composed path of event, or none where the event has
 * no composedPath.
 */
export const pathOf = (event) => (typeof event.composedPath === "function" ? event.composedPath() : []);

/**
 * startOf returns the node event started on, also inside an open shadow
 * tree, whose host stands as its target.
 */
export const startOf = (event) => pathOf(event)[0] ?? event.target;

/**
 * parseUrl returns text resolved against base as a URL, or null when it is
 * not one. URL.parse would do, but older browsers lack it.
 */
export const parseUrl = (text, base) => {
  try {
    return new URL(text, base);
  } catch {
    return null;
  }
};

/**
 * isHtmlNoscript reports whether el is a noscript element of HTML. In SVG
 * and MathML an element of that name is an ordinary one, whose children are
 * shown.
 */
export const isHtmlNoscript = (el) => localName(el) === "noscript" && get(el, "namespaceURI") === htmlNamespace;

/**
 * precedes reports whether node a comes before node b in document order.
 */
export const precedes = (a, b) => (call(a, "compareDocumentPosition", b) & 4) !== 0; // DOCUMENT_POSITION_FOLLOWING
