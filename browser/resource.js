// Resources (add-resources): a template reads a resource, a named server
// function, with Get; translated code reads the page's cache of results,
// one entry per name and encoded arguments ("set"), filled from member r of
// a signal table (signalTable.js) and by POST /_templstack/resource/NAME,
// whose body is the argument arrays of 1 to maxSets sets and whose answer
// holds one item per set: [TYPE, VALUE], or [STATUS] for a set that failed.
// A read of an entry without a value throws a NotYet (reactive.js): its
// binding keeps what it shows and runs again when the answer lands. The sets
// a page wants go out in one request per name once the update is over
// (whenFlushed), or once the resource's debounce passed without a new want;
// those no binding shows by then are dropped. A refresh, from a handler or
// a mutation's answer, asks again for every set the page shows.

import { follow } from "./expr.js";
import { announceFailure } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { awaitRun } from "./device.js";
import { isShardName } from "./policy.js";
import { failure, post, redirectOf } from "./procedure.js";
import { NotYet, bookkeeping, computed, observed, runtimeState, signal, untracked, whenFlushed } from "./reactive.js";
import { optionLimits } from "./shardMarker.js";
import { keyOf, reportSkipped } from "./signalTable.js";
import { staleAnswer, staleText } from "./stale.js";
import { check, decodeTyped, encodeArgument } from "./wire.js";

const resourcePath = "/_templstack/resource/";

/**
 * maxSets is how many sets one request carries at most, the server's
 * maxResourceSets (ui/resourceserve.go).
 */
export const maxSets = 32;

/**
 * maxUnshown is how many sets with a value that nothing shows a name keeps:
 * beyond it the oldest leave the cache, so a polled shard whose results
 * vary or a debounced search does not grow it for the page's life.
 */
export const maxUnshown = 256;

/**
 * resourceHeader names the resources a procedure's or form's answer
 * refreshed (cx.Refresh), joined by ",".
 */
export const resourceHeader = "X-Templstack-Resources";

/** none is the value of an entry that has none yet. */
const none = Symbol("no value");

/**
 * gone is the value of an entry the cache dropped: a derived value that
 * read it reads again, so it asks for a fresh entry instead of keeping the
 * dropped one's value or wait.
 */
const gone = Symbol("dropped");

/**
 * resourceCache returns the cache of the page whose owner is page, bound at
 * root, whose requests go through fetch: names maps each resource name to
 * its state. Releasing the page aborts its requests, stops its timers and
 * stops every handler that waits for one of its sets.
 */
export const resourceCache = (page, root, fetch) => {
  const cache = { root, fetch, names: new Map(), controller: new AbortController(), refreshes: 0 };
  page.onDispose(() => {
    cache.controller.abort();
    const left = released();
    for (const state of cache.names.values()) {
      clearTimeout(state.timer);
      state.timer = null;
      for (const entry of state.entries.values()) for (const waiter of entry.waiters.splice(0)) waiter.reject(left);
    }
  });
  return cache;
};

/**
 * released is the error of a wait whose page was left: it stops the
 * awaiting handler, as a procedure call's (disposed: nothing reports it).
 */
const released = () => Object.assign(new Error("templstack: the resource's page was released"), { disposed: true });

/**
 * stateOf returns the state of resource name in cache: its entries, key ->
 * { key, args, cell, version, waiting, forced, waiters }; queued, the
 * entries for the next request; lost, the entries a failure left without a
 * value; the debounce timer; later, the work asked for once the update is
 * over ("send", "sweep"); calls, the number of entries waiting for an
 * answer, and failed, the text of the last failure, which every reader of
 * the name shares (Pending, Failed). words are the options of the first
 * capture, null before one. refreshed is the cache's count of refreshes at
 * the name's last one (resourceStamp).
 */
const stateOf = (cache, name) => {
  let state = cache.names.get(name);
  if (state !== undefined) return state;
  const calls = runtimeState(signal(0));
  state = {
    name,
    cache,
    words: null,
    debounce: 0,
    refreshed: 0,
    entries: new Map(),
    queued: new Set(),
    lost: new Set(),
    timer: null,
    later: new Set(),
    calls,
    failed: runtimeState(signal("")),
    pending: computed(() => calls.get() > 0, `resource ${name}`),
    view: null,
  };
  cache.names.set(name, state);
  return state;
};

/**
 * entryOf returns the entry of the encoded arguments args, created without
 * a value when there is none.
 */
const entryOf = (state, args) => {
  const key = keyOf(args);
  let entry = state.entries.get(key);
  if (entry === undefined) {
    entry = { key, args, cell: signal(none), version: 0, waiting: false, forced: false, waiters: [] };
    state.entries.set(key, entry);
  }
  return entry;
};

