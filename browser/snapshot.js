// Snapshots (add-snapshots): the values of the page's Snapshot signals kept
// with the history entry, in the tab's session storage, one record per
// entry: stored when the page is left, restored by back and forward. A
// record is untrusted input: it is decoded as strictly as a server payload,
// by testdata/snapshots.json. Records belong to one visitor: each carries
// the tag the page names (data-templstack-visitor, a digest of the session;
// "" for none) and is restored only into a page of the same tag; a page of
// another visitor drops them all. A page a shared cache may keep names the
// unknown visitor, "?": nothing is stored or restored there, and the
// records stay.

import { get, has } from "./dom.js";
import { flushPending } from "./waitingWrites.js";
import { sameValue } from "./reactive.js";
import { reportOnce, settledOf, stateSignals } from "./urlState.js";
import { decodeValue, encodeValue, parseValueType } from "./wireValues.js";

/**
 * snapshotBytes is the longest record, in characters of its JSON text;
 * snapshotEntries how many records are kept, the oldest dropped first
 * (testdata/limits.json).
 */
export const snapshotBytes = 65536;
export const snapshotEntries = 50;
const recordPrefix = "templstack:snapshot:";
const indexKey = "templstack:snapshots";
/**
 * visitorKey holds the tag every record is kept for.
 */
const visitorKey = "templstack:snapshotVisitor";
/**
 * traversalKey holds, for one document load, the entry a back or forward
 * went to when its page could not be shown in place: { key, url }.
 */
const traversalKey = "templstack:snapshotTraversal";
const unknownVisitor = "?";

/**
 * memories holds per window the records kept in memory when session
 * storage is blocked or refused a write (refused): restoring in place
 * works, after a document load nothing is restored.
 */
const memories = new WeakMap();
const refused = new WeakSet();

const memoryOf = (window) => {
  if (!memories.has(window)) {
    const items = new Map();
    memories.set(window, {
      getItem: (key) => items.get(key) ?? null,
      setItem: (key, value) => items.set(key, String(value)),
      removeItem: (key) => items.delete(key),
    });
  }
  return memories.get(window);
};

const storageOf = (window) => {
  if (refused.has(window)) return memoryOf(window);
  try {
    const storage = window.sessionStorage;
    storage.getItem(indexKey); // throws where storage is blocked
    return storage;
  } catch {
    return memoryOf(window);
  }
};

const reported = new Set();

const isPlainObject = (v) => typeof v === "object" && v !== null && !Array.isArray(v);

/**
 * recordUrl is how a record names its entry: the path and the query,
 * without the fragment.
 */
const recordUrl = (url) => url.pathname + url.search;

/**
 * applyRecord decodes the record text for a page that declares the keys of
 * declared (key -> type descriptor), of build, at url, for visitor: it
 * returns key -> value for each value that decodes as its declared type. A
 * record that is not well-formed, of another build, for another URL or of
 * another visitor gives nothing; a value of another type, not decoding, or
 * of an undeclared key is left out alone.
 */
export const applyRecord = (text, declared, build, url, visitor) => {
  let record;
  try {
    record = JSON.parse(text);
  } catch {
    return {};
  }
  if (!isPlainObject(record) || Object.keys(record).sort().join() !== "build,url,values,visitor") return {};
  if (record.build !== build || record.url !== recordUrl(url) || record.visitor !== visitor || !isPlainObject(record.values)) return {};
  const values = {};
  for (const [key, typeText] of Object.entries(declared)) {
    const pair = Object.hasOwn(record.values, key) ? record.values[key] : undefined;
    if (!Array.isArray(pair) || pair.length !== 2 || pair[0] !== typeText) continue;
    try {
      values[key] = decodeValue(parseValueType(typeText), pair[1]);
    } catch {
      // Left out alone.
    }
  }
  return values;
};

/**
 * readIndex returns the entry keys that have records, oldest first.
 */
const readIndex = (storage) => {
  try {
    const index = JSON.parse(storage.getItem(indexKey) ?? "[]");
    return Array.isArray(index) ? index.filter((key) => typeof key === "string") : [];
  } catch {
    return [];
  }
};

const writeIndex = (storage, index) => storage.setItem(indexKey, JSON.stringify(index));

/**
 * remove removes the record of entryKey; an entry without one writes
 * nothing.
 */
const remove = (storage, entryKey) => {
  const index = readIndex(storage);
  if (!index.includes(entryKey)) return;
  storage.removeItem(recordPrefix + entryKey);
  writeIndex(storage, index.filter((key) => key !== entryKey));
};

/**
 * adopt keeps the records only when they are visitor's: otherwise, or for a
 * page whose tag cannot be read (null), every record goes; for the unknown
 * visitor ("?") they stay. Without records it writes nothing.
 */
