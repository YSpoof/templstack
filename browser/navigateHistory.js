// The History driver: in-place navigation through pushState, replaceState
// and popstate, for browsers without the Navigation API. Clicks on links to
// pages of the application and GET forms to them are taken over, the
// runtime keeps one key per history entry and the scroll position of each.

import { get } from "./dom.js";
import { createPages, remember } from "./navigatePage.js";
import { submittedForm } from "./getForm.js";

/**
 * installHistory follows links to pages in place in document. startPage
 * binds the new page after a navigation, patterns is a promise of the page
 * list and options are the view navigation's, all as createPages takes them
 * (navigatePage.js).
 */
export const installHistory = (document, startPage, patterns, options) => {
  const window = get(document, "defaultView");
  const { history, location } = window;
  const pages = createPages(document, startPage, "history", patterns, options);
  let controller = null; // of the navigation in progress

  // The runtime's own entries carry its mark, the member templstack ({ key,
  // scroll }), in their state, written through the original methods. An
  // application must not use that member. The runtime merges its mark into
  // a plain object, keeps the application's members through its later
  // writes, and does not write into any other state (a string, a number, an
  // array): such an entry is the application's. A navigation that replaces
  // the current entry writes the mark alone, the entry's state gone, as a
  // load does: data-templstack-replace and ui.Replace, and a link or GET
  // form to the current entry's address, whether the entry is the runtime's
  // or the application's. The application's entries do not carry the
  // mark; those it makes while a page is on screen are noted here, by URL,
  // with that page, so that a back or forward to one of them while the page
  // is on screen again is left to it, as the Navigation API driver does. The
  // notes are bounded as the other driver's (maxAppEntries). They live in
  // memory only: after a document load everything is fresh anyway.
  // markOf returns the mark in state, or undefined when state carries none
  // the runtime could have written: key a non-empty string and scroll, when
  // present, two finite numbers. Another script or an older build may have
  // left anything there.
  const markOf = (state) => {
    const mark = state?.templstack;
    if (mark === null || typeof mark !== "object") return undefined;
    if (typeof mark.key !== "string" || mark.key === "") return undefined;
    const { scroll } = mark;
    if (scroll !== undefined && !(Array.isArray(scroll) && scroll.length === 2 && scroll.every(Number.isFinite))) return undefined;
    return mark;
  };
  const pushState = history.pushState;
  const replaceState = history.replaceState;
  const push = (state, url) => pushState.call(history, state, "", url);
  const replace = (state, url) => replaceState.call(history, state, "", url);
  // URL state writes the address of the entry on screen as it is, mark
  // included (add-url-state). A render key written makes the page on
  // screen the written address's; a write the browser refuses leaves it as
  // it was.
  pages.urlState.writer((url) => {
    const pushed = pushedOf(location.href);
    const was = shownUrl;
    shownUrl = pages.urlState.pageOf(url);
    try {
      replace(history.state, url.href);
    } catch (error) {
      shownUrl = was;
      throw error;
    }
    if (markOf(history.state) === undefined) note(url.href, pushed); // the application's entry keeps its note
  }, (url) => (shownUrl = pages.urlState.pageOf(url)));
  /**
   * marked returns state with the mark merged in, or null when the mark
   * cannot be added without destroying it.
   */
  const marked = (state, mark) => {
    if (state === null || state === undefined) return { templstack: mark };
    const plain = typeof state === "object" && (Object.getPrototypeOf(state) === Object.prototype || Object.getPrototypeOf(state) === null);
    return plain ? { ...state, templstack: mark } : null;
  };
  /**
   * indexOf returns the index of a mark, its entry's place in the order of
   * the runtime's entries (a push adds one, a replace keeps it), or
   * undefined for a mark without a valid one (an older build's): a
   * traversal to it counts as forward.
   */
  const indexOf = (mark) => (Number.isSafeInteger(mark?.index) && mark.index >= 0 ? mark.index : undefined);
  /**
   * remark writes mark into the current entry's state, keeping the rest, and
   * reports whether it could. The write fails when the application's state
   * is near the browser's size limit: then the entry stays as it was.
   */
  const remark = (mark, url) => {
    /**
     * An entry keeps its index (add-view-transitions) when the mark is
     * written anew without one.
     */
    const index = mark.index ?? indexOf(markOf(history.state)) ?? shownIndex;
    const state = marked(history.state, index === undefined ? mark : { ...mark, index });
    if (state === null) return false;
    try {
      replace(state, url);
      return true;
    } catch {
      return false;
    }
  };
  // Notes are kept by URL without the fragment: an entry the browser makes
  // for a fragment link on an application entry belongs to it as well.
  // Each note holds the page and its URL-state keys (add-url-state): the
  // entry's URL is compared without them, whatever page is on screen then.
  // pushed tells an entry the application pushed, which sits after the
  // runtime's entry of the page, from one it made of an entry in place
  // (replaceState), which sits where that entry was. Entries of one address
  // share its note, so it stays not pushed once one of the page's entries
  // there was not: an index too low only makes ui.BackOr show its
  // destination, one too high on the first entry makes it leave the site.
  const notes = new Map(); // entry URL without fragment -> { page, keys, pushed }
  const entryOf = (href) => pages.urlState.entry(new URL(href));
  const note = (href, pushed) => {
    const was = notes.get(entryOf(href));
    remember(notes, entryOf(href), { page: shownUrl, keys: pages.urlState.keys(), pushed: pushed && (was?.page !== shownUrl || was.pushed) });
  };
  const noted = (href) => notes.get(entryOf(href))?.page === shownUrl;
  const pushedOf = (href) => noted(href) && notes.get(entryOf(href)).pushed;
  /**
   * place is the current entry's index, which a replace keeps: one the
   * application pushed sits after the runtime's entry of the page.
   */
  const place = () => (markOf(history.state) === undefined && pushedOf(location.href) ? shownIndex + 1 : shownIndex);
  /**
   * enterEntry writes the runtime's entry key at href, the mark alone, in
   * place of the current entry (replacing) or as a new one, and returns its
   * order (add-view-transitions): the same on a replace, one more on a push.
   */
  const enterEntry = (key, href, replacing) => {
    const index = replacing ? place() : shownIndex + 1;
    (replacing ? replace : push)({ templstack: { key, index } }, href);
    return index;
  };
  /**
   * appEntry notes the current entry as the application's, and the one whose
   * position the runtime keeps now. pushed: the application pushed it.
   */
  const appEntry = (pushed = false) => {
    note(location.href, pushed);
    currentKey = appKey(location.href);
    pages.snapshots.shown(null); // the application's entry keeps no snapshot
  };
  history.pushState = function (...args) {
    keep(currentKey, here()); // the entry left
    pushState.apply(this, args);
    pages.urlState.leaveMove(); // it was for that entry, as under the Navigation API
    appEntry(true);
  };
  // The application replacing the state of the runtime's entry of the page
  // on screen keeps the entry the runtime's: the mark is merged into its
  // state. Any other replacement makes the entry the application's, also
  // one that clears the state (null or undefined): the application must see
  // the state it wrote, so the mark is not written; the entry is then the
  // application's entry of the page on screen. A relative URL resolves
  // against the document's base, as the browser resolves it.
  history.replaceState = function (state, ...rest) {
    const mark = markOf(history.state);
    const pushed = mark === undefined && pushedOf(location.href); // the entry stays where it is
    const [, url] = rest;
    const cleared = state === null || state === undefined;
    let samePage = false;
    try {
      samePage = url === undefined || url === null || pages.urlState.pageOf(new URL(url, get(document, "baseURI"))) === pages.urlState.pageOf(location);
    } catch {
      // Not a URL: the call below fails as it would without the runtime.
    }
    const kept = mark?.key === shownKey && samePage && !cleared ? marked(state, mark) : null;
    replaceState.call(this, kept ?? state, ...rest);
    if (kept === null && !(mark === undefined && !active && samePage && !cleared)) appEntry(pushed);
  };

  // Every history entry carries a key in its state. shownKey and shownUrl
  // name the entry whose page is on screen; during a pending back or forward
  // the address already shows another entry. currentKey names the entry
  // whose content is on screen: shownKey, or an application entry of the
  // same page (appKey). Scroll positions are written for it only, and kept by
  // key here, since an entry can only be written while it is the current
  // one, and in the entry's state for reloads and returns from another
  // document.
  // Bounded as the notes (maxAppEntries), the oldest dropped: an entry
  // without a kept position is shown at the top, or at its fragment. Two
  // application entries with the same URL share one position.
  const positions = new Map();
  const keep = (key, position) => remember(positions, key, position);
  // Never empty: an empty key reads as none. Math.random() may return 0,
  // whose digits after "0." are none.
  const newKey = () => Math.random().toString(36).slice(2) || "0";
  const here = () => [window.scrollX, window.scrollY];
  let shownKey = markOf(history.state)?.key ?? newKey();
  let shownIndex = indexOf(markOf(history.state)) ?? 0;
  let currentKey = shownKey;
  const appKey = (href) => `app ${href}`;
  const isAppKey = (key) => key.startsWith("app ");
  let shownUrl = pages.urlState.pageOf(location);
  const restored = markOf(history.state)?.scroll;

  /**
   * save records the shown entry's position, and writes it into the entry
   * only while that entry is the current one.
   */
  const save = () => {
    keep(currentKey, here());
    if (markOf(history.state)?.key === shownKey) remark({ key: shownKey, scroll: here() });
  };

  // Once the runtime navigates in place at all, it restores positions
  // itself: the browser would scroll the old body before the new one is in
  // place. Until then the browser's setting stays. Manual restoration holds
  // for the entries made after it too, the application's included: on those
  // the runtime restores nothing, and the browser does not either.
  let active = false;
  pages.active.then(() => {
    active = true;
    history.scrollRestoration = "manual";
    // The entry of the page on screen becomes the runtime's, unless the
    // application keeps a state there the mark cannot join.
    if (currentKey !== shownKey || !remark({ key: shownKey, scroll: restored })) appEntry();
    // Snapshots: the entry of the document's own page, the runtime's or none.
    pages.snapshots.started(currentKey === shownKey ? shownKey : null, location.href);
    // A reload or a return from another document lands here; with manual
    // restoration the browser no longer brings the position back.
    if (restored) window.scrollTo(...restored);
    window.addEventListener("pagehide", save);
    // Reads the live position, so a late event still records the right one.
    window.addEventListener("scroll", () => keep(currentKey, here()), { passive: true });
  });

  // navigate shows url in place. Without key it is a new navigation, which
  // adds a history entry, or with replacing replaces the current one; with
  // key it shows the entry back or forward went to, at position. A redirect
  // answer on the way uses the same entry, which then holds the
  // destination, also on back or forward. link is the element followed, if
  // any, which carries the pending mark meanwhile.
  // stateNavigate shows a change of URL state only (add-url-state): a new
  // entry, or the current one replaced, the signals set from url, the
  // scroll position kept, nothing fetched and no pending mark.
  const stateNavigate = (url, replacing) => {
    // A navigation by a link or go still under way is left, as the
    // Navigation API aborts it: its page, answered later, is not shown.
    // (During a pending back or forward the address is another entry's.)
    if (controller !== null && pages.urlState.pageOf(location) === shownUrl) {
      controller.abort();
      pages.end();
    }
    save();
    const key = newKey();
    const index = enterEntry(key, url.href, replacing);
    shownKey = key;
    currentKey = key;
    shownIndex = index;
    pages.snapshots.shown(key, url);
    pages.urlState.apply(url);
    pages.announce(url, "none");
  };

  /**
   * leave starts a navigation in place to url, or the change of URL state
   * alone, after a waiting write of URL state was made.
   */
  const leave = (url, position, replacing, link) => {
    pages.urlState.flush();
    if (pages.urlState.stateOnly(url)) stateNavigate(url, replacing);
    else return navigate(url, null, position, replacing, link);
  };

  // skip is true when the browser animated the traversal itself. It resolves
  // to whether its own page was shown.
  const navigate = async (url, key = null, position = undefined, replacing = false, link = null, index = undefined, skip = false) => {
    const traversal = key !== null;
    controller?.abort();
    const own = (controller = new AbortController());
    pages.begin(link, url, { traversal });
    // Once the address shows url, a fallback load must not add a second
    // history entry for it.
    let entered = key !== null;
    try {
      const prepared = await pages.prepare(url, own.signal);
      const { address } = prepared;
      // The entry is written at the start of the swap: before the new body
      // goes in, so relative URLs in it resolve against the destination, and
      // not before, so a navigation superseded meanwhile (inside a view
      // transition, a frame or more) leaves the history as it was.
      const enter = () => {
        if (key === null) {
          save();
          key = newKey();
          // A link or form to the address on screen, as written, is the same
          // entry, as in a normal load and under the Navigation API: an entry
          // is its address's text, so one whose pairs, URL-state keys or
          // fragment differ is another. The address the link asked for
          // decides, not a redirect's (as for an HTTP redirect), and only
          // while that entry is the page on screen's: the runtime's entry of
          // it, or an entry the application made on it (noted), whose state
          // carries no mark. During a pending back the current entry is
          // another page's: a link to its address pushes, as under the
          // Navigation API, whose driver pushes a link to the address of the
          // entry a back or forward reached before its page is shown. As a
          // load, the
          // replacement drops the state the entry had. ui.Go and a
          // mutation's redirect push one (docs/redirects.md), as under the
          // Navigation API. A replaced entry keeps its place.
          const mark = markOf(history.state);
          const onScreen = mark === undefined ? noted(location.href) : mark.key === shownKey;
          const sameEntry = link !== null && onScreen && url.href === location.href;
          index = enterEntry(key, address.href, replacing || sameEntry);
          entered = true;
        } else if (prepared.redirected) {
          remark({ key }, address.href);
        }
      };
      // The page is shown scrolled to position, inside a view transition
      // (add-view-transitions) when the page opted in, of type back when the
      // entry is earlier than the shown one, decided by link (the element
      // followed, else html). A navigation superseded by then changes
      // nothing.
      const type = index !== undefined && index < shownIndex ? "back" : "forward";
      let replaced = null; // what the swap replaced, once it ran
      const swapped = pages.show(prepared, { type, decidedBy: link, skip, superseded: () => own.signal.aborted, enter }, (swap) => {
        replaced = swap;
        shownKey = key;
        currentKey = key;
        shownIndex = index ?? shownIndex;
        shownUrl = pages.urlState.pageOf(address);
        // Snapshots: the entry named, its values back on a traversal, inside
        // the transition's update so the new state is captured with them.
        pages.snapshots.shown(isAppKey(key) ? null : key, address, traversal);
        // The region's scrollers as the window: kept when position is the
        // current one (data-templstack-noscroll).
        if (traversal || !position) pages.scrollRegion(swap, key, traversal);
        if (position) window.scrollTo(...position);
        else if (!pages.scrollToFragment(address)) window.scrollTo(0, 0);
      });
      if (swapped) {
        await swapped;
        if (own.signal.aborted) return replaced !== null;
      }
      pages.announce(address, replaced);
      return true;
    } catch (error) {
      // A newer navigation took over; it decides what is shown.
      if (own.signal.aborted) return false;
      own.abort(); // what is still preparing (a limit passed) stops
      pages.end();
      if (error.refused) {
        // Already reported. A back or forward has moved the address: the
        // entry's page is loaded so that the address and the page agree.
        if (key !== null) pages.loadDocument(null, false, key);
        return false;
      }
      console.warn("templstack: loading the page instead", error);
      pages.loadDocument(error.target ?? url, entered || replacing, traversal ? key : null);
      return false;
    } finally {
      if (controller === own) controller = null;
    }
  };

  // An entry the runtime made in place has an index above the one it came
  // from; one before it may be another document's, which the runtime cannot
  // see. On an entry of the application (its key starts with "app ") the
  // index is the last runtime entry's, not its own: what is before it is
  // unknown, so the destination is shown.
  const backIfAny = () => {
    if (isAppKey(currentKey) || shownIndex === 0) return false;
    history.back();
    return true;
  };
  // ui.Go, ui.Replace and the redirects of procedures, shards and forms
  // (navigatePage.js serve) show a page of the list in place; a redirect
  // always fetches its destination.
  pages.serve((url, replacing, redirect) => (redirect ? navigate(url, null, undefined, replacing) : leave(url, undefined, replacing, null)), backIfAny);

  /**
   * follow takes over event, a click or a submission, and navigates to link,
   * a link or a GET form as linkOf and submittedForm give them.
   */
  const follow = (event, link) => {
    event.preventDefault();
    pages.urlState.flush(); // as in go
    const url = new URL(link.href);
    // A leave guard asks first; kept, the page stays as it is.
    if (!pages.mayGo(url)) return;
    // data-templstack-noscroll: the destination is shown where the page is
    // scrolled now; data-templstack-replace: it takes the current entry.
    leave(url, link.noscroll ? here() : undefined, link.replace, link.element);
  };

  // On the window, in the bubble phase, a link's click and a GET form's
  // submission alike: after the handlers of the element and the document; a
  // window listener registered after the runtime that cancels the event comes
  // too late.
  window.addEventListener("click", (event) => {
    const link = pages.linkAt(event);
    if (link !== null && pages.handles(event, link)) follow(event, link);
  });

  // A GET form to a page is followed in place as a link is, with the form
  // carrying the pending mark.
  window.addEventListener("submit", (event) => {
    const form = submittedForm(event, document, location, pages.follows);
    if (form !== null) follow(event, form);
  });

  // Without a build or a list at all: the browser's, untouched. Else the
  // focused field's waiting write is made first, for the state left
  // (typedFirst), then the entry reached is shown.
  window.addEventListener("popstate", (event) => pages.isActive() && pages.typedFirst(() => popped(event)));

  /**
   * popped shows the entry back or forward reached.
   */
  const popped = (event) => {
    // Whatever was loading is for an entry that is no longer current; so is
    // a waiting write of URL state.
    controller?.abort();
    pages.urlState.drop();
    keep(currentKey, here()); // the entry left
    const url = new URL(location.href);
    const page = pages.urlState.pageOf(url);
    let key = markOf(event.state)?.key;
    // While the page on screen shows a flash (navigatePage.js shownFlashed)
    // no entry is its own: each is shown in place as another page's.
    const own = page === shownUrl && !pages.flashed();
    if (!key) {
      // The application's own entry of the page on screen: its business,
      // but it gets back the position it had.
      if (noted(location.href) && !pages.flashed()) {
        pages.end();
        pages.urlState.apply(url);
        currentKey = appKey(location.href);
        pages.snapshots.shown(null);
        const position = positions.get(currentKey);
        if (position) window.scrollTo(...position);
        else if (url.hash) pages.scrollToFragment(url);
        return;
      }
      // Any other entry without the mark that leads to another page (made by
      // the application on another page, or unknown) is not one the runtime
      // can show: the address and the page must not part.
      //
      // A limit of this driver: an entry the application pushed through a
      // reference to pushState taken before the runtime loaded (or through
      // History.prototype) was never noted, and cannot be told apart from an
      // entry of another page, so going back or forward to it loads the
      // document. The Navigation API driver sees every entry and has no
      // such limit.
      if (page !== shownUrl) {
        // An entry the application took over on its own page (its state
        // cleared or one the mark cannot join) is that page's entry, as the
        // Navigation API driver sees it: shown in place.
        const owner = notes.get(entryOf(url.href));
        if (owner !== undefined && owner.page === pages.urlState.strip(url, owner.keys) && pages.traverses(url)) {
          const entryKey = appKey(location.href);
          navigate(url, entryKey, positions.get(entryKey), false, null, undefined, event.hasUAVisualTransition === true);
          return;
        }
        pages.loadDocument(null);
        return;
      }
      // An entry made for a fragment of the page on screen (by the browser
      // for a fragment link, or by the application before the runtime
      // started): it is the current one now, so it can get a key of its own,
      // merged into the state it has. One whose state takes no mark is the
      // application's.
      key = newKey();
      if (!remark({ key })) {
        pages.end();
        appEntry();
        return;
      }
    }
    const position = positions.get(key) ?? markOf(event.state)?.scroll;
    if (own) {
      // Within the shown page, in its URL state or at another fragment. With
      // manual restoration the browser scrolls neither back nor to the
      // fragment, so the runtime does.
      pages.end();
      pages.urlState.apply(url);
      shownKey = key;
      currentKey = key;
      shownIndex = indexOf(markOf(event.state)) ?? shownIndex;
      pages.snapshots.shown(key, location.href);
      if (position) window.scrollTo(...position);
      else pages.scrollToFragment(url);
      return;
    }
    // One of the runtime's entries of another page.
    if (!pages.traverses(url)) {
      pages.loadDocument(null, false, key);
      return;
    }
    navigate(url, key, position, false, null, indexOf(markOf(event.state)), event.hasUAVisualTransition === true);
  };
};