const peek = (entry) => untracked(() => entry.cell.get());
const count = (state, n) => bookkeeping(() => state.calls.set(state.calls.get() + n));

/**
 * want queues entry for the next request of its name: once the update is
 * over, or now (a handler's fetch, a refresh), else after the debounce,
 * restarted by each new want.
 */
const want = (state, entry, now = false) => {
  if (state.cache.controller.signal.aborted) return;
  state.lost.delete(entry);
  if (!entry.waiting) {
    entry.waiting = true;
    count(state, 1);
  }
  state.queued.add(entry);
  if (now || state.debounce === 0) {
    afterUpdate(state, "send");
    return;
  }
  clearTimeout(state.timer);
  state.timer = setTimeout(() => send(state), state.debounce);
};

/** settle ends entry's wait. */
const settle = (state, entry) => {
  if (!entry.waiting) return;
  entry.waiting = false;
  count(state, -1);
};

/**
 * forget removes entry from the cache: an answer for it is ignored, and
 * what read it reads again when next read.
 */
const forget = (state, entry) => {
  state.entries.delete(entry.key);
  state.queued.delete(entry);
  state.lost.delete(entry);
  settle(state, entry);
  bookkeeping(() => entry.cell.set(gone));
};

/**
 * wanted reports whether entry is still read: by a binding the page shows,
 * or by a handler that waits for it or stopped at it (force).
 */
const wanted = (entry) => entry.forced || entry.waiters.length > 0 || observed(entry.cell);

/**
 * land gives entry value: its readers run again, its waiters go on.
 */
const land = (state, entry, value) => {
  state.lost.delete(entry);
  bookkeeping(() => entry.cell.set(value));
  settle(state, entry);
  for (const waiter of entry.waiters.splice(0)) waiter.resolve(value);
};

/**
 * fail ends entry's wait with error. An entry left without a value is lost:
 * a read does not ask for it again, so a binding that reads the name's
 * state too does not ask in a loop; a refresh asks, and once an update
 * ends with nothing showing it, it leaves the cache (sweep), so a later
 * read asks again.
 */
const fail = (state, entry, error) => {
  if (peek(entry) === none) state.lost.add(entry);
  settle(state, entry);
  for (const waiter of entry.waiters.splice(0)) waiter.reject(error);
};

/**
 * trim drops the oldest of state's entries with a value that nothing shows
 * or waits for, beyond maxUnshown.
 */
const trim = (state) => {
  if (state.entries.size <= maxUnshown) return;
  const unshown = [...state.entries.values()].filter((entry) => !entry.waiting && peek(entry) !== none && !wanted(entry));
  for (const entry of unshown.slice(0, unshown.length - maxUnshown)) forget(state, entry);
};

/**
 * force asks for the set args at once, also when nothing shows it: a
 * handler stopped at a derived value that waits for it (stoppedWaiting in
 * reactive.js), whose next run then finds it.
 */
const force = (state, args) => {
  const entry = entryOf(state, args);
  if (peek(entry) !== none || (entry.waiting && !state.queued.has(entry))) return;
  entry.forced = true;
  want(state, entry, true);
};

/**
 * afterUpdate asks for work on state once the current update is over, every
 * binding having read what it reads: "sweep" removes the lost entries
 * nothing shows, so a later read asks for them again; "send" sends the
 * queued entries. Each runs once per update.
 */
const afterUpdate = (state, work) => {
  if (state.later.size === 0) {
    whenFlushed(() => {
      const asked = new Set(state.later);
      state.later.clear();
      if (asked.has("sweep")) for (const entry of state.lost) if (!wanted(entry)) forget(state, entry);
      if (asked.has("send")) send(state);
    });
  }
  state.later.add(work);
};

/**
 * send sends the queued entries still wanted, in requests of at most
 * maxSets sets; the others leave the cache: a refreshed one that nothing
 * shows any more must not keep its value from before the refresh.
 */
const send = (state) => {
  clearTimeout(state.timer);
  state.timer = null;
  if (state.cache.controller.signal.aborted) return;
  const sets = [];
  for (const entry of state.queued) {
    if (wanted(entry)) sets.push(entry);
    else forget(state, entry);
    entry.forced = false;
  }
  state.queued.clear();
  for (let i = 0; i < sets.length; i += maxSets) request(state, sets.slice(i, i + maxSets));
};

/**
 * request sends one request for sets and lands its answer. Only the latest
 * request of an entry still in the cache counts: an older one's answer, or
 * one for an entry a refresh asked for again, is ignored. A failure sets
 * Failed() of the name and announces templstack:error with kind resource;
 * the entries keep the value they had. A redirect is followed as a shard's.
 */
