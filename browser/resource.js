// Resources (add-resources): a template reads a resource, a named server
// function, with Get; translated code reads the page's cache of results,
// one entry per name and encoded arguments ("set"), filled from member r of
// a signal table (signalTable.js) and by POST /_templstack/resource/NAME,
// whose body is the argument arrays of 1 to maxSets sets and whose answer
// holds one item per set: [TYPE, VALUE], or [STATUS] for a set that failed.
// A read of an entry without a value throws a NotYet (reactive.js): its
// binding keeps what it shows and runs again when the answer lands. The sets
// a page wants go out in one request per name once the task that wanted
// them is over (a 0 ms timer, after every listener of the event), or once
// the resource's debounce passed without a new want;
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
import { isShardName, limitTimer, timeLimit, wordLimit } from "./policy.js";
import { joinLiveResource, liveCatchUp } from "./live.js";
import { NotYet, bookkeeping, computed, signal, untracked, whenFlushed } from "./reactive.js";
import { observed, runtimeState } from "./reactiveReads.js";
import { answer, failed } from "./resourceAnswer.js";
import { optionLimits } from "./shardMarker.js";
import { keyOf, reportSkipped } from "./signalTable.js";
import { bindingBy, bindingCause, follows, led, muted, news, notFollowed } from "./stale.js";
import { check, decodeTyped, encodeArgument } from "./wireValues.js";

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
 * capture, null before one, debounce and limit (its requests' time limit)
 * read from them; view the object translated code uses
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
    limit: timeLimit,
    refreshed: 0,
    riding: 0,
    entries: new Map(),
    queued: new Set(),
    lost: new Set(),
    timer: null,
    later: new Set(),
    calls,
    failed: runtimeState(signal("")),
    failedBy: news, // the cause of the failures since the last success (stale.js)
    pending: computed(() => calls.get() > 0, `resource ${name}`),
    view: null,
    gen: null,
    live: null,
    cause: news, // of all the entries queued (stale.js)
    dev: false, // development mode, from the first capture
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
 * want queues entry for the next request of its name: now (a handler's
 * fetch, a refresh: once the update is over), else once the task is over
 * or after the debounce, restarted by each new want. A quiet want
 * (liveRefresh) does not count in Pending(); cause is stale.js's.
 */
const want = (state, entry, now = false, quiet = false, cause = bindingCause(state.cache.root)) => {
  if (state.cache.controller.signal.aborted) return;
  state.lost.delete(entry);
  entry.waiting = true;
  if (!quiet && !entry.counted) {
    entry.counted = true;
    count(state, 1);
  }
  state.cause = cause & (state.queued.size === 0 ? news : state.cause);
  state.queued.add(entry);
  if (now) {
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
export const forget = (state, entry) => {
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
export const wanted = (entry) => entry.forced || entry.waiters.length > 0 || observed(entry.cell);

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
  const { cause } = state;
  for (let i = 0; i < sets.length; i += maxSets) request(state, sets.slice(i, i + maxSets), cause);
};

/**
 * request sends one request for sets and lands its answer. Only the latest
 * request of an entry still in the cache counts: an older one's answer, or
 * one for an entry a refresh asked for again, is ignored. A failure sets
 * Failed() of the name and announces templstack:error with kind resource;
 * the entries keep the value they had. A redirect is followed as a shard's:
 * not when another tab's news caused it (stale.js follows), unless a handler
 * of another cause waits for a set of it.
 * The request has the name's time limit until its answer is read whole:
 * past it, it is aborted and fails "timeout" (resourceAnswer.js answer).
 */
const request = async (state, sets, cause) => {
  const { cache, name } = state;
  const sent = sets.map((entry) => [entry, ++entry.version]);
  const current = ([entry, version]) => state.entries.get(entry.key) === entry && entry.version === version;
  const signal = cache.controller.signal;
  // The request's own signal: the page's release, or its time limit.
  const timed = new AbortController();
  const both = AbortSignal.any([signal, timed.signal]);
  const timer = limitTimer({ signal: both, abort: () => timed.abort() }, state.limit);
  const done = countRequest(cache.root);
  // by is the cause as the answer ends: a handler may wait for a set by now.
  const by = () => (sent.some((s) => current(s) && s[0].waiters.some((waiter) => follows(waiter.cause))) ? led : cause);
  // A retry goes for the sets still the latest of their entry: one that
  // nothing shows or waits for any more leaves the cache first, as send
  // drops it, and is read anew when it is read again. The retry sends the
  // text of the first try, with such sets too: their items are ignored.
  const retry = () => {
    for (const s of sent) if (current(s) && !wanted(s[0])) forget(state, s[0]);
    return sent.some(current);
  };
  try {
    const outcome = await answer(cache, name, sets, both, retry, timer, cause);
    timer.clear();
    if (signal.aborted) return;
    if (outcome.redirect !== undefined) {
      // A superseded request's redirect is ignored, as a shard's.
      if (!sent.some(current)) return;
      if (!follows(by())) notFollowed(state, `resource ${name}`, outcome.redirect, state.dev);
      else {
        handOver(cache.root, done); // the navigation's mark takes over
        await follow(outcome.redirect, { replace: true, external: true, redirect: true });
      }
      // A destination not followed, refused or loaded as a document: the
      // sets end without a value, silently, as a shard's request.
      const stop = Object.assign(new Error(`resource ${name} redirected to ${outcome.redirect}`), { redirected: true });
      if (!signal.aborted) for (const s of sent) if (current(s)) fail(state, s[0], stop);
      return;
    }
    bindingBy(cache.root, cause, () => settleAll(state, sent.map(([entry], i) => [entry, outcome.items[i]]).filter((_, i) => current(sent[i])), by()));
  } catch (error) {
    // Nothing above should throw; if it does, no set is left waiting.
    if (!signal.aborted) settleAll(state, sent.filter(current).map(([entry]) => [entry, { error: failed(name, "malformed response", 0, error) }]), by());
  } finally {
    timer.clear();
    done();
  }
};

/**
 * settleAll ends the sets of settled, each [entry, item], item { value }
 * or { error }: values land, failures set Failed() of the name and
 * announce templstack:error, a success clears it. cause is the request's.
 */
export const settleAll = (state, settled, cause = led) => {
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
    state.failedBy &= cause;
    bookkeeping(() => state.failed.set(failure.short));
    announceFailure(state.cache.root, "resource", state.name, failure.status, failure.short);
  } else if (landed) {
    state.failedBy = news;
    bookkeeping(() => state.failed.set(""));
  }
};

/**
 * refresh asks again for every entry of state the page shows or a handler
 * waits for, now, but those of skip, and drops the others: an answer under
 * way for one is ignored. It returns the entries it asked for; quiet ones
 * do not count in Pending(); cause is want's.
 */
export const refresh = (state, skip = new Set(), quiet = false, cause = undefined) => {
  state.refreshed = ++state.cache.refreshes;
  const asked = [];
  for (const entry of [...state.entries.values()]) {
    if (!wanted(entry)) {
      forget(state, entry);
      continue;
    }
    if (skip.has(entry)) continue;
    entry.version++;
    want(state, entry, true, quiet, cause);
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
 * while a mutation rides the name (liveRefresh); byNews, whether news asked
 * for the refresh held or following, and cause, that of all its causes.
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
      failedBy: () => state.failedBy,
      pushed: (done, again, cause) => liveRefresh(state, done, new Set(), cause),
    },
    sent: null,
    done: null,
    again: null,
    held: false,
    byNews: false,
    cause: news,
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
 * the page was left. cause is stale.js's; the request has that of all it
 * stands for.
 */
export const liveRefresh = (state, done, skip = new Set(), cause = led) => {
  // A page that was left asks nothing, and nothing of it settles any more.
  if (state.cache.controller.signal.aborted) {
    done();
    return;
  }
  const live = liveOf(state);
  live.byNews ||= muted(cause);
  live.cause &= cause;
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
  const sent = refresh(state, skip, true, live.cause);
  Object.assign(live, { byNews: false, cause: news });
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
export const followLive = (live, skip) => {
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
  else liveRefresh(state, done, again, live.cause);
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
 * then "limit=MS" for one declared with ui.TimeLimit (0 for none), then
 * "live" for one declared with ui.Live. limit is the time limit of its
 * requests (policy.js wordLimit).
 */
const debounceWord = /^debounce=([1-9][0-9]{0,15})$/;
const limitWord = /^limit=(0|[1-9][0-9]{0,9})$/;
const readEntry = (entry) => {
  if (isShardName(entry)) return { name: entry, words: "", debounce: 0, limit: timeLimit, live: false };
  const [name, ...words] = Array.isArray(entry) ? entry : [null];
  const live = words.at(-1) === "live";
  let options = live ? words.slice(0, -1) : words;
  // take returns the number of the first option word when it has form.
  const take = (form) => {
    const found = typeof options[0] === "string" ? form.exec(options[0]) : null;
    if (found !== null) options = options.slice(1);
    return found === null ? undefined : Number(found[1]);
  };
  const debounce = take(debounceWord) ?? 0;
  const limit = take(limitWord);
  const debounced = debounce === 0 || (debounce >= optionLimits.debounceMinMs && debounce <= optionLimits.debounceMaxMs);
  check(isShardName(name) && words.length > 0 && options.length === 0 && debounced && !(limit > optionLimits.limitMaxMs), () => `resource expected, got ${JSON.stringify(entry)}`);
  return { name, words: words.join(" "), debounce, limit: wordLimit(limit), live };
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
  const { name, words, debounce, limit, live } = readEntry(captured);
  const state = stateOf(ctx.resources, name);
  if (state.words === null) Object.assign(state, { words, debounce, limit, dev: ctx.dev });
  check(state.words === words, () => `resource ${name} has the options ${JSON.stringify(state.words)} on this page, not ${JSON.stringify(words)}`);
  if (live && ctx.resources.fetch === ctx.loadFetch) joinLiveResource(ctx, ctx.resources.root, liveOf(state).member);
  state.view ??= {
    get: (...args) => {
      const entry = entryOf(state, args.map(encodeArgument));
      if (state.lost.size > 0) afterUpdate(state, "sweep");
      const value = entry.cell.get();
      if (value !== none) return value;
      if (state.queued.has(entry)) state.cause &= bindingCause(state.cache.root); // one more cause of its request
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
      entry.waiters.push({ resolve, reject, cause: bindingCause(state.cache.root) });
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
 * changed since the page read it. One of another generation than the one
 * the live connection knows current asks there instead (live.js
 * liveCatchUp); one whose frame waits for a mutation keeps that frame's.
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
    // A frame that waits for a mutation's answer keeps its generation: the
    // answer settles it by generation (refreshResources).
    if (state.live?.held !== true) state.gen = gen;
    // Once the bindings the fill is for have read what they show. One of
    // another generation than the live connection knows current asks once
    // there, for every set (live.js liveCatchUp).
    if (liveCatchUp(ctx.resources.root, liveOf(state).member)) continue;
    if (untracked(() => state.failed.get()) !== "") queueMicrotask(() => liveRefresh(state, () => {}, new Set(), ctx.cause));
    else if (held !== null && held !== gen) queueMicrotask(() => liveRefresh(state, () => {}, filled.get(state), ctx.cause));
  }
};
