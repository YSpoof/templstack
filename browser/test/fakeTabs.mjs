// Fake tabs of one origin, for the modules that work across tabs
// (tabChannel.js, tabLock.js, and what is built on them): windows that share
// a BroadcastChannel hub and a lock manager. fakeBrowser() is the whole
// surface; settle (taskEnd.mjs) waits for a delivery and for a lock's grant.
import { runtimeUrl } from "../ownScript.js";
import { Document, h, makeDocument, withWindow } from "./fakeDom.mjs";

/**
 * createHub returns the origin's channels: classFor(tab) is the
 * BroadcastChannel of a tab's window, deliver sends as another script of the
 * origin would, openOf(tab) are the channels a tab has open.
 */
const createHub = () => {
  const channels = new Set(); // the open ones, in the order they opened
  const held = new Map(); // tab -> the deliveries it holds back
  // arrive runs in the delivery's own task, whose state counts: closed or
  // cached meanwhile, the message is lost.
  const arrive = (channel, type, data) => {
    if (!channels.has(channel) || channel.tab.cached) return;
    if (held.has(channel.tab)) held.get(channel.tab).push([channel, type, data]);
    else channel.dispatchEvent(new MessageEvent(type, { data }));
  };
  const deliver = (name, data, { type = "message", from = null } = {}) => {
    for (const channel of [...channels]) {
      if (channel === from || channel.name !== name) continue;
      const copy = structuredClone(data);
      setTimeout(() => arrive(channel, type, copy), 0);
    }
  };
  const classFor = (tab) =>
    class BroadcastChannel extends EventTarget {
      constructor(name) {
        super();
        Object.assign(this, { name: String(name), tab });
        channels.add(this);
      }
      postMessage(data) {
        if (!channels.has(this)) throw new DOMException("the channel is closed", "InvalidStateError");
        const copy = structuredClone(data); // throws DataCloneError, also with nobody listening
        deliver(this.name, copy, { from: this });
      }
      close() {
        channels.delete(this);
      }
    };
  const hold = (tab) => {
    if (!held.has(tab)) held.set(tab, []);
  };
  const release = (tab, { reverse = false } = {}) => {
    const deliveries = held.get(tab) ?? [];
    held.delete(tab);
    for (const delivery of reverse ? deliveries.reverse() : deliveries) setTimeout(() => arrive(...delivery), 0);
  };
  return { deliver, classFor, hold, release, openOf: (tab) => [...channels].filter((channel) => channel.tab === tab) };
};

const laterTask = () => {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 0);
  return promise;
};

/**
 * createLocks returns the origin's lock manager: per name a queue of
 * requests, whose first is granted in a microtask and holds until its
 * callback's promise settles. Of a request's options it knows signal alone
 * and throws on any other (ifAvailable, mode, steal). A cached tab's request keeps its place, and is
 * granted: a page that leaves one behind stalls the others, as a test must
 * see.
 */
const createLocks = () => {
  const queues = new Map(); // name -> [{ tab, callback, answer, granted }]
  const queueOf = (name) => {
    if (!queues.has(name)) queues.set(name, []);
    return queues.get(name);
  };
  const grant = (name) => {
    const [first] = queueOf(name);
    if (first === undefined || first.granted) return;
    first.granted = true;
    queueMicrotask(async () => {
      // Stolen before its callback ran: the callback runs all the same,
      // after the request was rejected.
      if (first.stolen) await laterTask();
      if (first.gone) return;
      try {
        first.answer.resolve(await first.callback({ name, mode: "exclusive" }));
      } catch (error) {
        first.answer.reject(error);
      }
      drop(name, first);
    });
  };
  const drop = (name, entry) => {
    const queue = queueOf(name);
    if (queue.includes(entry)) queue.splice(queue.indexOf(entry), 1);
    grant(name);
  };
  const ask = async (tab, name, signal, callback) => {
    if (name.startsWith("-")) throw new DOMException("a name may not start with -", "NotSupportedError");
    signal?.throwIfAborted();
    const entry = { tab, callback, answer: Promise.withResolvers(), granted: false };
    queueOf(name).push(entry);
    // An abort takes a waiting request back, never a granted one.
    signal?.addEventListener("abort", () => {
      if (entry.granted) return;
      entry.answer.reject(signal.reason);
      drop(name, entry);
    });
    grant(name);
    return entry.answer.promise;
  };
  const managerFor = (tab) => ({
    request(name, options, callback) {
      const { signal, ...others } = typeof options === "function" ? {} : options;
      // Thrown, not rejected: a rejection reads as a browser that refuses.
      if (Object.keys(others).length > 0) throw new Error(`the fake lock manager does not model ${Object.keys(others).join(", ")}`);
      return ask(tab, name, signal, callback ?? options);
    },
  });
  return {
    managerFor,
    steal(name) {
      const queue = queueOf(name);
      const thief = { tab: null, granted: true };
      const [holder] = queue;
      if (holder?.granted) {
        queue.shift();
        holder.stolen = true;
        holder.answer?.reject(new DOMException("the lock was stolen", "AbortError"));
      }
      queue.unshift(thief);
      return () => drop(name, thief);
    },
    entriesOf: (tab) => [...queues.values()].flat().filter((entry) => entry.tab === tab),
    dropTab(tab) {
      for (const [name, queue] of queues) for (const entry of queue.filter((e) => e.tab === tab)) {
        entry.gone = true;
        drop(name, entry);
      }
    },
  };
};

