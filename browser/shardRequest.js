// The parts of a shard's request and update that need none of bindShard's
// state (runtime.js): the arguments and scope signals a request carries, the
// answer's media type, token and HTML, and the focus kept across an update.

import { call, get, ownerDocument, precedes, set } from "./dom.js";
import { check, decodeSignal, encodeValue, inScope, signalInfo } from "./wire.js";
import { storedOf } from "./storageState.js";
import { answerHtml } from "./trusted.js";

/**
 * shardArgument reads one argument entry: a signal is [id, TYPE, value], or
 * [id] in a render with a signal table (decodeSignal), and is sent back
 * with its current value; any other argument, a scalar or a
 * struct, is sent back as written. A shard payload carries no types, so an
 * array is always a signal entry and a slice cannot be a plain argument.
 */
export const shardArgument = (entry, ctx) => {
  if (Array.isArray(entry)) {
    // The entry's own identity, which the server rebuilds: a storage
    // signal's is the first declaration's of its key (storageState.js).
    return { id: entry[0], signal: decodeSignal(entry, ctx) };
  }
  const plain = typeof entry === "string" || typeof entry === "boolean" || (typeof entry === "object" && entry !== null);
  check(plain, `argument expected, got ${JSON.stringify(entry)}`);
  return { entry };
};

export const currentEntry = (s) => encodeValue(signalInfo.get(s).type, s.value());

/**
 * scopedSignals returns the current values of the signals created inside
 * the shard instance, "INSTANCE:n", and inside shards nested in it,
 * "INSTANCE.m:n", so the server starts them where the browser has them.
 * A storage signal's declaration is left out: its value is the browser's
 * alone (storageState.js).
 */
export const scopedSignals = (signals, instance) => {
  const scoped = {};
  for (const s of signals.values()) {
    const info = signalInfo.get(s); // computeds have none: they are derived
    if (info !== undefined && inScope(info.id, instance) && !storedOf.has(s)) scoped[info.id] = [info.typeText, currentEntry(s)];
  }
  return scoped;
};

export const mediaType = (response) => (response.headers.get("Content-Type") ?? "").split(";")[0].trim().toLowerCase();

/**
 * parseHtml turns the server's HTML into nodes through a template element.
 * This is the runtime's one use of innerHTML: the HTML is the server's own
 * render, and scripts parsed this way never run.
 */
export const parseHtml = (html, doc) => {
  const template = call(doc, "createElement", "template");
  set(template, "innerHTML", answerHtml(html));
  return Array.from(get(get(template, "content"), "childNodes"));
};

/**
 * focusIn returns the focused element between the comments start and end,
 * with its document and its selection (null when it has none), or null.
 */
export const focusIn = (start, end) => {
  const doc = ownerDocument(start);
  const el = doc === null ? null : get(doc, "activeElement");
  if (el === null || !precedes(start, el) || !precedes(el, end)) return null;
  return { doc, el, selection: selectionOf(el) };
};

/**
 * selectionOf returns the selection of el, [start, end, direction], or null
 * when it has none.
 */
export const selectionOf = (el) => {
  try {
    const from = get(el, "selectionStart");
    if (from !== null && from !== undefined) return [from, get(el, "selectionEnd"), get(el, "selectionDirection")];
  } catch {
    // An element without a selection.
  }
  return null;
};

/**
 * restoreFocus focuses the element focusIn noted again, with its selection,
 * when it is still in the document but lost focus (moved by a browser
 * without moveBefore). A removed element is not replaced by another. It is
 * best effort: an element that refuses (a throwing focus or selection)
 * leaves the update standing, not failed.
 */
export const restoreFocus = (focus) => {
  if (focus === null) return;
  const { doc, el, selection } = focus;
  if (!call(doc, "contains", el) || get(doc, "activeElement") === el) return;
  try {
    call(el, "focus", { preventScroll: true });
    if (selection !== null) call(el, "setSelectionRange", ...selection);
  } catch {
    // Focus or selection refused: the content is updated all the same.
  }
};

/**
 * responseToken returns the token the response's content carries: the
 * X-Templstack-Token header, null when the header is missing or empty (no
 * marker counts); in development it reports shard name's answer without one.
 */
export const responseToken = (response, name, dev) => {
  const header = response.headers.get("X-Templstack-Token");
  if (header) return header;
  if (dev) console.error(`templstack: shard ${name} answered without a token; its content is not bound`);
  return null;
};
