// The part of client-side navigation both drivers share: which clicks count
// (the rules of navigateRules.js), prefetch (prefetch.js), fetching and
// checking a destination or rendering it by its view (navigateView.js),
// swapping the page, and the navigation the page's expressions start
// (serve). The drivers (navigateApi.js, navigateHistory.js) decide when
// this runs and keep the history.

import { readBuild, readDev, readFlashed, readFrame, readHead, readToken, readVisitor } from "./bind.js";
import { parseReady } from "./parsePage.js";
import { clearMark, markLinks, setMark, showing } from "./current.js";
import { call, elementNode, get, parseUrl, getAttribute, has, hasAttribute, nodeType } from "./dom.js";
import { announceContent } from "./appEvents.js";
import { between } from "./rerender.js";
import { navigateWith } from "./expr.js";
import { createPrefetch, forgetPages, preloadOf } from "./prefetch.js";
import { mayLeave as leaveAllowed, resumeGuard } from "./guard.js";
import { adoptVisitor, createEntry, markTraversal } from "./snapshot.js";
import { applyUrl, dropWrites, entryAddress, flushWrites, onlyUrlState, pauseWrites, resumeWrites, setAddressWriter, stateKeys, withoutUrlState } from "./urlState.js";
import { holdKept, keepReport, keptAcross, leaveKept } from "./keepPage.js";
import { focusOutside, pageRegion, pendingAttribute, refocusKept, swapPage, swapRegion } from "./navigateSwap.js";
import { createRefresh } from "./navigateRefresh.js";
import { regionOf } from "./region.js";
import { noteKeep, restoreKept } from "./regionState.js";
import { createFetch, follow } from "./navigateFetch.js";
import { createRegionScroll } from "./regionScroll.js";
import { aroundSwap } from "./transition.js";
import { navigationMarked } from "./busy.js";
import { createLeave } from "./leave.js";
import { loadAsDocument } from "./navigateDocument.js";
import { whenFlushed, within } from "./reactive.js";
import { pendingWrites } from "./handlers.js";
import { checkDestination, differsOnlyInFragment, followsInPlace, movesWithinPage, fragmentId, isPageList, matchesPage, namesViews, prefetches, shouldHandle } from "./navigateRules.js";

export { copiesAttribute, headMarker, pendingAttribute, swapPage } from "./navigateSwap.js";
export { maxRedirects } from "./navigateFetch.js";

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
/**
 * pendingDelay is how long a navigation in place lasts before the html
 * element gets the pending mark (pendingAttribute, navigateSwap.js).
 */
