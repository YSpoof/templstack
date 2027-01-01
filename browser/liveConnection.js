// The live connection of one document (live.js): the request that lists the
// page's names and its frames, its attempts, waits, loss and refusal, the
// first frame and the names frame that keep or drop names, and what the
// restarting streams (liveStreams.js) use of it. What the names are and what
// a frame of a shard, a resource, an event or a stream does is the registry's
// (hub, from live.js).

import { get, listen, removeAttribute, setAttribute } from "./dom.js";
import { keyOf, liveLimits } from "./liveFrames.js";
import { sendNames, takeNames } from "./liveNames.js";
import { askAgain, backoff, boundLimits, cappedWait, connIdForm, earlyGap, lasting, lostFirst, namesWait, refusals, retryAfter, shutdownSpread, silence } from "./liveRetry.js";
import { post } from "./procedure.js";
import { otherFrame, serverRenewed, serverRenews, unmark } from "./sessionGone.js";
import { askedBy, follows, led, livePath, news, onServerAnswer, reading, retold, sessionChanged, sessionWord, unled } from "./stale.js";
import { streamLimits } from "./stream.js";

/**
 * valueLineBytes is the longest line of an attached stream's value: the
 * stream frame limit and the frame's envelope.
 */
const valueLineBytes = streamLimits.frameBytes + 32;
const stateAttribute = "data-templstack-live";

/** contentKinds are the frames that bring what the server gives one visitor. */
const contentKinds = new Set(["event", "value"]);

const utf8 = new TextEncoder();

/**
 * liveConnection makes the connection of doc, whose window is view (null
 * for none). hub is the registry's side: names() and bodyOf(listed, all) the
 * names to list and the request body that lists them, members() and
 * push(member, cause) the live members and their request (stale.js),
 * deliver(mine, line) the frame of a member's name or of a stream (true when it was one),
 * cut(cause) the end of the attached streams ("news" when another tab's news
 * ended an open connection), attachable(mine, { isCurrent, send }) what a
 * stream uses of the open connection mine, wanted() whether attached
 * streams want a connection, settle(value) the answer to the streams
 * waiting for one, and reportDrops(mine, listed) the names a development
 * page listed that the connection left out. It returns decide(cause), the
 * decision after cause changed the names; connected(), whether a connection is
 * held; use(ctx), what a joining owner brings; remake(); and open(),
 * waiting() and lend(send) for the streams.
 */
