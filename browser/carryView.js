// What a refresh of the page keeps of the view (add-refresh-page,
// refresh-keeps-open-dialogs): the open dialogs and popovers, the focus and
// its selection, by id, and the scroll position of the page. The values of
// bound controls are carry.js's; the refresh itself is navigateRefresh.js's.

import { call, elementNode, get, getAttribute, has, hasAttribute, localName, nodeType, parentNode } from "./dom.js";
import { selectionOf } from "./shardRequest.js";

/**
 * noteFocus returns the id and the selection of the focused element of
 * document, or null when it has no id.
 */
const noteFocus = (document) => {
  const el = get(document, "activeElement");
  const id = el === null ? null : getAttribute(el, "id");
  return id ? { id, selection: selectionOf(el) } : null;
};

/**
 * refocus focuses the element with the id note names and sets its
 * selection, also when it has the focus already: showModal (reopen) focuses
 * the dialog's first field itself, caret at the end.
 */
const refocus = (document, note) => {
  const el = note === null ? null : call(document, "getElementById", note.id);
  if (el === null) return;
  try {
    call(el, "focus", { preventScroll: true });
    if (note.selection !== null) call(el, "setSelectionRange", ...note.selection);
  } catch {
    // Refused: the page stays as it is.
  }
};

/**
 * matches is el.matches(selector), false where the browser does not know
 * the selector.
 */
const matches = (el, selector) => {
  try {
    return call(el, "matches", selector);
  } catch {
    return false;
  }
};

/**
 * opening returns the method that opens el again the way it is open: the
 * popover's showPopover, a dialog's showModal or show; null when it is
 * neither shown nor open.
 */
const opening = (el) => {
  if (matches(el, ":popover-open")) return "showPopover";
  if (localName(el) !== "dialog" || !hasAttribute(el, "open")) return null;
  return matches(el, ":modal") ? "showModal" : "show";
};

/**
 * idCounts returns id -> how many elements of document have it.
 */
const idCounts = (document) => {
  const counts = new Map();
  for (const el of call(document, "querySelectorAll", "[id]")) {
    const id = getAttribute(el, "id");
    counts.set(id, (counts.get(id) ?? 0) + 1);
  }
  return counts;
};

/**
 * noteOpen returns the open dialogs and the shown popovers of document
 * whose id no other element has, as { id, tag, method, el } (opening), in
 * document order: the order of the top layer cannot be read.
 */
const noteOpen = (document) => {
  const counts = idCounts(document);
  const noted = [];
  for (const el of call(document, "querySelectorAll", "dialog, [popover]")) {
    const id = getAttribute(el, "id");
    const method = opening(el);
    if (id && counts.get(id) === 1 && method !== null) noted.push({ id, tag: localName(el), method, el });
  }
  return noted;
};

/**
 * rendered reports whether el would be rendered once open: its parent is,
 * and it is no content of a closed details. Under a hidden element or in a
 * closed details a modal dialog would make the page inert with nothing on
 * screen. Without checkVisibility, the parent is taken as rendered.
 */
const rendered = (el) => {
  const parent = parentNode(el);
  if (nodeType(parent) !== elementNode) return true;
  if (localName(parent) === "details" && !hasAttribute(parent, "open") && localName(el) !== "summary") return false;
  return !has(parent, "checkVisibility") || call(parent, "checkVisibility") === true;
};

/**
 * reopen opens each element noteOpen noted again on the page of document:
 * the one with its id, when no other element has it, of the same tag,
 * rendered, not hidden by the new render (its state was reset: open, it
 * would sit in the top layer with nothing on screen, and no effect runs to
 * close it), and not open already (the new page's code opened it). A kept
 * modal dialog that a browser without moveBefore moved is open but modal no
 * more: it is opened modal again. A refusal (the popover attribute gone)
 * leaves it closed.
 */
const reopen = (document, noted) => {
  if (noted.length === 0) return;
  const counts = idCounts(document);
  for (const { id, tag, method, el: old } of noted) {
    const el = counts.get(id) === 1 ? call(document, "getElementById", id) : null;
    if (el === null || localName(el) !== tag || !rendered(el) || hasAttribute(el, "hidden")) continue;
    if (el === old && method === "showModal" && opening(el) === "show") call(el, "removeAttribute", "open"); // fires no close
    if (opening(el) !== null) continue;
    try {
      call(el, method);
    } catch {
      // Refused: the element stays closed.
    }
  }
};

/**
 * noteScroll returns the scroll position of the scrolling element of
 * document, [left, top], or null when it has none.
 */
const noteScroll = (document) => {
  const el = get(document, "scrollingElement");
  return el ? [get(el, "scrollLeft"), get(el, "scrollTop")] : null;
};

/**
 * rescroll puts the scrolling element of document back where noteScroll
 * found it, when it moved. Chrome moves it during the swap: removing the
 * old body blurs its focused element while the new body is already above
 * it, and a blur listener that reads the layout lets scroll anchoring shift
 * the scroll by the new body's height.
 */
const rescroll = (document, note) => {
  const el = get(document, "scrollingElement");
  if (note === null || !el) return;
  const [left, top] = note;
  if (get(el, "scrollLeft") === left && get(el, "scrollTop") === top) return;
  try {
    call(el, "scrollTo", { left, top, behavior: "instant" }); // not animated by a smooth scroll-behavior
  } catch {
    call(el, "scrollTo", left, top); // an engine that refuses "instant"
  }
};

/**
 * noteView returns what restoreView puts back on the page of document after
 * the swap: { focus, scroll, open }; scroll null without scroll (a
 * navigation that changes a render key: regionState.js).
 */
export const noteView = (document, scroll = true) => ({ focus: noteFocus(document), scroll: scroll ? noteScroll(document) : null, open: noteOpen(document) });

/**
 * restoreView puts back on the page of document what noteView noted: the
 * open dialogs and popovers first, since showModal moves the focus, then the
 * focus, then the scroll.
 */
export const restoreView = (document, note) => {
  reopen(document, note.open);
  refocus(document, note.focus);
  rescroll(document, note.scroll);
};
