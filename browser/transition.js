// View transitions (design of add-view-transitions): the runtime starts
// document.startViewTransition around a swap the page opted in to, with
// data-templstack-transition; CSS names and animates. aroundSwap is the one
// wrapper, whoever fills the swap: a shard's update here, a navigation's
// swap in the navigation half. A navigation's swap, in a transition or not,
// is also marked on html (markNavigation).

import { call, elementNode, firstChild, get, getAttribute, has, localName, nextSibling, nodeType, parentNode, removeAttribute, setAttribute } from "./dom.js";
import { keepsWhole } from "./keep.js";

const transitionAttribute = "data-templstack-transition";
// fragmentNode is the nodeType of a shadow root (a DocumentFragment).
const fragmentNode = 11;

/**
 * transitionTypes are the types a transition carries, which CSS selects with
 * :active-view-transition-type() (browser/testdata/protocol.json): a
 * navigation's forward or back, with same beside it when it shows the page
 * of the path already shown, and a shard's shard.
 */
export const transitionTypes = ["forward", "back", "same", "shard"];

/**
 * navigationAttribute marks the html element for a navigation's swap, for
 * CSS that needs no view transition: its value is the types the transition
 * would carry, space separated (docs/transitions.md).
 */
export const navigationAttribute = "data-templstack-navigation";

/**
 * frameWait (ms) removes the mark where no frame comes: a hidden tab,
 * headless Chrome under a virtual time budget.
 */
const frameWait = 200;

/** marks counts the marks written: only the newest one is removed. */
let marks = 0;

/**
 * markNavigation marks document's html element with types, before the swap
 * changes a node. The function it returns, called after the swap, removes the
 * mark once finished (the view transition's, when the swap ran in one)
 * settled, else after the swap's first rendered frame: two animation frames
 * later, or after frameWait. A newer mark stays.
 */
export const markNavigation = (document, types) => {
  const html = get(document, "documentElement");
  const mine = ++marks;
  setAttribute(html, navigationAttribute, types);
  const remove = () => {
    if (mine !== marks) return;
    // The new content is styled with the mark, also when no frame did it.
    void html.offsetWidth;
    removeAttribute(html, navigationAttribute);
  };
  return (finished) => {
    if (finished !== undefined) {
      finished.then(remove, remove);
      return;
    }
    const view = get(document, "defaultView");
    const timer = setTimeout(remove, frameWait);
    view.requestAnimationFrame?.(() =>
      view.requestAnimationFrame(() => {
        clearTimeout(timer);
        remove();
      }),
    );
  };
};

/**
 * optedIn reports whether element and its ancestors ask for a transition:
 * any value of the attribute but "off" (any case) turns it on, "off" on any
 * of them wins. For a shard's update (shard true) the html element cannot
 * turn it on: a page-wide setting does not animate every shard; its "off"
 * still counts. The rule's cases: browser/testdata/transitions.json.
 * The value "paths" (any case) is "off" for a navigation within the path on
 * screen (same) and a value as any other for the rest: stilled in CSS, such
 * a transition would still have the browser capture both states, a moment
 * in which the page takes no pointer.
 * With root, the html element, which a navigation gives: the walk goes on
 * from a shadow root to its host, as a link's other attributes are read
 * (prefetch.js closestAcross); and an element no longer in the document (a
 * link its own handler took away with the menu it stood in), which has no
 * html element above it, leaves the decision to root after its own marks and
 * those left above it, as a navigation without a link does.
 */
export const optedIn = (element, { shard = false, root = null, same = false } = {}) => {
  let on = false;
  let top = null;
  const above = (el) => {
    const up = parentNode(el);
    return root !== null && up !== null && nodeType(up) === fragmentNode && has(up, "host") ? get(up, "host") : up;
  };
  for (let el = element; el !== null && nodeType(el) === elementNode; el = above(el)) {
    top = el;
    const value = getAttribute(el, transitionAttribute);
    if (value === null) continue;
    const word = value.trim().toLowerCase();
    if (word === "off" || (same && word === "paths")) return false;
    if (!shard || localName(el) !== "html") on = true;
  }
  if (root === null || top === root) return on;
  return optedIn(root, { shard, same }) || (on && getAttribute(root, transitionAttribute) === null);
};

/**
 * canAnimate reports whether document may run a view transition now: the
 * browser has the API, the visitor does not prefer reduced motion, the
 * document is shown.
 */
export const canAnimate = (document) => {
  if (!has(document, "startViewTransition") || get(document, "visibilityState") === "hidden") return false;
  const view = get(document, "defaultView");
  return view?.matchMedia?.("(prefers-reduced-motion: reduce)").matches !== true;
};

/**
 * keptCount numbers the temporary names of kept elements in a document.
 */
let keptCount = 0;

/**
 * nameKept gives each element of kept that has no view-transition-name of
 * its own a temporary one, so it is captured on its own and not cross-faded
 * with the page; it returns the function that removes them. A temporary
 * name still in place (the previous transition, still animating) is the
 * runtime's own: it is replaced, and its remover then leaves the new one.
 */
const nameKept = (kept) => {
  const named = [];
  for (const el of kept) {
    const style = get(el, "style");
    const view = get(get(el, "ownerDocument"), "defaultView");
    const own = view?.getComputedStyle?.(el).viewTransitionName;
    const ours = call(style, "getPropertyValue", "view-transition-name").startsWith("templstack-keep-");
    if (!ours && own !== undefined && own !== "" && own !== "none") continue;
    const name = `templstack-keep-${++keptCount}`;
    call(style, "setProperty", "view-transition-name", name);
    named.push([style, name]);
  }
  return () => {
    for (const [style, name] of named) {
      if (call(style, "getPropertyValue", "view-transition-name") === name) call(style, "removeProperty", "view-transition-name");
    }
  };
};

