// Live shards (design of add-live-shards): a visible page that shows live
// shards holds one connection, POST /_templstack/live, listing their names
// with the generation it saw of each. A frame names a shard whose content
// moved; the page then renders each instance of it again with an ordinary
// shard request, as a poll does. Live resources (resource.js) are listed
// beside them, and a resource frame makes the page ask again for the sets
// of the resource it shows. Server events (add-server-events) travel
// on the same connection: the page lists the events its window handlers
// listen to, and dispatches each event frame on its window as the events
// of an answer are; restarting streams attach to it (liveStreams.js), and
// their frames are routed by the stream's id. Nothing in a frame is
// rendered or evaluated.
//
// The registry is per document: the instances of the page on screen and
// the handlers of server events join it (bindShard, handlers.js), and leave
// with their owner, so a page reached by navigation in place lists its own
// names.

import { detailFits, documentOf, emitOn, isAppEvent } from "./appEvents.js";
import { get, listen, removeAttribute, setAttribute } from "./dom.js";
import { count, frameRequests, generation, keyOf, liveLimits, knownGenerations } from "./liveFrames.js";
import { sendNames, takeNames } from "./liveNames.js";
import { askAgain, backoff, boundLimits, cappedWait, connIdForm, earlyGap, lasting, lostFirst, namesWait, refusals, retryAfter, shutdownSpread, silence } from "./liveRetry.js";
import { keepaliveTake, post } from "./procedure.js";
import { onServerAnswer } from "./stale.js";
import { streamLimits } from "./stream.js";
import { shardState } from "./wire.js";

export { liveLimits };

const livePath = "/_templstack/live";
/**
 * liveFrames are the kinds of the frames, as browser/testdata/shards.json
 * lists them; ping and shutdown are spelled as a stream's.
 */
export const liveFrames = ["open", "refresh", "event", "names", "resource", "attach", "value", "end", "fail", "ping", "reconnect", "shutdown"];
/**
 * streamKinds are the frames of an attached stream, routed by its id.
 */
const streamKinds = new Set(["attach", "value", "end", "fail"]);
/**
 * valueLineBytes is the longest line of an attached stream's value: the
 * stream frame limit and the frame's envelope.
 */
const valueLineBytes = streamLimits.frameBytes + 32;
const detachPath = "/_templstack/live/detach";
/**
 * streamLinger is how long the connection outlives the last attached
 * stream that wanted it, so the stream's restart finds it open.
 */
const streamLinger = 5000;
const stateAttribute = "data-templstack-live";
/**
 * sessionHeader, "reconnect" on an answer whose request started or ended
 * the session, makes the connection again (remake).
 */
const sessionHeader = "X-Templstack-Live";

const utf8 = new TextEncoder();

const registries = new WeakMap(); // document -> registry

/**
 * joinLive adds a live instance of shard name, whose marker carried
 * generation gen, to the registry of its document, until ctx's owner is
 * released. pushed(done) renders it again for a frame and calls done when
 * the request it caused ended (at once when it sent none). It returns the
 * instance, { gen, failed }: gen the generation it holds, which a refresh
 * frame and a page swap (region.js) set; failed() the text its last request
 * failed with (what Failed() reads), "" for none.
 */
export const joinLive = (ctx, start, name, gen, pushed) => {
  const state = shardState(name, ctx); // what the shard's Failed() reads
  const instance = { start, name, gen, pushed, failed: () => state.failed() };
  registryOf(start)?.join(ctx, instance);
  return instance;
};

/**
 * joinLiveResource lists member, a live resource's (resource.js liveOf:
 * { name, start: null, gen, failed, pushed }), on the live connection of
 * node's document, or of node, a document, until ctx's owner is released:
 * a binding captured it.
 * A frame of it sets its gen and pushes it.
 */
export const joinLiveResource = (ctx, node, member) => registryOf(node)?.joinResource(ctx, member);

/**
 * liveCatchUp reports whether member, a live resource's that a render
 * filled (resource.js fillResources), holds another generation than the
 * live connection of node's document knows current: then it asks once
 * there (catchUp), the one owner of that ask, and the fill asks nothing.
 */
