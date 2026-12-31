// Rendering shards again on request (design of add-shard-refresh): the
// page's registry of live shard instances, by name, which x.refresh() in a
// handler and the X-Templstack-Refresh header of a procedure's answer reach;
// and their rides (add-single-flight): the requests of the instances of the
// shards a procedure or form declares with ui.Refreshes, sent inside its
// call or submission, whose answer carries their render.

import { isShardName } from "./policy.js";
import { digestHeader, validDigest } from "./shardDigest.js";
import { bindingBy, bindingCause } from "./stale.js";

/**
 * maxRiders is how many instances one call or submission carries at most
 * (browser/testdata/procedures.json, singleFlight).
 */
export const maxRiders = 16;

/**
 * instances maps a page's shard state map (ctx.shards, one per start, shared
 * by every owner of the page) to name -> the set of its live instances, each
 * { now, ride }. A page reached by navigation in place has a new map, so it
 * starts with no instance but its own.
 */
const instances = new WeakMap();

const instancesOf = (ctx, name) => {
  let byName = instances.get(ctx.shards);
  if (byName === undefined) instances.set(ctx.shards, (byName = new Map()));
  let set = byName.get(name);
  if (set === undefined) byName.set(name, (set = new Set()));
  return set;
};

/**
 * joinShard records now, the request function of one bound instance of
 * shard name, and ride, which starts its request inside a mutation's (null
 * for none), until ctx's owner, the instance's, is released: instances of
 * content a render replaced leave, their successors join.
 */
export const joinShard = (ctx, name, now, ride = null) => {
  const set = instancesOf(ctx, name);
  const member = { now, ride };
  set.add(member);
  ctx.owner.onDispose(() => set.delete(member));
};

/**
 * refreshShards renders every live instance of each named shard on the page
 * of ctx again, but those of skip. A name without an instance is ignored.
 */
export const refreshShards = (ctx, names, skip = new Set()) => {
  const byName = instances.get(ctx.shards);
  if (byName === undefined) return;
  for (const name of names) {
    for (const member of [...(byName.get(name) ?? [])]) {
      if (!skip.has(member)) member.now();
    }
  }
};

const utf8 = new TextEncoder();

/**
 * riderText is the JSON of one ride in a mutation's body: {"name",
 * "digest", "request"}, the digest only when the instance sends one.
 */
const riderText = ({ name, digest, text }) => `{"name":${JSON.stringify(name)},${digest === null ? "" : `"digest":${JSON.stringify(digest)},`}"request":${text}}`;

/**
 * ridersText is the JSON array of rides, the value of a call's "shards" and
 * of a submission's pair _shards.
 */
export const ridersText = (rides) => `[${rides.map(riderText).join(",")}]`;

/**
 * callBody returns the body of a call whose arguments are argsText: the
 * array alone without rides, else {"args": ARGS, "shards": RIDES,
 * "resources": READS}, each of the last two only when it holds any;
 * reads is the text of the resources' rides (resourceRides.js readsText), "[]"
 * for none.
 */
export const callBody = (argsText, rides, reads = "[]") => {
  if (rides.length === 0 && reads === "[]") return argsText;
  const shards = rides.length === 0 ? "" : `,"shards":${ridersText(rides)}`;
  const resources = reads === "[]" ? "" : `,"resources":${reads}`;
  return `{"args":${argsText}${shards}${resources}}`;
};

/**
 * rideShards starts, inside a mutation, the next request of every live
 * instance of the shards names on the page of ctx, in the order they joined
 * (document order), at most maxRiders, their text within room bytes as
 * measure counts them (UTF-8 by default); an
 * instance over the room does not ride, takes over nothing it owes (its
 * ride checks the room first) and is refreshed after the answer. Each ride
 * is { name, instance, text, digest, current(), land(entry, stamp),
 * release(), member }.
 */
export const rideShards = (ctx, names, room, measure = (text) => utf8.encode(text).length) => {
  const byName = instances.get(ctx.shards);
  const rides = [];
  let bytes = 0;
  const fits = (ride) => (bytes = measure(`${riderText(ride)},`)) <= room;
  for (const name of names) {
    for (const member of [...(byName?.get(name) ?? [])]) {
      if (rides.length === maxRiders) return rides;
      const ride = member.ride?.(fits) ?? null;
      if (ride === null) continue;
      room -= bytes;
      rides.push({ ...ride, member });
    }
  }
  return rides;
};

/**
 * nextTask runs fn in a task of its own, once the microtasks queued so far,
 * and those they queue, have run: a MessageChannel message, which a tab in
 * the background does not delay as it delays timers.
 */
const nextTask = (fn) => {
  const { port1, port2 } = new MessageChannel();
  port1.onmessage = () => {
    port1.close();
    fn();
  };
  port2.postMessage(null);
};

/**
 * releaseRides ends each ride without an answer: its instance ends as it
 * was. A ride landed or released already is left as it is.
 */
export const releaseRides = (rides) => {
  for (const ride of rides) ride.release();
};