const adopt = (storage, visitor) => {
  if (visitor === unknownVisitor) return;
  const index = readIndex(storage);
  if (index.length === 0 || (visitor !== null && storage.getItem(visitorKey) === visitor)) return;
  for (const key of index) storage.removeItem(recordPrefix + key);
  storage.removeItem(indexKey);
  storage.removeItem(visitorKey);
};

/**
 * adoptVisitor is adopt for the page shown, of the tag visitor: another
 * visitor's records leave the storage at once.
 */
export const adoptVisitor = (document, visitor) => adopt(storageOf(get(document, "defaultView")), visitor);

/**
 * write stores text for entryKey as the newest record, keeps
 * snapshotEntries, and on a full storage drops the oldest records one by
 * one and tries again; it throws when even alone the record does not fit,
 * and the storage then holds no record.
 */
const write = (storage, entryKey, text, visitor) => {
  adopt(storage, visitor);
  const index = readIndex(storage).filter((key) => key !== entryKey);
  while (index.length >= snapshotEntries) storage.removeItem(recordPrefix + index.shift());
  for (;;) {
    try {
      storage.setItem(visitorKey, visitor);
      // The index first: a record it does not name would never be dropped
      // (adopt, remove), also not for another visitor.
      writeIndex(storage, [...index, entryKey]);
      storage.setItem(recordPrefix + entryKey, text);
      return;
    } catch (error) {
      if (index.length > 0) {
        storage.removeItem(recordPrefix + index.shift());
        continue;
      }
      // Left for memory, where the window adopts from now on: the entry's
      // older record does not stay behind.
      storage.removeItem(recordPrefix + entryKey);
      throw error;
    }
  }
};

/**
 * snapshotLoss returns the first snapshot the visitor would lose by a render
 * that replaces the part of the page of document whose owners mine accepts,
 * as { key, signal }, or null: one that part alone declares (a layout that
 * stays keeps its own) and whose value is not the one the page was rendered
 * with. coming holds the snapshots of the page to show, key -> [TYPE,
 * VALUE], where the render keeps those it renders with the same value as
 * the page on screen; null where it keeps none (a move). It loses none that
 * it renders with the value entered, one that was saved.
 */
export const snapshotLoss = (document, mine, coming) => {
  for (const [key, e] of stateSignals(document, "s")) {
    const now = settledOf(e);
    if (keepsSnapshot(key, e, mine, coming) || sameValue(now, e.initial) || rendersWith(coming, key, e, now)) continue;
    return { key, signal: e.signal };
  }
  return null;
};

/** keepsSnapshot reports whether such a render keeps the snapshot key of entry e, whatever its value. */
export const keepsSnapshot = (key, e, mine, coming) => ![...e.decls].every((decl) => mine(decl.page)) || rendersWith(coming, key, e, e.initial);

/** rendersWith reports whether coming renders the snapshot key of entry e with value. */
const rendersWith = (coming, key, { typeText }, value) => {
  const [type, encoded] = coming?.get(key) ?? [];
  try {
    return type === typeText && sameValue(decodeValue(parseValueType(type), encoded), value);
  } catch {
    return false; // the page's binding reports it
  }
};

/**
 * storeSnapshot stores the real values of the page's snapshot signals for
 * the history entry entryKey at url, of build, for visitor; a page without
 * them, or whose tag is unknown, removes the entry's record. A record over
 * snapshotBytes is not stored and is reported once. A waiting write of the
 * focused field (Lazy, Debounce) is made first, as a handler makes it, so
 * the record holds what was typed, but for a page that stays (stays). A storage that refuses the write is
 * reported once and left for memory.
 */
export const storeSnapshot = (document, entryKey, url, build, visitor, stays = false) => {
  if (visitor === unknownVisitor) return;
  if (!stays) flushPending(document);
  const window = get(document, "defaultView");
  try {
    storeIn(storageOf(window), document, entryKey, url, build, visitor);
  } catch (error) {
    reportOnce(reported, "snapshots kept in memory: the session storage refused a write", error);
    refused.add(window);
    storeIn(memoryOf(window), document, entryKey, url, build, visitor);
  }
};

const storeIn = (storage, document, entryKey, url, build, visitor) => {
  const signals = stateSignals(document, "s");
  if (signals.size === 0 || visitor === null) {
    remove(storage, entryKey);
    return;
  }
  const values = {};
  for (const [key, e] of signals) values[key] = [e.typeText, encodeValue(parseValueType(e.typeText), settledOf(e))];
  const text = JSON.stringify({ build, url: recordUrl(url), visitor, values });
  if (text.length > snapshotBytes) {
    reportOnce(reported, `snapshot not stored: its record is longer than ${snapshotBytes} characters`);
    remove(storage, entryKey);
    return;
  }
  write(storage, entryKey, text, visitor);
};

/**
 * restoreSnapshot sets the page's snapshot signals from the record of
 * entryKey, when it is one for url, build and visitor, each value that
 * decodes. After a document load (inPlace false) a signal that changed
 * since the page was bound keeps its value: the visitor typed while the
 * load waited for the page list. A back or forward in place sets every live
 * one, also a layout's, which the page before changed, to what a document
 * load of the entry shows: the record's value, or the signal's initial one
 * where the record does not name it (no record: too long, dropped, another
 * visitor's). Records of another visitor are dropped first.
 */
