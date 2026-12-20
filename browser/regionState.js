// The page region's State across a navigation that changes a render key
// and stays on the page, where the server keeps it (render.KeepState,
// experimental, off in every release: keepsState).
//
// THE INVARIANT: A VALUE MOVES ONLY FROM A STATE TO ITSELF. The old entry
// and the new entry at the same position of the region's list of States
// (member k of the server's table, $.seed in a view) must both be
// keepable (keys not null), with the same identity, the same type and the
// same site, none of the new entry's keys changed, and every entry before
// them must agree too: once two entries differ, the same position proves
// nothing (two instances of one component shift together). Anything else:
// that State starts again from its seed, as a fresh load shows it
// (internal/templgen/statekeys.go says which States are keepable).
//
// The region is rendered again, by the server or by the page's view, from
// the States' seeds; then each State the invariant allows takes the value
// it had. The open dialogs and popovers, the focus and its selection are
// kept by id (carryView.js), not the scroll.
//
// Where the server does not say it keeps them, a navigation that changes a
// render key keeps nothing, as a fresh load.

import { readKeepState } from "./bind.js";
import { noteView, restoreView } from "./carryView.js";
import { untracked } from "./reactive.js";
import { readFlag, readQuery, stateSignals, withoutUrlState } from "./urlState.js";
import { encodeValue, parseValueType, registryKey, sameEncoded, seedKeys, signalInfo, varied } from "./wire.js";

/** keeps holds, per document, what keepsState read. */
const keeps = new WeakMap();

/**
 * keepsState reports whether the server of document keeps the page
 * region's States across a navigation that changes a render key: its
 * script element's mark (bind.js readKeepState), read once per document.
 */
export const keepsState = (document) => {
  if (!keeps.has(document)) keeps.set(document, readKeepState(document));
  return keeps.get(document);
};

/**
 * viewStates returns the States of a page region its view rendered, whose
 * signals the render declared in signals: [{ id, typeText, site, keys }]
 * in render order, as member k lists a server's (signalTable.js
 * checkKeep): keys null for one made in a body of an if, a for or a switch
 * case (wire.js varied).
 */
export const viewStates = (signals) => {
  const states = [];
  for (const s of signals.values()) {
    const info = signalInfo.get(s);
    if (info === undefined || !seedKeys.has(s) || typeof info.id !== "string" || !info.id.startsWith("0:")) continue;
    const { keys, site } = seedKeys.get(s);
    states.push({ id: info.id, typeText: info.typeText, site, keys: varied.has(s) ? null : keys });
  }
  return states.sort((a, b) => order(a.id) - order(b.id));
};

/** order is the number N of a region identity "0:N". */
const order = (id) => Number(id.slice(2));

/**
 * valueAt returns the value of URL state key, bound as entry says
 * (urlState.js stateSignals), at url, encoded.
 */
const valueAt = (url, key, { typeText, flag, initial }) => {
  const query = url.search.slice(1);
  return JSON.stringify(encodeValue(parseValueType(typeText), flag ? readFlag(query, key) : readQuery(query, key, typeText, initial)));
};

/**
 * noteKeep returns what a navigation from the address from to the address
 * to keeps of region, the page region on screen of document (region.js
 * regionOf), before its swap: null unless the server keeps State
 * (keepsState), both name the same page (equal without the page's URL
 * state) with another value of some key, and the region's States are
 * known. Else { states, signals, changed, known, view,
 * page, noted, dev }: the region's States, the signal of each the registry
 * holds by identity, the keys whose value changed, the keys the page binds,
 * the open dialogs and the focus (carryView.js noteView, without the
 * scroll), the page for the development note and the pages of document
 * noted already, and dev.
 */
