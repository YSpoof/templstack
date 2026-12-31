// Storage signals (add-storage-signals): signals declared with LocalStorage
// and SessionStorage keep their value in the browser's storage, as the JSON
// text of the wire encoding under the key given; Memory keeps that text in
// the window's memory alone, until the document loads again
// (memory-state-shared-by-a-document); Broadcast is Memory shared by the
// open tabs, and Leader a bool the browser alone sets, true in one of them
// (tabState.js). Every declaration of one
// area and key in a page is one signal, read while the page is bound: the
// declaration's own signal (decodeSignal's, in ctx.signals) keeps the
// server's initial value, and storedOf maps it to the page's storage
// signal, which every expression uses. A shard answer that declares it
// again gets a new own signal (wire.js), mapped again by area and key, so
// nothing of it is kept or asked for again. A value read from storage is
// untrusted input: it is decoded as strictly as a server payload, except
// that a bare JSON number another script wrote reads for an int or a
// float64, and anything else reads as the initial value.

import { own, signalInfo } from "./wire.js";
import { check, decodeValue, encodeValue, storedNumbers } from "./wireValues.js";
import { signal } from "./reactive.js";
import { storedState } from "./reactiveReads.js";
import { leaderSignal, readOnly, shareValue } from "./tabState.js";
import { reportOnce } from "./urlState.js";

/**
 * storedBytes is the longest JSON text kept under a key of a storage area,
 * in UTF-16 code units (testdata/limits.json), and the longest one sent to
 * the other tabs (tabState.js); memory has no limit.
 */
export const storedBytes = 65536;

/**
 * storageKinds are the kinds of a signal entry's binding member that name a
 * storage area: l localStorage, t sessionStorage, m the window's memory, b
 * memory the open tabs share, e whether this tab leads, by name
 * (testdata/markers.json, signalBindings).
 */
export const storageKinds = ["l", "t", "m", "b", "e"];
const areaNames = { l: "localStorage", t: "sessionStorage" };
/** inStorage reports whether area is the browser's, with its quota, not the window's memory. */
const inStorage = (area) => Object.hasOwn(areaNames, area);

/**
 * isStorageKey reports whether key may name a storage signal: an ASCII
 * letter, then ASCII letters, digits, ".", "_", "-" and ":", at most 64
 * bytes, not starting with "templstack" in any case, the prefix of the
 * runtime's own keys (testdata/names.json, storedKeys).
 */
export const isStorageKey = (key) => typeof key === "string" && /^[A-Za-z][A-Za-z0-9._:-]{0,63}$/.test(key) && !key.toLowerCase().startsWith("templstack");

/**
 * storedOf maps each declaration's own signal to the page's storage signal
 * of its area and key.
 */
export const storedOf = new WeakMap();

// ---------------------------------------------------------------------------
// The storage areas, with memory in place of what the browser refuses

/**
 * memories holds per window, for each area, the keys the browser refused to
 * store (blocked storage, a full quota): key -> text, null for removed; and
 * for m every key set: key -> { typeText, text }, with the type of the
 * declaration that set it. They outlive the page, so a navigation in place,
 * also one that swaps the body, keeps them; a document load starts without.
 * reported holds the failures reported once. m never drops a key: a key may
 * be computed, so it grows with the keys set (docs/storedstate.md).
 */
const memories = new WeakMap();
const noWindow = {};

const memoryOf = (view) => {
  if (!memories.has(view)) memories.set(view, { l: new Map(), t: new Map(), m: new Map(), reported: new Set() });
  return memories.get(view);
};

const refused = (memory, area, error) => reportOnce(memory.reported, `storage ${areaNames[area]} kept in memory: the browser refused it`, error);

/**
 * areaOf returns the storage object of area, or null where it is blocked.
 */
const areaOf = (view, area) => {
  try {
    return view[areaNames[area]];
  } catch {
    return null;
  }
};

/**
 * readText returns the text under entry's key in its area, or null: in
 * memory also for text set by a declaration of another type.
 */