export const restoreSnapshot = (document, entryKey, url, build, visitor, inPlace = false) => {
  const known = visitor !== unknownVisitor;
  if (!known && !inPlace) return;
  const storage = storageOf(get(document, "defaultView"));
  if (known) adopt(storage, visitor);
  const text = known ? storage.getItem(recordPrefix + entryKey) : null;
  if (text === null && !inPlace) return;
  const signals = stateSignals(document, "s");
  const declared = Object.fromEntries([...signals].map(([key, e]) => [key, e.typeText]));
  const values = text === null ? {} : applyRecord(text, declared, build, url, visitor);
  const encoded = (e, v) => JSON.stringify(encodeValue(parseValueType(e.typeText), v));
  for (const [key, e] of signals) {
    const named = Object.hasOwn(values, key);
    if (inPlace) e.signal.set(named ? values[key] : e.initial);
    else if (named && encoded(e, settledOf(e)) === encoded(e, e.initial)) e.signal.set(values[key]);
  }
};

/**
 * dropSnapshot removes the record of entryKey: a reload asks for the
 * server's state.
 */
export const dropSnapshot = (document, entryKey) => remove(storageOf(get(document, "defaultView")), entryKey);

/**
 * markTraversal notes that a back or forward to the entry entryKey at url
 * loads it as a document, for the next document (takeTraversal). An entry
 * without a record writes nothing.
 */
export const markTraversal = (document, entryKey, url) => {
  const storage = storageOf(get(document, "defaultView"));
  try {
    if (storage.getItem(recordPrefix + entryKey) !== null) storage.setItem(traversalKey, JSON.stringify({ key: entryKey, url: recordUrl(url) }));
  } catch {
    // The draft is lost; the load goes on.
  }
};

/**
 * takeTraversal returns, once, the entry key markTraversal noted for a
 * document at url, or null.
 */
const takeTraversal = (document, url) => {
  const storage = storageOf(get(document, "defaultView"));
  const text = storage.getItem(traversalKey);
  if (text === null) return null;
  storage.removeItem(traversalKey);
  try {
    const mark = JSON.parse(text);
    return typeof mark?.key === "string" && mark.url === recordUrl(url) ? mark.key : null;
  } catch {
    return null;
  }
};

/**
 * createEntry returns the history entry of the page on screen in document,
 * { key, url }, which the driver names, null for an entry of the
 * application, for the navigation of the program of build
 * (navigatePage.js). Its values are stored when the page is left in place
 * (store) or the document is hidden; a page shown by back or forward, in
 * place or as a document, gets them back; a reload drops them. visitor()
 * is the tag of the visitor the page on screen is of by now (visitor.js
 * visitorNow).
 *
 * - key() is the entry's key, null for none; forget() names none, for a
 *   page a document load replaces; moved(url) gives the entry the address
 *   a write of URL state made, which its record names; renewed() gives it
 *   the record of the page a move just showed in it, whose values are no
 *   more those of the page the entry had.
 * - shown(key, url, traversal) names the entry on screen after a page or
 *   an entry was shown; traversal: by back or forward, whose values are
 *   restored.
 * - started(key, url) names the entry of the document's own page once
 *   navigation runs: a document loaded by back or forward gets its values
 *   back, a reload drops them; a document of another visitor drops all. A
 *   back or forward the driver had to load as a document left a mark
 *   (markTraversal) that counts as one.
 */
export const createEntry = (document, build, visitor) => {
  const window = get(document, "defaultView");
  let entry = null;
  const store = () => entry !== null && storeSnapshot(document, entry.key, entry.url, build, visitor());
  window.addEventListener("pagehide", store);
  const shown = (key, url, traversal = false) => {
    entry = key === null || key === undefined ? null : { key, url: new URL(url) };
    if (traversal && entry !== null) restoreSnapshot(document, key, entry.url, build, visitor(), true);
  };
  const started = (key, url) => {
    adoptVisitor(document, visitor());
    const type = window.performance?.getEntriesByType?.("navigation")?.[0]?.type;
    const traversed = takeTraversal(document, new URL(url));
    shown(key, url);
    if (entry === null) return;
    if (traversed !== null || type === "back_forward") restoreSnapshot(document, traversed ?? key, entry.url, build, visitor());
    else if (type === "reload") dropSnapshot(document, entry.key);
  };
  return {
    key: () => entry?.key ?? null,
    store,
    forget() {
      entry = null;
    },
    moved(url) {
      if (entry !== null) entry.url = new URL(url);
    },
    renewed() {
      if (entry !== null) storeSnapshot(document, entry.key, entry.url, build, visitor(), true);
    },
    shown,
    started,
  };
};
