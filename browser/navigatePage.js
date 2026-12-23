// The part of client-side navigation both drivers share: which clicks count
// (the rules of navigateRules.js), prefetch (prefetch.js), fetching and
// checking a destination or rendering it by its view (navigateView.js),
// swapping the page, and the navigation the page's expressions start
// (serve). The navigation under way (its marks, leave and guard questions)
// is navigatePending.js's. The drivers (navigateApi.js, navigateHistory.js)
// decide when this runs and keep the history.

import { readBuild, readDev, readFlashed, readFrame, readHead, readToken, readVisitor } from "./bind.js";
import { parseReady } from "./parsePage.js";
import { markLinks, showing } from "./current.js";
import { addressForms } from "./formMarker.js";
import { call, elementNode, get, parseUrl, getAttribute, has, hasAttribute, nodeType } from "./dom.js";
import { announceContent } from "./appEvents.js";
import { between } from "./rerender.js";
import { navigateWith } from "./expr.js";
import { closestAcross, createPrefetch, preloadOf, targetOf } from "./prefetch.js";
import { adoptVisitor, createEntry, markTraversal } from "./snapshot.js";
import { applyUrl, behind, dropWrites, entryAddress, firstAddress, flushWrites, noteLive, onlyUrlState, restoreLive, setAddressWriter, stateKeys, withoutUrlState } from "./urlState.js";
import { holdKept, keepReport, keptAcross, leaveKept } from "./keepPage.js";
import { focusOutside, pageRegion, refocusKept, swapPage, swapRegion } from "./navigateSwap.js";
import { createRefresh } from "./navigateRefresh.js";
import { createWritten } from "./navigateWritten.js";
import { inPart } from "./carryView.js";
import { pendingWrites } from "./handlers.js";
import { regionOf } from "./region.js";
import { noteKeep, restoreKept } from "./regionState.js";
import { createFetch, follow } from "./navigateFetch.js";
import { createRegionScroll } from "./regionScroll.js";
import { aroundSwap } from "./transition.js";
import { loadAsDocument } from "./navigateDocument.js";
import { createPending } from "./navigatePending.js";
import { checkDestination, differsOnlyInFragment, followsInPlace, fragmentId, isPageList, matchesPage, namesViews, prefetches, shouldHandle } from "./navigateRules.js";

export { copiesAttribute, headMarker, pendingAttribute, swapPage } from "./navigateSwap.js";
export { maxRedirects } from "./navigateFetch.js";
export { pendingDelay } from "./navigatePending.js";

export const reloadAttribute = "data-templstack-reload";
/**
 * On a link, a GET form or an ancestor, with any value: a navigation in
 * place replaces the current entry, or keeps the scroll position
 * (add-navigation-hooks).
 */
export const replaceAttribute = "data-templstack-replace";
export const noscrollAttribute = "data-templstack-noscroll";
/**
 * maxAppEntries bounds what both drivers remember of the history entries the
 * application made (pushState, replaceState) and their pages: 200 entries
 * overall, the oldest dropped first. A dropped entry is unknown, and a back
 * or forward to it loads as a document.
 */
const maxAppEntries = 200;
/**
 * remember sets map's entry for key as its newest and drops the oldest beyond
 * maxAppEntries. A key that is undefined (an entry without one) is not kept.
 */
export const remember = (map, key, value) => {
  if (key === undefined) return;
  map.delete(key); // re-inserted as the newest
  map.set(key, value);
  if (map.size > maxAppEntries) map.delete(map.keys().next().value);
};

// ---------------------------------------------------------------------------
// Pages

/**
 * createPages returns what both drivers use to show a destination in place.
 * driver names the driver in the templstack:navigate event.
 * startPage(body, token, refresh, region) binds the new body element after a
 * swap, or the page region alone (body null) when region, what swapRegion
 * placed, is not null; refresh is true for a refresh of the page with the
 * values the visitor changed. patterns is a promise of the page list
 * (pages.js); it loads once per document. views is a promise of the pages
 * whose navigation renders them in the browser (pages.js views), null for
 * none; importView(name) imports a module beside the runtime (a view's, or
 * pages.js for its export slash). Only with both, and a page list that
 * names views, the view navigation (navigateView.js) loads.
 */
