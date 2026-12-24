// The parts of a shard's request and update that need none of bindShard's
// state (runtime.js): the arguments and scope signals a request carries, the
// answer's media type, token and HTML, and the focus kept across an update.

import { call, elementNode, get, getAttribute, localName, nodeType, ownerDocument, precedes, set, setAttribute } from "./dom.js";
import { decodeSignal, inScope, signalInfo } from "./wire.js";
import { check, encodeValue } from "./wireValues.js";
import { settled } from "./reactive.js";
import { storedOf } from "./storageState.js";
import { answerHtml, renderedHtml } from "./trusted.js";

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

/** currentEntry encodes the settled value of s: a shard asked for by a handler that moves the page on is still this page's. */
export const currentEntry = (s) => encodeValue(signalInfo.get(s).type, settled(s));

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

const foreignNamespaces = ["http://www.w3.org/2000/svg", "http://www.w3.org/1998/Math/MathML"];

/**
 * parseHtml turns the server's HTML, a same-origin answer, into nodes
 * (parse). parent, when given, is the node the nodes go into.
 */
export const parseHtml = (html, doc, parent = null) => parse(html, doc, parent, false);

/**
 * parseRendered turns markup the runtime built in the browser from a
 * translated template, a block's render (block.js), into nodes (parse), as
 * parseHtml does the server's. parent, when given, is the node the nodes go
 * into.
 */
export const parseRendered = (html, doc, parent = null) => parse(html, doc, parent, true);

/**
 * parse turns html into nodes through a template element. This is the
 * runtime's one use of innerHTML, through the Trusted Types helper of the
 * markup's origin (trusted.js): renderedHtml when the runtime rendered it,
 * answerHtml for the server's; scripts parsed this way never run. Under an
 * element parent of SVG or MathML the HTML is parsed as the children of an
 * element of its name and namespace (and encoding, which makes an
 * annotation-xml hold HTML), made in the template's inert document: so it
 * parses as the page's parser parsed it there, a circle into SVG rather than
 * an unknown element of HTML, and HTML again in a foreignObject or an mtext.
 * Anywhere else the template parses as the page did, rows and options
 * included.
 */
const parse = (html, doc, parent, rendered) => {
  const template = call(doc, "createElement", "template");
  const context = foreignContext(parent, template);
  set(context ?? template, "innerHTML", rendered ? renderedHtml(html) : answerHtml(html));
  return Array.from(get(context ?? get(template, "content"), "childNodes"));
};

/**
 * foreignContext returns an element like parent, of its name, namespace and
 * encoding, made in template's inert document; null when parent is not an
 * element of SVG or MathML, or its name cannot be made again: a prefixed one
 * (the page's parser makes <svg><x:title> an element named x:title, which
 * holds no HTML, createElementNS a title, which does) or one createElementNS
 * refuses. There the template parses as before.
 */
const foreignContext = (parent, template) => {
  if (parent === null || nodeType(parent) !== elementNode || !foreignNamespaces.includes(get(parent, "namespaceURI"))) return null;
  const name = localName(parent);
  if (name.includes(":")) return null;
  let context;
  try {
    context = call(get(get(template, "content"), "ownerDocument"), "createElementNS", get(parent, "namespaceURI"), name);
  } catch {
    return null;
  }
  const encoding = getAttribute(parent, "encoding");
  if (encoding !== null) setAttribute(context, "encoding", encoding);
  return context;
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
