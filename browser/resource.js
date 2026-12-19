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
// a mutation's answer, asks again for every set the page shows; a mutation
// that declares the resource (ui.Refreshes) sends those sets with it, and
// the items its answer carries land instead (rideResources). A live
// resource (ui.Live) is named on the page's live connection (live.js): a
// frame of it, or a fill that brings another generation, asks again,
// quietly (liveRefresh).

import { follow } from "./expr.js";
import { announceFailure } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { awaitRun } from "./device.js";
import { isShardName } from "./policy.js";
import { joinLiveResource } from "./live.js";
import { failure, post, redirectOf } from "./procedure.js";
import { NotYet, bookkeeping, computed, observed, runtimeState, signal, untracked, whenFlushed } from "./reactive.js";
import { optionLimits } from "./shardMarker.js";
import { reread } from "./shardTiming.js";
import { keyOf, reportSkipped } from "./signalTable.js";
import { refusalText } from "./stale.js";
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
      liveEnded(state);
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
 * { key, args, cell, version, waiting, counted, forced, waiters }; queued, the
 * entries for the next request; lost, the entries a failure left without a
 * value; the debounce timer; later, the work asked for once the update is
 * over ("send", "sweep"); calls, the number of entries waiting for an
 * answer, and failed, the text of the last failure, which every reader of
 * the name shares (Pending, Failed). words are the options of the first
 * capture, null before one; view the object translated code uses
 * (resource), null before one. refreshed is the cache's count of refreshes at
 * the name's last one (resourceStamp). riding counts the mutations under
 * way whose rides include sets of the name (rideResources). gen is the
 * generation of a live resource the page holds, null before one is known;
 * live its live refresh's state (liveOf), null before one.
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
    riding: 0,
    entries: new Map(),
    queued: new Set(),
    lost: new Set(),
    timer: null,
    later: new Set(),
    calls,
    failed: runtimeState(signal("")),
    pending: computed(() => calls.get() > 0, `resource ${name}`),
    view: null,
    gen: null,
    live: null,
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
    entry = { key, args, cell: signal(none), version: 0, waiting: false, counted: false, forced: false, waiters: [] };
    state.entries.set(key, entry);
  }
  return entry;
};

const peek = (entry) => untracked(() => entry.cell.get());
const count = (state, n) => bookkeeping(() => state.calls.set(state.calls.get() + n));

/**
 * want queues entry for the next request of its name: once the update is
 * over, or now (a handler's fetch, a refresh), else after the debounce,
 * restarted by each new want. A quiet want (liveRefresh) does not count in
 * Pending().
 */