const request = async (state, sets) => {
  const { cache, name } = state;
  const sent = sets.map((entry) => [entry, ++entry.version]);
  const current = ([entry, version]) => state.entries.get(entry.key) === entry && entry.version === version;
  const signal = cache.controller.signal;
  const done = countRequest(cache.root);
  try {
    const outcome = await answer(cache, name, sets, signal);
    if (signal.aborted) return;
    if (outcome.redirect !== undefined) {
      // A superseded request's redirect is ignored, as a shard's.
      if (!sent.some(current)) return;
      handOver(cache.root, done); // the navigation's mark takes over
      await follow(outcome.redirect, { replace: true, external: true, redirect: true });
      // A destination refused or loaded as a document: the sets end
      // without a value, silently, as a shard's request.
      const stop = Object.assign(new Error(`resource ${name} redirected to ${outcome.redirect}`), { redirected: true });
      if (!signal.aborted) for (const s of sent) if (current(s)) fail(state, s[0], stop);
      return;
    }
    settleAll(state, sent.filter(current), outcome.items.filter((_, i) => current(sent[i])));
  } catch (error) {
    // Nothing above should throw; if it does, no set is left waiting.
    const left = sent.filter(current);
    if (!signal.aborted) settleAll(state, left, left.map(() => ({ error: failed(name, "malformed response", 0, error) })));
  } finally {
    done();
  }
};

/**
 * settleAll ends the sets sent, each [entry, version], with their items,
 * { value } or { error }: values land, failures set Failed() of the name
 * and announce templstack:error, a success clears it.
 */
const settleAll = (state, sent, items) => {
  let failure = null;
  let landed = false;
  items.forEach((item, i) => {
    const [entry] = sent[i];
    if (item.error === undefined) {
      landed = true;
      land(state, entry, item.value);
      return;
    }
    failure = item.error;
    fail(state, entry, item.error);
  });
  trim(state);
  if (failure !== null) {
    bookkeeping(() => state.failed.set(failure.short));
    announceFailure(state.cache.root, "resource", state.name, failure.status, failure.short);
  } else if (landed) bookkeeping(() => state.failed.set(""));
};

/**
 * failed is the error of a set that failed: short is what Failed() shows,
 * status the answer's HTTP status, 0 when there was none.
 */
const failed = (name, short, status, cause) => failure(name, short, short, cause, status, "resource");

/**
 * answer sends the request of sets and returns { items }, one { value } or
 * { error } per set, or { redirect }. A request that fails as a whole gives
 * each set its error: network, status N, stale page or malformed response.
 */
const answer = async (cache, name, sets, signal) => {
  const all = (error) => ({ items: sets.map(() => ({ error })) });
  let response;
  try {
    response = await post(cache.fetch, resourcePath + encodeURIComponent(name), JSON.stringify(sets.map((entry) => entry.args)), signal);
  } catch (error) {
    return all(failed(name, "network", 0, error));
  }
  if (!response.ok) return all(failed(name, staleAnswer(response) ? staleText : `status ${response.status}`, response.status));
  const to = redirectOf(response);
  if (to !== null) return { redirect: to };
  let items;
  try {
    items = await response.json();
    check(Array.isArray(items) && items.length === sets.length, "not one item per set");
  } catch (error) {
    return all(failed(name, "malformed response", response.status, error));
  }
  return {
    items: items.map((item) => {
      if (Array.isArray(item) && item.length === 1 && Number.isInteger(item[0]) && item[0] >= 400 && item[0] <= 599) {
        return { error: failed(name, `status ${item[0]}`, item[0]) };
      }
      try {
        return { value: decodeTyped(item) };
      } catch (error) {
        return { error: failed(name, "malformed response", response.status, error) };
      }
    }),
  };
};

/**
 * refresh asks again for every entry of state the page shows or a handler
 * waits for, now, and drops the others: an answer under way for one is
 * ignored.
 */
const refresh = (state) => {
  state.refreshed = ++state.cache.refreshes;
  for (const entry of [...state.entries.values()]) {
    if (!wanted(entry)) {
      forget(state, entry);
      continue;
    }
    entry.version++;
    want(state, entry, true);
  }
};

/**
 * readEntry reads a captured resource's payload entry: NAME, or [NAME,
 * "debounce=MS"] for a resource declared with ui.Debounce.
 */
const debounceWord = /^debounce=([1-9][0-9]{0,15})$/;
const readEntry = (entry) => {
  if (isShardName(entry)) return { name: entry, words: "", debounce: 0 };
  const word = Array.isArray(entry) && entry.length === 2 && isShardName(entry[0]) && typeof entry[1] === "string" ? debounceWord.exec(entry[1]) : null;
  const ms = Number(word?.[1]);
  check(word !== null && ms >= optionLimits.debounceMinMs && ms <= optionLimits.debounceMaxMs, () => `resource expected, got ${JSON.stringify(entry)}`);
  return { name: entry[0], words: entry[1], debounce: ms };
};

