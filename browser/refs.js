// Element references (add-refs): data-ts-ref="TOKEN ID" names an element, and
// a capture of type r decodes to an object whose methods call one DOM method
// on the element of the identity when the method runs: the one the
// decoding render bound, while it is in the page, for a handler that goes
// on after a render (handler-runs-to-its-end); nothing once the page was
// left. Nothing else of the element is reachable from a handler. rx.ElementByID (add-element-by-id)
// gives the same methods on the element of an id, as $.byID(id).

import { call, get, has, localName, ownerDocument } from "./dom.js";
// Cycles: bind.js imports bindRef, and expr.js exports byID while bind.js
// imports expr.js. Safe, as each module uses the others' exports only when
// called, never while the modules load.
import { readDev } from "./bind.js";

/**
 * scrollToChild scrolls el, and only el, so that its element child number i
 * (a BigInt) stands where block says in el's client area, on both axes:
 * "start" (the default), "center", "end", or "nearest", as little as needed
 * to show it. In a right-to-left element (its computed direction) the
 * horizontal start is the right edge. It measures both boxes and adds the
 * difference to el's scroll position, which works whatever way el scrolls,
 * with el's own scrollTo, so no ancestor moves. behavior is "smooth" with
 * Smooth, else absent: el's CSS scroll-behavior decides. An index out of
 * range, or a child that is not rendered (no box), does nothing.
 */
const scrollToChild = (el, i, block = "start", behavior) => {
  const children = get(el, "children");
  const index = Number(i);
  if (index < 0 || index >= children.length || call(children[index], "getClientRects").length === 0) return;
  const box = call(el, "getBoundingClientRect");
  const child = call(children[index], "getBoundingClientRect");
  const left = box.left + get(el, "clientLeft");
  const top = box.top + get(el, "clientTop");
  const right = left + get(el, "clientWidth");
  // The window's own member, as a global object's operations are.
  const rtl = get(ownerDocument(el), "defaultView").getComputedStyle(el).direction === "rtl";
  // Right to left, the axis is mirrored, so that start is the right edge.
  const dx = rtl ? -shift(block, -child.right, -child.left, -right, -left) : shift(block, child.left, child.right, left, right);
  const dy = shift(block, child.top, child.bottom, top, top + get(el, "clientHeight"));
  const to = { left: get(el, "scrollLeft") + dx, top: get(el, "scrollTop") + dy };
  // A behavior of undefined is absent (Web IDL): CSS scroll-behavior decides.
  call(el, "scrollTo", { ...to, behavior: motion(el, behavior) });
};

/**
 * shift returns how far to scroll along one axis so that the child, from
 * start to end, stands where block says in the area from areaStart to
 * areaEnd.
 */
const shift = (block, start, end, areaStart, areaEnd) => {
  switch (block) {
    case "center":
      return (start + end - areaStart - areaEnd) / 2;
    case "end":
      return end - areaEnd;
    case "nearest":
      // A child that covers the area on both sides is shown as well as it
      // can be.
      if (start < areaStart && end > areaEnd) return 0;
      if (start < areaStart) return start - areaStart;
      if (end > areaEnd) return end - areaEnd;
      return 0;
  }
  return start - areaStart;
};

/**
 * motion returns behavior, "smooth" for Smooth, unless the visitor prefers
 * reduced motion: then undefined, as without Smooth, so CSS scroll-behavior
 * decides. The media query of el's window is read when the call runs, so a
 * change of the setting counts at once. A window without matchMedia, or
 * whose matchMedia throws, keeps Smooth.
 */
const motion = (el, behavior) => {
  if (behavior !== "smooth") return behavior;
  try {
    // The window's own member, as a global object's operations are.
    const reduced = get(ownerDocument(el), "defaultView").matchMedia("(prefers-reduced-motion: reduce)").matches === true;
    return reduced ? undefined : behavior;
  } catch {
    return behavior;
  }
};

/**
 * scrollIntoView scrolls el into view with block, the alignment of its
 * options, "nearest" without one, and behavior "smooth" with Smooth, unless
 * the visitor prefers reduced motion; otherwise CSS scroll-behavior decides.
 */
const scrollIntoView = (el, block = "nearest", behavior) => call(el, "scrollIntoView", { block, inline: "nearest", behavior: motion(el, behavior) });

/**
 * finders holds, per object methodsOf returned, the function that finds its
 * element, so that a method can take another ref (ShowPopoverAt's anchor)
 * without the handler ever holding an element.
 */
const finders = new WeakMap();

/**
 * showPopoverAt shows el, a popover, with the element of anchor, a ref's
 * object, as its source: the browser then anchors the popover to it for CSS
 * (position-anchor) and puts it after the anchor in the focus order. An
 * anchor without an element in the page shows it unanchored. A browser
 * without the option ignores it (Web IDL drops an argument a method does not
 * declare), and one that refuses the source with a TypeError (no
 * HTMLElement) gets the plain call.
 */
const showPopoverAt = (el, anchor) => {
  const source = finders.get(anchor)?.() ?? null;
  if (source === null || get(source, "isConnected") !== true) return call(el, "showPopover");
  try {
    return call(el, "showPopover", { source });
  } catch (error) {
    if (!(error instanceof TypeError)) throw error;
    return call(el, "showPopover");
  }
};