/**
 * settleRides ends the rides of one mutation once its answer was read:
 * refreshed names the shards it refreshed, entries the renders it carries.
 * Without rides the refreshed shards are asked for at once. With rides it
 * ends them in a task of its own (nextTask), so the code after an awaited
 * call runs first, up to its next wait, also inside the shard the entry
 * replaces: a ride of a refreshed shard that is still its instance's
 * latest request and has an entry lands it; every other ride is released;
 * then every live instance of a refreshed shard that landed nothing is
 * refreshed, as without rides: one that appeared during the mutation, got
 * no entry, or started a newer request before the answer was read. One
 * whose newer request started after needs nothing: that request is newer
 * than the mutation. stamp is resourceStamp after the mutation's refresh
 * of resources: an entry's results, rendered after the mutation ran, fill
 * the cache over it.
 */
export const settleRides = (ctx, rides, refreshed, entries, stamp) => {
  if (rides.length === 0) {
    refreshShards(ctx, refreshed);
    return;
  }
  const answered = new Set(rides.filter((ride) => ride.current()));
  const cause = bindingCause(ctx.root); // of the mutation
  nextTask(() => {
    const done = new Set();
    for (const ride of rides) {
      const entry = refreshed.includes(ride.name) && ride.current() ? entries.find((e) => e.name === ride.name && e.instance === ride.instance) : undefined;
      if (entry !== undefined) ride.land(entry, stamp);
      else ride.release();
      if (entry !== undefined || (answered.has(ride) && !ride.current())) done.add(ride.member);
    }
    bindingBy(ctx.root, cause, () => refreshShards(ctx, refreshed, done));
  });
};

const entryKeys = new Set(["name", "instance", "html", "token", "digest", "poll"]);

/**
 * tokenForm is the form of an entry's token: what X-Templstack-Token
 * carries, visible ASCII. Any other text could not be the header of the
 * entry's answer (inlineResponse).
 */
const tokenForm = /^[!-~]*$/;

/**
 * isEntry reports whether e is an inline shard answer: {"name", "instance",
 * "digest"} with "html", a string, "token", a string of tokenForm, and
 * "poll", whole milliseconds, each optional.
 */
const isEntry = (e) =>
  e !== null &&
  typeof e === "object" &&
  !Array.isArray(e) &&
  Object.keys(e).every((key) => entryKeys.has(key)) &&
  isShardName(e.name) &&
  typeof e.instance === "string" &&
  validDigest(e.digest) &&
  (e.html === undefined || typeof e.html === "string") &&
  (e.token === undefined || (typeof e.token === "string" && tokenForm.test(e.token))) &&
  (e.poll === undefined || (Number.isSafeInteger(e.poll) && e.poll >= 0));

/**
 * envelopeOf returns { shards, resources } of body, an answer that carries
 * the render of shards or the items of resources (resource.js): an object
 * with the members named, sorted, and "shards", an array of inline shard
 * answers, or "resources", an array of items, or both; the one left out is
 * []. It throws for any other value.
 */
export const envelopeOf = (body, members) => {
  const object = body !== null && typeof body === "object" && !Array.isArray(body);
  const keys = object ? Object.keys(body).filter((key) => key !== "shards" && key !== "resources") : [];
  const { shards = [], resources = [] } = object ? body : {};
  const carries = object && (body.shards !== undefined || body.resources !== undefined);
  if (!carries || keys.sort().join() !== members.join() || !Array.isArray(shards) || !shards.every(isEntry) || !Array.isArray(resources)) throw new Error("malformed envelope");
  return { shards, resources };
};

/**
 * inlineResponse builds the Response the instance's own request would get
 * for entry: 200 with the content, or the 204 of an unchanged digest.
 */
export const inlineResponse = (entry) => {
  const headers = new Headers({ [digestHeader]: entry.digest });
  if (entry.poll !== undefined) headers.set("X-Templstack-Poll", String(entry.poll));
  if (entry.html === undefined) return new Response(null, { status: 204, headers });
  headers.set("Content-Type", "text/html; charset=utf-8");
  if (entry.token !== undefined) headers.set("X-Templstack-Token", entry.token);
  return new Response(entry.html, { status: 200, headers });
};

/**
 * refreshHeader names the shards a procedure made stale, joined by ",".
 */
const refreshHeader = "X-Templstack-Refresh";

/**
 * refreshNames returns the shard names a procedure's answer carries, or the
 * names of another header (the resources': resourceRides.js), none when it has
 * no header. Each is trimmed: a second header field, added by a proxy or
 * the application, is joined with ", ".
 */
export const refreshNames = (response, header = refreshHeader) =>
  (response.headers.get(header) ?? "")
    .split(",")
    .map((name) => name.trim())
    .filter((name) => name !== "");

/**
 * refreshesPage reports whether a procedure's or a form's answer asks for a
 * refresh of the page (cx.RefreshPage), which renders every shard anew.
 */
export const refreshesPage = (response) => response.headers.get("X-Templstack-Refresh-Page") === "1";
