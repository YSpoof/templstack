// URL state (add-url-state): signals declared with Query live in the page
// URL's query. This module holds the names both sides share
// (testdata/names.json, markers.json), the page's bindings and the writes
// back to the address. The query's text and which navigations change only
// URL state are urlQuery.js's.

import { documentOf } from "./appEvents.js";
import { get } from "./dom.js";
import { addressForms } from "./formMarker.js";
import { effect, sameValue, settled, untracked } from "./reactive.js";
import { reportSkipped } from "./signalTable.js";
import { queryText, queryValueBytes, readFlag, readQuery, valueText, writeFlag, writeQuery } from "./urlQuery.js";
import { writer } from "./writer.js";
import { decodeSignal, inScope, sameEncoded, signalInfo } from "./wire.js";
import { check, decodeValue, encodeValue, parseValueType } from "./wireValues.js";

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
// The page's bindings

/**
 * registries holds, per document, the bindings of the page on screen: per
 * kind one key space, key -> { signal, typeText, flag, render, initial,
 * initialText, shared, decls, stop, by }, by the field that wrote URL state
 * last or null (writer.js); per signal its one binding, "KIND KEY"; the
 * driver's replaceAddress (setAddressWriter); what takes the moves
 * (setMover); the keys reported once; the address the document had before
 * any write (firstAddress). Of the write back: the pending write's timer,
 * when the change it waits for was made (changed) and when the one the last
 * write wrote was (writtenChange), when the last write was made
 * (lastWrite), whether writes are held back (paused) and whether a change
 * was made meanwhile (missed).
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
      else if (!sameSettled(s, entry.signal)) ctx.redeclaration?.kept.add(entry.signal);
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

/** plainSet holds the set of each signal whose set was replaced (replaceSet): what the runtime itself writes. */
const plainSet = new WeakMap();

/** replaceSet makes set take the writes of s by the page's code; put still writes s itself. */
export const replaceSet = (s, set) => {
  if (!plainSet.has(s)) plainSet.set(s, s.set);
  s.set = set;
};

/** put gives s, a signal of URL state or any other, value as the runtime: a navigation's, a page's, another tab's, no one's write. */
export const put = (s, value) => (plainSet.get(s) ?? s.set)(value);

/**
 * watchWrites tells what a write of s, the signal of entry of key or one a
 * view mirrors it with (sharedOf), is (writer.js): one of a render key that
 * is not typed is a move, which the mover of registry takes (setMover); any
 * other is made, entry.by the field that wrote it, whose effects run later.
 */
const watchWrites = (registry, key, entry, s) => {
  const { set } = s;
  replaceSet(s, (next) => {
    const { typing, ...by } = writer();
    const moves = typing === null && entry.render && registry.keys.q.get(key) === entry;
    if (moves && registry.mover?.({ key, entry, signals: new Set([entry.signal, s]), next, ...by }) === true) return;
    if (!sameValue(untracked(() => settled(s)), next)) entry.by = typing;
    set(next);
  });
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
 * sameSettled reports whether signals a and b, of one type, hold equal
 * settled values.
 */
export const sameSettled = (a, b) => {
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
export const stateKeys = (document) => [...stateSignals(document, "q")].filter(([, e]) => !e.render).map(([key]) => key);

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
  for (const [key, e] of stateSignals(document, "q")) put(e.signal, valueAt(url, key, e));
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
    if (e?.typeText !== was.typeText || (kind === "s" && !sameValue(e.initial, was.initial))) continue;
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
 * stateSignals returns the bindings of kind ("q" URL state, "s" snapshots)
 * of the page on screen, key -> its entry (registries); none for a
 * document without bindings, for which it makes no registry.
 */
export const stateSignals = (document, kind) => registries.get(document)?.keys[kind] ?? new Map();
