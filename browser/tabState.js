// What the open tabs of the origin share: the value of a signal declared
// with rx.Broadcast (storageState.js binds it, kind b), and which tab leads
// for a name, the signal of rx.Leader (kind e). Both belong to the window, and
// a document load starts anew. A navigation in place keeps a value, and the
// lead while the page it shows declares the name (leaderSignal).
//
// Each value travels with its clock, the counter of the set and the id of
// the tab that made it, and of two values the later one counts: the higher
// counter, then the greater tab id. So the tabs end with one value in
// whatever order the messages come, several answers to one question do no
// harm, and no tab decides for the others. The messages, on the channel
// "state" (tabChannel.js):
//
//   set  { key, type, text, counter, tab }  the JSON text of the encoded
//        value, with the signal's type and its clock: after a set, as the
//        answer to an ask, and by a tab shown again from the back-forward
//        cache, for a tab that asked while nobody could answer
//   ask  { keys }  at most askedKeys of them: a tab that declares a key
//        first, or is shown again from the back-forward cache
//
// An answer comes in a later task than the bind that asked: the page shows
// the initial value until then, and data-templstack-stored is set before
// (runtime.js), so a style that waits for it cannot hide that. A value
// another tab set is a change like any other: the Effects that watch it run
// in every tab, and a shard that takes it asks again in every tab, a deferred
// one maybe twice at load, with the initial value and with the answer's.
//
// Any script of the origin can send here, and no other: a message is
// checked as a stored value is, and what is not a later value of a declared
// key is dropped. A forged one can thus do what the page's own code can, set
// a shared signal to a value of its type, and one thing more: with the last
// counter (lastCounter) it pins that value in every tab whose id is not
// greater than the one it gives, until those tabs close. No bound on the
// counter prevents it: a tab opened late, at 0, could not tell a forged
// counter from an answer. It cannot give a value of another type or a longer
// one, make a tab keep a key it does not declare, or make a page fail. An
// ask is not paced: a script that sends many makes the tabs answer as many.

import { signal } from "./reactive.js";
import { storedBytes } from "./storageState.js";
import { openTabChannel } from "./tabChannel.js";
import { leadTab } from "./tabLock.js";
import { put, replaceSet, reportOnce } from "./urlState.js";
import { decodeValue, isPlainObject, parseValueType } from "./wireValues.js";

/** askedKeys is how many keys one ask may name; a longer one is not answered. */
export const askedKeys = 64;

const tabForm = /^[0-9a-f]{32}$/;
// Not randomUUID, which plain HTTP outside localhost lacks.
const newTabId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, "0")).join("");

/** lastCounter is the greatest counter a clock can hold. */
const lastCounter = Number.MAX_SAFE_INTEGER;

/** nobody is what a key holds until a tab sets it. */
const nobody = { type: null, text: null, counter: 0, tab: "" };

/**
 * windows holds per window { tab, channel, values, asking, leaders, reported }:
 * the tab's id; its channel, null until the first shared value; the values
 * by key, only of keys a page of the window declared; the keys to ask for
 * once the task is over; the leaders by name (leaderSignal); the problems reported
 * once. A value is { key, type, held, show }: the type of its last
 * declaration; what it holds, { type, text, counter, tab }; and what shows a
 * text another tab sent on the page, null while no page on screen declares
 * the key.
 */
const windows = new WeakMap();

const stateOf = (view) => {
  if (!windows.has(view)) windows.set(view, { tab: newTabId(), channel: null, values: new Map(), asking: new Set(), leaders: new Map(), reported: new Set() });
  return windows.get(view);
};

// ---------------------------------------------------------------------------
// Shared values

/** isLater reports whether the clock of a comes after the one of b. */
const isLater = (a, b) => a.counter > b.counter || (a.counter === b.counter && a.tab > b.tab);

/**
 * send tells the other tabs what value holds, once a tab set it: not a text
 * too long for them (shareValue).
 */
const send = (state, { key, held: { type, text, counter, tab } }) => {
  if (counter > 0 && text.length <= storedBytes) state.channel.post("set", { key, type, text, counter, tab });
};

const ask = (state, keys) => {
  for (let i = 0; i < keys.length; i += askedKeys) state.channel.post("ask", { keys: keys.slice(i, i + askedKeys) });
};

/** askSoon asks for key with the other keys the page declares in this task. */
const askSoon = (state, key) => {
  if (state.asking.size === 0) {
    queueMicrotask(() => {
      ask(state, [...state.asking]);
      state.asking.clear();
    });
  }
  state.asking.add(key);
};

/** decodes reports whether text is the JSON text of a value of type. */
const decodes = (type, text) => {
  try {
    decodeValue(parseValueType(type), JSON.parse(text));
    return true;
  } catch {
    return false;
  }
};

/** heldOf returns what value holds of its declared type: a value of another type is not this declaration's, so any of its type counts. */
const heldOf = (value) => (value.held.type === value.type ? value.held : nobody);

