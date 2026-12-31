// Resources a mutation declares (ui.Refreshes, cx.Refresh; resource.js):
// the sets of theirs the page shows ride with a procedure call or a form
// submission, the items its answer carries land in the page's cache, and
// the names it refreshed are asked for again.

import { isShardName } from "./policy.js";
import { followLive, forget, liveRefresh, maxSets, refresh, resourceStamp, settleAll, wanted } from "./resource.js";
import { outcomeOf } from "./resourceAnswer.js";
import { bindingCause, news } from "./stale.js";

/**
 * resourceHeader names the resources a procedure's or form's answer
 * refreshed (cx.Refresh), joined by ",".
 */
export const resourceHeader = "X-Templstack-Resources";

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
      // The frame held was of this generation; news asks whatever it is, as
      // the mutation may have read under the old session.
      if (gen === state.gen && !state.live.byNews) Object.assign(state.live, { held: false, cause: news });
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
    const held = takeHeld(state);
    const asked = held ? new Set() : skip;
    // A live refresh under way is followed by one more, after it: never two
    // requests of a name at once.
    if (state.live?.sent != null) {
      followLive(state.live, asked);
      state.live.cause &= bindingCause(state.cache.root);
    } else {
      if (held) Object.assign(state.live, { byNews: false, cause: news });
      refresh(state, asked);
    }
  }
  for (const state of riding) if (takeHeld(state)) liveRefresh(state, () => {}, new Set(), state.live.cause);
};

/**
 * releaseReads ends rides, those of a mutation that got no answer to land
 * (a failure, a body without them): a live refresh held meanwhile asks.
 */
export const releaseReads = (rides) => refreshResources(null, [], rides);
