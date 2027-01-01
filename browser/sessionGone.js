// The "session gone" signal: a guard that knows the visitor's session is no
// more says so in a header of its answer (ui.SessionGone; stale.js
// sessionWord), on the live connection's answer or on any other to a request
// of the runtime. The html element then carries data-templstack-session="gone",
// for the page's styles, and the page fetches itself again when the guard
// asked for it: the guard's redirect leads to the login with the page's own
// address to return to. Nothing else says it: no 401, no refused connection,
// no news of another tab.
//
// The same header says "changed" when the session is another visitor's than
// the one the page was rendered for (visitor.js): the server's own word, on a
// refused act and on the answer to a read. It only marks the page, as
// data-templstack-session="changed": what to do with what was entered is for
// the visitor to say. Of the two words the last one counts.
//
// The refresh is for a session the server lost or expired. A tab nobody
// touched never navigates because another tab signed out: after news of one,
// answers only mark the page (sessionTold).

import { documentLoadPending } from "./documentLoad.js";
import { get, getAttribute, listen, removeAttribute, setAttribute, watch } from "./dom.js";
import { refreshPage } from "./expr.js";
import { guardMessage } from "./guard.js";
import { mayReload, ofLive, onSessionAnswer, sessionChanged, sessionWord, shown } from "./stale.js";
import { onVisitorAdopted, visitorBrought, visitorMixed, visitorOutdated } from "./visitor.js";

/**
 * refreshStop allows one refresh a minute in this tab, across its documents:
 * a refresh may end as a document load, whose page may be told the same.
 */
const refreshStop = { key: "templstack.sessionRefreshes", max: 1, noStorage: null, tooMany: () => null };

const due = new WeakSet(); // documents whose refresh waits until they are shown

/**
 * The documents another tab's news reached, or may be about to, as the server
 * ended their connection: until a page is shown, the live connection's answers
 * only mark those of liveMarks; until then or the visitor's next act on the
 * page, any other answer those of untouched.
 */
const liveMarks = new WeakSet();
const untouched = new WeakSet();
/**
 * renewing are the documents whose connection the server ended and that has
 * not opened again since: its answers only mark. A set of its own, as the open
 * that ends this hold must not end that of news (liveMarks).
 */
const renewing = new WeakSet();
/**
 * acts are the events of a visitor that acts on the page. Not change: input
 * comes before it, and a browser fires one, trusted, for an edited field that
 * an update removes.
 */
const acts = ["keydown", "pointerdown", "click", "input"];

/**
 * sessionTold says that another tab's news of a session change reached
 * document, as it is heard (sessionNews.js): what the page learns from now on
 * may follow from it, whatever asks. A refresh that waits is dropped.
 */
export const sessionTold = (document) => {
  due.delete(document);
  liveMarks.add(document);
  untouched.add(document);
};

/**
 * serverRenews says that the server ended document's live connection to have
 * it made again, which a sign-out in another tab does ahead of its news:
 * from this moment, before the new connection is answered or when it fails,
 * what the page's parts ask only marks, until the visitor acts, and so do the
 * live connection's answers, until it opens (serverRenewed).
 */
export const serverRenews = (document) => {
  untouched.add(document);
  renewing.add(document);
};

/**
 * serverRenewed says that document's live connection opened, no guard saying
 * that the session is gone: one lost later is for the tab to find again.
 */
export const serverRenewed = (document) => renewing.delete(document);

/**
 * clear takes the mark from document, and drops the refresh that waits; a page
 * with another visitor's content is marked "changed" instead. A navigation's
 * copy of the html element's attributes leaves the mark alone
 * (navigateSwap.js copiesAttribute).
 */
const clear = (document) => {
  due.delete(document);
  const root = get(document, "documentElement");
  if (root === null) return;
  if (visitorMixed(get(document, "defaultView"))) setAttribute(root, "data-templstack-session", "changed");
  else removeAttribute(root, "data-templstack-session");
};

/**
 * unmark is clear but for "changed": a live shard was kept again, or the
 * session changed, and the page is still another visitor's. The news stays
 * known: a public shard kept says nothing of the session.
 */
export const unmark = (document) => {
  const root = get(document, "documentElement");
  if (root === null || getAttribute(root, "data-templstack-session") !== "changed") clear(document);
};

/**
 * otherFrame says that the live connection that response, an answer marked
 * changed, opened brings content to document: a server event's detail, a
 * stream's value, which may come before the answer to its attach. The other
 * frames bring none: what they have the page ask says itself whose it is.
 * A guard's word that came since the page was locked stays.
 */
export const otherFrame = (document, response) => {
  if (visitorBrought(get(document, "defaultView"), response)) unmark(document);
};

/** sessionBack is clear for a page shown, which also forgets the news. */
export const sessionBack = (document) => {
  liveMarks.delete(document);
  untouched.delete(document);
  renewing.delete(document);
  clear(document);
};

/**
 * refreshOnce fetches the page of document again, in view, once it is
 * visible. Not while a leave guard is true: the visitor is never asked for
 * what they did not do. Not while a document load leaves the page anyway.
 */
const refreshOnce = async (document, view) => {
  if (due.has(document)) return;
  due.add(document);
  await shown(document);
  if (!due.delete(document)) return;
  if (documentLoadPending() !== null || guardMessage(document) !== null || !mayReload(view, refreshStop)) return;
  refreshPage();
};

/**
 * openSessionGone hears the guards' word for the page of document, whose
 * window is view, as it starts. forget() drops the pages fetched ahead as the
 * page takes another tag: each was rendered for the one before, so its own
 * acts would be refused.
 */
export const openSessionGone = (document, view, { forget = () => {} } = {}) => {
  if (!view) return;
  watch(document, acts, (event) => event.isTrusted === true && untouched.delete(document), { passive: true });
  // Shown again from the back-forward cache, the page learns anew.
  const restored = (event) => event.persisted && clear(document);
  onVisitorAdopted(view, () => {
    clear(document); // the page acts for the session's visitor again
    forget();
  });
  onSessionAnswer(view, (response, mayRefresh) => {
    if (sessionChanged(response)) unmark(document);
    const live = ofLive(response);
    // Made for news, or as the server ended the one before, which a sign-out
    // in another tab does ahead of its news. The answer speaks of the live
    // shards alone: what a stream or a poll asks next may follow from it too.
    if (live && !mayRefresh) untouched.add(document);
    const word = sessionWord(response);
    if (word === null || (word === "changed" && visitorOutdated(response))) return;
    const root = get(document, "documentElement");
    if (root !== null) setAttribute(root, "data-templstack-session", word === "changed" ? word : "gone");
    listen(view, "pageshow", restored); // the same listener: added once
    if (word === "changed") {
      due.delete(document); // a refresh that waits was for the word before
      return;
    }
    // Gone, it is as good as the news: a later attempt only marks too.
    if (live && (!mayRefresh || renewing.has(document))) sessionTold(document);
    if (word === "gone refresh" && mayRefresh && !(live ? liveMarks : untouched).has(document)) refreshOnce(document, view);
  });
};