/** adopt takes the value of a set message when it is a later one of a declared key. */
const adopt = (state, { key, type, text, counter, tab }) => {
  const value = state.values.get(key);
  if (value === undefined || type !== value.type) return;
  if (!Number.isSafeInteger(counter) || counter <= 0 || typeof tab !== "string" || !tabForm.test(tab)) return;
  // The clock first: most messages end here, before their text is read.
  if (!isLater({ counter, tab }, heldOf(value))) return;
  if (typeof text !== "string" || text.length > storedBytes || !decodes(type, text)) return;
  value.held = { type, text, counter, tab };
  value.show?.(text);
};

/** answer sends what this tab holds of the keys asked for. */
const answer = (state, { keys }) => {
  if (!Array.isArray(keys) || keys.length > askedKeys) return;
  for (const key of new Set(keys)) {
    const value = state.values.get(key);
    if (value !== undefined) send(state, value);
  }
};

const openChannel = (view, state) =>
  openTabChannel(view, "state", {
    onMessage: (kind, payload) => {
      if (!isPlainObject(payload)) return;
      if (kind === "set") adopt(state, payload);
      else if (kind === "ask") answer(state, payload);
    },
    // The others may have missed this tab's values as it missed theirs: a
    // tab opened meanwhile found nobody to answer, and never asks again.
    onRestore: () => {
      ask(state, [...state.values.keys()]);
      for (const value of state.values.values()) send(state, value);
    },
  });

/**
 * shareValue declares key with the values of type typeText for a page of
 * view, and returns { text, share, leave }: text() is the text of the value
 * the window holds, null for none of that type; share(text) is a set in this
 * tab, which the others get; leave() ends the page's part. show(text) gets
 * each value another tab set, checked, until then.
 *
 * After the last counter a set keeps it, and is later by a greater tab id
 * alone. One that is not would be dropped by the others, so it is by this
 * tab too: show gets the value held again, and the tabs stay at one value.
 *
 * Text longer than storedBytes stays in this tab, reported once, and keeps
 * the clock it had, nobody's after a value of another type, so a later clock
 * from any tab replaces it. That is the next set of a tab that knows the
 * clock kept. One that does not, since this tab made its last set while
 * cached, may set the same counter, which the greater tab id decides: this
 * tab may then keep its text until that tab's second set.
 */
export const shareValue = (view, key, typeText, show) => {
  const state = stateOf(view);
  state.channel ??= openChannel(view, state);
  if (!state.values.has(key)) state.values.set(key, { key, type: null, held: nobody, show: null });
  const value = state.values.get(key);
  if (value.type !== typeText) askSoon(state, key);
  value.type = typeText;
  value.show = show;
  return {
    text: () => (value.held.type === typeText ? value.held.text : null),
    share: (text) => {
      if (text.length > storedBytes) {
        reportOnce(state.reported, `the shared signal ${JSON.stringify(key)} not sent to the other tabs: its text is longer than ${storedBytes} characters`);
        value.held = { ...heldOf(value), type: typeText, text };
        return;
      }
      const next = { type: typeText, text, counter: Math.min(value.held.counter + 1, lastCounter), tab: state.tab };
      if (!isLater(next, heldOf(value))) {
        show(value.held.text);
        return;
      }
      value.held = next;
      send(state, value);
    },
    leave: () => {
      if (value.show === show) value.show = null;
    },
  };
};

// ---------------------------------------------------------------------------
// The leading tab

/**
 * readOnly refuses every write of s, a signal of the leader name, by the
 * page's code: a handler, an Effect function, a bound field. It is reported
 * once and changes nothing; the runtime itself writes s with put.
 */
export const readOnly = (view, s, name) => {
  const refuse = () => reportOnce(stateOf(view).reported, `the leader signal ${JSON.stringify(name)} is read-only`);
  replaceSet(s, refuse);
  s.optimistic = refuse;
};

/**
 * settleLead asks for the lead of leader, or gives it up, or its place in
 * the queue, when no page on screen declares the name any more.
 */
const settleLead = (view, leader) => {
  if (leader.pages.size > 0) leader.lead ??= leadTab(view, `lead.${leader.name}`, (leads) => put(leader.signal, leads));
  else {
    leader.lead?.release();
    leader.lead = null;
  }
};

/**
 * leaderSignal returns the window's signal of the leader name, true while
 * this tab leads (tabLock.js), and declares it for page, the owner of the
 * layouts or of the page region (ctx.page). The first page asks for the
 * lead, and the window keeps it, or waits for it, while a page on screen
 * declares the name: a layout across its pages, a page until a navigation in
 * place shows one without it, since the code that did the work of the lead
 * is gone with it. A page is released before the next one is bound, in one
 * task, so that is told in a microtask after: two pages that declare the
 * name hand it on.
 *
 * A leader is { name, signal, pages, lead }: lead is leadTab's, or null.
 */
export const leaderSignal = (view, name, page) => {
  const { leaders } = stateOf(view);
  if (!leaders.has(name)) {
    const s = signal(false);
    readOnly(view, s, name);
    leaders.set(name, { name, signal: s, pages: new Set(), lead: null });
  }
  const leader = leaders.get(name);
  if (!leader.pages.has(page)) {
    leader.pages.add(page);
    page.onDispose(() => {
      leader.pages.delete(page);
      queueMicrotask(() => settleLead(view, leader));
    });
    settleLead(view, leader);
  }
  return leader.signal;
};
