// The links and GET forms the Navigation API driver (navigateApi.js) follows:
// which link a navigate event comes from, and the navigations the driver
// starts itself where the browser's own has the wrong history kind.

import { get, listen } from "./dom.js";
import { submittedForm } from "./getForm.js";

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
export const settled = ({ committed, finished }) => {
  committed.catch(() => {});
  return finished.catch((error) => {
    if (error?.name === "AbortError" || error?.refused || error?.loadsAsDocument) return;
    console.error("templstack: navigation failed", error);
  });
};

/**
 * createStarts listens for the clicks and submissions of document that pages
 * (createPages) follows, and returns followedLink. reachedUnshown reports
 * whether the current entry's page is not on screen yet; cancel cancels a
 * navigate event.
 */
export const createStarts = (document, pages, reachedUnshown, cancel) => {
  const window = get(document, "defaultView");
  const { location, navigation } = window;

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
   * followedLink returns the link or GET form event, a push or a replace,
   * follows in place, as linkOf gives it, or null for a navigation left to
   * the browser or started again as the driver's own (restarted).
   */
  const followedLink = (event) => {
    const own = event.info?.[ownInfo];
    const link = own ?? pageLink(event);
    return link === null || (own === undefined && restarted(event, link)) ? null : link;
  };

  return followedLink;
};