/**
 * textOf returns what ui.CopyTextOf copies of the element of ref, a ref's
 * object: the value of an input or a textarea, else its text without the
 * white space around it, which the template's indentation adds; null
 * without an element in the page. It is the one read of a ref's element,
 * made for the clipboard only (device.js copyText).
 */
export const textOf = (ref) => {
  const el = finders.get(ref)?.() ?? null;
  if (el === null || get(el, "isConnected") !== true) return null;
  const name = localName(el);
  if (name === "input" || name === "textarea") return get(el, "value");
  return get(el, "textContent").trim();
};

/**
 * focusable reports whether node may take the focus now: rendered (no
 * hidden attribute, display: none or content-visibility: hidden on it or an
 * ancestor, so not in a closed <details>), visibility not hidden, not
 * disabled (a control, or one inside a disabled fieldset) and not inside an
 * inert element. Whether it is focusable at all is the browser's answer to
 * focus(): see focusMatch.
 */
const focusable = (node) =>
  call(node, "checkVisibility", { visibilityProperty: true }) === true && !call(node, "matches", ":disabled") && call(node, "closest", "[inert]") === null;

/**
 * focusMatch focuses the first element below el, in document order, that
 * matches selector and takes the focus when it runs, the last with last:
 * each match that passes focusable gets focus(), and the walk stops at the
 * first one that became its document's active element (a plain <li> without
 * tabindex ignores focus(), so the next match is tried). None does nothing.
 * A selector the browser cannot parse throws.
 */
const focusMatch = (el, selector, last) => {
  const found = Array.from(call(el, "querySelectorAll", selector));
  for (const node of last ? found.reverse() : found) {
    if (!focusable(node)) continue;
    call(node, "focus");
    if (get(ownerDocument(node), "activeElement") === node) return;
  }
};

/**
 * methods are the methods a ref offers: a DOM method with its constant
 * arguments, or a function of the element and the method's arguments.
 */
const methods = {
  focus: [],
  focusFirst: (el, selector) => focusMatch(el, selector, false),
  focusLast: (el, selector) => focusMatch(el, selector, true),
  blur: [],
  select: [],
  scrollIntoView,
  click: [],
  showModal: [],
  show: [],
  close: [],
  showPopover: [],
  showPopoverAt,
  hidePopover: [],
  reset: [],
  requestSubmit: [],
  requestFullscreen: [],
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
    // popover attribute, showModal on an open dialog, requestFullscreen
    // without a user activation, which rejects its promise. It then does
    // nothing, and the handler goes on.
    const failed = (error) => say(name, `${name} failed: ${error?.name ?? error}`);
    try {
      const result = typeof how === "function" ? how(el, ...args) : call(el, name, ...how);
      if (typeof result?.then === "function") result.then(undefined, failed);
    } catch (error) {
      failed(error);
    }
  };
  const ref = Object.fromEntries(Object.entries(methods).map(([name, how]) => [name, run(name, how)]));
  finders.set(ref, find);
  return ref;
};

/**
 * registries holds, per page, the element each ref identity names, as
 * { el }. A page is known by its signals map, which its shards share,
 * as ref identities are numbered with the signals'.
 */
const registries = new WeakMap();
const registry = (page) => {
  if (!registries.has(page)) registries.set(page, { refs: new Map(), logged: new Set(), made: 0 });
  return registries.get(page);
};

/**
 * refIdentity keys the identity of a ref on the object decodeRef returns,
 * for the builder to write it in data-ts-ref (blockRender.js refAttr).
 */
export const refIdentity = Symbol("ref identity");

/**
 * browserRefId returns a new identity, "bN", for a ref a render in the
 * browser makes that no server render named (a row the browser adds): one
 * counter per page, a form no server identity has, which bind.js accepts
 * for data-ts-ref only.
 */
export const browserRefId = (ctx) => `b${registry(ctx.signals).made++}`;

/**
 * bound holds, per owner, the element its render bound for each ref
 * identity, kept after the owner's release: a handler of that render still
 * running (handler-runs-to-its-end) reaches its own element while it is in
 * the page, never another one the identity names now (identities follow
 * render order). It goes with the owner, once nothing holds the owner.
 */
const bound = new WeakMap();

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
  if (!bound.has(ctx.owner)) bound.set(ctx.owner, new Map());
  bound.get(ctx.owner).set(key, el);
  ctx.owner.onDispose(() => {
    if (refs.get(key) === entry) refs.delete(key);
  });
};

/**
 * decodeRef returns the object translated code calls for the ref id, a
 * valid identity, a browser's ("bN", browserRefId) or null. A ref whose element is gone does nothing, silently.
 * The element is the one ctx's render bound (ctx.refOwner, else ctx.owner:
 * bind.js), or, for an identity that render did not bind, the one the
 * identity names when a method runs; none once ctx's page was left.
 */
export const decodeRef = (id, ctx) => {
  if (id === null) throw new Error("malformed element reference");
  const key = String(id);
  const { refs, logged } = registry(ctx.signals);
  const say = reporter({ logged, dev: ctx.dev }, `ref ${key}`);
  const render = ctx.refOwner ?? ctx.owner;
  // Nothing of a page left: an element it carried into the next page
  // (data-templstack-keep) is still in the document.
  const find = () => (ctx.page.disposed ? null : (bound.get(render)?.get(key) ?? refs.get(key)?.el));
  const ref = methodsOf(find, () => {}, say);
  ref[refIdentity] = id;
  return ref;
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
