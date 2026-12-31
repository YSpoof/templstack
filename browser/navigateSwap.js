// Swapping the page on screen for a destination parsed by a navigation in
// place (navigatePage.js): the head region, the html element's attributes
// and the body, or the page region alone (region.js).

import { attributeList, call, commentNode, elementNode, firstChild, get, insertBefore, localName, nextSibling, nodeType, parentNode, precedes, removeChild, getAttribute, hasAttribute, removeAttribute, set, setAttribute } from "./dom.js";
import { restoreFocus, selectionOf } from "./shardRequest.js";
import { carryKept, keptAcross } from "./keepPage.js";
import { busyAttribute } from "./busy.js";
import { navigationAttribute } from "./transition.js";
import { regionMarker, wellPlaced } from "./region.js";
import { pageTable } from "./signalTable.js";

/**
 * pendingAttribute marks the link being followed in place at once, and the
 * html element once a navigation in place has lasted pendingDelay ms
 * (navigatePending.js), so a fast one does not flash.
 */
export const pendingAttribute = "data-templstack-pending";

/**
 * copiesAttribute reports whether a navigation copies the html element's
 * attribute name from the new page. data-templstack,
 * data-templstack-pending, data-templstack-busy, data-templstack-live,
 * data-templstack-session and data-templstack-navigation are the runtime's own marks and stay. data-templstack-stored is copied,
 * and so removed, on purpose: runtime.js sets it again once the new page is
 * bound, in the same task. Bindings on the html element are not supported: the element stays
 * across navigations, so its markers (data-ts-...) are neither copied nor
 * removed. Inline event handlers (on...) are not copied either: writing one
 * is a Trusted Types sink; a page whose handlers differ loads as a document
 * (parsePage.js).
 */
export const copiesAttribute = (name) => name !== "data-templstack" && name !== pendingAttribute && name !== busyAttribute && name !== navigationAttribute && name !== "data-templstack-live" && name !== "data-templstack-session" && !name.startsWith("data-ts-") && !name.startsWith("on");

/**
 * headMarker is the kind of the comments around the head region the server
 * writes (ui/pagehead.go): <!--ts^ TOKEN-->, the page's title and
 * descriptive metadata, <!--/ts^ TOKEN-->. browser/testdata/protocol.json
 * holds it for both sides.
 */
export const headMarker = "ts^";

/**
 * headMarkers returns the comments of the head region's kind among the
 * direct children of head, in order: the region's start and end, and
 * between them the separator of a frame document (viewHead.js).
 */
export const headMarkers = (head) => {
  const markers = [];
  for (let node = firstChild(head); node !== null; node = nextSibling(node)) {
    if (nodeType(node) === commentNode && (node.data.startsWith(headMarker) || node.data.startsWith(`/${headMarker}`))) markers.push(node);
  }
  return markers;
};

/**
 * headRegion returns the markers of the head region of doc, or null when it
 * has none that is well formed: exactly one start and one end marker among
 * the head's direct children, in that order, both carrying token. A region
 * the parser moved out of the head (the head ended early), a doubled or
 * forged one, or a page without a token has none.
 */
export const headRegion = (doc, token) => {
  const head = get(doc, "head");
  if (head === null || token === null) return null;
  const markers = headMarkers(head);
  const [start, end] = markers;
  if (markers.length !== 2 || start.data !== `${headMarker} ${token}` || end.data !== `/${headMarker} ${token}`) return null;
  return { start, end };
};

/**
 * adoptBefore moves the nodes from coming.start to coming.end, adopted by
 * document, into parent before its child before.
 */
const adoptBefore = (document, parent, coming, before) => {
  const nodes = [coming.start];
  while (nodes.at(-1) !== coming.end) nodes.push(nextSibling(nodes.at(-1)));
  for (const node of nodes) insertBefore(parent, call(document, "adoptNode", node), before);
};

/** removeRange removes parent's children from start to end. */
const removeRange = (parent, { start, end }) => {
  for (let node = start; node !== end; ) {
    const following = nextSibling(node);
    removeChild(parent, node);
    node = following;
  }
  removeChild(parent, end);
};

/**
 * swapHead replaces the head region of document, markers included, with
 * next's, adopted, when both are well formed (headRegion; shownToken is the
 * token of the page on screen, nextToken the one next announced): the title
 * then follows from the region. Otherwise it copies the title. Nothing else
 * in the head changes, also what scripts added to it.
 */
const swapHead = (document, next, shownToken, nextToken) => {
  const live = headRegion(document, shownToken);
  const coming = headRegion(next, nextToken);
  if (live === null || coming === null) {
    set(document, "title", get(next, "title"));
    return;
  }
  const head = parentNode(live.start);
  adoptBefore(document, head, coming, live.start);
  removeRange(head, live);
};

/**
 * copyHtml gives the html element of document the attributes of next's
 * that copiesAttribute names, writing only those that differ.
 */
const copyHtml = (document, next) => {
  const html = get(document, "documentElement");
  const nextHtml = get(next, "documentElement");
  for (const { name } of attributeList(html)) {
    if (copiesAttribute(name) && !hasAttribute(nextHtml, name)) removeAttribute(html, name);
  }
  for (const { name, value } of attributeList(nextHtml)) {
    if (copiesAttribute(name) && getAttribute(html, name) !== value) setAttribute(html, name, value);
  }
};

