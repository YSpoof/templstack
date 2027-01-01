// The navigation under way, for createPages (navigatePage.js): from begin to
// end, its pending marks, its leave (leave.js) and the leave guard's
// questions; prepare, which waits for the leave around the fetch; and the
// focused field's waiting write a navigation makes first.

import { clearMark, setMark } from "./current.js";
import { get } from "./dom.js";
import { forgetPages } from "./prefetch.js";
import { mayLeave as leaveAllowed, resumeGuard } from "./guard.js";
import { dropWrites, pauseWrites, resumeWrites } from "./urlState.js";
import { pendingAttribute } from "./navigateSwap.js";
import { regionOf } from "./region.js";
import { navigationMarked } from "./busy.js";
import { createLeave } from "./leave.js";
import { whenFlushed, within } from "./reactive.js";
import { flushPending } from "./waitingWrites.js";
import { movesWithinPage } from "./navigateRules.js";

/**
 * pendingDelay is how long a navigation in place lasts before the html
 * element gets the pending mark (pendingAttribute, navigateSwap.js).
 */
export const pendingDelay = 200; // ms

/**
 * prepareLimit is how long the preparation of a destination in place (its
 * fetch or the prefetched answer taken, its view, its code modules) may
 * take; then it loads as a document: the browser's own loading UI, which
 * the visitor can stop, and a fresh module cache (code.js keeps an import
 * that hangs for the whole document; only a shard answer's or start-up's
 * wait for it gives up, at codeLimit, and navigation's has this bound
 * alone). 30 s, as the runtime's other give-ups.
 */
export const prepareLimit = 30_000; // ms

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
 * bounded returns preparation, or rejects once signal aborts, with its
 * reason, or once prepareLimit passed, with an error whose target is
 * reached.url, the address the preparation had reached (a redirect's
 * destination, preparePage): it loads as a document. Its timer is in
 * timers until it settles, when the timer and the listener go.
 */
const bounded = (reached, preparation, signal, timers) => {
  const { promise, reject } = Promise.withResolvers();
  const stop = () => reject(signal.reason);
  const lapse = () => reject(Object.assign(new Error(`${reached.url.href} was not ready within ${prepareLimit} ms`), { target: reached.url }));
  const timer = setTimeout(lapse, prepareLimit);
  timers.add(timer);
  signal?.addEventListener("abort", stop, { once: true });
  if (signal?.aborted) stop();
  return Promise.race([preparation, promise]).finally(() => {
    clearTimeout(timer);
    timers.delete(timer);
    signal?.removeEventListener("abort", stop);
  });
};

/**
 * createPending returns the navigation under way of createPages. dev is
 * development mode (leave.js reports); prefetch is createPrefetch's
 * { claim, release, cancel, rearm }; stopRefresh(url) aborts a refresh under
 * way, and drops one the brake holds back when url is not null, move for a
 * move (navigateMove.js);
 * preparePage(url, signal, reached) fetches and checks a destination,
 * keeping in reached.url the address it has reached; stateOnly(url)
 * and traverses(url) are createPages'; loadDocument(url) loads url as a
 * document, or reloads the page for null; ended() runs once a navigation, a
 * refresh or a render ended.
 */
