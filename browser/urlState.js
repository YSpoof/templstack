// URL state (add-url-state): signals declared with Query live in the page
// URL's query. This module holds the rules both sides share
// (testdata/query.json, names.json, markers.json, limits.json), the page's
// bindings, the writes back to the address, and which navigations change
// only URL state.

import { documentOf } from "./appEvents.js";
import { get } from "./dom.js";
import { addressForms } from "./formMarker.js";
import { effect, sameValue as sameContent, settled, untracked } from "./reactive.js";
import { reportSkipped } from "./signalTable.js";
import { writer } from "./writer.js";
import { check, decodeSignal, decodeValue, encodeValue, inScope, parseValueType, sameEncoded, signalInfo } from "./wire.js";

/**
 * queryValueBytes is the longest value, in bytes of decoded UTF-8, read
 * from a query or written to one (testdata/limits.json).
 */
export const queryValueBytes = 1024;

/**
 * isStateKey reports whether key may name URL state or a snapshot: an ASCII
 * letter, then ASCII letters, digits, "-", "_" and ".", at most 32 bytes
 * (testdata/names.json, stateKeys).
 */
export const isStateKey = (key) => typeof key === "string" && /^[A-Za-z][A-Za-z0-9._-]{0,31}$/.test(key);

/**
 * bindingKinds are the kinds of a signal entry's binding member: q for URL
 * state, s for a snapshot (add-snapshots; testdata/markers.json,
 * signalBindings).
 */
export const bindingKinds = ["q", "s"];

// ---------------------------------------------------------------------------
// Text forms (testdata/query.json): the server's rule (internal/render/query.go).

const utf8 = new TextEncoder();
/**
 * ignoreBOM keeps a leading byte order mark, as the server's unescape does.
 */
const strict = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true });
/** plain is ASCII text without "%". */
const plain = /^[\x00-\x24\x26-\x7f]*$/;

/**
 * decoded returns a query part with "+" as a space and escapes as UTF-8, or
 * null for a malformed escape or invalid UTF-8. A URL's query is ASCII, and
 * as long as the server lets it be: ASCII without an escape is its own
 * text, and an ASCII character its own byte, without a call for each.
 */
const decoded = (part) => {
  if (plain.test(part)) return part.replaceAll("+", " ");
  const bytes = [];
  for (let i = 0; i < part.length; i++) {
    const code = part.charCodeAt(i);
    if (code === 0x25) {
      const hex = part.slice(i + 1, i + 3);
      if (!/^[0-9A-Fa-f]{2}$/.test(hex)) return null;
      bytes.push(parseInt(hex, 16));
      i += 2;
    } else if (code === 0x2b) bytes.push(32);
    else if (code < 0x80) bytes.push(code);
    else bytes.push(...utf8.encode(part[i]));
  }
  try {
    return strict.decode(new Uint8Array(bytes));
  } catch {
    return null;
  }
};

/**
 * pairs returns the pairs of a query (without "?") as { text, key, value },
 * key and value decoded, null for a pair skipped by the rule: a malformed
 * escape, invalid UTF-8 or a ";". Empty parts are left out.
 */
const pairs = (query) =>
  query
    .split("&")
    .filter((text) => text !== "")
    .map((text) => {
      const at = text.indexOf("=");
      const key = decoded(at < 0 ? text : text.slice(0, at));
      const value = decoded(at < 0 ? "" : text.slice(at + 1));
      const skipped = text.includes(";") || key === null || value === null;
      return { text, key: skipped ? null : key, value: skipped ? null : value };
    });

/**
 * queryValue returns the value of the one pair whose key is key, or null
 * when there is none or several, or it exceeds queryValueBytes.
 */
const queryValue = (query, key) => {
  const found = pairs(query).filter((pair) => pair.key === key);
  return found.length === 1 && utf8.encode(found[0].value).length <= queryValueBytes ? found[0].value : null;
};