export const noteKeep = (region, document, from, to, dev) => {
  if (!keepsState(document) || region === null || (region.states ?? null) === null) return null;
  const entries = stateSignals(document, "q");
  const known = [...entries.keys()];
  if (from.origin !== to.origin || withoutUrlState(from, known) !== withoutUrlState(to, known)) return null;
  const changed = new Set(known.filter((key) => valueAt(from, key, entries.get(key)) !== valueAt(to, key, entries.get(key))));
  if (changed.size === 0) return null;
  const signals = new Map();
  for (const { id } of region.states) {
    const s = region.parent.signals.get(registryKey(id));
    if (signalInfo.has(s)) signals.set(id, s);
  }
  if (!noted.has(document)) noted.set(document, new Set());
  return { states: region.states, signals, changed, known, view: noteView(document, false), page: to.pathname, noted: noted.get(document), dev };
};

/**
 * noted holds, per document, the pages the development note was given
 * for, once each.
 */
const noted = new WeakMap();

/**
 * sameEntry reports whether old, the entry at a position of the old list
 * (undefined beyond its end), and now, the one at that position of the new
 * list, agree: the same identity, site, type and keepable-ness. Where two
 * entries first disagree, the States before them were made the same way
 * and those at and after them may stand for other things.
 */
const sameEntry = (old, now) => old !== undefined && old.id === now.id && old.site === now.site && old.typeText === now.typeText && (old.keys === null) === (now.keys === null);

/**
 * keptSignals returns, for keep (noteKeep, or null) and states, the States
 * of the new render of the region, the signals of the old region whose
 * value the new one keeps, by registry key: up to the first position where
 * the old and the new list disagree (sameEntry; also where the old list
 * ends), each keepable State of a type the wire carries (not "?") whose
 * seed reads only keys the page binds and the navigation did not change;
 * none at or after that position, which development mode says once per
 * page.
 */
export const keptSignals = (keep, states) => {
  const kept = new Map();
  if (keep === null || states === null) return kept;
  for (const [i, now] of states.entries()) {
    if (!sameEntry(keep.states[i], now)) {
      noteDiffers(keep, now);
      break;
    }
    const s = keep.signals.get(now.id);
    if (s !== undefined && now.keys !== null && now.typeText !== "?" && now.keys.every((key) => keep.known.includes(key) && !keep.changed.has(key))) kept.set(registryKey(now.id), s);
  }
  return kept;
};

/**
 * noteDiffers says in development, once per page, that now is the first
 * State that differs from the one at its place in the last render: it and
 * every State after it start again.
 */
const noteDiffers = (keep, now) => {
  if (!keep.dev || keep.noted.has(keep.page)) return;
  keep.noted.add(keep.page);
  console.error(`templstack: the State ${now.id} of the page ${keep.page} is the first that differs from the State at its place in the last render (a State declared under a condition before it came or went, or another component there): it and every State after it start again from their seeds across a navigation that changes a render key; declare the States under a condition after the others`);
};

/**
 * carryKept gives the signals of a region its view rendered with the
 * context prepared (region.js prepareRegion) the values of the kept ones
 * that differ from the seeds it rendered, after the render and before the
 * bind: its bindings that read one write on their first run (wire.js
 * readsKept), a shard given one asks once (runtime.js bindShard), as on a
 * region the server rendered (wire.js decodeSignal), and no effect, made at
 * the bind, sees a change.
 */
export const carryKept = (prepared, kept) => {
  for (const [key, old] of kept) {
    const s = prepared.signals.get(key);
    if (s === undefined) continue;
    const { type } = signalInfo.get(s);
    const value = untracked(() => old.value());
    if (sameEncoded(encodeValue(type, value), encodeValue(type, untracked(() => s.value())))) continue;
    s.set(value);
    prepared.redeclaration.kept.add(s);
  }
};

/**
 * restoreKept opens again the dialogs and popovers keep noted and gives
 * the focus and its selection back, once the new region is bound.
 */
export const restoreKept = (document, keep) => {
  if (keep !== null) restoreView(document, keep.view);
};