const readText = (view, { area, key, typeText, shared }) => {
  if (area === "b") return shared.text();
  const memory = memoryOf(view);
  if (area === "m") {
    const kept = memory.m.get(key);
    return kept?.typeText === typeText ? kept.text : null;
  }
  if (memory[area].has(key)) return memory[area].get(key);
  try {
    return view[areaNames[area]].getItem(key);
  } catch (error) {
    refused(memory, area, error);
    return null;
  }
};

/**
 * writeText stores text under entry's key in its area, or removes the key
 * for null; memory keeps the entry's type with it.
 */
const writeText = (view, { area, key, typeText, shared }, text) => {
  if (area === "b") {
    shared.share(text);
    return;
  }
  const memory = memoryOf(view);
  if (area === "m") {
    memory.m.set(key, { typeText, text });
    return;
  }
  try {
    const storage = view[areaNames[area]];
    if (text === null) storage.removeItem(key);
    else storage.setItem(key, text);
    memory[area].delete(key);
  } catch (error) {
    refused(memory, area, error);
    memory[area].set(key, text);
  }
};

// ---------------------------------------------------------------------------
// The page's storage signals

/**
 * registries holds per page (ctx.top, the whole page's owner, also inside
 * the page region, else ctx.page) its storage signals, "AREA KEY" ->
 * entry, and the problems reported once. An entry is { area, key, signal,
 * type, typeText, initial, initialText, lastText, held, shared }: lastText
 * is the text storage holds as last read or written, held the value last
 * read or written, which the write back skips, shared the part of the page
 * in a value of the open tabs (tabState.js shareValue). A leader's signal is
 * the window's: its entry has neither text nor value.
 */
const registries = new WeakMap();

/**
 * apply sets entry's signal from text read from storage (null: none): the
 * decoded value, or the initial value for text that is missing, too long
 * (in a storage area), not JSON or not of the type. Nothing is written back.
 */
const apply = (entry, text) => {
  let value = entry.initial;
  if (text !== null && (text.length <= storedBytes || !inStorage(entry.area))) {
    try {
      value = decodeValue(entry.type, storedNumbers(entry.type, JSON.parse(text)));
    } catch {
      // The initial value; the key stays as it is until the next write.
    }
  }
  entry.lastText = text ?? entry.initialText;
  entry.held = value;
  entry.signal?.set(value);
  return value;
};

/**
 * write stores entry's value: in a storage area its initial value removes
 * the key and text over storedBytes is not written (reported once); memory
 * keeps every value, of any length; the text storage holds already writes
 * nothing.
 */
const write = (view, registry, entry, value) => {
  if (value === entry.held) return;
  entry.held = value;
  const text = JSON.stringify(encodeValue(entry.type, value));
  if (text === entry.lastText) return;
  // Memory is the window's own, as any signal's value: no quota to protect.
  // It keeps the current value once set: another page of the document may
  // declare the key with another initial value.
  const inMemory = !inStorage(entry.area);
  if (!inMemory && text.length > storedBytes) {
    reportOnce(registry.reported, `storage ${JSON.stringify(entry.key)} not written: its text is longer than ${storedBytes} characters`);
    return;
  }
  // First: a shared value may be refused, which applies the one held again.
  entry.lastText = text;
  writeText(view, entry, text === entry.initialText && !inMemory ? null : text);
};

/**
 * pageOf returns the owner of the whole page of ctx: a storage signal
 * declared in the page region and in a layout is one, and outlives a region
 * shown in place of another (region.js).
 */
const pageOf = (ctx) => ctx.top ?? ctx.page;

/**
 * registryOf returns the registry of ctx's page, created with the page's
 * listeners: a storage event of an area and key sets its signal (a key of
 * null, a cleared area, every key of it), and a page shown again from the
 * back-forward cache reads every key again.
 */