/**
 * valueOf reads text as a value of the scalar type typeText ("t", "i", "f",
 * "b"), or returns undefined when text is not in its form.
 */
const valueOf = (typeText, text) => {
  switch (typeText) {
    case "t":
      return text;
    case "b":
      if (text === "true") return true;
      return text === "false" ? false : undefined;
    default:
      try {
        return decodeValue(parseValueType(typeText), text);
      } catch {
        return undefined;
      }
  }
};

/**
 * readQuery returns the value of key in query (without "?") as a value of
 * typeText, or initial.
 */
export const readQuery = (query, key, typeText, initial) => {
  const text = queryValue(query, key);
  const value = text === null ? undefined : valueOf(typeText, text);
  return value === undefined ? initial : value;
};

/**
 * readFlag reads a presence flag (QueryFlag): whether query (without "?")
 * holds key, whatever its value; false where queryValue finds none (several
 * pairs, a value over the limit).
 */
export const readFlag = (query, key) => queryValue(query, key) !== null;

/**
 * valueText returns the text form of a value of typeText.
 */
export const valueText = (typeText, value) => String(encodeValue(parseValueType(typeText), value));

/**
 * queryText form-encodes text: ASCII letters, digits and *-._ as they are,
 * a space as "+", every other byte percent-encoded; null for text longer
 * than queryValueBytes, which is not written.
 */
export const queryText = (text) => {
  const bytes = utf8.encode(text);
  if (bytes.length > queryValueBytes) return null;
  let out = "";
  for (const b of bytes) {
    const c = String.fromCharCode(b);
    if (/[A-Za-z0-9*\-._]/.test(c)) out += c;
    else if (c === " ") out += "+";
    else out += `%${b.toString(16).toUpperCase().padStart(2, "0")}`;
  }
  return out;
};

/**
 * writeQuery returns query (without "?") with key set to text, already
 * form-encoded: the first pair of key keeps its place, later ones go, and
 * it is appended when absent; null removes every pair of key. Other pairs
 * keep their text and order.
 */
export const writeQuery = (query, key, text) => {
  const out = [];
  let placed = text === null;
  for (const pair of pairs(query)) {
    if (pair.key !== key) out.push(pair.text);
    else if (!placed) {
      out.push(`${queryText(key)}=${text}`);
      placed = true;
    }
  }
  if (!placed) out.push(`${queryText(key)}=${text}`);
  return out.join("&");
};

/**
 * writeFlag returns query with the presence flag key set to on: true leaves
 * a query that reads true as it is (?add=1 stays) and writes key= otherwise;
 * false removes every pair of key.
 */
export const writeFlag = (query, key, on) => {
  if (!on) return writeQuery(query, key, null);
  return readFlag(query, key) ? query : writeQuery(query, key, "");
};

// ---------------------------------------------------------------------------
// Navigations that change only URL state (testdata/urlstate.json)

/**
 * otherPairs returns the pairs of query (without "?") whose key is none of
 * keys, as the server reads them (by key, the values of one key in their
 * order): each decoded and encoded again, ordered by key, joined. Two
 * queries that decode to the same pairs, in another order among keys or
 * with other escapes, give the same text; a pair skipped by the rule keeps
 * its own.
 */
const otherPairs = (query, keys) =>
  pairs(query)
    .filter((pair) => !keys.includes(pair.key))
    .map((pair) => (pair.key === null ? { key: pair.text, text: pair.text } : { key: encodeURIComponent(pair.key), text: `${encodeURIComponent(pair.key)}=${encodeURIComponent(pair.value)}` }))
    .sort((a, b) => (a.key > b.key) - (a.key < b.key))
    .map((pair) => pair.text)
    .join("&");

/**
 * onlyUrlState reports whether a navigation from current to destination
 * (URLs) changes only URL state of keys: the same origin and path, no
 * fragment, another URL, and the same other pairs (otherPairs).
 */