const want = (state, entry, now = false, quiet = false) => {
  if (state.cache.controller.signal.aborted) return;
  state.lost.delete(entry);
  entry.waiting = true;
  if (!quiet && !entry.counted) {
    entry.counted = true;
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

/** settle ends entry's wait; a forced one is wanted until then. */
const settle = (state, entry) => {
  entry.forced = false;
  if (!entry.waiting) return;
  entry.waiting = false;
  if (entry.counted) {
    entry.counted = false;
    count(state, -1);
  }
  liveSettled(state, entry);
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
  // A retry goes for the sets still the latest of their entry: one that
  // nothing shows or waits for any more leaves the cache first, as send
  // drops it, and is read anew when it is read again. The retry sends the
  // text of the first try, with such sets too: their items are ignored.
  const retry = () => {
    for (const s of sent) if (current(s) && !wanted(s[0])) forget(state, s[0]);
    return sent.some(current);
  };
  try {
    const outcome = await answer(cache, name, sets, signal, retry);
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
    settleAll(state, sent.map(([entry], i) => [entry, outcome.items[i]]).filter((_, i) => current(sent[i])));
  } catch (error) {
    // Nothing above should throw; if it does, no set is left waiting.
    if (!signal.aborted) settleAll(state, sent.filter(current).map(([entry]) => [entry, { error: failed(name, "malformed response", 0, error) }]));
  } finally {
    done();
  }
};

/**
 * settleAll ends the sets of settled, each [entry, item], item { value }
 * or { error }: values land, failures set Failed() of the name and
 * announce templstack:error, a success clears it.
 */
const settleAll = (state, settled) => {
  let failure = null;
  let landed = false;
  for (const [entry, item] of settled) {
    if (item.error === undefined) {
      landed = true;
      land(state, entry, item.value);
      continue;
    }
    failure = item.error;
    fail(state, entry, item.error);
  }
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
 * One that got no answer is sent again while wanted(), a set of it still
 * the latest of its entry and read (reread).
 */
const answer = async (cache, name, sets, signal, wanted) => {
  const all = (error) => ({ items: sets.map(() => ({ error })) });
  let response;
  try {
    const text = JSON.stringify(sets.map((entry) => entry.args));
    response = await reread(() => post(cache.fetch, resourcePath + encodeURIComponent(name), text, signal), signal, wanted);
  } catch (error) {
    return all(failed(name, "network", 0, error));
  }
  if (!response.ok) return all(failed(name, refusalText(response), response.status));
  const to = redirectOf(response);
  if (to !== null) return { redirect: to };
  let items;
  try {
    items = await response.json();
    check(Array.isArray(items) && items.length === sets.length, "not one item per set");
  } catch (error) {
    return all(failed(name, "malformed response", response.status, error));
  }
  return { items: items.map((item) => outcomeOf(name, item, response.status)) };
};

/**
 * outcomeOf returns what the item of a set of resource name says, in an
 * answer of status: { value }, or { error } for [STATUS] or an item that
 * does not decode.
 */
const outcomeOf = (name, item, status) => {
  if (Array.isArray(item) && item.length === 1 && Number.isInteger(item[0]) && item[0] >= 400 && item[0] <= 599) {
    return { error: failed(name, `status ${item[0]}`, item[0]) };
  }
  try {
    return { value: decodeTyped(item) };
  } catch (error) {
    return { error: failed(name, "malformed response", status, error) };
  }
};

/**
 * refresh asks again for every entry of state the page shows or a handler
 * waits for, now, but those of skip, and drops the others: an answer under
 * way for one is ignored. It returns the entries it asked for; quiet ones
 * do not count in Pending().
 */
const refresh = (state, skip = new Set(), quiet = false) => {
  state.refreshed = ++state.cache.refreshes;
  const asked = [];
  for (const entry of [...state.entries.values()]) {
    if (!wanted(entry)) {
      forget(state, entry);
      continue;
    }
    if (skip.has(entry)) continue;
    entry.version++;
    want(state, entry, true, quiet);
    asked.push(entry);
  }
  return asked;
};

/**
 * liveOf returns the live state of state, a live resource's, made on first
 * use: member, what the page's live registry holds of it (live.js); sent,
 * the entries the live refresh under way asked for, null for none; done,
 * what that refresh calls when they settled; again, null, or the entries
 * to skip in the refresh that follows it; held, whether one was asked for
 * while a mutation rides the name (liveRefresh).
 */
const liveOf = (state) => {
  state.live ??= {
    member: {
      name: state.name,
      start: null, // asks before the shards: it holds no place in the document
      get gen() {
        return state.gen ?? 0;
      },
      set gen(gen) {
        state.gen = gen;
      },
      failed: () => untracked(() => state.failed.get()),
      pushed: (done) => liveRefresh(state, done),
    },
    sent: null,
    done: null,
    again: null,
    held: false,
  };
  return state.live;
};

/**
 * liveRefresh asks again, quietly, for the sets of state the page shows,
 * but those of skip, for a frame of the live connection or a fill that
 * brought another generation: Pending() does not show it, Failed() and
 * templstack:error do. One is under way per name at a time: one asked for
 * meanwhile follows it, once. One asked for while a mutation rides the
 * name waits for its answer, which may carry that generation
 * (refreshResources). done is called when the sets it asked for settled,
 * at once when it asked for none, follows one under way or waits, or when
 * the page was left.
 */
const liveRefresh = (state, done, skip = new Set()) => {
  // A page that was left asks nothing, and nothing of it settles any more.
  if (state.cache.controller.signal.aborted) {
    done();
    return;
  }
  const live = liveOf(state);
  if (state.riding > 0) {
    live.held = true;
    done();
    return;
  }
  if (live.sent !== null) {
    followLive(live, skip);
    done();
    return;
  }
  const sent = refresh(state, skip, true);
  if (sent.length === 0) {
    done();
    return;
  }
  live.sent = new Set(sent);
  live.done = done;
};

/**
 * followLive asks for one more live refresh after the one under way,
 * skipping the entries both skip.
 */
const followLive = (live, skip) => {
  live.again = live.again === null ? skip : new Set([...live.again].filter((entry) => skip.has(entry)));
};

/**
 * liveSettled notes that entry of state settled: the live refresh that
 * asked for it ends with its last entry, and the one asked for meanwhile
 * follows.
 */
const liveSettled = (state, entry) => {
  const live = state.live;
  if (live === null || live.sent === null || !live.sent.delete(entry) || live.sent.size > 0) return;
  const { done, again } = live;
  Object.assign(live, { sent: null, done: null, again: null });
  if (again === null) done();
  else liveRefresh(state, done, again);
};

/**
 * liveEnded ends the live refresh under way of state, whose page was
 * left: its entries never settle.
 */
const liveEnded = (state) => {
  const done = state.live?.done ?? null;
  if (done === null) return;
  Object.assign(state.live, { sent: null, done: null, again: null });
  done();
};

/**
 * readEntry reads a captured resource's payload entry: NAME, or [NAME,
 * WORD...] with "debounce=MS" for a resource declared with ui.Debounce,
 * then "live" for one declared with ui.Live.
 */
const debounceWord = /^debounce=([1-9][0-9]{0,15})$/;
const readEntry = (entry) => {
  if (isShardName(entry)) return { name: entry, words: "", debounce: 0, live: false };
  const [name, ...words] = Array.isArray(entry) ? entry : [null];
  const live = words.at(-1) === "live";
  const options = live ? words.slice(0, -1) : words;
  const ms = options.length === 1 && typeof options[0] === "string" ? Number(debounceWord.exec(options[0])?.[1]) : 0;
  const debounced = options.length === 0 || (ms >= optionLimits.debounceMinMs && ms <= optionLimits.debounceMaxMs);
  check(isShardName(name) && words.length > 0 && options.length <= 1 && debounced, () => `resource expected, got ${JSON.stringify(entry)}`);
  return { name, words: words.join(" "), debounce: ms, live };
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
 *
 * A live resource's capture names it on the page's live connection until
 * the capture's owner is released. Only the page's own cache joins, whose
 * requests go through the page's loading fetch: a view check's scratch
 * cache (blockPage.js) asks nothing and never does.
 */
export const resource = (captured, ctx) => {
  const { name, words, debounce, live } = readEntry(captured);
  const state = stateOf(ctx.resources, name);
  if (state.words === null) Object.assign(state, { words, debounce });
  check(state.words === words, () => `resource ${name} has the options ${JSON.stringify(state.words)} on this page, not ${JSON.stringify(words)}`);
  if (live && ctx.resources.fetch === ctx.loadFetch) joinLiveResource(ctx, ctx.resources.root, liveOf(state).member);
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
 *
 * Then each live resource takes the generation of member l, unless
 * skipped by the stamp; one that held another generation asks again for
 * the sets it shows that the fill did not bring, one whose last request
 * failed for all (liveRefresh), once the bindings the fill is for ran: it
 * changed since the page read it.
 */
export const fillResources = (ctx, table, stamp = resourceStamp(ctx)) => {
  if (table.problem !== null) return;
  const filled = new Map(); // state -> the entries filled
  for (const [name, args, ...result] of table.resources) {
    try {
      const decoded = decodeTyped(result);
      const state = stateOf(ctx.resources, name);
      if (state.refreshed > stamp) continue;
      const entry = entryOf(state, args);
      entry.version++;
      state.queued.delete(entry);
      land(state, entry, decoded);
      if (!filled.has(state)) filled.set(state, new Set());
      filled.get(state).add(entry);
    } catch (error) {
      reportSkipped(`templstack: result of resource ${name} in the signal table skipped`, error);
    }
  }
  for (const state of filled.keys()) trim(state);
  for (const [name, gen] of table.live ?? []) {
    const state = stateOf(ctx.resources, name);
    if (state.refreshed > stamp) continue;
    const held = state.gen;
    state.gen = gen;
    // Once the bindings the fill is for have read what they show.
    if (untracked(() => state.failed.get()) !== "") queueMicrotask(() => liveRefresh(state, () => {}));
    else if (held !== null && held !== gen) queueMicrotask(() => liveRefresh(state, () => {}, filled.get(state)));
  }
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

const utf8 = new TextEncoder();

/**
 * rideResources returns the rides of a mutation that declares the
 * resources names, sent with it when it leaves: each set of theirs the
 * page of ctx shows or a handler waits for, in the order of names and of
 * the sets, at most maxSets, whose text, [NAME, ARGS], fits room bytes as
 * measure counts it (UTF-8 by default); a set left out is asked for after
 * the answer. Each ride is { name, state, entry, text, stamp }, stamp the
 * cache's count of refreshes when it left. The rides end with the
 * mutation's answer (refreshResources) or without one (releaseReads).
 */
export const rideResources = (ctx, names, room, measure = (text) => utf8.encode(text).length) => {
  const rides = [];
  const stamp = resourceStamp(ctx);
  for (const name of names) {
    const state = ctx.resources.names.get(name);
    for (const entry of state?.entries.values() ?? []) {
      if (rides.length === maxSets) break;
      const text = JSON.stringify([name, entry.args]);
      const bytes = measure(`${text},`);
      if (!wanted(entry) || bytes > room) continue;
      room -= bytes;
      rides.push({ name, state, entry, text, stamp });
    }
  }
  for (const state of new Set(rides.map((ride) => ride.state))) state.riding++;
  return rides;
};

/**
 * readsText is the JSON array of rides, the value of a call's "resources"
 * and of a submission's pair _resources.
 */
export const readsText = (rides) => `[${rides.map((ride) => ride.text).join(",")}]`;

/**
 * takeLive returns [the answer body without its member live, the member]:
 * the generations of the live resources whose items ride in a mutation's
 * answer, [[NAME, GEN]...], each name once, GEN from 1 to 2^53 - 1, only
 * beside "resources"; [] without it. It throws for any other value.
 */
export const takeLive = (body) => {
  if (body === null || typeof body !== "object" || !Object.hasOwn(body, "live")) return [body, []];
  const { live, ...rest } = body;
  const valid = (pair) => Array.isArray(pair) && pair.length === 2 && isShardName(pair[0]) && Number.isSafeInteger(pair[1]) && pair[1] >= 1;
  const once = Array.isArray(live) && new Set(live.map((pair) => pair?.[0])).size === live.length;
  if (!Object.hasOwn(rest, "resources") || !once || live.length === 0 || !live.every(valid)) throw new Error("malformed member live");
  return [rest, live];
};

/**
 * refreshResources refreshes the resources names on the page of ctx, the
 * names of a mutation's X-Templstack-Resources, once its answer was read:
 * rides are those the mutation sent, items the answer's, one per ride
 * (none when it carries none; null for a set it did not run), live the
 * answer's generations (takeLive). The item of a ride of a refreshed name
 * lands, a value or a failure as its own request's would, unless the set
 * left the cache or its name was refreshed since the ride left (that
 * request is newer than the mutation's). A name that landed holds the
 * answer's generation, as after a fill (member l): a frame of it asks
 * nothing. A live refresh held while the mutation ran (liveRefresh) is
 * settled by the generation it was for; otherwise it asks, once no
 * mutation rides the name: with the name's refresh, every set shown, the
 * landed ones too, else on its own. Then each name is refreshed as
 * without rides, the landed sets left out: one request per name for the
 * sets that did not ride. A name the page holds nothing of is ignored.
 * Items that are not one per ride land none.
 */
export const refreshResources = (ctx, names, rides = [], items = [], live = []) => {
  const gens = new Map(live);
  const landed = new Map(); // state -> [entry, outcome] of the rides that land
  rides.forEach((ride, i) => {
    const { name, state, entry, stamp } = ride;
    const item = items.length === rides.length ? items[i] : null;
    if (item === null || !names.includes(name) || state.refreshed > stamp || state.entries.get(entry.key) !== entry) return;
    entry.version++; // an answer under way for it is older
    state.queued.delete(entry);
    if (!landed.has(state)) landed.set(state, []);
    landed.get(state).push([entry, outcomeOf(name, item, 200)]);
  });
  const skip = new Set();
  for (const [state, list] of landed) {
    const gen = gens.get(state.name);
    if (gen !== undefined && state.live?.held === true) {
      if (gen === state.gen) state.live.held = false; // the frame held was of this generation
    } else if (gen !== undefined) state.gen = gen;
    settleAll(state, list);
    for (const [entry] of list) skip.add(entry);
  }
  const riding = new Set(rides.map((ride) => ride.state));
  for (const state of riding) state.riding--;
  // takeHeld ends a live refresh held on state once no mutation rides it,
  // and tells whether there was one.
  const takeHeld = (state) => {
    if (state.riding > 0 || state.live?.held !== true) return false;
    state.live.held = false;
    return true;
  };
  for (const name of names) {
    const state = ctx.resources.names.get(name);
    if (state === undefined) continue;
    const asked = takeHeld(state) ? new Set() : skip;
    // A live refresh under way is followed by one more, after it: never two
    // requests of a name at once.
    if (state.live?.sent != null) followLive(state.live, asked);
    else refresh(state, asked);
  }
  for (const state of riding) if (takeHeld(state)) liveRefresh(state, () => {});
};

/**
 * releaseReads ends rides, those of a mutation that got no answer to land
 * (a failure, a body without them): a live refresh held meanwhile asks.
 */
export const releaseReads = (rides) => refreshResources(null, [], rides);
