// Live shards (design of add-live-shards): a visible page that shows live
// shards holds one connection, POST /_templstack/live, listing their names
// with the generation it saw of each. A frame names a shard whose content
// moved; the page then renders each instance of it again with an ordinary
// shard request, as a poll does. Only names and generations travel: nothing
// in a frame is rendered or evaluated.
//
// The registry is per document: the instances of the page on screen join
// it (bindShard), and leave with their owner, so a page reached by
// navigation in place lists its own names.

import { get, listen, ownerDocument, precedes, removeAttribute, setAttribute } from "./dom.js";
import { post } from "./procedure.js";
import { onServerAnswer } from "./stale.js";
import { shardState } from "./wire.js";

/**
 * liveLimits are those of the shared table (browser/testdata/shards.json):
 * names a connection lists, bytes of a line, frame-caused requests under
 * way per page.
 */
export const liveLimits = { liveNames: 64, liveLineBytes: 4096, liveRequests: 4 };

const livePath = "/_templstack/live";
/**
 * liveFrames are the kinds of the frames, as browser/testdata/shards.json
 * lists them; ping and shutdown are spelled as a stream's.
 */
export const liveFrames = ["open", "refresh", "ping", "reconnect", "shutdown"];
const stateAttribute = "data-templstack-live";
/**
 * sessionHeader, "reconnect" on an answer whose request started or ended
 * the session, makes the connection again (remake).
 */
const sessionHeader = "X-Templstack-Live";
/**
 * silence is how long a connection may go without a line: the server pings
 * every 15 s.
 */
const silence = 45_000;
/**
 * The waits before a new attempt, in milliseconds. The wait after a loss
 * doubles up to its bound: the one the last open frame named (ui.Reconnect,
 * from boundLimits.min to boundLimits.max), else boundLimits.max.
 */
const lostFirst = 1000;
const boundLimits = { min: 1000, max: 30_000 };
const cappedWait = { first: 60_000, max: 600_000 };
/**
 * earlyGap is the least time between two early attempts (hurry), so a
 * server that does not answer yet is not asked on every hint.
 */
const earlyGap = 1000;
/**
 * lasting is how long a connection has to stay open to bring the wait after
 * a loss back to its first: a proxy that cuts it right after the open frame
 * would otherwise bring an attempt a second.
 */
const lasting = 30_000;
const shutdownSpread = 5000;
/**
 * refusals are the statuses of the request checks: final for the page.
 */
const refusals = new Set([400, 403, 404, 405, 413, 415]);

const utf8 = new TextEncoder();
const registries = new WeakMap(); // document -> registry

/**
 * joinLive adds a live instance of shard name, whose marker carried
 * generation gen, to the registry of its document, until ctx's owner is
 * released. pushed(done) renders it again for a frame and calls done when
 * the request it caused ended (at once when it sent none).
 */
export const joinLive = (ctx, start, name, gen, pushed) => {
  const doc = ownerDocument(start);
  if (doc === null) return;
  let registry = registries.get(doc);
  if (registry === undefined) registries.set(doc, (registry = liveRegistry(doc)));
  const state = shardState(name, ctx); // what the shard's Failed() reads
  registry.join(ctx, { start, name, gen, pushed, failed: () => state.failed() !== "" });
};

/**
 * backoff returns a wait from first doubling n times up to max, plus a random
 * part of up to a tenth; one that would pass bound is the random part less
 * instead, so no wait passes it.
 */
const backoff = ({ first, max }, n, bound = Infinity) => {
  const base = Math.min(first * 2 ** n, max);
  const spread = Math.floor(Math.random() * (base / 10));
  return base + spread > bound ? base - spread : base + spread;
};

/**
 * retryAfter reads Retry-After in whole seconds, bounded to 1 s and 10
 * minutes; null for none or a date.
 */
const retryAfter = (response) => {
  const value = response.headers.get("Retry-After");
  if (value === null || !/^[0-9]{1,9}$/.test(value)) return null;
  return Math.min(Math.max(Number(value), 1), 600) * 1000;
};

