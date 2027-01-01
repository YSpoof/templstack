// A refresh of the page in place (add-refresh-page), for navigatePage.js:
// the page on screen fetched again and shown with what the visitor entered
// kept, slowed by the brake (refreshBrake.js).

import { get } from "./dom.js";
import { forgetPages } from "./prefetch.js";
import { flushWrites } from "./urlState.js";
import { noteView, restoreView } from "./carryView.js";
import { flushPending } from "./waitingWrites.js";
import { whenFlushed } from "./reactive.js";
import { brake } from "./refreshBrake.js";
import { prepareLimit } from "./navigatePending.js";
import { limitTimer } from "./policy.js";
import { visitorNow, visitorSame } from "./visitor.js";

/**
 * keepsFor reports whether a refresh, or the render after a write of a
 * render key (navigateWritten.js), keeps what was entered, opened and
 * focused on the page in view in the new page, of tag to (ownScript.js
 * readVisitor): the same visitor's (visitor.js visitorSame), or, entered
 * while the page was no one's (""), the one's who signed in since. A page a
 * shared cache may keep ("?") counts as a visitor of its own, as for the kept
 * elements; one whose tag cannot be read (null) takes nothing, as from the
 * snapshots.
 */
export const keepsFor = (view, to) => to !== null && (visitorNow(view) === "" || visitorSame(view, to));

/**
 * createRefresh returns the refresh of the page of document for
 * createPages, which hands it its own steps: busy() whether a navigation is
 * under way, active() whether pages are shown in place, begin and end of
 * the pending marks, fetchPage, parse(page) the parsed page with its swap
 * decided, show, announce and reload. It returns refresh(go), slowed to one
 * a second; drop(), which forgets a refresh the brake holds back;
 * abort(), which stops the one under way; and running(), whether one is.
 */
export const createRefresh = (document, { busy, active, begin, end, fetchPage, parse, show, announce, reload }) => {
  const { location } = get(document, "defaultView");
  /**
   * refreshNow fetches the page on screen again and shows it in place
   * (add-refresh-page): no history entry, address or scroll change, no
   * leave guard or leave event, no view transition, what the visitor
   * entered, the open dialogs and popovers, the focus and the scroll
   * position kept (carry.js, carryView.js); in a page of another visitor the
   * scroll position alone (keepsFor). Waiting writes of the focused
   * Lazy or Debounce field and of URL state are made first. The page is
   * fetched, never taken from the fetched pages, which are forgotten. A
   * redirect answer goes to its destination through the driver's go, as a
   * replace; a page that cannot be shown in place, or a failed fetch,
   * reloads the document after the leave guard's question, and a visitor
   * who stays ends the refresh; a failure once the new body is in reloads
   * without the question. The fetch and the parse take at most
   * navigation's limit (prepareLimit): past it the document reloads, as a
   * navigation's destination loads as a document. A refresh while a
   * navigation is under way does nothing: that navigation shows a fresh
   * page. A later refresh or navigation aborts this one.
   */
  let refreshing = null; // the controller of the refresh under way
  const refreshNow = async (go) => {
    if (busy()) return;
    if (!active()) {
      reload();
      return;
    }
    flushPending(document);
    flushWrites(document);
    const address = new URL(location.href);
    begin(null, null);
    const own = (refreshing = new AbortController());
    const timer = limitTimer(own, prepareLimit, { capped: false }); // a lapse loads the document, no timeout the page sees
    forgetPages(document);
    let body = null; // the old body, once the swap may have begun
    try {
      const page = await timer.bound(fetchPage(address, own.signal));
      own.signal.throwIfAborted();
      if (page.redirect !== undefined) {
        timer.clear();
        end();
        await go(page.redirect, { replace: true, external: true, redirect: true });
        return;
      }
      const parsed = await timer.bound(parse(page));
      own.signal.throwIfAborted();
      timer.clear();
      const view = noteView(document);
      body = get(document, "body");
      // A microtask later: the new page's mount handlers ran up to their
      // first awaited call (triggers.js); a dialog one of them opened by then
      // is left alone.
      show({ ...parsed, address }, { skip: true, refresh: true }, (swap, keeps) =>
        queueMicrotask(() =>
          whenFlushed(() => {
            restoreView(document, view, keeps);
            announce(address, swap, true);
          }),
        ),
      );
    } catch (error) {
      if (own.signal.aborted && !timer.fired()) return;
      console.warn("templstack: loading the page instead", error);
      // Once the new body is in, the old page is gone: staying would leave
      // a body without bindings, so the guard is not asked.
      if (!reload({ ask: body === null || get(document, "body") === body })) end();
    } finally {
      timer.clear();
      if (refreshing === own) refreshing = null;
    }
  };

  const { ask, drop } = brake(refreshNow);
  return { refresh: ask, drop, abort: () => refreshing?.abort(), running: () => refreshing !== null };
};