export const onlyUrlState = (destination, current, keys) => {
  if (keys.length === 0 || destination.origin !== current.origin || destination.pathname !== current.pathname) return false;
  if (destination.href.includes("#") || destination.href === current.href) return false;
  return otherPairs(destination.search.slice(1), keys) === otherPairs(current.search.slice(1), keys);
};

// ---------------------------------------------------------------------------
// The page's bindings

/**
 * registries holds, per document, the bindings of the page on screen: per
 * kind one key space, key -> { signal, typeText, flag, render, initial,
 * shared, decls, stop, by }, by the field that wrote URL state last or null
 * (writer.js); per signal its one binding, "KIND KEY"; the
 * pending write's timer; the driver's replaceAddress (setAddressWriter); what
 * takes the moves (setMover);
 * the keys reported once; the address the document had before any write
 * (firstAddress).
 */
const registries = new WeakMap();

const registryOf = (document) => {
  if (!registries.has(document)) {
    const registry = { keys: { q: new Map(), s: new Map() }, bound: new WeakMap(), timer: null, writer: null, mover: null, reported: new Set(), address: get(document, "defaultView")?.location?.href };
    registries.set(document, registry);
    // A write still waiting when the page is left goes out first.
    get(document, "defaultView")?.addEventListener("pagehide", () => flushWrites(document));
  }
  return registries.get(document);
};

/**
 * firstAddress returns the address the server rendered document for: the one
 * it had when its first binding was made, before a write changed it.
 */
export const firstAddress = (document) => new URL(registryOf(document).address ?? get(document, "defaultView").location.href);

const scalarTypes = ["t", "i", "f", "b"];

/**
 * followsAddress reports whether s is bound to URL state in the document of
 * ctx's page: a navigation sets it from the new address.
 */
export const followsAddress = (s, ctx) => registryOf(documentOf(ctx.root)).bound.get(s)?.startsWith("q ") === true;

/**
 * reportOnce reports what (a refused binding, write or storage) once per
 * set reported: a page's, a window's, the module's.
 */
export const reportOnce = (reported, what, error) => {
  if (reported.has(what)) return;
  reported.add(what);
  console.error(`templstack: ${what}`, ...(error === undefined ? [] : [error]));
};

/**
 * queryWords are the words a binding of URL state may carry after its
 * initial value, in this order: "flag" for a presence flag (QueryFlag),
 * "shared" for a handle's (rx.NewQueryState, sharedOf), "render" for a
 * render key, which the page reads where the browser does not follow it,
 * so a navigation that changes it renders the page again. A snapshot's
 * binding may carry "shared" after its key.
 */
const queryWords = ["flag", "shared", "render"];

/**
 * sharedOf maps the signal of a handle's binding that found its key bound
 * already (a page's under its layout's) to the signal of that entry, which
 * every binding of the handle reads and sets.
 */
export const sharedOf = new WeakMap();

/** shareHint is how a refused second binding of a key names the way to share it. */
const shareHint = "a layout and its pages share a key through one handle, rx.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use(ctx) in each template";

/**
 * bindSignal checks the binding member of an entry of signal s, [KIND, KEY,
 * ...]: q (URL state) with the initial value encoded as the value is, then
 * "flag" for a presence flag of type b, initial false (QueryFlag),
 * "shared" for a handle's and "render" for a render key (queryWords); s (a
 * snapshot, add-snapshots) with the key, then "shared" for a handle's. The
 * first binding of a key registers it in the page's table, with the write
 * back of URL state; a later one of a handle, when the first is a handle's
 * of the same type and initial value (a snapshot's: type), joins it: s maps
 * to the entry's signal (sharedOf). Any other second binding of a key, or
 * another binding of a bound signal, is refused. The entry lives while one
 * of its bindings' pages does, its render flag the OR of theirs. It returns
 * the signal s stands for.
 */