const liveRegistry = (doc) => {
  const view = get(doc, "defaultView");
  const root = get(doc, "documentElement");
  const instances = new Set();
  let fetch = null;
  let dev = false;
  let conn = null; // { controller, key, kept }
  let retry = null; // the timer of the next attempt
  let retryCause = null; // the cause of the end it follows
  let calm = null; // the timer of the second after an early attempt
  let bound = boundLimits.max; // of the wait after a loss
  let refusedKey = null; // the names whose connection was refused for good
  let lostWaits = 0;
  let cappedWaits = 0;
  let afterLoss = false; // the next attempt is the first after a lost or shutdown end
  let reached = false; // the last attempt got an HTTP answer
  let warned = false; // a warning was written since the last open
  const reportedDrops = new Set();
  let cutReported = false;

  const show = (state) => {
    if (root === null) return;
    if (state === null) removeAttribute(root, stateAttribute);
    else setAttribute(root, stateAttribute, state);
  };
  const hidden = () => get(doc, "visibilityState") === "hidden";

  /**
   * names returns the names to list, sorted, at most liveNames;
   * generation the one listed for name: the one its instances share, else
   * 0, which the server answers with a refresh frame. Generations of an
   * audience are random: no order tells which of two is the newer.
   */
  const names = () => {
    const all = [...new Set([...instances].map((i) => i.name))].sort();
    if (all.length > liveLimits.liveNames && !cutReported) {
      cutReported = true;
      console.error(`templstack: the page shows ${all.length} live shards; the live connection lists the first ${liveLimits.liveNames}`);
    }
    return all.slice(0, liveLimits.liveNames);
  };
  const generation = (name) => {
    const gens = new Set([...instances].filter((i) => i.name === name).map((i) => i.gen));
    return gens.size === 1 ? [...gens][0] : 0;
  };

  // Requests caused by frames: at most liveRequests under way, the others
  // waiting in document order.
  const waiting = [];
  let running = 0;
  const pump = () => {
    waiting.sort((a, b) => (precedes(a.start, b.start) ? -1 : 1));
    while (running < liveLimits.liveRequests && waiting.length > 0) {
      const instance = waiting.shift();
      running++;
      let done = false;
      instance.pushed(() => {
        if (done) return;
        done = true;
        running--;
        pump();
      });
    }
  };
  const push = (instance) => {
    if (waiting.includes(instance)) return;
    waiting.push(instance);
    pump();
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
   * Names refused before are tried again. A hidden page, or one waiting
   * after a loss, connects with the new session anyway when it does.
   */
  const remake = () => {
    const refused = refusedKey !== null;
    refusedKey = null;
    if (conn === null && !refused) return;
    close("reconnect");
    decide();
  };

  // decide connects when the page should hold a connection and holds none
  // for its names, after the instances or the visibility changed.
  let deciding = false;
  const decide = () => {
    if (deciding) return;
    deciding = true;
    queueMicrotask(() => {
      deciding = false;
      const listed = names();
      if (listed.length === 0) {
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
      const key = listed.join("\n");
      if (key === refusedKey) return;
      refusedKey = null;
      if (conn !== null ? conn.key === key : retry !== null) return;
      connect(listed, key);
    });
  };

  const connect = async (listed, key) => {
    const old = conn;
    const mine = { controller: new AbortController(), key, kept: new Set() };
    conn = mine;
    old?.controller.abort();
    show("connecting");
    const body = JSON.stringify({ shards: Object.fromEntries(listed.map((name) => [name, generation(name)])) });
    let response;
    reached = false;
    try {
      response = await post(fetch, livePath, body, mine.controller.signal);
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
    else if (status === 412) {
      // A page of another build: staleFetch reloads it, and the answer
      // never settles; a page the visitor kept asks no more.
      conn = null;
      refusedKey = key;
      show("refused");
    } else ended(mine, "lost", true);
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
          if (utf8.encode(line).length > liveLimits.liveLineBytes) throw new Error("a line over the limit");
          const end = opened ? frame(mine, JSON.parse(line)) : open(mine, JSON.parse(line), listed);
          opened = true;
          if (end === "refused") return;
          if (end !== null) {
            ended(mine, end, false);
            return;
          }
        }
        if (buffered.length > liveLimits.liveLineBytes) throw new Error("a line over the limit");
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
   * open reads the first frame, ["open", [KEPT...]] or ["open", [KEPT...],
   * BOUND]: "refused" when it keeps nothing, else null. Every instance whose
   * shard failed asks again: a server that kept running sends no frame for
   * what failed while the connection was lost.
   */
  const open = (mine, line, listed) => {
    const [kind, kept, ...rest] = Array.isArray(line) ? line : [];
    const [named = boundLimits.max] = rest;
    const valid = kind === "open" && rest.length <= 1 && Array.isArray(kept) && kept.every((name) => listed.includes(name)) && Number.isSafeInteger(named) && named >= boundLimits.min && named <= boundLimits.max;
    if (!valid) throw new Error("no open frame");
    mine.kept = new Set(kept);
    if (dev) {
      for (const name of listed) {
        if (mine.kept.has(name) || reportedDrops.has(name)) continue;
        reportedDrops.add(name);
        console.error(`templstack: live shard ${name} is left out of the live connection: unknown, not live, of another route tree, or refused by its middleware`);
      }
    }
    if (mine.kept.size === 0) {
      refuse(mine, "no name kept");
      return "refused";
    }
    show("open");
    bound = named;
    for (const instance of instances) {
      if (instance.failed()) push(instance);
    }
    // Every end of a connection aborts it.
    const lasted = setTimeout(() => (lostWaits = 0), lasting);
    mine.controller.signal.addEventListener("abort", () => clearTimeout(lasted));
    cappedWaits = 0;
    afterLoss = false;
    if (warned) console.info("templstack: the live connection is open again");
    warned = false;
    return null;
  };

  /**
   * frame acts on a frame after the first: the cause of an end, or null.
   */
  const frame = (mine, line) => {
    const [kind, name, gen, ...rest] = Array.isArray(line) ? line : [];
    if (kind === "refresh" && rest.length === 0 && mine.kept.has(name) && Number.isSafeInteger(gen) && gen >= 0) {
      for (const instance of instances) {
        if (instance.name !== name) continue;
        instance.gen = gen;
        push(instance);
      }
      return null;
    }
    if (line.length === 1 && kind === "ping") return null;
    if (line.length === 1 && (kind === "reconnect" || kind === "shutdown")) return kind;
    throw new Error("an unknown frame");
  };

  /**
   * refuse ends a connection refused by the checks: final for the page
   * until its live names change.
   */
  const refuse = (mine, reason) => {
    if (conn === mine) conn = null;
    mine.controller.abort();
    refusedKey = mine.key;
    show("refused");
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
    let wait = 0;
    switch (cause) {
      case "reconnect":
        afterLoss = true; // only a failure of the new connection counts
        break;
      case "capped":
        if (!warned) console.warn("templstack: the server holds the most live connections; the page connects again later");
        warned = true;
        wait = after ?? backoff(cappedWait, cappedWaits++);
        break;
      default: // lost, shutdown
        if (failed && afterLoss) {
          // The first attempt after a loss failed: each live shard asks
          // once, so its Failed() and templstack:error show it.
          afterLoss = false;
          if (!warned) console.warn("templstack: the live connection is lost; the page connects again");
          warned = true;
          for (const instance of instances) push(instance);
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
  if (view !== null) {
    listen(view, "pagehide", () => close("hidden"));
    listen(view, "pageshow", visibilityChanged);
    listen(view, "online", hurry);
    onServerAnswer(view, answered);
  }
  listen(doc, "visibilitychange", visibilityChanged);

  return {
    join: (ctx, instance) => {
      fetch = ctx.loadFetch;
      dev = ctx.dev;
      instances.add(instance);
      ctx.owner.onDispose(() => {
        instances.delete(instance);
        const at = waiting.indexOf(instance);
        if (at >= 0) waiting.splice(at, 1);
        decide();
      });
      decide();
    },
  };
};
