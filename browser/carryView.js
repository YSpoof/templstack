// What a refresh of the page keeps of the view (add-refresh-page,
// refresh-keeps-open-dialogs): the open dialogs and popovers, the focus and
// its selection, by id, and the scroll position of the page. The values of
// bound controls are carry.js's; the refresh itself is navigateRefresh.js's,
// as is the render after a write of a render key, which finds the focused
// field without an id too (placeOf).

import { attributeList, call, elementNode, get, getAttribute, has, hasAttribute, localName, nodeType, parentNode, precedes, set } from "./dom.js";
import { edited, holds } from "./entered.js";
import { bindingOf } from "./model.js";
import { sameValue, settled, untracked } from "./reactive.js";
import { selectionOf } from "./shardRequest.js";
import { stateSignals } from "./urlState.js";
import { signalInfo } from "./wire.js";

/**
 * inPart reports whether node is in part of its document: a range
 * { start, end } (a page region), or the body for null.
 */
export const inPart = (part, node) => part === null || (precedes(part.start, node) && precedes(node, part.end));

/**
 * noteFocus returns { el, find, selection, number } of the focused element
 * of document: find finds the element that stands for it on the page shown
 * next, by its id; null without one. typed is a render after a write of a
 * render key: the visitor may be typing in it, so placeOf finds it, and
 * number holds what a number field shows, { raw, value }, value its
 * signal's: "1.0" and an emptied field are no change of it.
 */
const noteFocus = (document, typed) => {
  const el = get(document, "activeElement");
  if (el === null) return null;
  const id = getAttribute(el, "id");
  const byId = id ? () => call(document, "getElementById", id) : null;
  const find = typed ? placeOf(document, el) : byId;
  if (find === null) return null;
  const binding = typed ? bindingOf(el) : undefined;
  return { el, find, selection: selectionOf(el), typed, number: binding?.kind === "number" ? { raw: get(el, "value"), value: valueOf(binding) } : null };
};

/**
 * shownBy returns what puts back what the unbound field el shows after a
 * render that a field's write asked for, { find, name, value }: el has the
 * focus or wrote the key (writing), as a search box whose on.Input handler
 * sets it, and can be found again; null for any other.
 */
export const shownBy = (document, el, writing) => {
  const field = ["input", "select", "textarea"].includes(localName(el)) && bindingOf(el) === undefined;
  const name = field && (el === get(document, "activeElement") || writing.has(el)) ? holds(el) : null;
  const find = name === null ? null : placeOf(document, el);
  return find === null ? null : { find, name, value: get(el, name) };
};

/** valueOf returns the value of a two-way binding now. */
const valueOf = ({ root, pick }) => pick(untracked(() => settled(root)));

/**
 * placeOf returns what finds the element that stands for el on the page on
 * screen when it is called, or in the page given: by its id; else, for a
 * field, by what it is bound to, a key of URL state, which is one signal a
 * page, or a signal of one identity (on the page on screen alone); else by
 * its name in its form; else by the handlers its template gives it. Each
 * only where el is the one of its kind so, then as now; null when none
 * tells it.
 */
export const placeOf = (document, el) => {
  const id = getAttribute(el, "id");
  const byId = (page = document) => call(page, "getElementById", id);
  if (id && byId() === el) return byId;
  const kind = kindOf(el);
  const only = (same) => {
    const find = (page = document) => {
      const found = [...call(page, "querySelectorAll", localName(el))].filter((field) => kindOf(field) === kind && same(field));
      return found.length === 1 ? found[0] : null;
    };
    return find() === el ? find : null;
  };
  const bound = bindingOf(el);
  const name = getAttribute(el, "name");
  const form = formOf(el);
  const marks = marksOf(el);
  return (
    (bound === undefined ? null : only(boundAs(document, bound))) ??
    (name ? only((field) => getAttribute(field, "name") === name && formOf(field) === form) : null) ??
    (marks === "" ? null : only((field) => marksOf(field) === marks))
  );
};