export const pendingDelay = 200; // ms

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
  Promise.resolve(patterns)
    .then((value) => {
      if (!isPageList(value)) throw new Error("pages.js exports neither a list of page patterns nor null");
      if (build === null) return;
      list = value;
      if (Array.isArray(list)) activated.resolve();
    })
    .catch((error) => console.error("templstack: the page list did not load; links load as documents", error));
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
   * also a elements inside SVG.
   */
  const linkOf = (target) => {
    if (target === null || typeof target !== "object" || !has(target, "closest")) return null;
    const element = call(target, "closest", "a[href], area[href]");
    if (!element) return null;
    const href = parseUrl(getAttribute(element, "href"), get(document, "baseURI"))?.href ?? "";
    return {
      element,
      href,
      reload: call(element, "closest", `[${reloadAttribute}]`) !== null,
      preload: preloadOf(element),
      rel: getAttribute(element, "rel") ?? "",
      download: hasAttribute(element, "download"),
      /**
       * As the browser does: the link's own target, or else the first base
       * element's.
       */
      target: getAttribute(element, "target") ?? baseTarget(),
      replace: call(element, "closest", `[${replaceAttribute}]`) !== null,
      noscroll: call(element, "closest", `[${noscrollAttribute}]`) !== null,
    };
  };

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

  const { take, claim, release, cancel: cancelHover, rearm, reset: resetPrefetch } = createPrefetch(document, {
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

  /**
   * prepare fetches url, or takes its prefetched page, follows the redirect
   * answers it meets, parses the page and checks that it can be shown in
   * place. address is the URL to show: url itself, with its own fragment (a
   * prefetch may have been made for a link with another one), or the
   * destination of the last redirect, with its own. redirected says whether
   * it is the latter. An error that is to load a document holds the URL to
   * load as target.
   * The leave event (leave.js) fires here, before the fetch is requested,
   * unless begin's microtask fired it already (see leave below); leave is
   * null only when the navigation ended meanwhile. The swap waits for the
   * leave handlers (add-leave-hook), and so does the document load a failed
   * fetch falls back to; the fetch runs meanwhile. When the page asked for
   * leave work first (add-leave-before-fetch), the handlers start here, the
   * fetch waits for them, and the pages fetched before are forgotten: they
   * may not show what the leave saved. An aborted navigation does not wait,
   * and fetches nothing once aborted.
   */
  const prepare = async (url, signal) => {
    const { before, all } = leave?.announce() ?? { before: null, all: null };
    if (before !== null) {
      await untilAborted(before, signal);
      forgetPages(document);
      release();
    }
    signal?.throwIfAborted();
    const left = untilAborted(all, signal);
    let prepared;
    try {
      prepared = await preparePage(url, signal);
    } catch (error) {
      // A destination that loads as a document replaces the layouts too.
      if (!signal?.aborted && !error.refused && !error.declined) await Promise.all([left, leaveLayouts(url, signal)]);
      else if (!signal?.aborted) await left;
      throw error;
    }
    const layoutsLeft = prepared.region === null ? leaveLayouts(url, signal) : null;
    await left;
    await layoutsLeft;
    signal?.throwIfAborted();
    return prepared;
  };

  /**
   * leaveLayouts leaves the layouts on screen, which the navigation to url
   * replaces (a body swap or a document load): their guards ask, unless
   * the question was skipped or asked already (askLayouts), and a visitor
   * who stays ends the navigation as refused; then their leave handlers run
   * and hold it as the region's do. Nothing without a region on screen.
   */
  const leaveLayouts = (url, signal) => {
    if (regionOf(document) === null) return null;
    if (askLayouts && !leaveAllowed(document, outsideRegion())) {
      throw Object.assign(new Error(`${url} replaces the layouts, which the visitor kept`), { refused: true, target: new URL(url) });
    }
    askLayouts = false; // accepted, or nothing to ask: not again in this leave
    return untilAborted(leave?.rest() ?? null, signal);
  };

  /**
   * insideRegion returns what counts for the leave work and guards of a
   * navigation in place, which replaces the page region at least: an owner
   * inside the region on screen, or any owner when there is none.
   * outsideRegion is the rest, the layouts'.
   */
  const insideRegion = () => {
    const region = regionOf(document);
    return region === null ? () => true : (owner) => within(owner, region.owner);
  };
  const outsideRegion = () => {
    const region = regionOf(document);
    return (owner) => region === null || !within(owner, region.owner);
  };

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
   * untilAborted returns a promise that settles with wait (a promise or
   * null) or once signal aborts, whichever comes first: an aborted
   * navigation does not wait for the leave work.
   */
  const untilAborted = (wait, signal) => {
    if (wait === null || !signal) return wait;
    const { promise, resolve } = Promise.withResolvers();
    if (signal.aborted) resolve();
    signal.addEventListener("abort", () => resolve(), { once: true });
    wait.then(resolve);
    return promise;
  };

  /**
   * preparePage is prepare without the wait: by the view navigation, once
   * loaded, and by the server's when the browser could not render the page
   * (an error marked viewFailed, navigateView.js). Before, the server's;
   * the module of url's view loads once the view navigation is made, for
   * the next navigation there.
   */
  const preparePage = (url, signal) => {
    if (views === null) {
      created?.then(() => views?.loadModule(new URL(url)));
      return preparedPage(url, signal, false);
    }
    return preparedPage(url, signal, true).catch((error) => {
      if (!error.viewFailed || signal?.aborted) throw error;
      return preparedPage(url, signal, false);
    });
  };
  const preparedPage = async (url, signal, inBrowser) => {
    let found;
    try {
      found = await follow((target, signal) => take(target, signal, (target, signal) => (inBrowser ? views?.fetch(target, signal) : null) ?? fetchPage(target, signal)), route, url, signal);
    } catch (error) {
      error.target ??= new URL(url);
      throw error;
    }
    const { page, target } = found;
    signal?.throwIfAborted();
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

  // The pending marks of the navigation under way (design decision 3 of
  // add-pending-state). begin(link, url) starts a navigation in place to
  // url, from link or from none (null): link is marked at once, replacing
  // the mark of an earlier navigation's link, and the html element
  // pendingDelay ms after the first navigation that is still under way.
  // end() removes both. A refresh of the page, begin(null, null), leaves
  // nothing: no leave event, no wait. Any start aborts a refresh under way,
  // and a navigation drops one the brake holds back.
  let pendingLink = null;
  // The leave under way (leave.js), from the first navigation of a leave
  // until end(); a navigation that replaces one under way reuses it: one
  // event and one run per leave. Where it starts:
  // - the event: in prepare, before the fetch, or in begin's microtask when
  //   that runs first (the Navigation API calls its handler after it on a
  //   click);
  // - the handlers, without leave work first: in begin's microtask, after
  //   the code that navigated returned and the fetch was requested (on a
  //   click under the Navigation API before the request: the browser runs
  //   the microtask before it calls the handler);
  // - the handlers, with leave work first: in prepare, with the event, and
  //   begin's microtask finds them started.
  let leave = null;
  // Once the visitor accepted a leave guard's question, the page is left:
  // until the navigation ends, a second click or a go is not asked again.
  let leaving = false;
  // Whether the layouts' guards ask once the answer shows a body swap: the
  // navigation's question was asked (mayGo), not skipped, and it is no
  // back or forward.
  let askLayouts = false;
  let pendingTimer = null;
  /**
   * typed makes the focused field's waiting write (Lazy, Debounce) and
   * reports whether it held one. Only the focused field can: change, which a
   * field gets when it loses the focus, makes its write.
   */
  const typed = () => has(document, "activeElement") && pendingWrites.get(get(document, "activeElement"))?.() === true;
  /**
   * typedFirst starts a back or forward: the focused field's waiting write
   * is made first, so the effects of the state left see what was typed.
   * Once they ran, the URL-state write they caused is dropped: the entry
   * left keeps its address, and nothing is written to the entry reached.
   * Then then runs, which shows the entry reached; without a waiting write,
   * at once. Until then, through the flush of that write (a microtask
   * later), the traversal wins: a navigation those effects start is not
   * started (serve returns false). An effect that awaits anything first and
   * then navigates is past that window: its navigation takes over and the
   * back or forward is dropped (accepted; the page shown and the address
   * agree on its destination).
   */
  let typing = false;
  const typedFirst = (then) => {
    if (!typed()) return then();
    typing = true;
    whenFlushed(() => {
      typing = false;
      // then runs whatever happens: the driver waits for it. dropWrites
      // cannot throw, so an error of then hides none.
      try {
        dropWrites(document);
      } finally {
        then();
      }
    });
  };
  /**
   * traversal: a back or forward (typedFirst), else the focused field's
   * waiting write is made now, so the effects of the page that leaves see
   * it before the swap.
   */
  const begin = (link, url, traversal = false) => {
    if (!traversal) typed();
    refreshing.abort();
    if (url !== null) refreshing.drop();
    cancelHover(); // nothing waiting is fetched ahead
    if (url !== null) claim(new URL(url)); // its take finds it after the leave handlers' calls
    resumeGuard(document);
    if (pendingLink !== null) clearMark(pendingLink, pendingAttribute, "");
    pendingLink = link;
    if (link !== null) setMark(link, pendingAttribute, "");
    pendingTimer ??= setTimeout(() => {
      setMark(get(document, "documentElement"), pendingAttribute, "");
      navigationMarked(document); // a redirect's busy mark ends now (busy.js)
    }, pendingDelay);
    // No URL-state write while the navigation is under way (until end).
    const pause = () => pendingTimer !== null && pauseWrites(document);
    if (traversal) typedFirst(pause);
    else pause();
    // The leave's start, in a microtask: the driver has started the
    // navigation by then, so a listener or handler that navigates replaces
    // one fully under way.
    if (url !== null && leave === null) {
      leave = createLeave(document, url, dev, insideRegion());
      queueMicrotask(leave.start);
    }
  };
  const end = () => {
    leaving = false;
    askLayouts = false;
    leave = null;
    release();
    resumeWrites(document);
    rearm(); // the links in view of a page that stays are fetched ahead again
    clearTimeout(pendingTimer);
    pendingTimer = null;
    if (pendingLink !== null) clearMark(pendingLink, pendingAttribute, "");
    pendingLink = null;
    clearMark(get(document, "documentElement"), pendingAttribute, "");
  };
  // A page restored from the back-forward cache shows no navigation under
  // way, whatever it was doing when it was left.
  // Nor a suspended leave guard.
  window.addEventListener("pageshow", (event) => {
    if (!event.persisted) return;
    end();
    resumeGuard(document);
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
   * with what the visitor entered into bound controls (carry.js).
   */
  const show = ({ next, url, head, token, address, status, visitor = null, frame = null, region = null, view = null }, { type = "forward", decidedBy = null, skip = false, superseded = () => false, enter = () => {}, refresh = false } = {}, after = () => {}) => {
    entry.store(); // the page left keeps its snapshot values (add-snapshots), before anything is captured
    regionScroll.leave(entry.key(), shownFrame, region !== null); // also by a body swap: a later traversal into it may be a page swap
    const report = keepReport(dev);
    // A kept element is the visitor's: a page of another visitor shows its own.
    const pairs = visitor === shownVisitor ? keptAcross(document, next, token, report, region) : [];
    const swap = () => {
      if (superseded()) return;
      enter();
      // A page of another visitor drops the records of the last one.
      shownVisitor = visitor;
      adoptVisitor(document, visitor);
      // The old links are gone; a pending trigger must not keep one alive.
      resetPrefetch();
      shownHead = head;
      if (shownToken === undefined) shownToken = readToken(document);
      try {
        // The page region alone, bound again; the layouts stay, and their
        // links are marked for the new address. Or the body.
        if (region !== null) {
          const keep = refresh ? null : noteKeep(regionOf(document), document, shownAddress, address, dev); // the State a render key's change keeps (regionState.js)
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
            // The address is the truth for URL state: the kept layouts'
            // signals take its values, as the server rendered the region's.
            applyUrl(document, address);
          });
        } else {
          const body = swapPage(document, next, shownToken, token, report, pairs);
          if (driver === "history") leaveKept(document); // the browser resets focus under the Navigation API
          showing(document, address.href, () => startPage(body, token, refresh));
        }
        shownToken = token;
        shownAddress = address;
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
    end();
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

  /**
   * reload loads the page again as a document, a real reload (a page the
   * application made cacheable is fetched again), after the leave guard's
   * question unless ask is false (a development rebuild); the guard is then
   * suspended, so the browser does not ask again. It returns whether the
   * page goes: false when the visitor kept it.
   */
  const reload = ({ ask = true } = {}) => {
    if (ask && !leaving && !(leaving = leaveAllowed(document))) return false;
    loadDocument(null);
    return true;
  };

  const refreshing = createRefresh(document, {
    busy: () => leave !== null,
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

  /**
   * mayGo reports whether a navigation to url may go ahead: a redirect
   * (redirect true) and a move within the page are never asked; anything
   * else asks the visitor when a leave guard is true. how is "inPlace" for
   * a navigation in place, which asks the guards of the page region on
   * screen (insideRegion), the layouts' later if they are replaced
   * (leaveLayouts); "traverse" for a back or forward the browser lets the
   * runtime cancel, and "document" for a document load, which ask every
   * guard at once: the browser cannot wait for the answer before it
   * decides a traversal. By default a page of the list is shown in place.
   * Once the visitor let the page go (leaving), a second navigation of the
   * same leave asks nothing, the layouts' guard included.
   */
  const mayGo = (url, redirect = false, how = traverses(url) ? "inPlace" : "document") => {
    if (redirect || movesWithinPage(url, new URL(location.href)) || stateOnly(url) || leaving) return true;
    askLayouts = how === "inPlace";
    return (leaving = leaveAllowed(document, how === "inPlace" ? insideRegion() : undefined));
  };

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
  const serve = (inPlace, backIfAny) => {
    const go = async (to, { replace = false, external = false, redirect = false } = {}) => {
      // The page is leaving that state for a back or forward (typedFirst).
      if (typing) return false;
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
   * keys; entry is an entry's address as written, for their decisions
   * about entries (entryAddress). flush makes a waiting write before a
   * navigation starts; drop forgets it on back and forward. A page whose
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

  // The address changes here without a page shown: the links are marked
  // for it (current.js markLinks), once per change.
  const urlState = {
    stateOnly,
    pageOf,
    keys,
    strip: (url, keys) => withoutUrlState(url, keys),
    entry: (url, keys = []) => entryAddress(url, keys),
    apply: (url) => {
      applyUrl(document, url);
      markLinks(document);
    },
    flush: () => flushWrites(document),
    drop: () => dropWrites(document),
    /**
     * The entry on screen takes the address the write made, which its
     * snapshot record names, and so does the page on screen (shownAddress).
     */
    writer: (replaceAddress) =>
      setAddressWriter(document, (url) => {
        replaceAddress(url);
        shownAddress = new URL(url, location.href);
        entry.moved(url);
        markLinks(document);
      }),
  };

  return { active: activated.promise, isActive, flashed: () => shownFlashed, linkOf, follows, handles, traverses, loadDocument, mayGo, prepare, show, announce, refocus, scrollToFragment, scrollRegion, typedFirst, begin, end, serve, urlState, snapshots: entry };
};
