// Fetching pages ahead, for both drivers (navigatePage.js): the cache of
// fetched pages, the triggers that fill it (add-prefetch-triggers) and their
// limits. The numbers and the rules of the values are pinned by
// testdata/preload.json.

import { call, elementNode, get, getAttribute, has, hasAttribute, listen, localName, nodeType, ownerDocument, parseUrl } from "./dom.js";

const preloadAttribute = "data-templstack-preload";
export const prefetchDelay = 80; // ms a pointer or a keyboard focus rests on a link
export const visibleDelay = 200; // ms a visible link stays in the viewport
export const prefetchConcurrent = 2; // prefetches under way at once
export const visiblePerPage = 8; // visible prefetches per page shown
const cacheSize = 8;
const cacheLifetime = 30_000; // ms

/**
 * withoutHash returns url as a string without its fragment.
 */
export const withoutHash = (url) => url.href.replace(/#.*$/, "");

/**
 * linkSelector matches the links: a and area elements with href, also a
 * elements inside SVG. isLink reports whether el is one.
 */
export const linkSelector = "a[href], area[href]";
export const isLink = (el) => (localName(el) === "a" || localName(el) === "area") && hasAttribute(el, "href");

/**
 * targetOf returns the node a link lookup for event starts from: the first
 * link in its composed path, which lists the real target's ancestors in the
 * flat tree (through open shadow roots, and from slotted content through
 * its slot, so to a shadow link around that slot); else the path's first
 * node; else the event's target.
 */
export const targetOf = (event) => {
  const path = typeof event.composedPath === "function" ? event.composedPath() : [];
  // nodeType read plainly: the window, a document and a shadow root are
  // passed over without a lookup; a name that clobbers it (a form's field,
  // the window's named element) can only pass over a node that is no link.
  return path.find((node) => node.nodeType === elementNode && call(node, "matches", linkSelector)) ?? path[0] ?? event.target;
};

// fragmentNode is the nodeType of a shadow root (a DocumentFragment).
const fragmentNode = 11;

/**
 * closestAcross is el's closest(selector) that goes on from a shadow root
 * to its host, as a composed event does: an ancestor outside the shadow
 * tree counts. Only a fragment's host is crossed: a detached link is its
 * own root, whose host is a part of its URL.
 */
export const closestAcross = (el, selector) => {
  let node = el;
  while (node) {
    const found = call(node, "closest", selector);
    if (found !== null) return found;
    const root = has(node, "getRootNode") ? call(node, "getRootNode") : null;
    node = root !== null && nodeType(root) === fragmentNode && has(root, "host") ? get(root, "host") : null;
  }
  return null;
};

/**
 * preloadOf returns the data-templstack-preload that applies to el: "off"
 * when el or any ancestor carries off, else the value on the nearest element
 * that carries the attribute, or null. Off cannot be undone below it: data
 * inside a part of the page marked off could carry hover.
 */
export const preloadOf = (el) => {
  if (closestAcross(el, `[${preloadAttribute}=off]`) !== null) return "off";
  const found = closestAcross(el, `[${preloadAttribute}]`);
  return found === null ? null : getAttribute(found, preloadAttribute);
};

const intent = ["pointer", "press", "touch", "focus"];
const slowConnections = ["slow-2g", "2g"];

/**
 * triggersOf returns what fetches a link with the preload value ahead on
 * connection (navigator.connection, which only some browsers have): a
 * resting pointer, a press, a touch start and a keyboard focus for hover;
 * those and the viewport for visible, except on a slow connection; nothing
 * for off, nor when the visitor asked to save data; a press for any other
 * value, none included. A press is the primary button of a mouse or a pen
 * going down: its click follows on release, so its page is fetched that
 * much earlier. A touch start is not one: it may begin a scroll, so only a
 * link marked for it fetches on touch.
 */
export const triggersOf = (value, connection) => {
  if (connection?.saveData === true) return [];
  switch (value) {
    case "hover":
      return intent;
    case "visible":
      return slowConnections.includes(connection?.effectiveType) ? intent : [...intent, "viewport"];
    case "off":
      return [];
    default:
      return ["press"];
  }
};

/**
 * createCache holds prefetched pages by URL: at most cacheSize entries, each
 * for cacheLifetime ms and for one use. now is the clock, in ms.
 */
export const createCache = (now = Date.now) => {
  const entries = new Map(); // url -> { at, value }, oldest first
  const fresh = (url) => {
    const entry = entries.get(url);
    if (entry && now() - entry.at <= cacheLifetime) return entry;
    entries.delete(url);
    return undefined;
  };
  return {
    has: (url) => fresh(url) !== undefined,
    put(url, value) {
      entries.delete(url); // re-inserted as the newest
      entries.set(url, { at: now(), value });
      if (entries.size > cacheSize) entries.delete(entries.keys().next().value);
    },
    take(url) {
      const entry = fresh(url);
      entries.delete(url);
      return entry?.value;
    },
    /**
     * drop removes url's entry if it still holds value.
     */
    drop(url, value) {
      if (entries.get(url)?.value === value) entries.delete(url);
    },
    clear() {
      entries.clear();
    },
  };
};

/**
 * caches holds the cache of fetched pages of each document navigation runs
 * in.
 */
const caches = new WeakMap();

/**
 * forgetPages empties the cache of fetched pages of document: a procedure
 * call or a shard request may change what the server renders (a sign-in, a
 * sign-out), so a page fetched before it, or a page's data (navigateView.js
 * ahead), must be asked for again. The
 * document becoming visible again does the same (createPrefetch).
 */
export const forgetPages = (document) => caches.get(document)?.clear();

/**
 * watched holds, per document, the links with preload visible that the
 * walk found and whose owner is not released, and, once navigation runs,
 * the viewport watch of createPrefetch: { observe(el), unobserve(el) }.
 */
const watched = new WeakMap();

const watchedIn = (document) => {
  if (!watched.has(document)) watched.set(document, { links: new Set(), watch: null });
  return watched.get(document);
};

/**
 * observeLink watches el while owner lives when it is a link whose preload
 * is visible: the runtime's walk hands it every element of a page and of a
 * shard's new content.
 */
export const observeLink = (el, owner) => {
  if (!isLink(el) || preloadOf(el) !== "visible") return;
  // An element always has an owner document; only a document has none.
  const state = watchedIn(ownerDocument(el));
  state.links.add(el);
  state.watch?.observe(el);
  owner.onDispose(() => {
    state.links.delete(el);
    state.watch?.unobserve(el);
  });
};

/**
 * createPrefetch fetches links of document ahead and keeps what it fetched.
 * active resolves once links are followed in place at all; linkOf(target)
 * returns the link an event happened in, or null; prefetchable(link) whether
 * it may be fetched ahead; addressOf(url) the form of url the server answers
 * without a redirect, as the navigation asks for it (navigateView.js
 * address): a link is fetched and kept at that URL, where the click's take
 * finds it; fetchAhead(url, signal, priority) sends ahead the request a
 * navigation to url sends, marked a prefetch: the page's, or the page data
 * request when the browser renders it (navigateView.js ahead); fresh(page)
 * whether an answer it got may still be shown.
 * It returns take(url, signal, fetch), the answer fetched ahead for url or
 * else fetch(url, signal), the navigation's own request; claim(url), for a
 * navigation to url that starts: what was fetched ahead for it is kept for
 * its take, which a forgetting (forgetPages) does not drop: the leave
 * handlers start before the take under the Navigation API, and a procedure
 * they call forgets the fetched pages; release(), for one that ended or
 * must not take a copy fetched before (leave work first): what it claimed
 * is dropped; cancel(), for a navigation that starts: nothing waiting is
 * fetched; rearm(), for one that ended with the page still on screen; and
 * reset(), for a new page on screen.
 */
export const createPrefetch = (document, { active, linkOf, prefetchable, addressOf = (url) => url, fetchAhead, fresh = () => true }) => {
  const window = get(document, "defaultView");
  const cache = createCache();
  caches.set(document, cache);
  // A sign-in or sign-out in another tab changes what the server renders:
  // the pages fetched before the tab was hidden are asked for again.
  listen(document, "visibilitychange", () => {
    if (get(document, "visibilityState") === "visible") cache.clear();
  });
  let hovered = null; // the link under the pointer
  let hoverTimer = 0;
  let focusTimer = 0;
  const visibleTimers = new Map(); // link element -> its timer in the viewport
  let waiting = []; // { element, trigger, visible }: intent first, then visible
  const running = new Set(); // { page, key, visible, controller, taken }, oldest first
  const visibleFetched = new Set(); // URLs fetched for visible on this page
  const inView = new Set(); // watched links in the viewport

  /**
   * allowed returns the link of element when trigger may fetch it ahead now,
   * or null. Checked when a trigger arms and again when it fires: an href
   * may change, the page list may load, the connection may change. Its
   * href is in the form addressOf gives. A link whose address is no URL
   * (linkOf gives it an empty href) is never fetched.
   */
  const allowed = (element, trigger) => {
    const found = linkOf(element);
    const url = found === null ? null : parseUrl(found.href);
    if (url === null) return null;
    const link = { ...found, href: addressOf(url).href };
    if (!prefetchable(link)) return null;
    return triggersOf(link.preload, window.navigator.connection).includes(trigger) ? link : null;
  };

  const start = (link, visible) => {
    const url = new URL(link.href);
    const key = withoutHash(url);
    const controller = new AbortController();
    const page = fetchAhead(url, controller.signal, visible ? "low" : "auto");
    const entry = { page, key, visible, controller, taken: false };
    if (visible) visibleFetched.add(key);
    running.add(entry);
    // One that has not answered within the cache's lifetime would never be
    // used: it gives up its slot, unless a navigation waits for it (then
    // when that one stops waiting: release, take).
    const stalled = setTimeout(() => entry.taken || controller.abort(), cacheLifetime);
    // An answer that is to load as a document stays for the prefetch's
    // lifetime, so the click goes straight to the document load instead of
    // asking again; any other failure (the network, a prefetch the server
    // declined) is dropped and asked again by the click.
    page
      .catch((error) => error.loadsAsDocument || cache.drop(key, page))
      .finally(() => {
        clearTimeout(stalled);
        running.delete(entry);
        pump();
      });
    cache.put(key, page);
  };

  /**
   * pump starts waiting prefetches while fewer than prefetchConcurrent are
   * under way.
   */
  const pump = () => {
    while (running.size < prefetchConcurrent && waiting.length > 0) {
      const { element, trigger, visible } = waiting.shift();
      const link = allowed(element, trigger);
      if (link !== null && !cache.has(withoutHash(new URL(link.href))) && !(visible && spent(link))) start(link, visible);
    }
  };

  /**
   * spent reports whether link may not be fetched for visible any more on
   * this page: it was, or visiblePerPage links were. A link counts when it
   * is fetched, so one dropped while it waited may come again.
   */
  const spent = (link) => visibleFetched.has(withoutHash(new URL(link.href))) || visibleFetched.size >= visiblePerPage;

  /**
   * fire queues the link of element for trigger: a prefetch from intent
   * before the visible ones waiting, a visible one once per page and at
   * most visiblePerPage of them.
   */
  const fire = (element, trigger) => {
    const link = allowed(element, trigger);
    if (link === null) return;
    const key = withoutHash(new URL(link.href));
    if (cache.has(key)) return;
    const visible = trigger === "viewport";
    if (visible && spent(link)) return;
    // A link that waits already keeps its place, unless intent moves a
    // visible one up.
    const queued = waiting.find((w) => w.element === link.element);
    if (queued !== undefined && (visible || !queued.visible)) return;
    waiting = waiting.filter((w) => w !== queued);
    const at = visible ? -1 : waiting.findIndex((w) => w.visible);
    waiting.splice(at === -1 ? waiting.length : at, 0, { element: link.element, trigger, visible });
    // A touch or a press is about to become a click: when visible
    // prefetches take every slot, the oldest makes room, unless a
    // navigation uses it.
    const [oldest] = running;
    if ((trigger === "touch" || trigger === "press") && running.size >= prefetchConcurrent && [...running].every((r) => r.visible && !r.taken)) {
      running.delete(oldest);
      visibleFetched.delete(oldest.key); // never fetched: it does not count
      oldest.controller.abort();
    }
    pump();
  };

  /**
   * cancel drops what waits: the timers of the triggers and the queue.
   */
  const cancel = () => {
    clearTimeout(hoverTimer);
    clearTimeout(focusTimer);
    for (const timer of visibleTimers.values()) clearTimeout(timer);
    visibleTimers.clear();
    waiting = [];
  };
  /**
   * rearm arms again the watched links in the viewport, whose timers cancel
   * cleared: a navigation that stopped leaves the page on screen, and the
   * observer reports no link that stayed in view.
   */
  const rearm = () => {
    for (const element of inView) arm(element);
  };
  /**
   * reset also forgets the link under the pointer, whose page is gone, and
   * starts the count of visible prefetches anew.
   */
  const reset = () => {
    cancel();
    hovered = null;
    visibleFetched.clear();
  };

  listen(document, "pointerover", (event) => {
    const target = targetOf(event);
    const link = linkOf(target);
    if (link?.element === hovered) return;
    clearTimeout(hoverTimer);
    hovered = link?.element ?? null;
    if (allowed(target, "pointer") !== null) hoverTimer = setTimeout(() => fire(link.element, "pointer"), prefetchDelay);
  });

  listen(document, "pointerout", (event) => {
    if (hovered !== null && event.relatedTarget && call(hovered, "contains", event.relatedTarget)) return; // moved within the link
    clearTimeout(hoverTimer);
    hovered = null;
  });

  // A press of a mouse's or a pen's primary button without modifier keys is
  // about to become a click, on release: no delay. A touch's is the touch
  // start below.
  listen(
    document,
    "pointerdown",
    (event) => {
      if (event.button !== 0 || !["mouse", "pen"].includes(event.pointerType)) return;
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      fire(targetOf(event), "press");
    },
    { passive: true },
  );

  // A touch is about to become a click: no delay.
  listen(document, "touchstart", (event) => fire(targetOf(event), "touch"), { passive: true });

  // Only a focus the keyboard gave: a pointer's is followed by its click.
  listen(document, "focusin", (event) => {
    clearTimeout(focusTimer);
    const link = allowed(targetOf(event), "focus");
    if (link !== null && call(link.element, "matches", ":focus-visible")) focusTimer = setTimeout(() => fire(link.element, "focus"), prefetchDelay);
  });
  listen(document, "focusout", () => clearTimeout(focusTimer));

  // The viewport: an observer with threshold 0 and no margin; a link armed
  // when it enters and disarmed when it leaves or its owner is released,
  // which also drops its visible prefetch if it still waits.
  const disarm = (element) => {
    clearTimeout(visibleTimers.get(element));
    visibleTimers.delete(element);
    waiting = waiting.filter((w) => !(w.visible && w.element === element));
  };
  const arm = (element) => {
    // Nothing more to fetch on this page: not even linkOf runs.
    if (visibleFetched.size >= visiblePerPage) return;
    if (visibleTimers.has(element) || allowed(element, "viewport") === null) return;
    visibleTimers.set(
      element,
      setTimeout(() => {
        visibleTimers.delete(element);
        fire(element, "viewport");
      }, visibleDelay),
    );
  };
  const seen = (entries) => {
    for (const { target, isIntersecting } of entries) {
      disarm(target);
      if (isIntersecting) inView.add(target);
      else inView.delete(target);
      if (isIntersecting) arm(target);
    }
  };
  active.then(() => {
    if (typeof window.IntersectionObserver !== "function") return;
    const observer = new window.IntersectionObserver(seen);
    const state = watchedIn(document);
    state.watch = {
      observe: (el) => observer.observe(el),
      unobserve: (el) => {
        observer.unobserve(el);
        inView.delete(el);
        disarm(el);
      },
    };
    for (const el of state.links) observer.observe(el);
  });

  /**
   * mark marks the prefetch of page as one a navigation waits for: it keeps
   * its slot and its time (start, fire). It returns page.
   */
  const mark = (page) => {
    for (const entry of running) if (entry.page === page) entry.taken = true;
    return page;
  };
  /**
   * giveUp aborts the prefetch of page if it is under way: nobody waits for
   * it any more, and its slot is free at once, as a press's room (fire).
   */
  const giveUp = (page) => {
    for (const entry of running) {
      if (entry.page !== page) continue;
      running.delete(entry);
      entry.controller.abort();
    }
    pump();
  };
  const claimed = new Map(); // URL without its fragment -> its answer, for the navigation under way
  const claim = (url) => {
    for (const key of new Set([withoutHash(url), withoutHash(addressOf(url))])) {
      const page = cache.take(key);
      if (page !== undefined) claimed.set(key, mark(page));
    }
  };
  /**
   * release drops what was claimed and not taken: claim took it out of the
   * cache, so nothing can take it any more, and its prefetch gives up.
   */
  const release = () => {
    for (const page of claimed.values()) giveUp(page);
    claimed.clear();
  };
  /**
   * take returns the answer fetched ahead for url, or else fetch(url,
   * signal); a prefetch the server declined (navigateFetch.js fetchPage)
   * is no answer, nor is one that is not fresh: the click fetches. A page
   * is taken once (it leaves the cache and the claims): when signal, its
   * navigation's, aborts, nobody waits for it any more, and a prefetch still
   * under way for it is aborted, which frees its slot.
   */
  const take = (url, signal, fetch) => {
    const key = withoutHash(url);
    const page = mark(claimed.get(key) ?? cache.take(key));
    for (const [k, p] of claimed) if (p === page) claimed.delete(k); // its other form too
    if (page === undefined) return fetch(url, signal);
    if (signal?.aborted) giveUp(page);
    signal?.addEventListener("abort", () => giveUp(page), { once: true });
    return page.then(
      (answer) => (fresh(answer) ? answer : fetch(url, signal)),
      (error) => {
        if (!error.declined) throw error;
        signal?.throwIfAborted(); // given up as its navigation ended: nothing to fetch
        return fetch(url, signal);
      },
    );
  };

  return { take, claim, release, cancel, rearm, reset };
};
