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
//
// This file holds the registry and the frames of its names; the connection
// itself (attempts, waits, loss, refusal) is liveConnection.js.

import { detailFits, documentOf, emitOn, isAppEvent } from "./appEvents.js";
import { get } from "./dom.js";
import { count, frameRequests, generation, liveLimits, knownGenerations } from "./liveFrames.js";
import { liveConnection } from "./liveConnection.js";
import { keepaliveTake, post } from "./procedure.js";
import { shardState } from "./wire.js";

/**
 * liveFrames are the kinds of the frames, as browser/testdata/shards.json
 * lists them; ping and shutdown are spelled as a stream's.
 */
export const liveFrames = ["open", "refresh", "event", "names", "resource", "attach", "value", "end", "fail", "ping", "reconnect", "shutdown"];
/**
 * streamKinds are the frames of an attached stream, routed by its id.
 */
const streamKinds = new Set(["attach", "value", "end", "fail"]);
const detachPath = "/_templstack/live/detach";
/**
 * streamLinger is how long the connection outlives the last attached
 * stream that wanted it, so the stream's restart finds it open.
 */
const streamLinger = 5000;

const registries = new WeakMap(); // document -> registry

/**
 * joinLive adds a live instance of shard name, whose marker carried
 * generation gen, to the registry of its document, until ctx's owner is
 * released. pushed(done, again, byNews) renders it again for a frame and calls done
 * when the request it caused ended or its answer is held (at once when it
 * sent none: its request is under way, and again() asks once more as that
 * ends). It returns the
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
 * renewLive makes the live connection of doc again for a session another
 * tab changed, and has every live shard and live resource of the page ask
 * again, once, though its generation did not move: what it shows may be the
 * old session's. A page without live parts does nothing.
 */
export const renewLive = (doc) => registries.get(doc)?.renew();

/**
 * bindingNews runs bind, which puts an answer to a request byNews (stale.js
 * askedByNews) in place in node's document, or in node, a document: what the
 * live parts it brings ask to reach the current generation is by news too,
 * and so is what its bindings ask for (bindsNews).
 */
export const bindingNews = (node, bind) => {
  const registry = registries.get(documentOf(node));
  if (registry === undefined) bind();
  else registry.bindingNews(bind);
};

/**
 * bindsNews reports whether such an answer is being put in place in node's
 * document, the update its values cause included: a resource read first now
 * (resource.js get) is asked for by news.
 */
