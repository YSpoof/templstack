// The Navigation API driver: in-place navigation through the navigate event.
// The browser starts every navigation, keeps the history entries and their
// keys, and restores scroll positions; this driver only decides which
// navigations to intercept and shows the destination.
//
// Intercepted: a push or replace navigation that comes from a link to a page
// of the application (followsInPlace), one the driver starts for a GET form
// or a link with data-templstack-replace, and a back or forward to another
// page of this document.
// Left to the browser: everything canIntercept rules out (cross-origin,
// cross-document traversals), fragment changes, downloads, POST and dialog
// form submissions (GET forms to pages are the driver's own), reloads, and
// navigations started by scripts.

import { get, listen } from "./dom.js";
import { addressForms } from "./formMarker.js";
import { createPages, remember } from "./navigatePage.js";
import { submittedForm } from "./getForm.js";

/**
 * goInfo marks the navigations the driver starts for go (navigatePage.js
 * serve), which it intercepts like those of a link.
 */
const goInfo = Symbol("templstack go");
/**
 * redirectInfo marks those of them that follow a redirect answer, which is
 * never a change of URL state alone.
 */
const redirectInfo = Symbol("templstack redirect");
/**
 * ownInfo is the member of the info of a navigation the driver starts for a
 * link or a GET form, as linkOf gives it: every GET form, a link with
 * data-templstack-replace, and a link to the address of an entry a back or
 * forward reached before its page is shown, pushed.
 */
const ownInfo = Symbol("templstack link");

/**
 * settled handles both promises of a navigation the driver starts
 * ({ committed, finished }) and returns finished, settled. They reject with
 * the same error, reported once: nothing for an abort (a newer navigation,
 * Stop, a document load), a destination refused or one loaded as a
 * document, which were handled; anything else is a failure.
 */
const settled = ({ committed, finished }) => {
  committed.catch(() => {});
  return finished.catch((error) => {
    if (error?.name === "AbortError" || error?.refused || error?.loadsAsDocument) return;
    console.error("templstack: navigation failed", error);
  });
};

/**
 * installApi follows links to pages in place in document. startPage(body)
 * binds the new body element after a navigation. patterns is a promise of
 * the page list; options are createPages'.
 */