const registryOf = (ctx) => {
  const page = pageOf(ctx);
  if (registries.has(page)) return registries.get(page);
  const registry = { entries: new Map(), reported: new Set() };
  registries.set(page, registry);
  const view = ctx.view;
  if (typeof view?.addEventListener !== "function") return registry;
  const listeners = {
    storage: (e) => {
      const area = Object.keys(areaNames).find((a) => e.storageArea !== null && e.storageArea === areaOf(view, a));
      if (area === undefined) return;
      // The other tab's write is the truth now, also for a key this window
      // kept in memory.
      const memory = memoryOf(view)[area];
      if (e.key === null) memory.clear();
      else memory.delete(e.key);
      for (const entry of registry.entries.values()) {
        if (entry.area === area && (e.key === null || e.key === entry.key)) apply(entry, e.key === null ? null : e.newValue);
      }
    },
    pageshow: (e) => {
      if (!e.persisted) return;
      for (const entry of registry.entries.values()) if (entry.area !== "e") apply(entry, readText(view, entry));
    },
  };
  for (const [type, listener] of Object.entries(listeners)) {
    view.addEventListener(type, listener);
    page.onDispose(() => view.removeEventListener(type, listener));
  }
  return registry;
};

/**
 * openEntry gives entry, of the first declaration of its area and key in
 * ctx's page, its signal: a leader's is the window's, any other is read from
 * storage and writes its changes back.
 */
const openEntry = (registry, entry, ctx) => {
  const view = ctx.view ?? noWindow;
  if (entry.area === "e") {
    entry.signal = storedState(leaderSignal(view, entry.key, ctx.page));
    return;
  }
  const page = pageOf(ctx);
  if (entry.area === "b") {
    entry.shared = shareValue(view, entry.key, entry.typeText, (text) => apply(entry, text));
    page.onDispose(entry.shared.leave);
  }
  entry.signal = storedState(signal(apply(entry, readText(view, entry))));
  // The real value, never a guess (an optimistic layer); the first run
  // reads the held value and writes nothing.
  own({ ...ctx, owner: page }, () => write(view, registry, entry, entry.signal.value()), `storage ${entry.key}`);
};

/**
 * bindStorage binds the declaration s of a storage signal, whose entry's
 * binding member is [KIND, KEY]: the first declaration of the area and key
 * in the page reads storage and creates the page's storage signal, which
 * writes its changes back; later ones of the same type and initial value
 * map to it (storedOf). A malformed binding, or a declaration that
 * disagrees, is reported once, and s works in memory from its initial
 * value. A leader is a bool that starts false, and s itself, which a page
 * the browser renders shows, is read-only too. It returns s.
 */
export const bindStorage = (s, binding, ctx) => {
  const registry = registryOf(ctx);
  const [area, key] = Array.isArray(binding) ? binding : [];
  try {
    check(Array.isArray(binding) && binding.length === 2 && storageKinds.includes(area) && isStorageKey(key), `malformed binding ${JSON.stringify(binding)}`);
    const info = signalInfo.get(s);
    check(area !== "e" || (info.typeText === "b" && info.initial === false), `leader ${key} of type ${info.typeText}, initial ${JSON.stringify(info.initial)}`);
    const initialText = JSON.stringify(info.initial);
    const name = `${area} ${key}`;
    let entry = registry.entries.get(name);
    if (entry === undefined) {
      entry = { area, key, type: info.type, typeText: info.typeText, initial: decodeValue(info.type, info.initial), initialText };
      openEntry(registry, entry, ctx);
      signalInfo.set(entry.signal, { ...info });
      registry.entries.set(name, entry);
    }
    check(entry.typeText === info.typeText && entry.initialText === initialText, `storage ${key} declared with another type or initial value`);
    if (area === "e") {
      // Each page that declares it keeps the lead, not the first alone.
      leaderSignal(ctx.view ?? noWindow, key, ctx.page);
      readOnly(ctx.view ?? noWindow, s, key);
    }
    storedOf.set(s, entry.signal);
  } catch (error) {
    reportOnce(registry.reported, `storage binding ${JSON.stringify(key ?? null)} skipped`, error);
  }
  return s;
};