export const bindSignal = (s, binding, ctx) => {
  const [kind, key, initial] = Array.isArray(binding) ? binding : [];
  const document = documentOf(ctx.root);
  const registry = registryOf(document);
  try {
    check(Array.isArray(binding) && bindingKinds.includes(kind) && isStateKey(key) && (kind !== "q" || binding.length >= 3), `malformed binding ${JSON.stringify(binding)}`);
    const words = binding.slice(kind === "q" ? 3 : 2);
    const allowed = kind === "q" ? queryWords : ["shared"];
    check(allowed.filter((w) => words.includes(w)).join() === words.join(), `malformed binding ${JSON.stringify(binding)}`);
    const flag = words.includes("flag");
    const { typeText } = signalInfo.get(s);
    check(kind !== "q" || scalarTypes.includes(typeText), `URL state ${key} of type ${typeText}`);
    check(!flag || (typeText === "b" && initial === false), `URL flag ${key} of type ${typeText}, initial ${JSON.stringify(initial)}`);
    const name = `${kind} ${key}`;
    const known = registry.bound.get(s);
    if (known !== undefined) {
      check(known === name, `a signal bound as ${known} cannot be bound as ${name}`);
      return sharedOf.get(s) ?? s;
    }
    const shared = words.includes("shared");
    const decl = { render: words.includes("render"), page: ctx.page };
    let entry = registry.keys[kind].get(key);
    if (entry === undefined) {
      // initial: URL state's default; a snapshot's value when bound, which a
      // restore leaves alone once it changed (snapshot.js).
      entry = { signal: s, typeText, flag, render: false, initial: kind === "q" ? decodeValue(parseValueType(typeText), initial) : untracked(() => s.value()), initialText: JSON.stringify(initial), shared, decls: new Set() };
      registry.keys[kind].set(key, entry);
      if (kind === "q") {
        watchWrites(registry, key, entry, s);
        entry.stop = writeBack(document, registry, s, key);
      }
    } else {
      check(shared && entry.shared && entry.typeText === typeText && entry.flag === flag && entry.initialText === JSON.stringify(initial), `${name} is bound to another signal: ${shareHint}`);
      sharedOf.set(s, entry.signal);
      if (kind === "q") watchWrites(registry, key, entry, s);
      // The joining markup was rendered with s's value. URL state's is the
      // address's, the truth: the entry takes it now, before the region's
      // bindings run, as applyUrl would after them. Where a snapshot's
      // entry differs, its bindings write on their first run (wire.js
      // readsKept).
      if (kind === "q") put(entry.signal, untracked(() => s.value()));
      else if (!sameValue(s, entry.signal)) ctx.redeclaration?.kept.add(entry.signal);
    }
    registry.bound.set(s, name);
    entry.decls.add(decl);
    entry.render ||= decl.render;
    ctx.page.onDispose(() => release(registry.keys[kind], key, entry, decl));
    return entry.signal;
  } catch (error) {
    reportOnce(registry.reported, `binding ${JSON.stringify(key ?? null)} skipped`, error);
  }
  return s;
};

/** plainSet holds the set of each signal watchWrites watches: what the runtime itself writes. */
const plainSet = new WeakMap();

/** put gives s, a signal of URL state or any other, value as the runtime: a navigation's, a page's, no one's write. */
export const put = (s, value) => (plainSet.get(s) ?? s.set)(value);

/**
 * watchWrites tells what a write of s, the signal of entry of key or one a
 * view mirrors it with (sharedOf), is (writer.js): one of a render key that
 * is not typed is a move, which the mover of registry takes (setMover); any
 * other is made, entry.by the field that wrote it, whose effects run later.
 */
const watchWrites = (registry, key, entry, s) => {
  const { set } = s;
  plainSet.set(s, set);
  s.set = (next) => {
    const { typing, ...by } = writer();
    const moves = typing === null && entry.render && registry.keys.q.get(key) === entry;
    if (moves && registry.mover?.({ key, entry, signals: new Set([entry.signal, s]), next, ...by }) === true) return;
    if (!sameContent(untracked(() => settled(s)), next)) entry.by = typing;
    set(next);
  };
};