/**
 * createCookies returns the origin's cookies as scripts reach them: a Map of
 * name to value, and written, each line a script wrote, in order. A write
 * without Path=/, or of a __Host- name without Secure, changes nothing:
 * the browser refuses it, or makes a cookie of another path. kept holds
 * cookies of another domain or path: scripts read them beside the others,
 * also one of a name the Map holds too, and no write here reaches them.
 */
const createCookies = () => {
  const jar = Object.assign(new Map(), { written: [], kept: new Map() });
  const write = (line) => {
    jar.written.push(line);
    const [pair, ...attributes] = line.split(";").map((part) => part.trim());
    const [name, value] = [pair.slice(0, pair.indexOf("=")), pair.slice(pair.indexOf("=") + 1)];
    if (!attributes.includes("Path=/") || (name.startsWith("__Host-") && !attributes.includes("Secure"))) return;
    if (attributes.includes("Max-Age=0")) jar.delete(name);
    else jar.set(name, value);
  };
  return { jar, read: () => [...jar.kept, ...jar].map(([name, value]) => `${name}=${value}`).join("; "), write };
};

const cookiesOf = new WeakMap(); // document -> { read, write } of its browser
// On the prototype, as in browsers, where markup cannot shadow it.
Object.defineProperty(Document.prototype, "cookie", {
  configurable: true,
  get() {
    return cookiesOf.get(this)?.read() ?? "";
  },
  set(line) {
    cookiesOf.get(this)?.write(line);
  },
});

/**
 * fakeBrowser returns a browser whose tabs show pages of one origin.
 *
 * - channel: "works", "absent" (no window.BroadcastChannel) or "throws" (its
 *   constructor does, an opaque origin).
 * - locks: "works", "absent" (no navigator.locks, plain HTTP) or "refused"
 *   (each request rejects with a SecurityError, an opaque origin).
 * - cookies: "works" or "refused" (document.cookie throws, a sandboxed
 *   document).
 * - dev: whether the pages open() makes announce development mode.
 *
 * It has:
 *
 * - open(doc): a new tab showing doc, or an empty page: see below.
 * - deliver(name, data, type): sends data to every open channel of the full
 *   name, as another script would; type "messageerror" for one that could
 *   not be read.
 * - steal(name): takes the lock of the full name as another script would,
 *   with steal; returns what gives it back.
 * - cookies: the cookies of its documents (createCookies).
 *
 * A tab is { window, document, cached } with:
 *
 * - pagehide(persisted), pageshow(persisted): fire the event, persisted by
 *   default: the page goes into the back-forward cache and comes back.
 * - holdMessages(), releaseMessages({ reverse }): what arrives for this tab
 *   waits, also what is under way, until it is released, in later tasks, in
 *   its order or in reverse. A browser promises no order across tabs:
 *   without these every tab gets the messages in the one order they were
 *   sent, so a test of concurrent writes must use them.
 * - close(): the page goes for good; what it held is released.
 * - holdsBack(): how many open channels and lock requests, held or waiting,
 *   would keep the browser from caching the page.
 */
export const fakeBrowser = ({ channel = "works", locks = "works", cookies = "works", dev = false } = {}) => {
  const hub = createHub();
  const manager = createLocks();
  const refused = () => new DOMException("the origin is opaque", "SecurityError");
  const channelOf = {
    works: (tab) => ({ BroadcastChannel: hub.classFor(tab) }),
    absent: () => ({}),
    throws: () => ({
      BroadcastChannel: class {
        constructor() {
          throw refused();
        }
      },
    }),
  };
  const locksOf = {
    works: (tab) => ({ locks: manager.managerFor(tab) }),
    absent: () => ({}),
    refused: () => ({ locks: { request: () => Promise.reject(refused()) } }),
  };
  const { jar, ...works } = createCookies();
  const refuse = () => {
    throw refused();
  };
  const cookieOf = { works, refused: { read: refuse, write: refuse } };
  const emptyPage = () => makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, ...(dev ? { "data-templstack-dev": "test" } : {}) })), h("body")));

  const open = (document = emptyPage()) => {
    const window = withWindow(document, "https://site.test/");
    cookiesOf.set(document, cookieOf[cookies]);
    const tab = {
      window,
      document,
      cached: false,
      pagehide(persisted = true) {
        window.dispatchEvent({ type: "pagehide", persisted });
        tab.cached = persisted;
      },
      pageshow(persisted = true) {
        tab.cached = false;
        window.dispatchEvent({ type: "pageshow", persisted });
      },
      holdMessages: () => hub.hold(tab),
      releaseMessages: (options) => hub.release(tab, options),
      close() {
        tab.pagehide(false);
        for (const each of hub.openOf(tab)) each.close();
        manager.dropTab(tab);
      },
      holdsBack: () => hub.openOf(tab).length + manager.entriesOf(tab).length,
    };
    return Object.assign(tab, { window: Object.assign(window, { document, navigator: locksOf[locks](tab) }, channelOf[channel](tab)) });
  };

  return { open, deliver: (name, data, type) => hub.deliver(name, data, { type }), steal: manager.steal, cookies: jar };
};