export const liveCatchUp = (node, member) => registryOf(node)?.catchUpResource(member) ?? false;

/**
 * joinLiveEvent lists the server event name on the live connection of
 * el's document until ctx's owner is released: a window handler of it
 * listens.
 */
export const joinLiveEvent = (ctx, el, name) => registryOf(el)?.listen(ctx, name);

/**
 * liveStreams returns the live connection of doc for the restarting
 * streams of liveStreams.js, or null for a document without a window,
 * whose streams are read directly.
 */
export const liveStreams = (doc) => (get(doc, "defaultView") === null ? null : registryIn(doc).streams);

/**
 * registryOf returns the registry of node's document, or of node, a
 * document; null for a node without one.
 */
const registryOf = (node) => {
  const doc = documentOf(node);
  return doc === null ? null : registryIn(doc);
};

/**
 * registryIn returns the registry of doc, made on first use.
 */
const registryIn = (doc) => {
  let registry = registries.get(doc);
  if (registry === undefined) registries.set(doc, (registry = liveRegistry(doc)));
  return registry;
};

const liveRegistry = (doc) => {
  const view = get(doc, "defaultView");
  const root = get(doc, "documentElement");
  const instances = new Set();
  const resources = new Map(); // live resource member -> count of the bindings that captured it
  const members = () => [...instances, ...resources.keys()];
  const events = new Map(); // server event -> count of its handlers
  let fetch = null;
  let dev = false;
  let conn = null; // { controller, key, kept, resources, events, id, pending: the { key, listed } of an update under way, or null }
  let retry = null; // the timer of the next attempt
  let retryCause = null; // the cause of the end it follows
  let calm = null; // the timer of the second after an early attempt
  let bound = boundLimits.max; // of the wait after a loss
  let refusedKey = null; // the names whose connection was refused for good
  let lostWaits = 0;
  let cappedWaits = 0;
  let afterLoss = false; // the next attempt is the first after a lost or shutdown end
  let asked = false; // the last end was a reconnect, with no frame after an open one since
  let reached = false; // the last attempt got an HTTP answer
  let warned = false; // a warning was written since the last open
  let remade = false; // the session changed since the last open (remake)
  const reportedDrops = new Set();
  let cutReported = false;
  const routes = new Map(); // attached stream id -> its route (liveStreams.js)
  let lastId = 0; // the last id given to an attached stream
  let streamWants = 0; // attached streams that want a connection
  let lingering = null; // the timer that keeps it after the last one
  const waiters = new Set(); // streams waiting for an open connection
  const detaching = new Map(); // connection id -> stream ids to detach

  /**
   * cut ends every attached stream of the connection with cause.
   */
  const cut = (cause) => {
    const ended = [...routes.values()];
    routes.clear();
    for (const route of ended) route.ended(cause);
  };
  /**
   * settle hands value, an open connection or null (stream directly), to
   * the streams waiting for one.
   */
  const settle = (value) => {
    for (const waiter of [...waiters]) waiter(value);
  };

  const show = (state) => {
    if (root === null) return;
    if (state === null) removeAttribute(root, stateAttribute);
    else setAttribute(root, stateAttribute, state);
  };
  const hidden = () => get(doc, "visibilityState") === "hidden";

  /**
   * names returns the names to list, sorted, at most liveNames: shards,
   * then resources, then events; generation the one listed for name of
   * those of members: the one they share, else 0, which the server answers
   * with a frame. Generations of an audience are random: no order tells
   * which of two is the newer.
   */
  const names = () => {
    const nameSet = (list) => [...new Set(list.map((m) => m.name))].sort();
    const [shards, named, heard] = [nameSet([...instances]), nameSet([...resources.keys()]), [...events.keys()].sort()];
    if (shards.length + named.length + heard.length > liveLimits.liveNames && !cutReported) {
      cutReported = true;
      console.error(`templstack: the page shows ${shards.length} live shards and ${named.length} live resources and listens to ${heard.length} server events; the live connection lists the first ${liveLimits.liveNames}`);
    }
    const listed = shards.slice(0, liveLimits.liveNames);
    const listedResources = named.slice(0, liveLimits.liveNames - listed.length);
    return { shards: listed, resources: listedResources, events: heard.slice(0, liveLimits.liveNames - listed.length - listedResources.length) };
  };
  /**
   * bodyOf returns the body that lists listed: resources and events only
   * when it lists some. The server compares the generations it lists: all
   * at connect, those of new names at an update (rename).
   */
  const bodyOf = (listed, all) => {
    const gens = (names, of) => Object.fromEntries(names.map((name) => [name, generation(name, of)]));
    const body = { shards: gens(listed.shards, [...instances]) };
    if (listed.resources.length > 0) body.resources = gens(listed.resources, [...resources.keys()]);
    if (listed.events.length > 0) body.events = listed.events;
    current.shards.listed(body.shards, all);
    current.resources.listed(body.resources ?? {}, all);
    return body;
  };
  // The generations the connection knows current of the shards and of the
  // resources it lists (catchUp).
  const current = { shards: knownGenerations(), resources: knownGenerations() };

  const { push, unqueue } = frameRequests();

  /**
   * catchUp compares member, which joined, or whose resource a render
   * filled, once the task ends (bound: a lazy shard not seen asks nothing;
   * each once): when its generation is not the one the connection knows
   * current of its name, it asks once. Its render may predate a frame
   * that the content it replaced took (a refresh or a navigation of the
   * page, a parent shard's answer), or one the server merged into a later
   * frame: none comes for it. Or it follows a frame still on its way: the
   * ask is needless, and that frame asks nothing, as the member keeps the
   * generation of its render. None when the connection knows none: the
   * server compares the generation listed.
   */
  const catching = new Map(); // member -> the known generations of its kind
  const catchUp = (member, gens) => {
    if (catching.size === 0) queueMicrotask(caughtUp);
    catching.set(member, gens);
  };
  const caughtUp = () => {
    const due = [...catching];
    catching.clear();
    for (const [member, gens] of due) {
      const known = gens.of(member.name);
      if (conn !== null && known !== undefined && known !== member.gen && (instances.has(member) || resources.has(member))) push(member);
    }
  };

  /**
   * close ends the connection, or the wait for the next attempt, with
   * cause.
   */
  const close = (cause) => {
    clearTimeout(retry);
    const had = conn !== null || retry !== null;
    retry = null;
    const old = conn;
    conn = null;
    old?.controller.abort();
    if (had) show(cause);
    cut(cause ?? "reconnect");
  };

  /**
   * hurry tries at once on a hint that the server answers again (online,
   * shown, a successful answer to another request) while the page waits
   * after a loss: at most once per earlyGap. A failed attempt continues the
   * backoff; the wait a full server asked for (capped) and the spread after
   * a shutdown are never shortened.
   */
  const hurry = () => {
    if (retry === null || retryCause === "capped" || retryCause === "shutdown" || calm !== null || hidden()) return;
    calm = setTimeout(() => (calm = null), earlyGap);
    clearTimeout(retry);
    retry = null;
    decide();
  };

  /**
   * answered hurries on a successful answer of the server to another
   * request only when the last attempt got no HTTP answer at all: after one,
   * the server is known to be reachable and only the live request fails
   * (a proxy's error or cut), so the backoff stands. Any answer that says
   * the session changed makes the connection again.
   */
  const answered = (response, ok) => {
    // On the connection's own answer the header tells of its checks:
    // acting on it would loop.
    if (response?.headers.get(sessionHeader) === "reconnect" && !response.url?.endsWith(livePath)) remake();
    if (ok && !reached) hurry();
  };

  /**
   * remake makes the connection again for an answer that started or ended
   * the session: the server keeps the audience a connection started with.
   * Names refused before are tried again, and the first open after it asks
   * every failed member again. A hidden page, or one waiting after a loss,
   * connects with the new session anyway when it does.
   */
  const remake = () => {
    remade = true;
    const refused = refusedKey !== null;
    refusedKey = null;
    if (conn === null && !refused) return;
    close("reconnect");
    decide();
  };

  // decide connects when the page should hold a connection and holds none
  // for its names, after the instances or the visibility changed; an open
  // connection changes its names in place (rename).
  let deciding = false;
  const decide = () => {
    if (deciding) return;
    deciding = true;
    queueMicrotask(() => {
      deciding = false;
      const listed = names();
      if (listed.shards.length + listed.resources.length + listed.events.length === 0 && streamWants === 0 && lingering === null) {
        close(null);
        show(null);
        return;
      }
      if (hidden()) {
        // A server gone while the page was hidden shows when it is shown:
        // the first attempt then counts as the first after a loss.
        if (conn !== null) afterLoss = true;
        close("hidden");
        return;
      }
      const key = keyOf(listed);
      if (key === refusedKey) return;
      refusedKey = null;
      if (conn !== null ? conn.key === key : retry !== null) return;
      if (conn !== null && conn.id !== null) rename(conn, listed, key);
      else connect(listed, key);
    });
  };

  /**
   * rename asks the server to change the names of the open connection mine
   * to listed in place: one update under way at a time; its names frame
   * decides again, so the names wanted meanwhile follow, the last of them.
   * Any answer but 204, or none within namesWait, makes the connection
   * again; a 412 is a stale page's.
   */
  const rename = async (mine, listed, key) => {
    if (mine.pending !== null) return;
    const status = await sendNames(fetch, mine, { key, listed }, bodyOf(listed, false), namesWait);
    if (status === 204 || conn !== mine || mine.controller.signal.aborted) return;
    if (status === 412) {
      endForGood(mine, key);
      return;
    }
    const now = names();
    connect(now, keyOf(now));
  };

  const connect = async (listed, key) => {
    const old = conn;
    const mine = { controller: new AbortController(), key, kept: new Set(), resources: new Set(), events: new Set(), id: null, pending: null };
    conn = mine;
    old?.controller.abort();
    if (old !== null) cut("reconnect");
    show("connecting");
    let response;
    reached = false;
    try {
      response = await post(fetch, livePath, JSON.stringify(bodyOf(listed, true)), mine.controller.signal);
    } catch {
      if (conn === mine) ended(mine, "lost", true);
      return;
    }
    if (conn !== mine) return;
    reached = true;
    const { status } = response;
    if (status === 200) {
      await read(mine, response, listed);
      return;
    }
    if (status === 429 || status === 503) ended(mine, "capped", true, retryAfter(response));
    else if (refusals.has(status)) refuse(mine, `status ${status}`);
    else if (status === 412) endForGood(mine, key);
    else ended(mine, "lost", true);
  };

  /**
   * endForGood ends the connection mine, final for the page until its live
   * names are no longer those of key. Alone it is the end of a page of
   * another build (412): staleFetch reloads it, and the answer never
   * settles; a page the visitor kept asks no more.
   */
  const endForGood = (mine, key) => {
    if (conn === mine) conn = null;
    mine.controller.abort();
    refusedKey = key;
    show("refused");
    cut("refused");
    settle(null);
  };

  /**
   * read reads the frames of an open connection until it ends.
   */
  const read = async (mine, response, listed) => {
    const reader = response.body.getReader();
    const decoder = new TextDecoder("utf-8", { fatal: true });
    let buffered = "";
    let opened = false;
    let timer = null;
    const limitOf = (text) => (text.startsWith('["value",') ? valueLineBytes : liveLimits.liveLineBytes);
    const heard = () => {
      clearTimeout(timer);
      timer = setTimeout(() => mine.controller.abort(), silence);
    };
    try {
      heard();
      for (;;) {
        const chunk = await reader.read();
        if (conn !== mine) return;
        if (chunk.done) break;
        heard();
        buffered += decoder.decode(chunk.value, { stream: true });
        for (let newline = buffered.indexOf("\n"); newline >= 0; newline = buffered.indexOf("\n")) {
          const line = buffered.slice(0, newline);
          buffered = buffered.slice(newline + 1);
          if (utf8.encode(line).length > limitOf(line)) throw new Error("a line over the limit");
          const end = opened ? frame(mine, JSON.parse(line)) : open(mine, JSON.parse(line), listed);
          if (opened && end === null) asked = false;
          opened = true;
          if (end === "refused") return;
          if (end !== null) {
            ended(mine, end, false);
            return;
          }
        }
        if (buffered.length > limitOf(buffered)) throw new Error("a line over the limit");
      }
      throw new Error("the connection ended without a frame that ends it");
    } catch {
      if (conn === mine) ended(mine, "lost", !opened);
    } finally {
      clearTimeout(timer);
      reader.cancel?.().catch?.(() => {});
    }
  };

  /**
   * open reads the first frame, ["open", [KEPT...], [EVENTS...], BOUND,
   * CONN], and [RESOURCES...] after it when the page listed resources:
   * "refused" when it keeps nothing, else null. Every member that failed
   * so that asking again may change it (askAgain) asks again: a server that
   * kept running sends no frame for what failed
   * while the connection was lost. The first open after the session
   * changed (remake) asks every failed member again, a final status too:
   * the visitor is someone else now.
   */
  const open = (mine, line, listed) => {
    const [kind, kept, events, named, id, ...rest] = Array.isArray(line) ? line : [];
    if (kind !== "open" || rest.length !== (listed.resources.length > 0 ? 1 : 0) || typeof id !== "string" || !connIdForm.test(id)) throw new Error("no open frame");
    mine.id = id;
    if (keep(mine, kept, events, named, listed, rest[0])) return "refused";
    show("open");
    const everyFailed = remade;
    remade = false;
    for (const member of members()) {
      const failed = member.failed();
      if (everyFailed ? failed !== "" : askAgain(failed)) push(member);
    }
    // Every end of a connection aborts it.
    const lasted = setTimeout(() => (lostWaits = 0), lasting);
    mine.controller.signal.addEventListener("abort", () => clearTimeout(lasted));
    cappedWaits = 0;
    afterLoss = false;
    if (warned) console.info("templstack: the live connection is open again");
    warned = false;
    settle(attachable(mine));
    return null;
  };

  /**
   * keep takes the names an open or names frame kept of listed, KEPT,
   * EVENTS and RESOURCES ([] when the page listed none), with the bound of
   * the wait after a loss, BOUND: true when it kept none of them, which
   * refuses the connection. A frame of other names ends it as lost.
   */
  const keep = (mine, kept, events, named, listed, keptResources = []) => {
    const among = (names, all) => Array.isArray(names) && names.every((name) => all.includes(name));
    const valid = among(kept, listed.shards) && among(events, listed.events) && among(keptResources, listed.resources) && Number.isSafeInteger(named) && named >= boundLimits.min && named <= boundLimits.max;
    if (!valid) throw new Error("a frame of other names");
    mine.kept = new Set(kept);
    mine.resources = new Set(keptResources);
    mine.events = new Set(events);
    if (dev) {
      const kinds = [["live shard", listed.shards, mine.kept], ["live resource", listed.resources, mine.resources], ["server event", listed.events, mine.events]];
      for (const [label, names, held] of kinds) {
        for (const name of names) {
          if (held.has(name) || reportedDrops.has(`${label} ${name}`)) continue;
          reportedDrops.add(`${label} ${name}`);
          console.error(`templstack: ${label} ${name} is left out of the live connection: unknown, not live, of another route tree, or refused by its middleware`);
        }
      }
    }
    if (listed.shards.length + listed.resources.length + listed.events.length > 0 && mine.kept.size + mine.resources.size + mine.events.size === 0) {
      refuse(mine, "no name kept");
      return true;
    }
    bound = named;
    return false;
  };

  /**
   * renamed takes the names frame of the update under way,
   * ["names", [KEPT...], [EVENTS...], BOUND, TOKEN, [RESOURCES...]?]: from
   * here on the connection's frames are of its names. The names wanted
   * meanwhile follow.
   */
  const renamed = (mine, { key, listed }, [, kept, events, named, , keptResources]) => {
    mine.key = key;
    if (keep(mine, kept, events, named, listed, keptResources)) return "refused";
    decide();
    return null;
  };

  /**
   * frame acts on a frame after the first: the cause of an end, or null. A
   * refresh or resource frame's field is a generation, an event frame's its
   * detail.
   */
  const frame = (mine, line) => {
    const [kind, name, field, ...rest] = Array.isArray(line) ? line : [];
    if (kind === "names") {
      // One the page did not ask for: the connection is made anew with the
      // page's own names.
      const update = takeNames(mine, line);
      return update === null ? "reconnect" : renamed(mine, update, line);
    }
    const [kept, of, gens] = kind === "refresh" ? [mine.kept, instances, current.shards] : [mine.resources, resources.keys(), current.resources];
    // A generation starts at 1: 0 is how a page lists a name it holds none
    // of, and a frame of it would pass for the one such a page holds.
    if ((kind === "refresh" || kind === "resource") && rest.length === 0 && kept.has(name) && Number.isSafeInteger(field) && field >= 1) {
      gens.framed(name, field);
      for (const member of of) {
        // A member that holds the generation already, its last request a
        // success (an answer ahead of its frame brought it), has nothing to
        // ask.
        if (member.name !== name || (member.gen === field && !member.failed())) continue;
        member.gen = field;
        push(member);
      }
      return null;
    }
    if (kind === "event" && rest.length === 0 && mine.events.has(name) && isAppEvent(name) && detailFits(field)) {
      emitOn(view, [{ name, detail: field }]);
      return null;
    }
    if (streamKinds.has(kind) && Number.isSafeInteger(name) && name >= 1 && name <= lastId) {
      // The frames of a stream detached or ended meanwhile are dropped.
      routes.get(name)?.frame(kind, line.slice(2));
      return null;
    }
    if (line.length === 1 && kind === "ping") return null;
    if (line.length === 1 && (kind === "reconnect" || kind === "shutdown")) return kind;
    throw new Error("an unknown frame");
  };

  /**
   * refuse ends a connection refused by the checks, for good.
   */
  const refuse = (mine, reason) => {
    endForGood(mine, mine.key);
    console.error(`templstack: the live connection was refused (${reason}); the page's live shards are not refreshed by the server`);
  };

  /**
   * ended ends a connection with cause and schedules the next attempt;
   * failed marks an attempt that never opened.
   */
  const ended = (mine, cause, failed, after = null) => {
    if (conn === mine) conn = null;
    mine.controller.abort();
    show(cause);
    cut(cause);
    // A stream waiting reads directly while the connection cannot open.
    if (cause === "lost" || cause === "capped") settle(null);
    let wait = 0;
    const again = asked;
    asked = cause === "reconnect";
    switch (cause) {
      case "reconnect":
        afterLoss = true; // only a failure of the new connection counts
        // At once, as a deploy hands its connections over; one right after
        // another, with no other end or frame after the open one between,
        // waits as after a loss: a faulty server does not get a connection
        // per round trip.
        if (again) wait = backoff({ first: lostFirst, max: bound }, lostWaits++, bound);
        break;
      case "capped":
        if (!warned) console.warn("templstack: the server holds the most live connections; the page connects again later");
        warned = true;
        wait = after ?? backoff(cappedWait, cappedWaits++);
        break;
      default: // lost, shutdown
        if (failed && afterLoss) {
          // The first attempt after a loss failed: each live shard and
          // resource asks once, so its Failed() and templstack:error show
          // it.
          afterLoss = false;
          if (!warned) console.warn("templstack: the live connection is lost; the page connects again");
          warned = true;
          for (const member of members()) push(member);
        }
        if (!failed) afterLoss = true;
        // After a shutdown the pages of a restart spread their first
        // attempts; later ones wait as after a loss.
        if (cause === "shutdown") wait = Math.floor(Math.random() * shutdownSpread);
        else wait = backoff({ first: lostFirst, max: bound }, lostWaits++, bound);
    }
    if (wait === 0) {
      decide();
      return;
    }
    retryCause = cause;
    retry = setTimeout(() => {
      retry = null;
      decide();
    }, wait);
  };

  /**
   * visibilityChanged decides again when the page shows or hides; shown
   * during a wait after a loss, it connects at once.
   */
  const visibilityChanged = () => {
    hurry();
    decide();
  };
  /**
   * online hurries a wait after a loss; while the connection is open, each
   * member whose last request failed so that asking again may change it
   * (askAgain) asks again: its retries
   * (shardTiming.js reread) gave up before the network came back, and the
   * server sends no frame for it.
   */
  const online = () => {
    hurry();
    if (conn === null || conn.id === null) return;
    for (const member of members()) {
      if (askAgain(member.failed())) push(member);
    }
  };
  if (view !== null) {
    listen(view, "pagehide", () => close("hidden"));
    listen(view, "pageshow", visibilityChanged);
    listen(view, "online", online);
    onServerAnswer(view, answered);
  }
  listen(doc, "visibilitychange", visibilityChanged);

  /**
   * flushDetaches sends the detaches of a task, one request per
   * connection, with keepalive when it fits the budget (keepaliveTake): the
   * page may be leaving.
   */
  const flushDetaches = () => {
    for (const [id, streams] of detaching) {
      const text = JSON.stringify({ conn: id, streams: [...streams] });
      const release = keepaliveTake(text);
      post(fetch, detachPath, text, undefined, release !== null)
        .catch(() => {})
        .finally(() => release?.());
    }
    detaching.clear();
  };

  /**
   * attachable returns what an attached stream uses of the open connection
   * mine: its id, attach(route), which routes the frames of a new stream id
   * to route and returns the id, forget(id), and detach(id), which stops
   * the stream on the server, batched per task.
   */
  const attachable = (mine) => ({
    id: mine.id,
    attach: (route) => {
      const id = ++lastId;
      if (conn === mine) routes.set(id, route);
      else route.ended("reconnect");
      return id;
    },
    forget: (id) => routes.delete(id),
    detach: (id) => {
      routes.delete(id);
      if (detaching.size === 0) queueMicrotask(flushDetaches);
      if (!detaching.has(mine.id)) detaching.set(mine.id, new Set());
      detaching.get(mine.id).add(id);
    },
  });

  const streams = {
    /**
     * want counts a stream that wants the connection until the function it
     * returns is called; fetch sends the connection's requests.
     */
    want: (send) => {
      fetch ??= send;
      streamWants++;
      clearTimeout(lingering);
      lingering = null;
      decide();
      let wanted = true;
      return () => {
        if (!wanted) return;
        wanted = false;
        if (--streamWants > 0) return;
        lingering = setTimeout(() => {
          lingering = null;
          decide();
        }, streamLinger);
      };
    },
    /**
     * opened resolves to the open connection (attachable), at once or once
     * it opens, or to null when it cannot open now: a loss or a full server
     * it waits after, a refusal, or signal aborted.
     */
    opened: (signal) => {
      if (conn !== null && conn.id !== null) return Promise.resolve(attachable(conn));
      if (retry !== null || refusedKey !== null || signal.aborted) return Promise.resolve(null);
      const { promise, resolve } = Promise.withResolvers();
      const waiter = (value) => {
        waiters.delete(waiter);
        signal.removeEventListener("abort", aborted);
        resolve(value);
      };
      const aborted = () => waiter(null);
      waiters.add(waiter);
      signal.addEventListener("abort", aborted);
      decide();
      return promise;
    },
    remake,
  };

  /**
   * joined decides the names again for what ctx's owner listed, and once
   * more when the owner is released, after leave took it back.
   */
  const joined = (ctx, leave) => {
    fetch = ctx.loadFetch;
    dev = ctx.dev;
    ctx.owner.onDispose(() => {
      leave();
      decide();
    });
    decide();
  };
  return {
    streams,
    join: (ctx, instance) => {
      instances.add(instance);
      joined(ctx, () => {
        instances.delete(instance);
        unqueue(instance);
      });
      catchUp(instance, current.shards);
    },
    joinResource: (ctx, member) => {
      const leave = count(resources, member);
      joined(ctx, () => {
        if (leave()) unqueue(member);
      });
      catchUp(member, current.resources);
    },
    catchUpResource: (member) => {
      const known = current.resources.of(member.name);
      if (conn === null || known === undefined || known === member.gen) return false;
      catchUp(member, current.resources);
      return true;
    },
    listen: (ctx, name) => joined(ctx, count(events, name)),
  };
};