/** marksOf names the markers of el, whose names hold their expressions' references: its place in its template. */
const marksOf = (el) => attributeList(el).map(({ name }) => name).filter((name) => name.startsWith("data-ts-")).sort().join();

/** boundAs returns what reports whether a field is bound, when it is called, to what bound is. */
const boundAs = (document, bound) => {
  const key = [...stateSignals(document, "q")].find(([, e]) => e.signal === bound.root)?.[0];
  const identity = signalInfo.get(bound.root).id;
  return (field) => {
    const now = bindingOf(field);
    if (now === undefined || now.id !== bound.id) return false;
    return key === undefined ? signalInfo.get(now.root).id === identity : now.root === stateSignals(document, "q").get(key)?.signal;
  };
};

/** formOf names the form of a field by what its author wrote on it, "" for none. */
const formOf = (el) => {
  const form = has(el, "form") ? get(el, "form") : null;
  return form === null ? "" : JSON.stringify(["id", "name", "action", "data-ts-form"].map((name) => getAttribute(form, name)));
};

/** kindOf tells the fields of one name or signal apart: the type, and a radio button's value. */
const kindOf = (el) => {
  const type = getAttribute(el, "type")?.toLowerCase();
  return type === "radio" ? `radio ${getAttribute(el, "value")}` : type;
};

/**
 * caretless are the types of input that take typed text and tell no
 * selection.
 */
const caretless = new Set(["number", "email"]);

/**
 * refocus focuses the element note finds and sets its selection, also when
 * it has the focus already: showModal (reopen) focuses the dialog's first
 * field itself, caret at the end. After a write (note.typed) a number field
 * shows what it showed, when its signal has the value it had; and a new
 * field that tells no selection gets its caret at the end, where writing
 * the value puts it: a fresh one has it at the start, and what is typed
 * next would go there.
 */
const refocus = (document, note) => {
  const el = note === null ? null : note.find();
  if (el === null) return;
  try {
    call(el, "focus", { preventScroll: true });
    if (note.typed) reshow(el, note);
    if (note.selection !== null) call(el, "setSelectionRange", ...note.selection);
  } catch {
    // Refused: the page stays as it is.
  }
};

const reshow = (el, { el: was, number }) => {
  const now = bindingOf(el);
  const same = number !== null && now?.kind === "number" && sameValue(valueOf(now), number.value);
  const value = same ? number.raw : get(el, "value");
  if (value === get(el, "value") && (el === was || localName(el) !== "input" || !caretless.has(getAttribute(el, "type")?.toLowerCase()))) return;
  set(el, "value", "");
  set(el, "value", value);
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
 * navigation that changes a render key: regionState.js). writing holds the
 * fields that wrote a render key, for the render after it (noteFocus);
 * entered: what the unbound fields among them and the focused one show is
 * put back too (shownBy).
 */
export const noteView = (document, { scroll = true, writing = null, entered = false } = {}) => ({ focus: noteFocus(document, writing !== null), entered: entered ? enteredIn(document, writing) : [], scroll: scroll ? noteScroll(document) : null, open: noteOpen(document) });

/** enteredIn returns what shownBy tells of each of writing, and of the focused field when it was edited. */
const enteredIn = (document, writing) => {
  const focused = get(document, "activeElement");
  const notes = [...writing].filter((el) => typeof el === "object" && el !== null).map((el) => shownBy(document, el, writing));
  const own = focused === null || writing.has(focused) ? null : shownBy(document, focused, writing);
  return [...notes, own !== null && edited(focused) ? own : null].filter((note) => note !== null);
};

/**
 * restoreView puts back on the page of document what noteView noted: the
 * open dialogs and popovers first, since showModal moves the focus, then the
 * focus, then the scroll.
 */
export const restoreView = (document, note) => {
  reopen(document, note.open);
  for (const { find, name, value } of note.entered ?? []) {
    const el = find();
    if (el === null || get(el, name) === value) continue;
    if (name === "checked") set(el, "checked", value);
    else set(el, "value", value);
  }
  refocus(document, note.focus);
  rescroll(document, note.scroll);
};