/**
 * setMover gives the moves of document (navigateMove.js) take(write), which
 * takes a write of a render key that is a move and says whether it did: it
 * does not where pages are not shown in place.
 */
export const setMover = (document, take) => {
  registryOf(document).mover = take;
};

/** settledOf returns the settled value of the key entry e binds (reactive.js settled): never one a handler only attempts. */
export const settledOf = (e) => untracked(() => settled(e.signal));

/**
 * writtenBy returns the field that wrote URL state key last (writer.js: an
 * element, or bound), null for anything else.
 */
export const writtenBy = (document, key) => stateSignals(document, "q").get(key)?.by ?? null;

/**
 * sameValue reports whether signals a and b, of one type, hold equal values.
 */
export const sameValue = (a, b) => {
  const { type } = signalInfo.get(a);
  return sameEncoded(encodeValue(type, untracked(() => settled(a))), encodeValue(type, untracked(() => settled(b))));
};

/**
 * writeBack starts the write of s, URL state of key, to the address on
 * each change, and returns its stop.
 */
const writeBack = (document, registry, s, key) => {
  let first = true;
  return effect(() => {
    // The real value: a guess (an optimistic layer) never travels in a
    // link.
    s.value();
    if (!first) schedule(document, registry);
    first = false;
  }, `url ${key}`);
};

/**
 * release ends decl, a binding of entry, the binding of key in keys: the
 * render flag is the OR of the bindings left; with the last one the entry
 * and its write back end.
 */
const release = (keys, key, entry, decl) => {
  entry.decls.delete(decl);
  entry.render = [...entry.decls].some((d) => d.render);
  if (entry.decls.size > 0) return;
  if (keys.get(key) === entry) keys.delete(key);
  entry.stop?.();
};

/**
 * bindTableKeys binds, with ctx, the render keys of the signal table of
 * ctx's render (ctx.signalTable) before its markers: a key no marker reads
 * has its entry there alone (rx/ref RenderKey), as a page's view declares
 * it, and the links the walk marks read its default (current.js). With
 * region true it binds the entries of the page region's scope (region.js
 * regionScope, identities "0:" and "0."), which the region's context binds
 * and its release ends; else the others, the page's or its layouts'. A
 * failing entry is reported and skipped.
 */
export const bindTableKeys = (ctx, region = false) => {
  const state = ctx.signalTable;
  if (state === undefined || state === null || state.problem !== null) return;
  for (const entry of state.signals.values()) {
    const binding = entry[3];
    if (!Array.isArray(binding) || binding[0] !== "q" || !binding.includes("render") || inScope(entry[0], "0") !== region) continue;
    try {
      decodeSignal(entry, ctx);
    } catch (error) {
      reportSkipped(`templstack: signal ${entry[0]} of the signal table skipped`, error);
    }
  }
};

/**
 * stateKeys returns the keys of the URL state of the page on screen that a
 * navigation may change without a render: those whose every read the
 * browser follows. A render key names the page as a path parameter does.
 */
export const stateKeys = (document) => [...(registries.get(document)?.keys.q ?? [])].filter(([, e]) => !e.render).map(([key]) => key);

/**
 * valueAt returns the value of URL state key, bound by entry e, at url: its
 * initial value where url holds none or one not of its form; a presence
 * flag by readFlag.
 */
const valueAt = (url, key, e) => {
  const query = url.search.slice(1);
  return e.flag ? readFlag(query, key) : readQuery(query, key, e.typeText, e.initial);
};

/**
 * sameAt reports whether URL state key, bound by entry e, has one value at
 * the addresses a and b.
 */
export const sameAt = (a, b, key, e) => sameText(e, valueAt(a, key, e), valueAt(b, key, e));