export const createPages = (document, startPage, driver, patterns, { views: viewList = null, importView = null } = {}) => {
  const window = get(document, "defaultView");
  const { location } = window;
  /**
   * build names this program's build, from the framework's own script
   * element. Only a response that names it in X-Templstack-Page is a page this
   * application rendered, with this build's expressions; anything else
   * (another handler's HTML, an uploaded file, a page of the build after a
   * deploy) loads as a document. Without it, every link does.
   */
  const build = readBuild(document);
  const dev = readDev(document) !== null; // development reports: keeping, a late hold of templstack:leave
  if (build === null) console.error("templstack: the page announces no build; links load as documents");
  let list; // undefined until the page list has loaded: links load as documents
  // active resolves once the runtime navigates in place at all: it has its
  // build and a list of pages. Until then the drivers leave everything,
  // history settings included, to the browser.
  const activated = Promise.withResolvers();
  let listed = build === null; // whether the list has loaded, or never will
  const decided = Promise.resolve(patterns)
    .then((value) => {
      if (!isPageList(value)) throw new Error("pages.js exports neither a list of page patterns nor null");
      if (build === null) return;
      list = value;
      if (Array.isArray(list)) activated.resolve();
      catchUp(); // a write made before the page list loaded
    })
    .catch((error) => console.error("templstack: the page list did not load; links load as documents", error))
    .finally(() => (listed = true));
  // The head stays across navigations, so its relative URLs keep meaning
  // what they meant for the document it came with; a full load installs
  // anew.
  // The head is not inspected: the server writes a digest of the head it
  // rendered on the framework's script element (data-templstack-head), and a
  // destination is shown in place only when its digest and the one of the
  // page on screen are both there and equal. What scripts or extensions add
  // to the head does not count. After each navigation in place the digest
  // is the destination's.
  let shownHead = readHead(document);
  /**
   * shownFrame is the frame digest of the layouts on screen (readFrame): a
   * destination that announces it, with one page region, replaces the
   * region alone (regionSwap).
   */
  let shownFrame = readFrame(document);
  // The address of the page on screen, also once a write of URL state
  // moved it: the Navigation API moves location before the page is shown.
  let shownAddress = new URL(location.href);
  /**
   * rendered is the address the render on screen was made for: shownAddress
   * until a write of URL state moved that. written is the address as it is
   * now, also after a change of URL state alone, which shownAddress does not
   * follow: what a later link keeps goes by it (keepOf). catchUp has the
   * page rendered for written when a render key of it changed
   * (navigateWritten.js); fresh: the address was written just now.
   * Where pages are not shown in place development mode says so, once per
   * page.
   */
  let rendered = firstAddress(document);
  let written = shownAddress;
  const keysBehind = () => behind(document, rendered, written);
  const unrendered = new Set(); // the pages said
  const catchUp = (fresh = false) => {
    rendering.written(fresh);
    if (!dev || list !== null || keysBehind().length === 0 || unrendered.has(written.pathname)) return;
    unrendered.add(written.pathname);
    console.error(`templstack: the page ${written.pathname} cannot be rendered again in place: a write of its render key changes the address only (${keysBehind().join(", ")}): serve it from a route tree, or list it with ui.RegisterPages`);
  };
  /**
   * shownFlashed is whether the render of the page on screen got a flash
   * (readFlashed), which a fresh load of any address shows no more: no
   * navigation from it changes URL state alone (keys below), so each
   * is fetched, and its frame differs, so the layouts are replaced.
   */
  let shownFlashed = readFlashed(document);
  // Development mode: where the frame of a body swap differs, by a module
  // loaded only then (frameParts.js).
  const frameParts = dev
    ? import("./frameParts.js").then(
        (parts) => parts.createFrameParts(document),
        (error) => (console.error("templstack: frame parts skipped", error), null),
      )
    : null;
  /**
   * shownToken is the token of the page on screen, for its head region: read
   * on the first navigation in place, then the one each page announced.
   */
  let shownToken;

  const baseTarget = () => {
    const base = call(document, "querySelector", "base[target]");
    return base === null ? "" : getAttribute(base, "target");
  };

  /**
   * linkOf returns the link an event happened in, as the plain object
   * followsInPlace takes, or null. Links are a and area elements with href,
   * also a elements inside SVG. target is where the lookup starts: an
   * element, or for an event the link of its composed path (prefetch.js
   * targetOf). The link and the attributes on its ancestors are looked for
   * on the target's own ancestors, from a shadow root on through its host
   * (closestAcross), as for a link of the page; the shadow elements around
   * the slot of a slotted link are not among them.
   */
  const linkOf = (target) => {
    if (target === null || typeof target !== "object" || !has(target, "closest")) return null;
    const element = closestAcross(target, "a[href], area[href]");
    if (!element) return null;
    const href = parseUrl(getAttribute(element, "href"), get(document, "baseURI"))?.href ?? "";
    return {
      element,
      href,
      reload: closestAcross(element, `[${reloadAttribute}]`) !== null,
      preload: preloadOf(element),
      rel: getAttribute(element, "rel") ?? "",
      download: hasAttribute(element, "download"),
      /**
       * As the browser does: the link's own target, or else the first base
       * element's.
       */
      target: getAttribute(element, "target") ?? baseTarget(),
      replace: closestAcross(element, `[${replaceAttribute}]`) !== null,
      noscroll: closestAcross(element, `[${noscrollAttribute}]`) !== null,
    };
  };

  // linkAt returns the link event, a click, happened in (linkOf).
  const linkAt = (event) => linkOf(targetOf(event));
  const follows = (link) => followsInPlace(link, location, list);
  /**
   * traverses reports whether a back or forward to url is shown in place:
   * the runtime has its build and the page list (list is set only then),
   * and url is a page of this origin in it. Other entries (those the
   * application made with pushState, say) stay with the browser.
   */
  const traverses = (url) => Array.isArray(list) && url.origin === location.origin && matchesPage(url.pathname, list);
  const handles = (event, link) => shouldHandle(event, link, location, list);

  /**
   * route says where a navigation to the destination to goes: null when
   * checkDestination refuses it; else its URL, and inPlace when it is a page
   * of this origin the runtime shows in place.
   */
  const route = (to, { external = false } = {}) => {
    const checked = checkDestination(to, location.href, external);
    if (checked === null) return null;
    const { url, form } = checked;
    const inPlace = form === "path" && traverses(url) && !differsOnlyInFragment(url, new URL(location.href));
    return { url, inPlace };
  };

  /**
   * fetchPage fetches a page as a navigation's request (navigateFetch.js).
   */
  const { fetchPage, pageStamp, readAnswer } = createFetch(document, build);

  // views is the view navigation (navigateView.js) once loaded, else null:
  // every navigation goes through the server. created settles once it is
  // made, or is not.
  let views = null;
  let created = null;
  if (importView !== null) {
    created = Promise.all([patterns, viewList])
      .then(async ([pages, named]) => {
        if (build === null || !namesViews(pages, named)) return;
        // pages.js, loaded already: whether the tree's addresses end in a slash.
        const [{ createViews }, { slash }] = await Promise.all([import("./navigateView.js"), importView("pages.js")]);
        const shown = () => ({ frame: shownFrame, visitor: shownVisitor, head: shownHead });
        views = createViews(document, { list: pages, views: named, slash: slash === true, build, shown, pageStamp, readAnswer, regionSwap, importView, dev });
      })
      .catch((error) => console.error("templstack: navigations render no page in the browser", error));
  }

  const prefetch = createPrefetch(document, {
    active: activated.promise,
    linkOf,
    prefetchable: (link) => prefetches(link, location, list) && !stateOnly(new URL(link.href)),
    addressOf: (url) => views?.address(url) ?? url,
    fetchAhead: (url, signal, priority) => {
      if (views === null) created?.then(() => views?.loadModule(url)); // a page's GET: its view loads, as a click's
      return views?.ahead(url, signal, priority) ?? fetchPage(url, signal, priority);
    },
    fresh: (page) => views?.fresh(page) ?? true,
  });
  const { take, reset: resetPrefetch } = prefetch;

  /**
   * regionSwap returns the page regions of the page on screen and of next,
   * { live, coming, stamp, visitor }, when next is shown by replacing the
   * region alone: it announces the frame digest of the layouts on screen,
   * it was rendered for the visitor the page on screen was (the layouts'
   * state, handlers and connections are that visitor's; visitor is its
   * tag), and both pages have one well-formed region. Otherwise null: the
   * body is swapped. stamp is the resource stamp of the page's fetch, which
   * the region's results fill with.
   */
  const regionSwap = ({ next, token, frame, visitor = null }, stamp) => {
    const region = regionOf(document);
    if (dev && region !== null && frame !== null && frame !== shownFrame && visitor === shownVisitor) frameParts.then((parts) => parts?.explain(next));
    if (region === null || frame === null || frame !== shownFrame || visitor !== shownVisitor) return null;
    const coming = pageRegion(next, token);
    return coming === null ? null : { live: { start: region.start, end: region.end }, coming, stamp, visitor };
  };

  /**
   * preparePage is prepare without the wait: by the view navigation, once
   * loaded, and by the server's when the browser could not render the page
   * (an error marked viewFailed, navigateView.js). Before, the server's;
   * the module of url's view loads once the view navigation is made, for
   * the next navigation there. reached.url is kept at the address the
   * preparation has reached: url, then each redirect's destination. once
   * follows no redirect answer: the preparation is { redirect } then.
   */
  const preparePage = (url, signal, reached = {}, once = false) => {
    if (views === null) {
      created?.then(() => views?.loadModule(new URL(url)));
      return preparedPage(url, signal, false, reached, once);
    }
    return preparedPage(url, signal, true, reached, once).catch((error) => {
      if (!error.viewFailed || signal?.aborted) throw error;
      return preparedPage(url, signal, false, reached, once);
    });
  };
  const preparedPage = async (url, signal, inBrowser, reached, once) => {
    const fetchOne = (target, signal) => {
      reached.url = target;
      return take(target, signal, (target, signal) => (inBrowser ? views?.fetch(target, signal) : null) ?? fetchPage(target, signal));
    };
    let found;
    try {
      found = once ? { page: await fetchOne(new URL(url), signal), target: new URL(url) } : await follow(fetchOne, route, url, signal);
    } catch (error) {
      error.target ??= new URL(url);
      throw error;
    }
    const { page, target } = found;
    signal?.throwIfAborted();
    if (page.redirect !== undefined) return { redirect: page.redirect }; // once
    const redirected = target.href !== new URL(url).href;
    const address = redirected ? target : new URL(url);
    try {
      const parsed = await parseReady(document, page, shownHead);
      // A page its view renders came from no answer of its own: 200.
      if (page.view !== undefined) return { ...views.render(parsed, page, signal), address, redirected, status: 200 };
      return { ...parsed, region: regionSwap(parsed, page.stamp), address, redirected, status: page.status };
    } catch (error) {
      throw Object.assign(error, { target });
    }
  };

  // The navigation under way: its marks, leave and guard questions, and
  // prepare, which is preparePage with the leave's wait (navigatePending.js).
  const { prepare, depart, begin, end, typedFirst, typing, busy, mayGo, mayLeave, reload } = createPending(document, {
    dev,
    prefetch,
    stopRefresh: (url, move) => {
      refreshing.abort();
      if (url !== null) refreshing.drop();
      rendering.drop(url !== null && !move);
    },
    preparePage,
    stateOnly: (url) => stateOnly(url),
    traverses,
    loadDocument: (url) => loadDocument(url),
    ended: () => catchUp(),
  });

  /**
   * show puts a prepared destination on screen: the swap, the binding, then
   * after(swap) (the driver's scroll; swap is "page" or "body", what was
   * replaced), inside a view transition when the page opted in (transition.js; add-view-transitions): of type forward or back,
   * decided by decidedBy (the link or form, else the html element), skipped
   * with skip (the browser animated the traversal). A navigation
   * superseded() by then changes nothing. The kept nodes are matched first,
   * so they are named before the old state is captured. enter() runs at the
   * start of the swap, before the new body goes in (the History driver
   * writes its entry there). In a transition it
   * returns a promise that settles when the swap ran; without one the swap
   * ran when it returns, and nothing is returned. refresh binds the new page
   * with what the visitor entered into bound controls (carry.js). written
   * is, for a render after a write of a render key (navigateWritten.js), in
   * the same history entry, the address of the values the signals had when
   * it was asked for: the visitor goes on typing, so what ran ahead of them
   * stays, and is written next (urlState.js noteLive). With move it is a
   * move (navigateMove.js), which keeps no snapshot, as a link.
   */
  const show = ({ next, url, head, token, address, status, visitor = null, frame = null, region = null, view = null }, { type = "forward", decidedBy = null, skip = false, superseded = () => false, enter = () => {}, refresh = false, written: asked = null, move = false } = {}, after = () => {}) => {
    if (asked === null) entry.store(); // the page left keeps its snapshot values (add-snapshots), before anything is captured
    regionScroll.leave(entry.key(), shownFrame, region !== null); // also by a body swap: a later traversal into it may be a page swap
    const report = keepReport(dev);
    // A kept element is the visitor's: a page of another visitor shows its own.
    const pairs = visitor === shownVisitor ? keptAcross(document, next, token, report, region) : [];
    const swap = () => {
      if (superseded()) return;
      enter();
      if (asked === null && !refresh) rendering.left();
      // A page of another visitor drops the records of the last one.
      shownVisitor = visitor;
      adoptVisitor(document, visitor);
      // The old links are gone; a pending trigger must not keep one alive.
      resetPrefetch();
      shownHead = head;
      if (shownToken === undefined) shownToken = readToken(document);
      // A field about to go makes its waiting write (Lazy, Debounce) first.
      const part = region?.live ?? null;
      const focused = asked === null ? null : get(document, "activeElement");
      if (focused !== null && inPart(part, focused)) pendingWrites.get(focused)?.();
      const live = asked === null ? [] : noteLive(document, asked, move);
      const keep = refresh || region === null ? null : keepOf(address); // the State a render key's change keeps (regionState.js)
      try {
        // The page region alone, bound again; the layouts stay, their links
        // marked and their forms' actions written for the new address. Or
        // the body.
        if (region !== null) {
          keptFocus = focusOutside(document, region.live);
          if (view !== null) view.shown = true;
          // The kept elements the view's markup does not take wait for its Component islands.
          const islands = view === null ? (bind) => bind() : holdKept(document, region.live, pairs, report, view.prepared);
          const placed = swapRegion(document, next, region, shownToken, token, report, pairs);
          if (driver === "history") leaveKept(document, placed);
          showing(document, address.href, () => {
            // A region the browser rendered binds with its prepared
            // context, and the table its render filled the cache from.
            islands(() => startPage(null, token, refresh, { ...placed, keep, ...(view === null ? {} : { signalTable: view.prepared.signalTable, view }) }));
            restoreKept(document, keep);
            if (view !== null) views.check(view, address);
            markLinks(document);
            addressForms(document, address);
            // The address is the truth for URL state: the kept layouts'
            // signals take its values, as the server rendered the region's.
            applyUrl(document, address);
          });
        } else {
          const body = swapPage(document, next, shownToken, token, report, pairs);
          if (driver === "history") leaveKept(document); // the browser resets focus under the Navigation API
          showing(document, address.href, () => startPage(body, token, refresh));
        }
        restoreLive(document, live);
        shownToken = token;
        shownAddress = rendered = written = address;
        shownFrame = frame;
        shownFlashed = readFlashed(next, { url });
        shownRender = view === null ? "server" : "browser";
        shownStatus = status;
        frameParts?.then((parts) => parts?.shown(next));
        after(region === null ? "body" : "page");
      } finally {
        end();
      }
    };
    const kept = pairs.map((pair) => pair.kept);
    return aroundSwap(document, swap, { type, decidedBy: decidedBy ?? get(document, "documentElement"), kept, skip });
  };

  /** keepOf is what noteKeep notes of the page on screen for its render for address. */
  const keepOf = (address) => noteKeep(regionOf(document), document, shownAddress, address, rendered, dev);

  /**
   * keptFocus is the focus in the layouts when the page region alone was
   * replaced (focusOutside): the Navigation API resets the focus once the
   * navigation is done, and refocus, which the driver calls then, gives it
   * back.
   */
  let keptFocus = null;
  const refocus = () => {
    refocusKept(document, keptFocus);
    keptFocus = null;
  };

  /**
   * announce dispatches templstack:navigate for the page shown at address,
   * with what was swapped (swap: "page" for the page region alone, "body",
   * "none" for a change of URL state alone) and who rendered it (render:
   * "browser" for a page its view rendered, "none" for a change of URL
   * state alone, else "server") and the HTTP status of the answer the page
   * on screen came from (status, shownStatus); a refresh of the page says
   * so (refresh true). Then templstack:content lists what was swapped: the
   * region's top-level elements, or the body; a change of URL state alone
   * swapped nothing (the blocks it renders again tell so themselves).
   */
  let shownRender = "server";
  /**
   * shownStatus is the status of the page on screen: at first its
   * document's (Navigation Timing's responseStatus; 200 where the browser
   * does not report it), then the one of each page show puts on screen
   * (200 for a page its view rendered). A change of URL state keeps it.
   */
  let shownStatus = window.performance?.getEntriesByType?.("navigation")?.[0]?.responseStatus || 200;
  const announce = (address, swap, refresh = false) => {
    call(document, "dispatchEvent", new window.CustomEvent("templstack:navigate", { detail: { url: address.href, driver, swap, render: swap === "none" ? "none" : shownRender, status: shownStatus, ...(refresh ? { refresh } : {}) } }));
    if (swap === "none") return;
    const region = swap === "page" ? regionOf(document) : null;
    const swapped = region === null ? [get(document, "body")] : between(region.start, region.end);
    announceContent(document, "navigate", (swapped ?? []).filter((n) => nodeType(n) === elementNode));
  };

  const scrollToFragment = (url) => {
    const element = call(document, "getElementById", fragmentId(url.hash));
    if (!element) return false;
    call(element, "scrollIntoView");
    return true;
  };

  const isActive = () => Array.isArray(list);

  /**
   * scrollRegion scrolls the elements around the page region that scroll
   * it (regionScroll.js) after a swap of the page region alone (swap, the
   * value show's after got, is "page"), as the driver scrolls the window,
   * for the entry key now shown: back where they were when it was left
   * (restore, by back or forward), else to the top. A driver calls it where
   * it scrolls the window, not when the position is kept nor for a change
   * of URL state alone (no swap).
   */
  const regionScroll = createRegionScroll(document);
  const scrollRegion = (swap, key, restore) => swap === "page" && regionScroll.show(key ?? null, shownFrame, restore);

  /**
   * loadDocument ends the navigation under way and loads url as a document,
   * adding a history entry or replacing the current one, or reloads the
   * page when url is null (navigateDocument.js loadAsDocument). Every
   * document load the drivers start goes through it. traversal is the key
   * of the entry a back or forward went to, whose snapshot the next
   * document restores.
   */
  const loadDocument = (url, replace = false, traversal = null) => {
    rendering.cancel(); // its page would come in under the address that loads
    end();
    rendering.drop(true); // the document shows what a write asked for
    if (traversal !== null) {
      entry.store(); // the page left keeps its values, as at a show
      entry.forget();
      markTraversal(document, traversal, url ?? new URL(location.href));
    }
    if (url === null) {
      // The address loads as it is: a waiting URL-state write is not made,
      // and no snapshot is stored for a page the reload starts afresh.
      dropWrites(document);
      entry.forget();
    }
    loadAsDocument(document, url, replace);
  };

  const refreshing = createRefresh(document, {
    busy: () => rendering.moving() || busy(), // a refresh takes the place of a field's render
    active: isActive,
    begin,
    end,
    fetchPage,
    parse: async (page) => {
      const parsed = await parseReady(document, page, shownHead);
      return { ...parsed, region: regionSwap(parsed, page.stamp), status: page.status };
    },
    show,
    announce,
    reload,
  });

  const rendering = createWritten(document, {
    busy: () => busy() || refreshing.running(),
    navigating: () => busy() && !rendering.moving(),
    active: () => (listed ? isActive() : null),
    decided,
    begin,
    end,
    mayLeave,
    prepare: (url, signal) => preparePage(url, signal, {}, true),
    prepareLeaving: (url, signal) => prepare(url, signal, true),
    depart,
    address: () => written,
    rendered: () => rendered,
    behind: keysBehind,
    samePage: (to, from) => {
      const url = checkDestination(to, from.href, true)?.url ?? null;
      return url !== null && url.origin === from.origin && url.pathname === from.pathname ? url : null;
    },
    move: (url) => moveAddress(url),
    place: (url) => {
      placeAddress(url);
      entry.moved(url);
    },
    partOf: (page) => (page === null ? regionOf(document) : page.region === null ? null : page.region.live),
    keepOf,
    show,
    shown: (url) => nameShown(url),
    renewed: () => entry.renewed(),
    announce,
    reload,
    loadDocument: (url) => loadDocument(url, true),
    go: (...args) => go(...args),
    dev,
  });

  /**
   * serve gives the page's expressions this navigation (expr.js
   * navigateWith), with the driver's backIfAny. Its go is the navigation of
   * ui.Go, ui.Replace and of the redirects of procedures and shards: a page
   * of the list by inPlace(url, replace, redirect), the driver's navigation
   * in place, anything else as a document. It resolves once the destination
   * is shown or its load has started, to false when it was refused or the
   * visitor kept the page at a leave guard's question; a redirect (redirect
   * true) is never asked, and never a change of URL state alone: it answers
   * a mutation, so the driver fetches its destination.
   */
  let go;
  const serve = (inPlace, backIfAny) => {
    go = async (to, { replace = false, external = false, redirect = false } = {}) => {
      // The page is leaving that state for a back or forward (typedFirst).
      if (typing()) return false;
      const found = route(to, { external });
      if (found === null) return false;
      // A waiting write of URL state first: the question and the choice
      // between a state change and a navigation see the address it makes.
      flushWrites(document);
      if (!mayGo(found.url, redirect)) return false;
      if (found.inPlace) await inPlace(found.url, replace, redirect);
      else loadDocument(found.url, replace);
    };
    navigateWith({ go, back: () => window.history.back(), backIfAny, reload, refresh: () => refreshing.refresh(go), scrollToFragment });
  };

  /**
   * URL state (add-url-state). stateOnly reports whether a navigation to url
   * changes only the URL state of the page on screen, and none of its
   * render keys (stateKeys): the drivers then set the signals, fetch
   * nothing, set no pending mark and ask no leave guard. pageOf is the page
   * a URL names, for what the drivers fetch: without fragment and those
   * keys; entry is an entry's address as written without its fragment, by
   * which the History driver notes entries (entryAddress). flush makes a
   * waiting write before a
   * navigation starts; drop forgets it on back and forward; leaveMove
   * ends a move under way: the entry on screen is another one now. A page whose
   * render got a flash has none (shownFlashed).
   */
  const keys = () => (shownFlashed ? [] : stateKeys(document));
  const stateOnly = (url) => onlyUrlState(url, new URL(location.href), keys());
  const pageOf = (url) => withoutUrlState(url, keys());
  // Snapshots (add-snapshots): the history entry of the page on screen,
  // which the driver names (snapshot.js createEntry). shownVisitor is the
  // tag of the visitor the page on screen was rendered for, which its
  // records carry.
  let shownVisitor = readVisitor(document);
  const entry = createEntry(document, build, () => shownVisitor);

  let placeAddress; // the driver's write of the address (writer)
  let moveAddress; // it, for a page that stays on screen
  let nameShown; // the driver's name of the page on screen (writer)
  // The address changes here without a page shown: the links are marked
  // for it (current.js markLinks) and the forms' actions written for it
  // (formMarker.js addressForms), once per change.
  const urlState = {
    stateOnly,
    pageOf,
    keys,
    strip: (url, keys) => withoutUrlState(url, keys),
    entry: (url) => entryAddress(url),
    apply: (url) => {
      applyUrl(document, url);
      markLinks(document);
      written = new URL(url, location.href);
      addressForms(document, written);
      urlState.leaveMove(); // it would show the address before
      catchUp(true);
    },
    flush: () => flushWrites(document),
    leaveMove: () => rendering.moving() && rendering.cancel(),
    drop: () => dropWrites(document),
    /**
     * The entry on screen takes the address the write made, which its
     * snapshot record names, and so does the page on screen (shownAddress),
     * which is rendered again when a render key changed (catchUp). named(url)
     * tells the driver that the page on screen, once so rendered, is url's:
     * the keys that tell a page may have changed with it (a page that showed
     * a flash had none).
     */
    writer(replaceAddress, named) {
      nameShown = named;
      placeAddress = replaceAddress;
      moveAddress = (url) => {
        replaceAddress(url);
        shownAddress = written = new URL(url, location.href);
        entry.moved(url);
        markLinks(document);
        addressForms(document, written);
      };
      setAddressWriter(document, (url) => {
        moveAddress(url);
        catchUp(true);
      });
    },
  };

  return { active: activated.promise, isActive, flashed: () => shownFlashed, linkOf, linkAt, follows, handles, traverses, loadDocument, mayGo, prepare, show, announce, refocus, scrollToFragment, scrollRegion, typedFirst, begin, end, serve, urlState, snapshots: entry };
};
