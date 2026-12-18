// The page region's scroll containers: the elements around the region that
// scroll it, as a layout's <main class="overflow-y-auto">{ children... }</main>
// does. A page swap keeps them, with the old page's position; they scroll as
// the window does (navigatePage.js scrollRegion): to the top on a
// navigation forward, not at all with data-templstack-noscroll or on a
// refresh of the page, and back to where they were when the entry was left
// on back and forward. A layout's scrollers beside the region keep theirs.

import { elementNode, get, localName, nodeType, parentNode, set } from "./dom.js";
import { regionOf } from "./region.js";

/**
 * scrolling are the computed overflow values of an element that scrolls.
 */
const scrolling = new Set(["auto", "scroll", "overlay"]);

/**
 * maxEntries bounds the entries whose positions are kept, oldest dropped
 * first.
 */
const maxEntries = 50;

/**
 * scrollersOf returns the elements around the region on screen in
 * document, from its parent up to, not including, body and html (the
 * window's), whose computed overflow scrolls: [{ el, x, y }], x and y
 * whether it scrolls that way. Each one's computed style is read once.
 */
const scrollersOf = (document) => {
  const region = regionOf(document);
  const view = get(document, "defaultView");
  const found = [];
  for (let el = region === null ? null : parentNode(region.start); el !== null && nodeType(el) === elementNode; el = parentNode(el)) {
    const name = localName(el);
    if (name === "body" || name === "html") break;
    const style = view.getComputedStyle(el);
    const x = scrolling.has(style.getPropertyValue("overflow-x"));
    const y = scrolling.has(style.getPropertyValue("overflow-y"));
    if (x || y) found.push({ el, x, y });
  }
  return found;
};

/**
 * createRegionScroll returns the scroll of the region's scrollers of
 * document: leave(key, frame, region) notes their positions before a swap
 * for the history entry key it leaves (null: none), of the frame digest
 * frame, and holds them for the show of a page swap (region true);
 * show(key, frame, restore) scrolls them after that swap, for the entry
 * key now shown of frame: back where they were when it was left (restore,
 * by back or forward; the same frame), else to the top. Neither holds an
 * element after the swap.
 */
export const createRegionScroll = (document) => {
  const saved = new Map(); // entry key -> { frame, at: [[left, top], ...] }
  let shown = [];
  return {
    leave(key, frame, region) {
      const found = scrollersOf(document);
      shown = region ? found : [];
      if (key === null) return;
      saved.delete(key); // re-inserted as the newest
      saved.set(key, { frame, at: found.map(({ el }) => [get(el, "scrollLeft"), get(el, "scrollTop")]) });
      if (saved.size > maxEntries) saved.delete(saved.keys().next().value);
    },
    show(key, frame, restore) {
      const kept = restore ? saved.get(key) : undefined;
      const at = kept?.frame === frame && kept.at.length === shown.length ? kept.at : [];
      shown.forEach(({ el, x, y }, i) => {
        const [left, top] = at[i] ?? [0, 0];
        if (x && get(el, "scrollLeft") !== left) set(el, "scrollLeft", left);
        if (y && get(el, "scrollTop") !== top) set(el, "scrollTop", top);
      });
      shown = [];
    },
  };
};