/** rendersAs reports whether the page of the address url was rendered with value for URL state key, bound by entry e. */
export const rendersAs = (url, key, e, value) => sameText(e, valueAt(url, key, e), value);

/** sameText reports whether a and b, values of entry e's type, travel alike. */
const sameText = ({ typeText }, a, b) => valueText(typeText, a) === valueText(typeText, b);

/**
 * applyUrl sets every URL-state signal of the page on screen from url
 * (valueAt).
 */
export const applyUrl = (document, url) => {
  for (const [key, e] of registries.get(document)?.keys.q ?? []) put(e.signal, valueAt(url, key, e));
};

/**
 * behind returns the render keys of the page on screen, rendered for the
 * address rendered, of which the address written since holds another value.
 */
export const behind = (document, rendered, written) => [...stateSignals(document, "q")].filter(([key, e]) => e.render && !sameAt(rendered, written, key, e)).map(([key]) => key);

/**
 * noteLive returns what a render of the page on screen asked for at the
 * address url would take back: the values of the URL-state signals that ran
 * ahead of url (the visitor typed on), and, but for a move, those of the
 * snapshots, with the value the page was rendered with. restoreLive gives
 * them to the bindings of the page shown then, whose writes the URL state's
 * changes cause: a snapshot's only where that page was rendered with the
 * same value, which tells that the same thing is edited. Another record's
 * page keeps its own (renderHold.js holds a render back that would lose an
 * edited one).
 */
export const noteLive = (document, url, move) => {
  const noted = (kind, live) => [...stateSignals(document, kind)].map(([key, e]) => ({ kind, key, value: settledOf(e), by: e.by, e })).filter(live);
  return [...noted("q", ({ key, e, value }) => !sameText(e, value, valueAt(url, key, e))), ...noted("s", () => !move)];
};

export const restoreLive = (document, live) => {
  for (const { kind, key, value, by, e: was } of live) {
    const e = stateSignals(document, kind).get(key);
    if (e?.typeText !== was.typeText || (kind === "s" && !sameContent(e.initial, was.initial))) continue;
    put(e.signal, value);
    e.by = by;
  }
};

// ---------------------------------------------------------------------------
// Writing back

/**
 * queryWriteDelay is how long after the last change of URL state the
 * address is written, in ms.
 */
export const queryWriteDelay = 300;
/**
 * queryWriteGap is the least time between two writes, in ms: browsers limit
 * replaceState (Safari: 100 calls in 30 s), and a value that keeps
 * changing every few hundred ms must not reach that.
 */
export const queryWriteGap = 1000;

/**
 * setAddressWriter gives the URL state of document the driver's
 * replaceAddress(url), which keeps the entry the runtime's. Without one
 * (no navigation in place) the entry is replaced directly.
 */
export const setAddressWriter = (document, replaceAddress) => {
  registryOf(document).writer = replaceAddress;
};

const schedule = (document, registry) => {
  // While a navigation is under way the address is the navigation's: a
  // write would cancel it, or put this page's value into the destination's
  // URL. The change is written once the navigation was cancelled.
  if (registry.paused) {
    registry.missed = true;
    return;
  }
  registry.changed ??= Date.now();
  clearTimeout(registry.timer);
  const wait = Math.max(queryWriteDelay, (registry.lastWrite ?? -Infinity) + queryWriteGap - Date.now());
  registry.timer = setTimeout(() => write(document, registry), wait);
};

/**
 * addressOf returns the address with the URL state's current values, those
 * of values (key -> value) instead of theirs: a value equal to the initial
 * one removes its key, one over the limit is not written (reported once)
 * and its pair stays as it is; a presence flag is written by writeFlag.
 */