/**
 * aroundSwap runs swap, inside a view transition of type (and, with same,
 * of the type same too) when the element
 * decidedBy (and its ancestors, decision 1 of the design) asked for one and
 * the document can animate; unless skip. kept lists the whole kept elements
 * that take part, named for the transition. Without a transition the swap
 * runs at once and nothing is returned (its error is thrown): the callers
 * go on in the order they had before view transitions. In one, swap gets the
 * transition's finished promise and it returns
 * a promise that settles when the swap ran: resolved, or rejected with its
 * error. A newer transition skips the running one's animation; its swap
 * still runs. A browser that refuses the transition gets the swap at once,
 * as without one; one that does not call the update in time (no frame
 * rendered: see updateWait) gets the swap without the transition. The swap
 * runs once, whoever calls it.
 */
export const aroundSwap = (document, swap, { type, same = false, decidedBy, kept = [], skip = false }) => {
  const root = type === "shard" ? null : get(document, "documentElement");
  if (skip || decidedBy === null || !optedIn(decidedBy, { shard: type === "shard", root, same }) || !canAnimate(document)) {
    swap();
    return undefined;
  }
  const unname = nameKept(kept);
  const done = Promise.withResolvers();
  let ran = false;
  let timer;
  const once = (finished) => {
    if (ran) return;
    ran = true;
    clearTimeout(timer);
    try {
      swap(finished);
      done.resolve();
    } catch (error) {
      done.reject(error);
      throw error;
    }
  };
  const transition = startTransition(document, () => once(transition.finished), same ? [type, "same"] : [type]);
  if (transition === null) {
    unname();
    swap();
    return undefined;
  }
  transition.finished.then(unname, unname);
  // The swap's outcome reaches the caller through done; a skipped
  // transition's ready rejects by design.
  transition.ready.catch(() => {});
  transition.updateCallbackDone.catch(() => {});
  timer = setTimeout(() => abandon(transition, once, unname, () => ran), updateWait);
  return done.promise;
};

/**
 * updateWait (ms) bounds the wait for the browser to call a transition's
 * update, which it does once it captured the old page, at a rendering
 * opportunity: long against a frame, short for a visitor. Where none comes
 * (headless Chrome under a virtual time budget renders no frame; a
 * minimised or throttled window may not for long) the transition is
 * abandoned. skipWait (ms) is how long a skipped transition may still take
 * to call it.
 */
const updateWait = 500;
const skipWait = 100;

/**
 * abandon skips transition, which by the standard ("skip the view
 * transition" before the update callback was called schedules it) makes the
 * browser call the update without animating; if it still has not (ran())
 * skipWait later, the swap runs directly and the temporary names go.
 */
const abandon = (transition, once, unname, ran) => {
  try {
    transition.skipTransition();
  } catch {
    // Not a standard transition object: the fallback below shows the page.
  }
  setTimeout(() => {
    if (ran()) return;
    unname();
    try {
      once();
    } catch {
      // once rejected the promise the caller awaits with the error.
    }
  }, skipWait);
};

/**
 * startTransition starts a view transition of types around swap, or returns
 * null when the browser refuses one.
 */
const startTransition = (document, swap, types) => {
  try {
    return call(document, "startViewTransition", { update: swap, types });
  } catch {
    // A browser without types takes the update function alone.
  }
  try {
    return call(document, "startViewTransition", swap);
  } catch {
    return null;
  }
};

/**
 * wholeKept returns the outermost whole kept elements between the comments
 * start and end: those a shard's update leaves as they are.
 */
export const wholeKept = (start, end) => {
  const found = [];
  const visit = (node) => {
    for (let n = node; n !== null && n !== end; n = nextSibling(n)) {
      if (nodeType(n) !== elementNode) continue;
      if (keepsWhole(n)) found.push(n);
      else visit(firstChild(n));
    }
  };
  visit(nextSibling(start));
  return found;
};

/**
 * shown holds, per shard instance (its start comment), the content of the
 * last answer it received, its token removed: an answer equal to it changes
 * nothing worth animating.
 */
const shown = new WeakMap();

/**
 * shownContent is html, an answer whose markers carry token, as shown keeps
 * it: without its signal table, which the server writes at its end and which
 * changes nothing shown (shard state no marker reads may advance on every
 * render), and without its token.
 */
const shownContent = (html, token) => {
  if (token === null) return html;
  const table = html.lastIndexOf(`<!--ts= ${token} `);
  return (table < 0 ? html : html.slice(0, table)).replaceAll(token, "");
};

/**
 * sameAsShown reports whether html, an answer whose markers carry token,
 * equals the last answer the shard opened by start received: it changes
 * nothing worth animating or holding (shardHold.js).
 */
export const sameAsShown = (start, html, token) => shown.get(start) === shownContent(html, token);

/**
 * shardSwap runs swap, the update of the shard between start and end to
 * html, an answer whose markers carry token, around a view transition of
 * type shard when an element around it opted in and the answer differs from
 * the last one; the first update always counts as a change (a deferred
 * part's fallback turning into its content). swap returns false when it
 * changed nothing (superseded); the answer counts as shown once it ran. It
 * returns what aroundSwap does: a promise in a transition, nothing without
 * one.
 */
export const shardSwap = (start, end, html, token, swap) => {
  const content = shownContent(html, token);
  const same = shown.get(start) === content;
  const run = () => {
    if (swap() !== false) shown.set(start, content);
  };
  const document = get(start, "ownerDocument");
  return aroundSwap(document, run, { type: "shard", decidedBy: parentNode(start), kept: same ? [] : wholeKept(start, end), skip: same });
};
