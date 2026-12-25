// Application events (add-app-events): the events rx.Dispatch sends from a
// handler and a procedure's cx.Emit asks the runtime to dispatch on the
// window, and the details that rx.DetailOf reads. browser/testdata/procedures.json pins the name rule and the limits
// for server and browser (render.ValidAppEvent and render.EmitHeader in
// internal/render/appevent.go).

import { call, get, has, nodeType, ownerDocument, parentNode, precedes } from "./dom.js";
import { whenFlushed } from "./reactive.js";
import { decodeValue, parseValueType, storedNumbers } from "./wireValues.js";

/**
 * appEventLimits are the limits of the events a server sends (cx.Emit,
 * ui.Emit), whose detail is a text. A handler's own have dispatchedBytes.
 */
export const appEventLimits = { nameBytes: 64, events: 8, detailBytes: 256, headerBytes: 4096 };

const visibleAscii = /^[!-~]+$/;
const excluded = /["'<>/=&`]/;
const separator = /[-:.]/;

/**
 * isAppEvent reports whether name may name an application event: a valid
 * event name of the marker rule (visible ASCII without " ' < > / = & and the
 * backtick), at most 64 bytes, holding - : or . and not starting with
 * templstack: in any case. Every event of a browser specification is
 * letters only, and the framework's own events (templstack:navigate) have
 * that prefix, so none of them can pass.
 */
export const isAppEvent = (name) =>
  typeof name === "string" &&
  name.length <= appEventLimits.nameBytes &&
  visibleAscii.test(name) &&
  !excluded.test(name) &&
  separator.test(name) &&
  !name.toLowerCase().startsWith("templstack:");

const utf8 = new TextEncoder();
export const detailFits = (detail) => typeof detail === "string" && utf8.encode(detail).length <= appEventLimits.detailBytes;

const fail = (message) => {
  throw new Error(message);
};

/**
 * parseEmitted reads the value of X-Templstack-Emit: [{ name, detail }, ...].
 * It throws on anything but at most 8 pairs of a name the rule accepts and
 * a text of at most 256 bytes, in a value of at most 4096 characters.
 */
export const parseEmitted = (text) => {
  if (text.length > appEventLimits.headerBytes) fail(`${text.length} characters, over the limit of ${appEventLimits.headerBytes}`);
  const list = JSON.parse(text);
  if (!Array.isArray(list) || list.length > appEventLimits.events) fail(`an array of at most ${appEventLimits.events} events expected`);
  return list.map((pair) => {
    const ok = Array.isArray(pair) && pair.length === 2 && isAppEvent(pair[0]) && detailFits(pair[1]);
    if (!ok) fail("a pair of an application event name and a detail of at most 256 bytes expected");
    return { name: pair[0], detail: pair[1] };
  });
};

/**
 * emittedEvents returns the events an answer of procedure name emitted: none
 * without the header, and none, reported once, when the header is refused.
 */
export const emittedEvents = (response, name) => {
  const text = response.headers.get("X-Templstack-Emit");
  if (text === null) return [];
  try {
    return parseEmitted(text);
  } catch (error) {
    console.error(`templstack: procedure ${name}: the events of its answer were refused`, error);
    return [];
  }
};

/**
 * documentOf returns the document of node, a document or a node in one.
 */
export const documentOf = (node) => (nodeType(node) === 9 ? node : ownerDocument(node));

/**
 * windowOf returns the window of root's document, or null for a document
 * without one (DOMParser's).
 */
export const windowOf = (root) => {
  const doc = documentOf(root);
  return doc === null ? null : (get(doc, "defaultView") ?? null);
};

/**
 * announce dispatches name, an event of the framework's own (templstack:),
 * on the document of node, as templstack:navigate is (navigatePage.js): a
 * custom event that does not bubble and cannot be cancelled, which the
 * page's own scripts listen to.
 */
export const announce = (node, name, detail) =>
  call(documentOf(node), "dispatchEvent", new CustomEvent(name, { detail }));

/**
 * announceContent dispatches templstack:content on the document of node:
 * the one event a page's script needs to set up content that appeared or
 * changed, after the event of the same moment. cause is "ready" (elements:
 * the body), "navigate" (the swapped region's top-level elements, or the
 * body), "shard" (the shard's top-level elements) or "block" (blockShown).
 * Only elements still in the page are listed, since a listener of the event
 * before may have removed some; with none left there is no event. No listed
 * element is inside another, so a setUp(root) over each visits every element
 * once; they are listed in document order. more adds what the cause knows:
 * a shard's name and instance.
 */
export const announceContent = (node, cause, elements, more = {}) => {
  const doc = documentOf(node);
  const present = new Set([...elements].filter((el) => call(doc, "contains", el)));
  if (present.size === 0) return;
  const outermost = [...present].filter((el) => !insideAnother(el, present));
  announce(doc, "templstack:content", { cause, elements: outermost.sort((a, b) => (precedes(a, b) ? -1 : 1)), ...more });
};

/**
 * insideAnother reports whether an ancestor of el is in elements: one walk
 * up the tree, whatever the number of elements.
 */
const insideAnother = (el, elements) => {
  for (let n = parentNode(el); n !== null; n = parentNode(n)) {
    if (elements.has(n)) return true;
  }
  return false;
};

/**
 * shown holds, per document, the elements blocks rendered anew in the
 * update under way; once it is over, blockShown's task dispatches one
 * templstack:content of cause block for each: those still in the page, in
 * document order. A listener may mark them: the runtime does not watch the
 * page, so nothing renders again.
 */
const shown = new Map();
const announceShown = () => {
  const all = [...shown];
  shown.clear();
  for (const [doc, set] of all) announceContent(doc, "block", set);
};

/**
 * blockShown adds elements a block rendered anew to the event of the
 * update under way (whenFlushed): fast updates make one event each, never
 * one per block.
 */
export const blockShown = (elements) => {
  for (const el of elements) {
    if (shown.size === 0) whenFlushed(announceShown);
    const doc = documentOf(el);
    if (!shown.has(doc)) shown.set(doc, new Set());
    shown.get(doc).add(el);
  }
};

/**
 * announceFailure dispatches templstack:error when a request of kind
 * (procedure, shard, stream or form) failed: reason is the text Failed()
 * shows, status the answer's HTTP status, 0 when there was none. Then it
 * calls the page's failure handlers (on.Failure), unless owner, the owner of
 * the call that failed, is a flash or failure handler's.
 */
export const announceFailure = (node, kind, name, status, reason, owner) => {
  const value = { Kind: kind, Name: name, Status: BigInt(status), Reason: reason };
  announce(node, "templstack:error", { kind, name, status, reason });
  callHandlers(node, "failure", value, owner);
};

/**
 * The limits of a flash (ui.Flash), the server's
 * (browser/testdata/flash.json).
 */
export const flashLimits = { kindBytes: 32, textBytes: 1024 };

const flashKind = /^[a-z0-9-]+$/;

/**
 * flashOf returns the flash an answer carries in X-Templstack-Flash,
 * { kind, text }, or null: none without the header, and none, reported
 * once, for a value that does not decode or breaks the rules of ui.Flash.
 * The value is the percent-encoding of kind:text, a space as +.
 */
export const flashOf = (response) => {
  const value = response.headers.get("X-Templstack-Flash");
  if (value === null) return null;
  try {
    const decoded = decodeURIComponent(value.replaceAll("+", " "));
    const at = decoded.indexOf(":");
    const kind = decoded.slice(0, at);
    const text = decoded.slice(at + 1);
    const kindOk = at > 0 && kind.length <= flashLimits.kindBytes && flashKind.test(kind);
    const size = utf8.encode(text).length;
    if (!kindOk || size === 0 || size > flashLimits.textBytes) fail("a kind of a-z, 0-9 and - and a text of 1 to 1024 bytes expected");
    return { kind, text };
  } catch (error) {
    console.error("templstack: the flash of an answer was refused", error);
    return null;
  }
};

/**
 * announceFlash dispatches templstack:flash with flash, { kind, text }, on
 * the document of node, when there is one: null and undefined are none.
 * Then it calls the page's flash handlers (on.Flash), unless owner, the
 * owner of the call answered, is a flash or failure handler's.
 */
export const announceFlash = (node, flash, owner) => {
  if (flash === null || flash === undefined) return;
  const value = { Kind: flash.kind, Text: flash.text };
  announce(node, "templstack:flash", flash);
  callHandlers(node, "flash", value, owner);
};

/**
 * The flash and failure handlers (on.Flash, on.Failure) of each document:
 * kind (flash or failure) -> start -> its owner. The runtime calls them
 * itself, never through the document's events, so a page script can
 * neither forge, replay, change nor stop what they get.
 */
const registries = new WeakMap();

/**
 * quiet holds the owners of flash and failure handlers: a flash or failure
 * of a call made through one calls no such handler, which would otherwise
 * feed itself (a failure handler whose report fails).
 */
const quiet = new WeakSet();
export const quietOwner = (owner) => {
  quiet.add(owner);
  return owner;
};

/**
 * addAnnounced registers start, which takes the value, as a handler of kind
 * of document while owner lives.
 */
export const addAnnounced = (document, kind, start, owner) => {
  if (!registries.has(document)) registries.set(document, { flash: new Map(), failure: new Map() });
  const handlers = registries.get(document)[kind];
  handlers.set(start, owner);
  owner.onDispose(() => handlers.delete(start));
};

/**
 * callHandlers calls the handlers of kind registered on node's document now,
 * in registration order, each whose part still lives, with its own copy of
 * value, read before the document's event.
 */
const callHandlers = (node, kind, value, owner) => {
  if (owner !== undefined && quiet.has(owner)) return;
  const handlers = registries.get(documentOf(node))?.[kind];
  for (const [start, live] of [...(handlers ?? [])]) if (!live.disposed) start({ ...value });
};

/**
 * emitOn dispatches events on view, the page's window, in order: custom
 * events that do not bubble, with their text as detail. A page without a
 * window (a document of DOMParser) cannot: reported once, skipped, as a
 * refused header is, so the call's result is never lost.
 */
export const emitOn = (view, events) => {
  if (events.length === 0) return;
  if ((view ?? null) === null) {
    console.error("templstack: the page has no window; the events of an answer were dropped");
    return;
  }
  for (const { name, detail } of events) call(view, "dispatchEvent", new CustomEvent(name, { detail }));
};

/**
 * connected reports whether node is in its document; a window, which has
 * no isConnected, is.
 */
const connected = (node) => !has(node, "isConnected") || get(node, "isConnected") === true;

/**
 * readUnits is the longest JSON text of a detail rx.DetailOf reads, in
 * UTF-16 code units, as storedBytes is of a storage key (storageState.js).
 */
export const readUnits = 65536;

/**
 * jsonOnly is the replacer that refuses a value JSON has no form for:
 * JSON.stringify writes null for it in an array, and for a number that is
 * not finite anywhere, which a pointer type would read as nil. It sees each
 * value, a hole of an array too, before that.
 */
const jsonOnly = (_, v) => {
  const n = v instanceof Number ? Number(v) : v;
  const ok = typeof n === "number" ? Number.isFinite(n) : !["undefined", "function", "symbol"].includes(typeof n);
  return ok ? v : fail("a value without a JSON form");
};

/**
 * allFinite reports whether no number in the decoded value v is NaN or an
 * infinity, whose texts the wire's float64 has (wireValues.js isFloatText)
 * and a detail's has not.
 */
const allFinite = (v) => {
  if (typeof v === "number") return Number.isFinite(v);
  return typeof v !== "object" || v === null || Object.values(v).every(allFinite);
};

/**
 * detailOf is rx.DetailOf(e, fallback): the detail of the event of the view
 * event as a value of the type typeText, else fallback. Any script of the
 * page may have sent it, so only plain data parsed from its JSON text is
 * read, as strictly as a storage key's: no getter or prototype reaches the
 * decoder. A string is the one e.Detail() gives, of any length.
 */
export const detailOf = (event, fallback, typeText) => {
  const type = parseValueType(typeText);
  const detail = event.rawDetail() ?? null;
  if (detail === null) return fallback;
  if ((type.value ?? type).kind === "t") return typeof detail === "string" ? detail : fallback;
  try {
    const text = JSON.stringify(detail, jsonOnly);
    if (text.length > readUnits) return fallback;
    const value = decodeValue(type, storedNumbers(type, JSON.parse(text)));
    return allFinite(value) ? value : fallback;
  } catch {
    // Not JSON (a cycle, a getter that throws), or not of the type.
    return fallback;
  }
};

/**
 * dispatchedBytes is the longest detail of rx.Dispatch in bytes of UTF-8:
 * of a text, or of the JSON of another value.
 */
export const dispatchedBytes = 65536;

/**
 * plainData returns the translated value v as new plain data for listeners:
 * a struct an object with its fields, a slice an array, an int a number. An
 * int a number cannot hold exactly throws: as a text it would change its
 * type with its value.
 */
const plainData = (name, v) => {
  if (typeof v === "bigint") {
    const n = Number(v);
    if (!Number.isSafeInteger(n)) fail(`rx.Dispatch of ${name}: the int ${v} is beyond 2^53-1, which a JavaScript number cannot hold; send it as a string`);
    return n;
  }
  if (Array.isArray(v)) return v.map((element) => plainData(name, element));
  if (typeof v !== "object" || v === null) return v;
  return Object.fromEntries(Object.entries(v).map(([field, value]) => [field, plainData(name, value)]));
};

/**
 * dispatch is rx.Dispatch(name, detail) in a handler: a custom event that
 * bubbles from the handler's element (the window or the document for a
 * handler bound there), which the event view the handler received names;
 * in the function of an Effect or a trigger with values, from the element
 * the run names. An element an update removed while the handler awaited
 * dispatches from the first node of the path it had at the start (startPath,
 * handlers.js) still in the document: listeners of the new content are not on it. The
 * generator checked the name and the detail's type; a detail over the limit
 * throws, so the handler fails there.
 */
export const dispatch = (event, name, value = "") => {
  if (!isAppEvent(name)) fail(`rx.Dispatch: ${JSON.stringify(name)} is not an application event name`);
  const detail = plainData(name, value);
  const text = typeof detail === "string" ? detail : JSON.stringify(detail);
  if (utf8.encode(text).length > dispatchedBytes) fail(`rx.Dispatch of ${name}: a detail over ${dispatchedBytes} bytes`);
  const target = event?.target ?? null;
  if (target === null) fail(`rx.Dispatch of ${name}: the handler has no element`);
  const from = [target, ...(event.path ?? [])].find(connected) ?? target;
  call(from, "dispatchEvent", new CustomEvent(name, { bubbles: true, detail }));
};