export const addressOf = (document, values = new Map()) => {
  const registry = registryOf(document);
  const url = new URL(get(document, "defaultView").location.href);
  let query = url.search.slice(1);
  for (const [key, e] of registry.keys.q) {
    const value = values.has(key) ? values.get(key) : settledOf(e);
    if (e.flag) {
      query = writeFlag(query, key, value);
      continue;
    }
    const text = valueText(e.typeText, value);
    const encoded = queryText(text);
    if (text === valueText(e.typeText, e.initial)) query = writeQuery(query, key, null);
    else if (encoded === null) reportOnce(registry.reported, `URL state ${JSON.stringify(key)} not written: its text is longer than ${queryValueBytes} bytes`);
    else query = writeQuery(query, key, encoded);
  }
  url.search = query === "" ? "" : `?${query}`;
  return url;
};

/** write replaces the address with addressOf. */
const write = (document, registry) => {
  registry.timer = null;
  registry.writtenChange = registry.changed ?? Date.now();
  registry.changed = null;
  const window = get(document, "defaultView");
  const url = addressOf(document);
  if (url.href === window.location.href) return;
  registry.lastWrite = Date.now();
  try {
    if (registry.writer !== null) registry.writer(url);
    else {
      window.history.replaceState(window.history.state, "", url.href);
      addressForms(document, url);
    }
  } catch (error) {
    // The browser refused it (its limit on replaceState): the signal keeps
    // its value, the next change tries again.
    reportOnce(registry.reported, "URL state not written: the browser refused the address", error);
  }
};

/** changedAt returns when the first change that the last write wrote was made. */
export const changedAt = (document) => registryOf(document).writtenChange ?? -Infinity;

/**
 * flushWrites makes a waiting write at once: a navigation starts, or the
 * page is hidden.
 */
export const flushWrites = (document) => {
  const registry = registries.get(document);
  if (registry === undefined || registry.timer === null) return;
  clearTimeout(registry.timer);
  write(document, registry);
};

/**
 * pauseWrites holds every write back while a navigation is under way
 * (begin); resumeWrites ends that (end), and writes a change made
 * meanwhile when the page is still the one that made it.
 */
export const pauseWrites = (document) => {
  const registry = registryOf(document);
  clearTimeout(registry.timer);
  registry.timer = null;
  registry.paused = true;
};

export const resumeWrites = (document) => {
  const registry = registries.get(document);
  if (registry === undefined || !registry.paused) return;
  registry.paused = false;
  if (registry.missed) schedule(document, registry);
  registry.missed = false;
};

/**
 * dropWrites forgets a waiting write, and a change held back while writes
 * are paused: back or forward changed the entry it was for.
 */
export const dropWrites = (document) => {
  const registry = registries.get(document);
  if (registry === undefined) return;
  clearTimeout(registry.timer);
  registry.timer = null;
  registry.missed = false;
};

/**
 * withoutUrlState returns url as a string without its fragment and without
 * the pairs of keys, its other pairs as otherPairs gives them: the page a
 * URL names, whatever its URL state, for what is fetched and rendered.
 */
export const withoutUrlState = (url, keys) => {
  const page = new URL(url.href.replace(/#.*$/, ""));
  const query = otherPairs(page.search.slice(1), keys);
  page.search = query === "" ? "" : `?${query}`;
  return page.href;
};

/**
 * entryAddress returns url as a string without its fragment, its pairs as
 * text and in order: the address of a history entry, by which the History
 * driver notes the application's entries. Two addresses whose pairs differ
 * in order are two entries.
 */
export const entryAddress = (url) => {
  const page = new URL(url.href.replace(/#.*$/, ""));
  const query = pairs(page.search.slice(1))
    .map((pair) => pair.text)
    .join("&");
  page.search = query === "" ? "" : `?${query}`;
  return page.href;
};

/**
 * stateSignals returns the bindings of kind ("q" URL state, "s" snapshots)
 * of the page on screen: key -> { signal, typeText, flag, initial }.
 */
export const stateSignals = (document, kind) => registries.get(document)?.keys[kind] ?? new Map();