/**
 * swapPage shows the page next, a parsed document, in document: the head
 * region or else the title (swapHead), the html element's attributes and the
 * body. The body element itself is replaced, so listeners and bindings on
 * the old one go with it. Returns the new body. Kept elements (keepPage.js)
 * move into the new body while both are in the document; report is told
 * what keeping refuses.
 */
export const swapPage = (document, next, shownToken = null, nextToken = null, report = () => {}, pairs = keptAcross(document, next, nextToken, report)) => {
  swapHead(document, next, shownToken, nextToken);
  copyHtml(document, next);
  const old = get(document, "body");
  const body = call(document, "adoptNode", get(next, "body"));
  // Before the old body: while kept nodes move (custom element callbacks run
  // inside the move), document.body and getElementById find the new one.
  insertBefore(parentNode(old), body, old);
  try {
    carryKept(pairs, report);
  } finally {
    removeChild(parentNode(old), old);
  }
  return body;
};

/**
 * pageRegion returns the comments of the page region of doc, { start, end },
 * or null when it has none that is well formed: exactly one start and one
 * end comment of token in its body, siblings, the start first, where any
 * content stays (wellPlaced). Comments without the token count for
 * nothing.
 */
export const pageRegion = (doc, token) => {
  const body = get(doc, "body");
  if (body === null || token === null) return null;
  const starts = [];
  const ends = [];
  const walker = call(doc, "createTreeWalker", body, 0x80); // NodeFilter.SHOW_COMMENT
  for (let node = walker.lastChild(); node !== null; node = walker.previousSibling()) {
    if (node.data === `${regionMarker} ${token} page`) starts.push(node);
    else if (node.data === `/${regionMarker} ${token}`) ends.push(node);
  }
  if (starts.length !== 1 || ends.length !== 1 || parentNode(starts[0]) !== parentNode(ends[0]) || !wellPlaced(starts[0])) return null;
  for (let node = nextSibling(starts[0]); node !== null; node = nextSibling(node)) {
    if (node === ends[0]) return { start: starts[0], end: ends[0] };
  }
  return null;
};

const shadowTemplate = "template[shadowrootmode]";

/**
 * declaresShadow reports whether one of nodes declares a shadow root
 * (<template shadowrootmode>), itself or below it. Only a document's own
 * parser attaches one: DOMParser, which parses a fetched page, and the
 * template a view's render is parsed in (shardRequest.js) leave the
 * template as one, its content never shown.
 */
export const declaresShadow = (nodes) =>
  nodes.some((node) => nodeType(node) === elementNode && ((localName(node) === "template" && hasAttribute(node, "shadowrootmode")) || call(node, "querySelector", shadowTemplate) !== null));

/**
 * placeable returns region, the region swap of the parsed page (null for a
 * body swap), unless what the navigation would place of it declares a
 * shadow root (declaresShadow), in its body or in the page region when that
 * alone is placed: then it throws, and the page loads as a document. One in
 * layouts that stay on screen was attached when their document loaded. only
 * exempts a page whose load shows the browser's render and no other (an
 * ssr=false page): nothing differs from it, and a load would render it the
 * same way.
 */
export const placeable = ({ next, url }, region, only = false) => {
  const nodes = [];
  for (let node = region?.coming.start ?? get(next, "body"); node !== null; node = region === null || node === region.coming.end ? null : nextSibling(node)) nodes.push(node);
  if (!only && declaresShadow(nodes)) throw new Error(`${url} declares a shadow root, which only a document load attaches`);
  return region;
};

/**
 * swapRegion shows the page region of next, coming, in place of the region
 * on screen, live (both { start, end }), with the head region or title and
 * the html element's attributes as swapPage does; the layouts around it
 * stay. Kept elements of the region (keptAcross with the regions) move into
 * the new one. Returns the new region's comments and the signal table of
 * next, which its markers resolve their references in (signalTable.js),
 * with the region's resource stamp (navigatePage.js regionSwap).
 */
export const swapRegion = (document, next, { live, coming, stamp, visitor }, shownToken, nextToken, report, pairs) => {
  swapHead(document, next, shownToken, nextToken);
  copyHtml(document, next);
  const parent = parentNode(live.start);
  adoptBefore(document, parent, coming, live.start);
  try {
    carryKept(pairs, report);
  } finally {
    removeRange(parent, live);
  }
  return { start: coming.start, end: coming.end, next, signalTable: pageTable(get(next, "body"), nextToken), stamp, visitor };
};

/**
 * focusOutside returns the focused element of document with its selection
 * when it is in the layouts, outside the page region { start, end } about
 * to be replaced; null when the focus is on the body or in the region.
 */
export const focusOutside = (document, { start, end }) => {
  const el = get(document, "activeElement");
  if (el === null || el === get(document, "body") || (precedes(start, el) && precedes(el, end))) return null;
  return { el, selection: selectionOf(el) };
};

/**
 * refocusKept gives kept, what focusOutside noted (null for nothing), the
 * focus and its selection back, when it lost them and is still on the page
 * (restoreFocus).
 */
export const refocusKept = (document, kept) => restoreFocus(kept === null ? null : { doc: document, ...kept });
