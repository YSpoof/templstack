// Kept elements across a navigation in place (design of add-keep-navigation):
// the rule of keep.js, applied page-wide. An outermost element whose mark
// of the whole form was verified (Keep(), the token of its render) stays
// the same node when the destination has exactly one element with its key,
// also an outermost one of the same name whose mark of the whole form
// carries the destination's token, and the page on screen has exactly one
// too. The node moves to the destination element's place, which is dropped
// without ever being connected. A destination element with a list takes the
// listed attributes from the page on screen's element of the same key. A
// data-templstack-keep without the token is ignored on both sides.

import { call, get, hasAttribute, insertBefore, moveBefore, ownerDocument, parentNode, precedes, removeChild, set } from "./dom.js";
import { copyKept, isKept, keepAttribute, keepsWhole, keptNames, keyOf, noKeyText, sameName, unverifiedText, verifyKeep } from "./keep.js";

/**
 * keepReport returns the report of one navigation: in development mode it
 * says each reason once, with console.error; otherwise nothing.
 */
export const keepReport = (dev) => {
  const said = new Set();
  return (reason, message) => {
    if (!dev || said.has(reason)) return;
    said.add(reason);
    console.error(`templstack: ${message}`);
  };
};

/**
 * insideWhole reports whether el is a whole kept element or inside one,
 * below body.
 */
const insideWhole = (el, body) => {
  for (let node = el; node !== null && node !== body; node = parentNode(node)) if (keepsWhole(node)) return true;
  return false;
};

/**
 * elementsIn returns a function that finds the elements matching a selector
 * in document order: under body, or among the nodes of a page region
 * { start, end } and in their subtrees.
 */
const elementsIn = (body, region) => {
  if (region === null) return (selector) => [...call(body, "querySelectorAll", selector)];
  const { start, end } = region;
  return (selector) => [...call(parentNode(start), "querySelectorAll", selector)].filter((el) => precedes(start, el) && precedes(el, end));
};

/**
 * scan returns, by key, the elements find gives (elementsIn) whose mark
 * verified(el) accepts that no whole kept element below body holds and
 * whose key no other element find gives carries, marked or not. An empty
 * key names nothing.
 */
const scan = (find, body, report, verified) => {
  const seen = new Set();
  const repeated = new Set();
  for (const el of find("[id], [data-templstack-key]")) {
    const key = keyOf(el);
    if (seen.has(key)) repeated.add(key);
    seen.add(key);
  }
  const marked = new Map();
  for (const el of find(`[${keepAttribute}]`)) {
    if (insideWhole(parentNode(el), body) || !verified(el)) continue;
    const key = keyOf(el) ?? "";
    if (key === "") report("noKey", `${noKeyText} across the navigation`);
    else if (repeated.has(key)) report("repeated", `the key ${key} of an element with data-templstack-keep repeats in the page; nothing is kept for it across the navigation`);
    else marked.set(key, el);
  }
  return marked;
};

/**
 * keptAcross prepares a navigation from document to next, a parsed
 * destination whose render announced nextToken, before anything on screen
 * changes: it copies the kept attributes of the list form onto next's
 * elements and puts a placeholder comment in place of each destination
 * element a node of the page on screen will take. It returns those pairs,
 * for carryKept. The page on screen's marks count when they were verified
 * as it was bound; the destination's when they carry nextToken. With
 * region, { live, coming }, the page regions of both (region.js), only the
 * elements of the regions count: the layouts stay as they are.
 */
export const keptAcross = (document, next, nextToken, report, region = null) => {
  const pairs = [];
  const shown = get(document, "body");
  const coming = get(next, "body");
  for (const doc of [document, next]) {
    for (const el of [get(doc, "documentElement"), get(doc, "body")]) {
      if (el !== null && hasAttribute(el, keepAttribute)) report("onBody", "data-templstack-keep on the html or body element keeps nothing");
    }
  }
  if (shown === null || coming === null) return pairs;
  const here = scan(elementsIn(shown, region?.live ?? null), shown, report, isKept);
  const there = scan(elementsIn(coming, region?.coming ?? null), coming, report, (el) => verifyKeep(el, nextToken) || (report("unverified", unverifiedText), false));
  for (const [key, element] of there) {
    // The page on screen's element must be a verified kept element too, in
    // either form: the destination's list says what is copied.
    const old = here.get(key);
    if (old === undefined) continue;
    if (!sameName(old, element)) {
      if (keepsWhole(old) && keepsWhole(element)) report("otherName", `the element with data-templstack-keep and key ${key} is another element on the next page; it is not kept`);
      continue;
    }
    if (!keepsWhole(element)) {
      copyKept(old, element, keptNames(element, (name) => report("ignoredName", `data-templstack-keep lists ${name}, which it does not keep; it keeps class, hidden, open, aria-* and data-*`)));
      continue;
    }
    if (!keepsWhole(old)) continue; // a list on the page left
    const placeholder = call(next, "createComment", "");
    insertBefore(parentNode(element), placeholder, element);
    removeChild(parentNode(element), element);
    pairs.push({ kept: old, element, placeholder });
  }
  return pairs;
};

const framed = new WeakSet(); // documents with the frame report

/**
 * holdsFrame reports whether el is or holds an element whose document a
 * move without moveBefore reloads.
 */
const holdsFrame = (el) => ["iframe", "object", "embed"].includes(get(el, "localName")) || call(el, "querySelector", "iframe, object, embed") !== null;

/**
 * carry moves a pair's kept node to its placeholder and writes its own
 * scroll offsets back.
 */
const carry = ({ kept, placeholder }, report) => {
  const parent = parentNode(placeholder);
  const top = get(kept, "scrollTop");
  const left = get(kept, "scrollLeft");
  const moved = moveBefore(parent, kept, placeholder); // insertBefore where moveBefore fails
  removeChild(parent, placeholder);
  if (get(kept, "scrollTop") !== top) set(kept, "scrollTop", top);
  if (get(kept, "scrollLeft") !== left) set(kept, "scrollLeft", left);
  const doc = ownerDocument(kept);
  if (!moved && !framed.has(doc) && holdsFrame(kept)) {
    framed.add(doc);
    report("frame", `the kept element ${keyOf(kept)} holds a frame, which reloaded: this browser has no moveBefore`);
  }
};

/**
 * fallBack shows the destination's own element at a pair's placeholder, as
 * without keeping, or leaves the place empty when that throws too.
 */
const fallBack = ({ element, placeholder }) => {
  const parent = parentNode(placeholder);
  if (parent === null) return;
  try {
    insertBefore(parent, element, placeholder);
  } catch {
    // Not even the destination's element stands there.
  }
  removeChild(parent, placeholder);
};

/**
 * carryKept carries each pair's kept node into the new body, once it is in
 * the document beside the old one. A pair whose move fails (with
 * moveBefore, then insertBefore: not seen in a browser, where both nodes are
 * connected in one document) shows the destination's own element; the
 * others are carried all the same.
 */
export const carryKept = (pairs, report) => {
  for (const pair of pairs) {
    try {
      carry(pair, report);
    } catch {
      fallBack(pair);
    }
  }
};

/**
 * leaveKept takes focus from an element inside a kept element of document:
 * after a navigation focus starts anew, as when the body is replaced. With
 * region, { start, end }, the page region just shown, only from one inside
 * it: focus in the layouts kept on screen stays.
 */
export const leaveKept = (document, region = null) => {
  const active = get(document, "activeElement");
  const body = get(document, "body");
  if (active === null || active === body || !insideWhole(active, body)) return;
  if (region === null || (precedes(region.start, active) && precedes(active, region.end))) call(active, "blur");
};