export const createPending = (document, { dev, prefetch, stopRefresh, preparePage, stateOnly, traverses, loadDocument, ended }) => {
  const window = get(document, "defaultView");
  const { location } = window;
  const { claim, release, cancel: cancelHover, rearm } = prefetch;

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
   * and fetches nothing once aborted. The fetch, the view and the code
   * modules end at once on an abort, and fail after prepareLimit with the
   * address they had reached as target (bounded); the leave's waits have
   * their own (leaveLimit). once is a render of the page after a write
   * (navigateWritten.js): it follows no redirect answer (preparePage), and
   * stays on the page when no answer comes.
   */
  const prepare = async (url, signal, once = false) => {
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
      const reached = { url: new URL(url) };
      prepared = await bounded(reached, preparePage(url, signal, reached, once), signal, limits);
    } catch (error) {
      // A destination that loads as a document replaces the layouts too.
      if (!signal?.aborted && !error.refused && !error.declined && !(once && error.network)) await Promise.all([left, leaveLayouts(url, signal)]);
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
   * depart leaves the page for url, whose page is prepared: a move no
   * event of the visitor's made (navigateMove.js), which asks nothing. It
   * returns true when the page asked for its leave work before the fetch:
   * page is prepared again then.
   */
  const depart = async (url, page, signal) => {
    leave ??= createLeave(document, url, dev, insideRegion());
    const { before, all } = leave.start();
    if (before !== null) {
      await untilAborted(before, signal);
      signal.throwIfAborted();
      forgetPages(document);
    }
    await untilAborted(all, signal);
    signal.throwIfAborted();
    if (page.region === null) await untilAborted(leave.rest(), signal);
    signal.throwIfAborted();
    return before !== null;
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
  // navigation's question was asked (mayGo), not skipped, and no redirect,
  // back or forward took its place since.
  let askLayouts = false;
  let pendingTimer = null;
  // The limits' timers of the preparations under way (bounded): a page
  // restored from the back-forward cache (end) drops them.
  const limits = new Set();
  let idled = null; // the resolvers of idle's promise, until end
  /**
   * idle returns a promise that resolves once the navigation under way, or
   * the last of those that take its place, ended: shown, failed, refused or
   * stopped (end); at once without one.
   */
  const idle = async () => leave !== null && (idled ??= Promise.withResolvers()).promise;
  /**
   * typed makes the waiting writes (Lazy, Debounce) and reports whether there
   * was one: the focused field's, or that of a field a press took the focus
   * from; change makes any other's.
   */
  const typed = () => flushPending(document);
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
   * it before the swap. written: a render of the page after a write of a
   * render key (navigateWritten.js), url null: the visitor goes on typing,
   * so no field's waiting write is made, and the writes of URL state go on;
   * a newer one renders the page anew. move: a move (navigateMove.js), url
   * null for one that leaves the page later (depart), whose waiting writes
   * the visitor's event made.
   */
  const begin = (link, url, { traversal = false, written = false, move = false } = {}) => {
    if (!traversal && !written && !move) typed();
    if (traversal) askLayouts = false; // asked up front (mayGo), or never: not for the navigation it replaces
    stopRefresh(url, move);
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
    else if (!written) pause();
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
    for (const timer of limits) clearTimeout(timer);
    limits.clear();
    if (pendingLink !== null) clearMark(pendingLink, pendingAttribute, "");
    pendingLink = null;
    clearMark(get(document, "documentElement"), pendingAttribute, "");
    idled?.resolve();
    idled = null;
    ended();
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
   * mayGo reports whether a navigation to url may go ahead: a redirect
   * (redirect true) is never asked; anything else asks the visitor when a
   * leave guard is true. how is "inPlace" for a navigation in place, which
   * asks the guards of the page region on screen (insideRegion), the
   * layouts' later if they are replaced (leaveLayouts), and nothing for a
   * change of URL state alone, which the driver then makes; "document" for
   * a document load, and "traverse" for a back or forward the driver shows
   * or loads, where the browser lets the runtime cancel it: both ask every
   * guard at once (the browser cannot wait for the answer before it decides
   * a traversal), whatever the address (the address on screen without its
   * fragment, an entry the driver does not know). A move within the page
   * (a fragment) is not asked, but for "traverse": the driver takes a
   * traversal only where it replaces the page, as from a page that showed
   * a flash. By default a page of the list is shown in place.
   * Once the visitor let the page go (leaving), a second navigation of the
   * same leave asks nothing, the layouts' guard included.
   */
  const mayGo = (url, redirect = false, how = traverses(url) ? "inPlace" : "document") => {
    const stays = (how !== "traverse" && movesWithinPage(url, new URL(location.href))) || (how === "inPlace" && stateOnly(url));
    if (redirect) askLayouts = false; // never asked, also where it takes the place of a navigation that was
    if (redirect || stays || leaving) return true;
    leaving = leaveAllowed(document, how === "inPlace" ? insideRegion() : undefined);
    askLayouts = leaving && how === "inPlace"; // a visitor who stayed leaves nothing to ask
    return leaving;
  };

  /**
   * unbegun forgets what mayGo was answered for a navigation that never
   * began (a navigate listener of the page cancelled a go's, or a back's to
   * an entry that loads a document): no page is being left, so the next
   * navigation asks again. Nothing while one is under way.
   */
  const unbegun = () => {
    if (leave === null) leaving = askLayouts = false;
  };

  /**
   * mayLeave asks for a move of the visitor's (navigateMove.js) what mayGo
   * asks for a navigation in place; the layouts' guards ask later.
   */
  const mayLeave = () => {
    if (leaving) return true;
    return (askLayouts = leaving = leaveAllowed(document, insideRegion()));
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

  return { prepare, depart, begin, end, typedFirst, typing: () => typing, busy: () => leave !== null, idle, mayGo, unbegun, mayLeave, reload };
};