/** resourceName returns the name of a captured resource's payload entry. */
export const resourceName = (entry) => readEntry(entry).name;

/**
 * resource returns the object translated code uses for the captured
 * resource entry captured, the same for every capture of its name on the
 * page:
 *
 * - get(...args): the value of the set args, read reactively. Without one
 *   it asks for it and throws a NotYet, whose force() asks for it also when
 *   nothing shows it.
 * - fetch(run, ...args): a handler's read, a promise of the value: asked
 *   for at once when the page holds none, the new one when the set is
 *   asked for again (a refresh). A failure rejects as a procedure call's;
 *   run stops when its page was left meanwhile (device.js awaitRun).
 * - refresh(): asks again for every set the page shows.
 * - pending(): a set of the name waits for an answer.
 * - failed(): the text of the name's last failure, "" after a success.
 *
 * A set that failed keeps the value it had, or none: the page shows
 * Failed(), and a retry is a handler that calls Refresh() (refresh), which
 * asks again for every set the page shows. A second capture of the name
 * with other options is refused, as a procedure's with another policy.
 */
export const resource = (captured, ctx) => {
  const { name, words, debounce } = readEntry(captured);
  const state = stateOf(ctx.resources, name);
  if (state.words === null) Object.assign(state, { words, debounce });
  check(state.words === words, () => `resource ${name} has the options ${JSON.stringify(state.words)} on this page, not ${JSON.stringify(words)}`);
  state.view ??= {
    get: (...args) => {
      const entry = entryOf(state, args.map(encodeArgument));
      if (state.lost.size > 0) afterUpdate(state, "sweep");
      const value = entry.cell.get();
      if (value !== none) return value;
      if (!entry.waiting && !state.lost.has(entry)) want(state, entry);
      throw new NotYet(() => force(state, entry.args));
    },
    fetch: (run, ...args) => {
      if (state.cache.controller.signal.aborted) return awaitRun(run, Promise.reject(released()));
      const entry = entryOf(state, args.map(encodeArgument));
      // A set asked for again (a refresh after a mutation) gives its new value.
      const value = peek(entry);
      if (value !== none && !entry.waiting) return awaitRun(run, Promise.resolve(value));
      const { promise, resolve, reject } = Promise.withResolvers();
      entry.waiters.push({ resolve, reject });
      // Asked for now, unless its request is under way already.
      if (!entry.waiting || state.queued.has(entry)) want(state, entry, true);
      return awaitRun(run, promise);
    },
    refresh: () => refresh(state),
    pending: () => state.pending.get(),
    failed: () => state.failed.get(),
  };
  return state.view;
};

/**
 * resourceStamp returns the count of refreshes of the page's cache so far:
 * a request that may carry results (a shard's) takes it when it is sent,
 * and gives it to fillResources with its answer.
 */
export const resourceStamp = (ctx) => ctx.resources.refreshes;

/**
 * fillResources puts the results the signal table of ctx's render carries
 * (member r) into the page's cache: a page's before its walk, a shard
 * answer's before its content binds. stamp is resourceStamp when its
 * request was sent: a resource refreshed since (a mutation's answer named
 * it) keeps the refresh's value, whichever lands first. Otherwise each
 * overwrites the entry of its set, the server's newer truth: an answer
 * under way for it is ignored. An entry whose value does not decode is
 * reported and skipped.
 */
export const fillResources = (ctx, table, stamp = resourceStamp(ctx)) => {
  if (table.problem !== null) return;
  const filled = new Set();
  for (const [name, args, ...result] of table.resources) {
    try {
      const decoded = decodeTyped(result);
      const state = stateOf(ctx.resources, name);
      if (state.refreshed > stamp) continue;
      const entry = entryOf(state, args);
      entry.version++;
      state.queued.delete(entry);
      land(state, entry, decoded);
      filled.add(state);
    } catch (error) {
      reportSkipped(`templstack: result of resource ${name} in the signal table skipped`, error);
    }
  }
  for (const state of filled) trim(state);
};

/**
 * dropUnobserved removes from the page's cache the entries nothing shows or
 * waits for, when a procedure call or a form submission is sent: it may
 * change them, and a later read asks again. The entries the page shows stay
 * until the mutation's answer refreshes them.
 */
export const dropUnobserved = (ctx) => {
  for (const state of ctx.resources.names.values()) {
    for (const entry of [...state.entries.values()]) if (!entry.waiting && !wanted(entry)) forget(state, entry);
  }
};

/**
 * refreshResources refreshes the resources names on the page of ctx, the
 * names of a mutation's X-Templstack-Resources: one request per name. A
 * name the page holds nothing of is ignored.
 */
export const refreshResources = (ctx, names) => {
  for (const name of names) {
    const state = ctx.resources.names.get(name);
    if (state !== undefined) refresh(state);
  }
};