export const installApi = (document, startPage, patterns, options) => {
  const window = get(document, "defaultView");
  const { history, location, navigation } = window;
  const pages = createPages(document, startPage, "api", patterns, options);
  let shownUrl = pages.urlState.pageOf(location); // the page the body shows

  // Each history entry's key maps to the page (its URL without the
  // fragment) the entry belongs to. The runtime's own entries (the
  // document's first one, and those it shows in place) are recorded once
  // their page is shown; any other entry (the application's pushState and
  // replaceState, a fragment link) with the page on screen when it became
  // current. The latter are bounded as the History driver's notes
  // (maxAppEntries); a dropped entry is unknown and loads as a document.
  const ownEntries = new Map();
  const appEntries = new Map();
  const ownerOf = (key) => ownEntries.get(key) ?? appEntries.get(key);
  // An entry records its page and the URL-state keys of that page
  // (add-url-state): its own URL is compared without them, whatever page is
  // on screen when it is gone back to.
  const shownPage = () => ({ page: shownUrl, keys: pages.urlState.keys() });
  remember(ownEntries, navigation.currentEntry?.key, shownPage());
  /**
   * shownKey is the key of the entry whose page is on screen. The browser
   * makes a navigation's entry current when it commits, before its page is
   * shown: a back or forward at once (it takes no precommit handler), so
   * while its page loads the address is not the page on screen's. A replace
   * keeps the entry's key (the navigation API key; its id changes), so the
   * runtime's own replaces and the application's replaceState leave it
   * equal.
   */
  let shownKey = navigation.currentEntry?.key;
  /**
   * reachedKey is the key of the entry the last back or forward shown in
   * place reached, until another entry is current. A push that commits
   * before its page is shown (without precommit handlers) is not one: a
   * link to its address is the same entry, as under the History driver,
   * which writes it at the swap. A replace keeps its entry's key: one that
   * commits during a pending back or forward leaves the entry reached.
   */
  let reachedKey = null;
  /**
   * reachedUnshown reports whether the current entry is one a back or
   * forward reached whose page is not on screen yet.
   */
  const reachedUnshown = () => {
    const key = navigation.currentEntry?.key;
    return key === reachedKey && key !== shownKey;
  };
  // Snapshots (add-snapshots): the entry on screen, the runtime's or none.
  const snapshotKey = () => (ownEntries.has(navigation.currentEntry?.key) ? navigation.currentEntry.key : null);
  pages.active.then(() => pages.snapshots.started(snapshotKey(), location.href));
  navigation.addEventListener("currententrychange", () => {
    if (navigation.currentEntry?.key !== reachedKey) reachedKey = null;
    if (navigation.transition !== null) return;
    const key = navigation.currentEntry?.key;
    // Another entry of the page on screen, a fragment's or the
    // application's: a move under way was for the one before.
    if (key !== shownKey) pages.urlState.leaveMove();
    shownKey = key;
    remember(ownEntries.has(key) ? ownEntries : appEntries, key, shownPage());
    pages.snapshots.shown(snapshotKey(), location.href);
  });

  /**
   * traversal says what a back or forward to destination is: "own" for an
   * entry of the page on screen, the browser's; "page" for an entry of
   * another page the runtime shows in place; "document" for any other entry
   * (made by the application on another page, or unknown), which loads as a
   * document so that the address and the page do not part. While the page
   * on screen shows a flash (navigatePage.js shownFlashed) no entry is its
   * own: each is shown in place as another page's, fetched.
   */
  const traversal = (destination) => {
    const url = new URL(destination.url);
    const owner = ownerOf(destination.key);
    if (owner?.page === shownUrl && !pages.flashed()) return "own";
    if (owner !== undefined && owner.page === pages.urlState.strip(url, owner.keys) && pages.traverses(url)) return "page";
    return "document";
  };
  /**
   * A precommit handler fetches before the address changes, so a failed
   * fetch (a redirect among them) can still turn into a normal load of the
   * same navigation. Safari has none yet.
   */
  const precommit = typeof window.NavigationPrecommitController === "function";

  // The link of the click that starts a navigation, with the click
  // itself: the navigate event's sourceElement may be a shadow host
  // (pageLink), and browsers before Chrome 135 have none. The navigate event
  // follows the click in the same task.
  let clicked = null;
  listen(document, "click", (event) => {
    const link = pages.linkAt(event);
    const handled = link !== null && pages.handles(event, link);
    // A waiting write of URL state goes to the entry it is for, before the
    // navigation starts, and before the click is recorded: its replaceState
    // is a navigation of its own, which would use up the click.
    if (handled) pages.urlState.flush();
    clicked = handled ? { link, event } : null;
    if (clicked === null) return;
    setTimeout(() => (clicked = null));
  });
  /**
   * ownHistory returns the history kind of the navigation the driver starts
   * for link itself, or null where the browser's own is right. A link with
   * data-templstack-replace: the browser's would add an entry, the driver's
   * replaces the current one. A link to the address of the entry a back or
   * forward reached while another entry's page is still on screen: the
   * browser's would replace that entry, the driver's adds one after it, as
   * the History driver does.
   */
  const ownHistory = (link) => {
    if (link.replace) return "replace";
    return link.href === location.href && reachedUnshown() ? "push" : null;
  };
  // It decides on the window, in the bubble phase, after the handlers of the
  // element and the document; a window listener registered after the runtime
  // that cancels the click comes too late. A click whose propagation the
  // page stops before is not heard here: its navigate event decides
  // (restarted).
  window.addEventListener("click", (event) => {
    if (clicked?.event !== event || event.defaultPrevented) return;
    const { link } = clicked;
    const history = ownHistory(link);
    if (history === null) return;
    event.preventDefault();
    start(link, history);
    clicked = null;
  });

  /**
   * start navigates to link's href with history ("push", "replace" or
   * "auto"), as a navigation of that link. A failure is the navigation's
   * own: it falls back to a document load.
   */
  const start = (link, history) => {
    pages.urlState.flush();
    settled(navigation.navigate(link.href, { history, info: { [ownInfo]: link } }));
  };

  // A GET form to a page is followed in place as a link is: the driver
  // starts the navigation, a push, or a replace for the URL of the current
  // entry (unless a back or forward reached it and its page is not shown
  // yet) or with data-templstack-replace, and the form carries the pending
  // mark. On the window, as the replacing links.
  window.addEventListener("submit", (event) => {
    const form = submittedForm(event, document, location, pages.follows);
    if (form === null) return;
    event.preventDefault();
    const same = form.href === location.href && !reachedUnshown();
    start(form, form.replace || same ? "replace" : "push");
  });

  /**
   * pageLink returns the link a navigate event comes from, as linkOf gives
   * it with the event's destination as href, when that link is followed in
   * place, or null.
   */
  const pageLink = (event) => {
    const source = "sourceElement" in event;
    const href = event.destination.url;
    // A click that a later listener cancelled started no navigation.
    const click = clicked !== null && !clicked.event.defaultPrevented && clicked.link.href === href ? clicked.link : null;
    // A navigation with no element as source, or none the browser names and
    // not to the click's address, is not the click's (a script, a
    // replaceState of the application's click listener): the browser keeps
    // it, and the click's record stays for the navigation the click starts.
    if (source ? event.sourceElement === null : click === null) return null;
    clicked = null;
    // The link of the click, from its composed path: the source of a link in
    // a shadow tree may be its host (whatwg/html#13384). Else the source's,
    // the same rule as for clicks: the browser has already left out
    // modifier keys and other buttons. The destination is the browser's: a
    // light-DOM link around the host of a closed shadow tree whose link was
    // clicked lends its attributes, never its href.
    const found = click ?? pages.linkOf(event.sourceElement);
    if (found === null) return null;
    const link = { ...found, href };
    return pages.follows(link) ? link : null;
  };

  // Every navigate event counts that neither the page nor the driver
  // cancelled, or cancelled too late (a listener after the runtime's), the
  // ones left to the browser too: an aborted navigation tells by the count
  // whether a newer one took its place.
  let navigations = 0;
  /** cancel cancels event, which then takes no one's place. */
  const cancel = (event) => {
    event.preventDefault();
    navigations--;
  };

  /**
   * restarted cancels event, the browser's own navigation to link, and starts
   * the driver's in its place where the browser's has the wrong history kind
   * (ownHistory), and reports whether it did. The driver's has its own
   * navigate event, which asks the leave guard.
   */
  const restarted = (event, link) => {
    const history = ownHistory(link);
    if (history === null || history === event.navigationType) return false;
    cancel(event); // before the driver's own, which counts
    start(link, history);
    return true;
  };

  /**
   * fetchedTraversal reports whether event is a back or forward from a page
   * that shows a flash: also one to another fragment of its address is
   * fetched (traversal).
   */
  const fetchedTraversal = (event) => event.navigationType === "traverse" && pages.flashed();

  /**
   * intercepted returns null for a navigation left to the browser or
   * started again as the driver's own (restarted), or
   * { link, noscroll } for one the driver shows in place, with the element
   * it follows (null for a traversal or go) and whether the destination
   * keeps the scroll position (data-templstack-noscroll).
   */
  const intercepted = (event) => {
    if (!event.canIntercept || (event.hashChange && !fetchedTraversal(event)) || event.downloadRequest !== null || event.formData !== null) return null;
    // A traversal to an entry of another page the runtime showed: its own
    // entries, and fragment entries the browser made on such a page. Only
    // with a build and a list at all.
    if (event.navigationType === "traverse") return pages.isActive() && traversal(event.destination) === "page" ? { link: null, noscroll: false } : null;
    // A link to the shown URL arrives as replace, as in a normal load.
    if (event.navigationType !== "push" && event.navigationType !== "replace") return null;
    if (event.info === goInfo || event.info === redirectInfo) return { link: null, noscroll: false };
    const own = event.info?.[ownInfo];
    const link = own ?? pageLink(event);
    if (link === null || (own === undefined && restarted(event, link))) return null;
    return { link: link.element, noscroll: link.noscroll };
  };

  // backIfAny steps this frame's own history, where canGoBack looked;
  // history.back steps the joint history of every frame.
  const backIfAny = () => {
    if (navigation.canGoBack !== true) return false;
    settled(navigation.back());
    return true;
  };
  // ui.Go, ui.Replace and the redirects of procedures and shards
  // (navigatePage.js serve) reach a page of the list through a navigation
  // the driver intercepts. A failure is the navigation's own: it falls
  // back to a document load.
  pages.serve((url, replace, redirect) => settled(navigation.navigate(url.href, { history: replace ? "replace" : "push", info: redirect ? redirectInfo : goInfo })), backIfAny);

  // URL state writes the address of the entry on screen (add-url-state):
  // a replace the driver does not intercept. A render key written makes
  // the page on screen the written address's, which the entry's record
  // takes when the entry changes (currententrychange), so it is named
  // before; a write the browser refuses leaves it as it was.
  pages.urlState.writer((url) => {
    const was = shownUrl;
    shownUrl = pages.urlState.pageOf(url);
    try {
      history.replaceState(history.state, "", url.href);
    } catch (error) {
      shownUrl = was;
      throw error;
    }
  }, (url) => {
    shownUrl = pages.urlState.pageOf(url);
    const { key } = navigation.currentEntry;
    remember(ownEntries.has(key) ? ownEntries : appEntries, key, shownPage());
  });

  /**
   * typedFirst makes the focused field's waiting write before a back or
   * forward (navigatePage.js typedFirst): its promise settles once the
   * effects it caused ran and the URL-state write they caused was dropped.
   */
  const typedFirst = () => {
    const typed = Promise.withResolvers();
    pages.typedFirst(typed.resolve);
    return typed.promise;
  };

  navigation.addEventListener("navigate", (event) => {
    // Cancelled by a navigate listener of the page: nothing is begun, and it
    // does not count, since it takes no aborted navigation's place.
    if (event.defaultPrevented) return;
    const number = ++navigations;
    // Back or forward to another document: the browser's, once the focused
    // field's waiting write was made; its effects run before the page goes.
    if (event.navigationType === "traverse" && !event.canIntercept && pages.isActive()) {
      typedFirst();
      return;
    }
    const leaves = event.navigationType === "traverse" && event.canIntercept && (!event.hashChange || fetchedTraversal(event)) && pages.isActive();
    // A waiting write of URL state is for the entry being left: dropped once
    // a traversal goes ahead, not when the visitor keeps the page.
    const dropWrite = () => event.navigationType === "traverse" && pages.urlState.drop();
    const destination = new URL(event.destination.url);
    // Back or forward to another entry of the page on screen, with or without
    // a fragment: the signals are set from its URL, nothing is fetched, the
    // browser restores the entry's position.
    if (leaves && traversal(event.destination) === "own" && pages.urlState.keys().length > 0) {
      dropWrite();
      const typed = typedFirst();
      event.intercept({
        handler: async () => {
          await typed;
          if (event.signal.aborted) return; // a newer navigation took over
          shownKey = navigation.currentEntry?.key;
          pages.urlState.apply(destination);
          pages.snapshots.shown(snapshotKey(), destination);
        },
      });
      return;
    }
    /**
     * A guard asks where the browser lets the navigation be cancelled; go
     * asked before it started its navigation.
     */
    const asks = event.cancelable && event.info !== goInfo && event.info !== redirectInfo;
    if (leaves && traversal(event.destination) === "document") {
      if (asks && !pages.mayGo(destination, false, "document")) {
        cancel(event);
        return;
      }
      dropWrite();
      const typed = typedFirst();
      // The address goes there; the document follows.
      // Manual scroll and focus: the old page must not jump to the entry's
      // stored position or lose focus before the reload paints.
      event.intercept({
        scroll: "manual",
        focusReset: "manual",
        handler: async () => {
          await typed;
          if (event.signal.aborted) return;
          pages.loadDocument(null, false, event.destination.key);
        },
      });
      return;
    }
    const taken = intercepted(event);
    if (taken === null) return;
    // A link, a form or a go that changes only URL state: the signals are
    // set, the position kept, nothing fetched, no pending mark, no question.
    // A redirect answers a mutation: its destination is always fetched.
    if (event.navigationType !== "traverse" && event.info !== redirectInfo && pages.urlState.stateOnly(destination)) {
      event.intercept({
        scroll: "manual",
        focusReset: "manual",
        handler: async () => {
          shownKey = navigation.currentEntry?.key;
          remember(ownEntries, shownKey, shownPage());
          pages.snapshots.shown(snapshotKey(), destination);
          pages.urlState.apply(destination);
          pages.announce(destination, "none");
        },
      });
      return;
    }
    // Back and forward ask every guard now, the layouts' too: their answer
    // cannot wait for the destination (navigatePage.js mayGo).
    if (asks && !pages.mayGo(destination, false, event.navigationType === "traverse" ? "traverse" : "inPlace")) {
      cancel(event);
      return;
    }
    dropWrite();
    pages.begin(taken.link, destination, { traversal: event.navigationType === "traverse" });
    if (event.navigationType === "traverse") reachedKey = event.destination.key;
    /**
     * afterAbort runs then once the task that aborted this navigation is
     * over. A newer navigation aborts it in the task of its own navigate
     * event, before dispatching it: the abort's microtasks, and the
     * rejection of its fetch, may run before that event or during it, while
     * no transition is under way and the address is still this navigation's
     * (Chrome). Stop aborts it the same way, with no newer event. Only once
     * that task is over is it known which it was.
     */
    const afterAbort = (then) => setTimeout(then, 0);
    /**
     * stopped ends the marks of a navigation that was aborted, unless a
     * newer one in place took them over.
     */
    const stopped = () => afterAbort(() => navigation.transition === null && pages.end());
    // A Stop ends the marks at once, also while a prefetched page, which
    // does not watch this signal, is still on its way.
    event.signal.addEventListener("abort", stopped, { once: true });
    const from = location.href; // the address before this navigation
    /**
     * The view transition's type: back for a traversal to an earlier entry,
     * read before the entry changes (add-view-transitions).
     */
    const type = event.navigationType === "traverse" && event.destination.index < (navigation.currentEntry?.index ?? -1) ? "back" : "forward";
    let prepared = null;
    // A redirect answer leaves the entry at the address asked for until the
    // navigation is done; then the entry gets the redirect's, as an HTTP
    // redirect would have given it. With a precommit handler the browser
    // takes the redirect's address before it commits.
    let redirected = false;
    const settleAddress = (address) => {
      if (!redirected) return;
      redirected = false;
      const transition = navigation.transition;
      const fix = () => {
        history.replaceState(history.state, "", address.href);
        addressForms(document, address); // a layout's block may have written the address before
      };
      if (transition) transition.finished.then(fix, () => {});
      else fix();
    };
    /**
     * abandoned runs when the navigation was aborted before its page was
     * shown. A newer navigation, shown in place or not, decides what is
     * shown: a reload would replace a document load the browser has started.
     * Without one (the visitor pressed Stop) the address may already show a
     * page that is not on screen: then that page is loaded. An entry of the
     * page on screen (the application's own) needs nothing, unless that page
     * shows a flash: every traversal from it is fetched, also one to another
     * state of the page, which the screen does not show.
     */
    const abandoned = () => {
      stopped();
      afterAbort(() => navigations === number && (ownerOf(navigation.currentEntry?.key)?.page !== shownUrl || pages.flashed()) && pages.loadDocument(null));
    };
    const options = {
      /**
       * The browser scrolls (to the top, to the fragment, or back to where a
       * traversed entry was) when the runtime calls scroll() after the swap.
       */
      scroll: "manual",
      async handler() {
        try {
          prepared ??= await pages.prepare(destination, event.signal);
        } catch (error) {
          if (event.signal.aborted) {
            abandoned();
            throw error;
          }
          if (event.navigationType === "traverse") {
            if (!error.refused) console.warn("templstack: loading the page instead", error);
            // The entry is the page's own: loading it is the normal load.
            pages.loadDocument(null, false, navigation.currentEntry?.key ?? null);
            return;
          }
          // Without a precommit handler the address shows the destination
          // already. It goes back first: for a download the document stays, and the
          // address must not claim otherwise; a refused redirect
          // destination stays on the page.
          history.replaceState(history.state, "", from);
          pages.end();
          if (error.refused) {
            // A committed push cannot be undone: once the navigation is
            // done, going back leaves the visitor on the entry they were on,
            // as the History driver does. The refused entry stays forward,
            // with the same address.
            const pushed = navigation.currentEntry?.key;
            const back = () => navigation.currentEntry?.key === pushed && settled(navigation.back());
            if (event.navigationType === "push") navigation.transition?.finished.then(back, () => {});
            return;
          }
          console.warn("templstack: loading the page instead", error);
          pages.loadDocument(error.target ?? destination, event.navigationType === "replace");
          return;
        }
        redirected ||= prepared.redirected;
        // The swap and the scroll run inside a view transition when the page
        // opted in, unless the browser animated the traversal itself; the
        // navigation is done when they ran.
        /**
         * The entry this navigation committed: a navigation the new page
         * starts while it binds may commit another before after() runs.
         */
        const entry = navigation.currentEntry?.key;
        // The entry's page is on screen from the start of the swap, before
        // the new page binds: also when binding it fails.
        const enter = () => (shownKey = entry);
        const around = { type, decidedBy: taken.link, skip: event.hasUAVisualTransition === true, superseded: () => event.signal.aborted, enter };
        let replaced = "body";
        const swapped = pages.show(prepared, around, (swap) => {
          replaced = swap;
          // The page on screen is named where the swap ran, so a navigation
          // aborted during it (started while the page binds) still leaves
          // it named; then a page shown by back or forward gets its snapshot
          // back, inside the transition's update, before the scroll.
          shownUrl = pages.urlState.pageOf(prepared.address);
          appEntries.delete(entry);
          remember(ownEntries, entry, shownPage());
          pages.snapshots.shown(entry, prepared.address, event.navigationType === "traverse");
          // The region's scrollers first, as the window: a fragment's
          // target is then scrolled into view inside them.
          if (!taken.noscroll) pages.scrollRegion(swap, entry, event.navigationType === "traverse");
          try {
            if (!taken.noscroll) event.scroll();
          } catch {
            // Already scrolled, or the navigation was cancelled meanwhile.
          }
        });
        if (swapped) {
          await swapped;
          // Aborted while the browser captured the old page (Stop, a
          // fragment link, a script's navigation): the update changed
          // nothing.
          if (event.signal.aborted) return abandoned();
        }
        // The rest waits until the navigation is done: Chrome finishes its
        // scroll handling only then, and a page that reacts to the event
        // must not have its own scrolling undone.
        const { address } = prepared;
        settleAddress(address);
        // The layouts' focus a page swap kept comes back after the browser's
        // focus reset, which runs before the transition is finished.
        const done = () => {
          pages.refocus();
          pages.announce(address, replaced);
        };
        const transition = navigation.transition;
        if (transition) transition.finished.then(done, () => {});
        else done();
      },
    };
    // A traversal takes no precommit handler, also where the browser makes
    // it cancelable: its controller cannot redirect it, so a redirect met on
    // the way would fail the navigation. The handler shows the destination,
    // and the entry gets its address once the traversal is done.
    if (precommit && event.cancelable && event.navigationType !== "traverse") {
      options.precommitHandler = async (controller) => {
        try {
          prepared = await pages.prepare(destination, event.signal);
        } catch (error) {
          if (event.signal.aborted) stopped();
          else pages.end();
          // Stopped or refused before it committed: the page stays, unless
          // a back or forward this one aborted had moved the address.
          if (event.signal.aborted || error.refused) {
            afterAbort(() => navigations === number && reachedUnshown() && pages.loadDocument(null));
            throw error;
          }
          console.warn("templstack: loading the page instead", error);
          // A new navigation from a script, which is not intercepted, ends
          // this one and loads the document.
          pages.loadDocument(error.target ?? destination, event.navigationType === "replace");
          throw Object.assign(error, { loadsAsDocument: true });
        }
        // The browser commits the destination of a redirect answer.
        if (prepared.redirected && typeof controller?.redirect === "function") {
          controller.redirect(prepared.address.href);
          prepared = { ...prepared, redirected: false };
        }
      };
    }
    event.intercept(options);
  });
};