export const bindsNews = (node) => registries.get(documentOf(node))?.bindsNews() ?? false;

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
  const instances = new Set();
  const resources = new Map(); // live resource member -> count of the bindings that captured it
  const members = () => [...instances, ...resources.keys()];
  const events = new Map(); // server event -> count of its handlers
  let cutReported = false;
  const reportedDrops = new Set();
  const routes = new Map(); // attached stream id -> its route (liveStreams.js)
  let lastId = 0; // the last id given to an attached stream
  const detaching = new Map(); // connection id -> stream ids to detach
  let streamWants = 0; // attached streams that want a connection
  let lingering = null; // the timer that keeps it after the last one
  const waiters = new Set(); // streams waiting for an open connection

  /**
   * cut ends every attached stream of the connection with cause.
   */
  const cut = (cause) => {
    const ended = [...routes.values()];
    routes.clear();
    for (const route of ended) route.ended(cause);
  };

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
    const gens = (names, of, known) => Object.fromEntries(names.map((name) => [name, known.renewing(name) ? 0 : generation(name, of)]));
    const body = { shards: gens(listed.shards, [...instances], current.shards) };
    if (listed.resources.length > 0) body.resources = gens(listed.resources, [...resources.keys()], current.resources);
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
    note(member);
    if (catching.size === 0) queueMicrotask(caughtUp);
    catching.set(member, gens);
  };
  const caughtUp = () => {
    const due = [...catching];
    catching.clear();
    for (const [member, gens] of due) {
      const known = gens.of(member.name);
      if (connection.connected() && known !== undefined && known !== member.gen && (instances.has(member) || resources.has(member))) push(member, brought.has(member));
    }
  };
  // The members the content of an answer byNews brought (bindingNews): their
  // catch up is by news, and so is the first frame of their name, until a
  // ping: a connection made meanwhile frames another generation at once.
  let binding = false;
  let updating = 0; // the answers byNews whose update is not over
  const brought = new Set();
  const note = (member) => {
    if (binding) brought.add(member);
    else brought.delete(member);
  };

  /**
   * flushDetaches sends the detaches of a task with send, one request per
   * connection, with keepalive when it fits the budget (keepaliveTake): the
   * page may be leaving.
   */
  const flushDetaches = (send) => {
    for (const [id, streams] of detaching) {
      const text = JSON.stringify({ conn: id, streams: [...streams] });
      const release = keepaliveTake(text);
      post(send, detachPath, text, undefined, release !== null)
        .catch(() => {})
        .finally(() => release?.());
    }
    detaching.clear();
  };

  /**
   * attachable returns what an attached stream uses of the open connection
   * mine: its id, attach(route), which routes the frames of a new stream id
   * to route and returns the id, forget(id), and detach(id), which stops
   * the stream on the server, batched per task. isCurrent() tells whether
   * mine is still the connection held; send() the fetch of its requests.
   */
  const attachable = (mine, { isCurrent, send }) => ({
    id: mine.id,
    attach: (route) => {
      const id = ++lastId;
      if (isCurrent()) routes.set(id, route);
      else route.ended("reconnect");
      return id;
    },
    forget: (id) => routes.delete(id),
    detach: (id) => {
      routes.delete(id);
      if (detaching.size === 0) queueMicrotask(() => flushDetaches(send()));
      if (!detaching.has(mine.id)) detaching.set(mine.id, new Set());
      detaching.get(mine.id).add(id);
    },
  });

  /**
   * settle hands value, an open connection or null (stream directly), to
   * the streams waiting for one.
   */
  const settle = (value) => {
    for (const waiter of [...waiters]) waiter(value);
  };

  const streams = {
    /**
     * want counts a stream that wants the connection until the function it
     * returns is called; send is the fetch of the connection's requests.
     */
    want: (send) => {
      connection.lend(send);
      streamWants++;
      clearTimeout(lingering);
      lingering = null;
      connection.decide();
      let wanted = true;
      return () => {
        if (!wanted) return;
        wanted = false;
        if (--streamWants > 0) return;
        lingering = setTimeout(() => {
          lingering = null;
          connection.decide();
        }, streamLinger);
      };
    },
    /**
     * opened resolves to the open connection (attachable), at once or once
     * it opens, or to null when it cannot open now: a loss or a full server
     * it waits after, a refusal, or signal aborted.
     */
    opened: (signal) => {
      const held = connection.open();
      if (held !== null) return Promise.resolve(held);
      if (connection.waiting() || signal.aborted) return Promise.resolve(null);
      const { promise, resolve } = Promise.withResolvers();
      const waiter = (value) => {
        waiters.delete(waiter);
        signal.removeEventListener("abort", aborted);
        resolve(value);
      };
      const aborted = () => waiter(null);
      waiters.add(waiter);
      signal.addEventListener("abort", aborted);
      connection.decide();
      return promise;
    },
    remake: () => connection.remake(),
  };

  /**
   * reportDrops writes, once each, the names of listed that the connection
   * mine left out.
   */
  const reportDrops = (mine, listed) => {
    const kinds = [["live shard", listed.shards, mine.kept], ["live resource", listed.resources, mine.resources], ["server event", listed.events, mine.events]];
    for (const [label, names, held] of kinds) {
      for (const name of names) {
        if (held.has(name) || reportedDrops.has(`${label} ${name}`)) continue;
        reportedDrops.add(`${label} ${name}`);
        console.error(`templstack: ${label} ${name} is left out of the live connection: unknown, not live, of another route tree, or refused by its middleware`);
      }
    }
  };

  /**
   * deliver acts on a frame of a name the connection mine kept, or of an
   * attached stream: a refresh or resource frame's field is a generation, an
   * event frame's its detail. It returns whether the frame was one of those.
   */
  const deliver = (mine, line) => {
    const [kind, name, field, ...rest] = Array.isArray(line) ? line : [];
    if (kind === "ping") brought.clear();
    const [kept, of, gens] = kind === "refresh" ? [mine.kept, instances, current.shards] : [mine.resources, resources.keys(), current.resources];
    // A generation starts at 1: 0 is how a page lists a name it holds none
    // of, and a frame of it would pass for the one such a page holds.
    if ((kind === "refresh" || kind === "resource") && rest.length === 0 && kept.has(name) && Number.isSafeInteger(field) && field >= 1) {
      const byNews = gens.renewing(name);
      gens.framed(name, field);
      for (const member of of) {
        // A member that holds the generation already, its last request a
        // success (an answer ahead of its frame brought it), has nothing to
        // ask; but after news, whose session it was brought for is unknown.
        if (member.name !== name) continue;
        const told = brought.delete(member) || byNews;
        if (member.gen === field && !member.failed() && !byNews) continue;
        member.gen = field;
        push(member, told);
      }
      return true;
    }
    if (kind === "event" && rest.length === 0 && mine.events.has(name) && isAppEvent(name) && detailFits(field)) {
      emitOn(view, [{ name, detail: field }]);
      return true;
    }
    if (streamKinds.has(kind) && Number.isSafeInteger(name) && name >= 1 && name <= lastId) {
      // The frames of a stream detached or ended meanwhile are dropped.
      routes.get(name)?.frame(kind, line.slice(2));
      return true;
    }
    return false;
  };

  const connection = liveConnection(doc, view, { names, bodyOf, members, push, deliver, cut, attachable, reportDrops, wanted: () => streamWants > 0 || lingering !== null, settle });

  /**
   * joined decides the names again for what ctx's owner listed, and once
   * more when the owner is released, after leave took it back.
   */
  const joined = (ctx, leave) => {
    connection.use(ctx);
    ctx.owner.onDispose(() => {
      leave();
      connection.decide(!binding);
    });
    connection.decide(!binding);
  };
  return {
    streams,
    bindingNews: (bind) => {
      binding = true;
      updating++;
      try {
        bind();
      } finally {
        binding = false;
        // The update bind caused was queued before this (reactive.js flush).
        queueMicrotask(() => updating--);
      }
    },
    bindsNews: () => updating > 0,
    /**
     * renew is renewLive: the names are listed with 0, which the server
     * frames.
     */
    renew: () => {
      current.shards.renew([...instances]);
      current.resources.renew([...resources.keys()]);
      connection.remake({ everyMember: true });
    },
    join: (ctx, instance) => {
      instances.add(instance);
      joined(ctx, () => {
        instances.delete(instance);
        brought.delete(instance);
        unqueue(instance);
      });
      catchUp(instance, current.shards);
    },
    joinResource: (ctx, member) => {
      const leave = count(resources, member);
      joined(ctx, () => {
        if (!leave()) return;
        brought.delete(member);
        unqueue(member);
      });
      catchUp(member, current.resources);
    },
    catchUpResource: (member) => {
      note(member);
      const known = current.resources.of(member.name);
      if (!connection.connected() || known === undefined || known === member.gen) return false;
      catchUp(member, current.resources);
      return true;
    },
    listen: (ctx, name) => joined(ctx, count(events, name)),
  };
};