export const liveConnection = (doc, view, hub) => {
  const root = get(doc, "documentElement");
  let fetch = null;
  let dev = false;
  let conn = null; // { controller, key, kept, resources, events, id, due, moves, firsts (madeFor), gone: a guard said the session is, other: its answer when marked changed (sessionGone.js otherFrame), or null, answered: the server answered, below 500 and to the end, pending: the { key, listed } of an update under way, or null }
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
  let own = false; // an answer here said so, or an attach was stale, and no attempt for news under way
  let renewed = false; // another tab said so: every member is to ask again
  let echoed = false; // the connection was made again for an answer to a request byNews
  // Whether the attempts until the next open one exist only for another tab's
  // news: it cut an open connection, or revived the refused one of the names of
  // this key. An attempt it found under way or waited for is the page's own.
  let cutByNews = false;
  let revivedKey = null;
  const madeByNews = () => cutByNews || revivedKey !== null;

  const show = (state) => {
    if (root === null) return;
    if (state === null) removeAttribute(root, stateAttribute);
    else setAttribute(root, stateAttribute, state);
  };
  const hidden = () => get(doc, "visibilityState") === "hidden";

  /**
   * attachable returns what an attached stream uses of the open connection
   * mine.
   */
  const attachable = (mine) => hub.attachable(mine, { isCurrent: () => conn === mine, send: () => fetch });

  /**
   * close ends the connection, or the wait for the next attempt, with
   * cause; the attached streams with cut.
   */
  const close = (cause, cut = cause ?? "reconnect") => {
    echoed = false;
    cutByNews = false;
    clearTimeout(retry);
    const had = conn !== null || retry !== null;
    retry = null;
    const old = conn;
    conn = null;
    old?.controller.abort();
    if (had) show(cause);
    hub.cut(cut);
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
  const answered = (response, ok, byNews, forNews) => {
    if (sessionChanged(response)) remake({ echo: byNews, forNews });
    if (ok && !reached) hurry();
  };

  /**
   * renewAll has the members that were to ask again for another session
   * (remake) do so on their own, by news: no connection opens soon that would
   * frame them, and without the news none would ask.
   */
  const renewAll = () => {
    if (renewed) for (const member of hub.members()) hub.push(member, news);
    renewed = false;
  };

  /**
   * remake makes the connection again for an answer that started or ended
   * the session: the server keeps the audience a connection started with.
   * Names refused before are tried again, and the first open after it asks
   * every failed member again. A hidden page, or one waiting after a loss,
   * connects with the new session anyway when it does. An echo, the change
   * told by the answer to a request byNews, has no member with an answer
   * ask again: that answer may be the one that told. With everyMember,
   * whose generations the registry lists as 0 (live.js renew), the members
   * that get no frame for it (their name not kept, the server full) ask
   * on their own. With stale, for an attach whose connection is gone, an
   * attempt another tab's news made stays the news'. With forNews, for an
   * answer to a request, or for an attach, that news led to, so is the one it
   * makes.
   */
  const remake = ({ everyMember = false, echo = false, stale = false, forNews = everyMember } = {}) => {
    remade ||= !echo;
    renewed ||= everyMember;
    if (!forNews && !echo) {
      if (!stale) [cutByNews, revivedKey] = [false, null]; // from here on the attempts are this tab's
      own ||= !madeByNews();
    }
    const refused = refusedKey !== null;
    if (refused && forNews) revivedKey = refusedKey;
    refusedKey = null;
    if (conn === null && !refused) {
      if (retry !== null && retryCause === "capped") renewAll();
      return;
    }
    const cut = cutByNews || (forNews && conn !== null && conn.id !== null);
    close("reconnect", forNews ? "news" : "reconnect");
    cutByNews = cut;
    echoed = echo;
    decide();
  };

  // namesCause is the cause of all changes of the names since they were last
  // sent (stale.js bindingBy): their update's.
  let namesCause = news;

  // decide connects when the page should hold a connection and holds none
  // for its names, after the instances or the visibility changed; an open
  // connection changes its names in place (rename).
  let deciding = false;
  const decide = (cause = news) => {
    namesCause &= cause;
    if (deciding) return;
    deciding = true;
    queueMicrotask(() => {
      deciding = false;
      const listed = hub.names();
      if (listed.shards.length + listed.resources.length + listed.events.length === 0 && !hub.wanted()) {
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
      if (conn !== null ? conn.key === key : retry !== null) {
        if (!conn?.pending) namesCause = news; // it holds them, or a new connection will
        return;
      }
      if (conn !== null && conn.id !== null) rename(conn, listed, key);
      else connect(listed, key);
    });
  };

  /**
   * rename asks the server to change the names of the open connection mine
   * to listed in place: one update under way at a time; its names frame
   * decides again, so the names wanted meanwhile follow, the last of them.
   * Any answer but 204, or none within namesWait, makes the connection
   * again, for the news when the update and the names wanted meanwhile only
   * follow from it, unless the server is gone (no answer, a 5xx): the page
   * would have lost the connection as well. A 412 is a stale page's.
   */
  const rename = async (mine, listed, key) => {
    if (mine.pending !== null) return;
    const cause = namesCause;
    namesCause = news;
    const status = await sendNames(askedBy(fetch, cause), mine, { key, listed }, hub.bodyOf(listed, false), namesWait);
    if (status === 204 || conn !== mine || mine.controller.signal.aborted) return;
    if (status === 412) {
      endForGood(mine, key);
      return;
    }
    cutByNews = status > 0 && status < 500 && !follows(cause & namesCause);
    const now = hub.names();
    connect(now, keyOf(now));
  };

  // unredirected is fetch for the live request: an HTTP redirect is an answer
  // (status 0, "opaqueredirect"), never followed, not a network error.
  const unredirected = (url, init) => fetch(url, { ...init, redirect: "manual" });

  const connect = async (listed, key) => {
    const old = conn;
    const mine = { controller: new AbortController(), key, kept: new Set(), resources: new Set(), events: new Set(), id: null, due: () => false, moves: false, firsts: new Set(), gone: false, other: null, answered: false, pending: null };
    conn = mine;
    if (key !== revivedKey) revivedKey = null; // other names connect without news
    namesCause = news;
    old?.controller.abort();
    if (old !== null) hub.cut(cutByNews ? "news" : "reconnect");
    show("connecting");
    let response;
    reached = false;
    try {
      // The server ends a connection itself (asked) also as another tab signs
      // out, before that tab's news can arrive.
      response = await post(askedBy(unredirected, madeByNews() || asked ? unled : led), livePath, JSON.stringify(hub.bodyOf(listed, true)), mine.controller.signal);
    } catch {
      if (conn === mine) ended(mine, "lost", true);
      return;
    }
    if (conn !== mine) return;
    reached = true;
    const word = sessionWord(response);
    mine.gone = word !== null;
    if (word === "changed") mine.other = response;
    const { status } = response;
    if (status === 200) {
      await read(mine, response, listed);
      return;
    }
    mine.answered = status < 500;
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
    echoed = false;
    cutByNews = false;
    revivedKey = null;
    if (conn === mine) conn = null;
    mine.controller.abort();
    refusedKey = key;
    show("refused");
    hub.cut("refused");
    hub.settle(null);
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
        mine.answered = false;
        const chunk = await reader.read();
        mine.answered = true;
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
   * asksAtOpen returns whether a member asks again as the connection mine
   * opens. When every one is to (remake), those of a name kept do for the
   * frame of its generation 0.
   */
  const asksAtOpen = (mine) => {
    if (renewed) return (member) => !(member.start === null ? mine.resources : mine.kept).has(member.name);
    if (remade) return (member) => member.failed() !== "";
    if (echoed) return (member) => member.failed() === "network";
    return (member) => askAgain(member.failed());
  };

  /**
   * madeFor sets what of the connection mine, which opens, would ask without
   * another tab's news, and is followed: due(member) whether member would as it
   * opens, not for a failure of an ask by news; moves whether one would whose generation moved, listed as 0 now
   * (live.js deliver). One made for the news alone would ask nothing: firsts
   * are the members whose first frame, until a ping, is the news' too: it
   * comes at once for another generation.
   */
  const madeFor = (mine) => {
    if (madeByNews()) {
      mine.firsts = new Set(hub.members());
      return;
    }
    const every = own;
    Object.assign(mine, { moves: true, due: (member) => follows(member.failedBy()) && (every ? member.failed() !== "" : askAgain(member.failed())) });
  };

  /**
   * open reads the first frame, ["open", [KEPT...], [EVENTS...], BOUND,
   * CONN], and [RESOURCES...] after it when the page listed resources:
   * "refused" when it keeps nothing, else null. Every member that failed
   * so that asking again may change it (askAgain) asks again: a server that
   * kept running sends no frame for what failed
   * while the connection was lost. The first open after the session
   * changed (remake) asks every failed member again, a final status too:
   * the visitor is someone else now (asksAtOpen).
   */
  const open = (mine, line, listed) => {
    const [kind, kept, events, named, id, ...rest] = Array.isArray(line) ? line : [];
    if (kind !== "open" || rest.length !== (listed.resources.length > 0 ? 1 : 0) || typeof id !== "string" || !connIdForm.test(id)) throw new Error("no open frame");
    mine.id = id;
    if (keep(mine, kept, events, named, listed, rest[0])) return "refused";
    // Beside a name a guard refused, one kept says nothing of the session.
    if (!mine.gone) {
      serverRenewed(doc);
      if (mine.kept.size > 0) unmark(doc);
    }
    show("open");
    const asks = asksAtOpen(mine);
    madeFor(mine);
    // The change that made the connection again was told already.
    const told = renewed || remade || echoed ? retold : led;
    [remade, own, renewed, echoed, cutByNews, revivedKey] = [false, false, false, false, false, null];
    for (const member of hub.members()) if (asks(member)) hub.push(member, mine.due(member) ? told : told | unled);
    // Every end of a connection aborts it.
    const lasted = setTimeout(() => (lostWaits = 0), lasting);
    mine.controller.signal.addEventListener("abort", () => clearTimeout(lasted));
    cappedWaits = 0;
    afterLoss = false;
    if (warned) console.info("templstack: the live connection is open again");
    warned = false;
    hub.settle(attachable(mine));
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
    if (dev) hub.reportDrops(mine, listed);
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
   * frame acts on a frame after the first: the cause of an end, or null.
   * The frames of names and streams are the registry's (deliver).
   */
  const frame = (mine, line) => {
    const kind = Array.isArray(line) ? line[0] : undefined;
    if (kind === "names") {
      // One the page did not ask for: the connection is made anew with the
      // page's own names.
      const update = takeNames(mine, line);
      return update === null ? "reconnect" : renamed(mine, update, line);
    }
    if (mine.other !== null && contentKinds.has(kind)) otherFrame(doc, mine.other);
    if (hub.deliver(mine, line)) return null;
    if (line.length === 1 && kind === "ping") return null;
    if (line.length === 1 && (kind === "reconnect" || kind === "shutdown")) return kind;
    throw new Error("an unknown frame");
  };

  /**
   * refuse ends a connection refused by the checks, for good.
   */
  const refuse = (mine, reason) => {
    endForGood(mine, mine.key);
    renewAll();
    console.error(`templstack: the live connection was refused (${reason}); the page's live shards are not refreshed by the server`);
  };

  /**
   * ended ends a connection with cause and schedules the next attempt;
   * failed marks an attempt that never opened. One made for news that the
   * server answered (something before it answers the address) is no loss for
   * the streams (live.js cut), and the next is the news' too: the server is
   * there, and the connection the news cut would be.
   */
  const ended = (mine, cause, failed, after = null) => {
    echoed = false;
    if (conn === mine) conn = null;
    mine.controller.abort();
    show(cause);
    const lost = !(failed && mine.answered && madeByNews());
    hub.cut(lost ? cause : "refused");
    // A stream waiting reads directly while the connection cannot open.
    if (cause === "lost" || cause === "capped") hub.settle(null);
    let wait = 0;
    const again = asked;
    asked = cause === "reconnect";
    switch (cause) {
      case "reconnect":
        serverRenews(doc);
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
        renewAll();
        break;
      default: // lost, shutdown
        if (failed && afterLoss) {
          // The first attempt after a loss failed: each live shard and
          // resource asks once, so its Failed() and templstack:error show
          // it.
          afterLoss = false;
          if (!warned) console.warn("templstack: the live connection is lost; the page connects again");
          warned = true;
          for (const member of hub.members()) hub.push(member, revivedKey === null ? led : news);
        }
        if (!failed) afterLoss = true;
        if (lost) cutByNews = false; // the page would have lost the one news cut as well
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
    for (const member of hub.members()) {
      if (askAgain(member.failed())) hub.push(member, member.failedBy() & unled);
    }
  };
  if (view !== null) {
    listen(view, "pagehide", () => close("hidden"));
    listen(view, "pageshow", visibilityChanged);
    listen(view, "online", online);
    onServerAnswer(view, answered);
  }
  listen(doc, "visibilitychange", visibilityChanged);

  return {
    decide,
    connected: () => conn !== null,
    /**
     * use takes what the owner ctx that joined brings: the fetch of its
     * requests and the dev flag.
     */
    use: (ctx) => {
      fetch = reading(ctx.loadFetch);
      dev = ctx.dev;
    },
    remake,
    /**
     * open returns what a stream uses of the open connection (attachable),
     * or null when none is open.
     */
    open: () => (conn !== null && conn.id !== null ? attachable(conn) : null),
    /**
     * waiting tells whether the connection cannot open now: a loss or a
     * full server it waits after, or a refusal.
     */
    waiting: () => retry !== null || refusedKey !== null,
    /**
     * lend takes send, the fetch of a restarting stream's requests, reads
     * too, when none is held.
     */
    lend: (send) => {
      fetch ??= send;
    },
  };
};
