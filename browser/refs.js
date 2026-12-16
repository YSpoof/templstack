// Element references (add-refs): data-ts-ref="TOKEN ID" names an element, and
// a capture of type r decodes to an object whose methods call one DOM method
// on the element the identity names when the method runs. Nothing else of
// the element is reachable from a handler. rx.ElementByID (add-element-by-id)
// gives the same methods on the element of an id, as $.byID(id).

import { call, get, has, localName, ownerDocument } from "./dom.js";
// Cycles: bind.js imports bindRef, and expr.js exports byID while bind.js
// imports expr.js. Safe, as each module uses the others' exports only when
// called, never while the modules load.
import { readDev } from "./bind.js";

/**
 * scrollToChild scrolls el, and only el, so that its element child number i
 * (a BigInt) starts where el's client area starts: left edges meet, right
 * edges in a right-to-left element (its computed direction), and top edges.
 * It measures both boxes and adds the difference to el's scroll position,
 * which works whatever way el scrolls. scrollTo gets no behavior: el's CSS
 * scroll-behavior decides. An index out of range, or a child that is not
 * rendered (no box), does nothing.
 */
const scrollToChild = (el, i) => {
  const children = get(el, "children");
  const index = Number(i);
  if (index < 0 || index >= children.length || call(children[index], "getClientRects").length === 0) return;
  const box = call(el, "getBoundingClientRect");
  const child = call(children[index], "getBoundingClientRect");
  const left = box.left + get(el, "clientLeft");
  // The window's own member, as a global object's operations are.
  const rtl = get(ownerDocument(el), "defaultView").getComputedStyle(el).direction === "rtl";
  const dx = rtl ? child.right - (left + get(el, "clientWidth")) : child.left - left;
  const dy = child.top - (box.top + get(el, "clientTop"));
  call(el, "scrollTo", { left: get(el, "scrollLeft") + dx, top: get(el, "scrollTop") + dy });
};

/**
 * methods are the methods a ref offers: a DOM method with its constant
 * arguments, or a function of the element and the method's arguments.
 * scrollIntoView scrolls as little as needed.
 */
const methods = {
  focus: [],
  blur: [],
  select: [],
  scrollIntoView: [{ block: "nearest", inline: "nearest" }],
  click: [],
  showModal: [],
  show: [],
  close: [],
  showPopover: [],
  hidePopover: [],
  reset: [],
  requestSubmit: [],
  scrollToChild,
};

/**
 * reporter returns say(name, message), which logs message about the element
 * that what names once per method name, in development mode only; logged
 * holds the keys said so far.
 */
const reporter = ({ logged, dev }, what) => (name, message) => {
  const key = `${what} ${name}`;
  if (!dev || logged.has(key)) return;
  logged.add(key);
  console.error(`templstack: ${what}: ${message}`);
};

/**
 * methodsOf returns the object translated code calls: each method looks its
 * element up with find when it runs and acts on it. With no element, or one
 * not in the page, it calls missing(name) instead.
 */
const methodsOf = (find, missing, say) => {
  const run = (name, how) => (...args) => {
    const el = find();
    if ((el ?? null) === null || get(el, "isConnected") !== true) {
      missing(name);
      return;
    }
    if (typeof how !== "function" && !has(el, name)) {
      say(name, `<${localName(el)}> has no method ${name}`);
      return;
    }
    // A method may refuse the element's state: showPopover without the
    // popover attribute, showModal on an open dialog. It then does nothing,
    // and the handler goes on.
    try {
      if (typeof how === "function") how(el, ...args);
      else call(el, name, ...how);
    } catch (error) {
      say(name, `${name} failed: ${error?.name ?? error}`);
    }
  };
  return Object.fromEntries(Object.entries(methods).map(([name, how]) => [name, run(name, how)]));
};

/**
 * registries holds, per page, the element each ref identity names, as
 * { el }. A page is known by its signals map, which its shards share,
 * as ref identities are numbered with the signals'.
 */
const registries = new WeakMap();
const registry = (page) => {
  if (!registries.has(page)) registries.set(page, { refs: new Map(), logged: new Set() });
  return registries.get(page);
};

/**
 * bindRef makes the ref id name el while ctx's owner lives. The latest
 * binding wins: a shard rendered again binds its new content before the old
 * content's owner is disposed, and disposing removes only its own entry.
 */
export const bindRef = (el, id, ctx) => {
  const { refs } = registry(ctx.signals);
  const key = String(id);
  const entry = { el };
  refs.set(key, entry);
  ctx.owner.onDispose(() => {
    if (refs.get(key) === entry) refs.delete(key);
  });
};

/**
 * decodeRef returns the object translated code calls for the ref id, a
 * valid identity or null. A ref whose element is gone does nothing, silently.
 */
export const decodeRef = (id, ctx) => {
  if (id === null) throw new Error("malformed element reference");
  const key = String(id);
  const { refs, logged } = registry(ctx.signals);
  const say = reporter({ logged, dev: ctx.dev }, `ref ${key}`);
  return methodsOf(() => refs.get(key)?.el, () => {}, say);
};

/**
 * documents holds, per document, what development mode has said about ids
 * and whether the page announces development mode, read once.
 */
const documents = new WeakMap();
const documentState = (doc) => {
  if (!documents.has(doc)) documents.set(doc, { logged: new Set(), dev: readDev(doc) !== null });
  return documents.get(doc);
};

/**
 * byID returns the object translated code calls for rx.ElementByID(id), an id
 * the generator checked: each method looks the element up with
 * getElementById when it runs, so the first in document order. The document
 * is the global one: the runtime keeps one per tab, as navigation adopts a
 * new page's body into it (navigatePage.js). With no such element,
 * development mode says so once per id and method.
 */
export const byID = (id) => {
  const doc = globalThis.document;
  const say = reporter(documentState(doc), `id ${JSON.stringify(id)}`);
  return methodsOf(
    () => call(doc, "getElementById", id),
    (name) => say(name, `no element in the page has this id; ${name} did nothing`),
    say,
  );
};
