// A page of another build (design of add-build-check): every request the
// runtime makes with X-Templstack-Request: 1 carries the page's build in
// X-Templstack-Page; the server answers one of another build with 412 and
// its own build, and the page reloads, once.

import { get, listen, ownerDocument, unlisten } from "./dom.js";
import { documentLoadPending } from "./documentLoad.js";
import { visitorAnswered, visitorHeader, visitorMixed, visitorSent } from "./visitor.js";

const pageHeader = "X-Templstack-Page";
const sessionHeader = "X-Templstack-Session";
const sessionWords = ["gone", "gone refresh", "changed"];

/**
 * staleText is what x.Failed() shows for a request of a stale page the
 * visitor kept (browser/testdata/protocol.json, stale.failed).
 */
export const staleText = "stale page";

/**
 * visitorText is what x.Failed() shows for an act the server refused because
 * the page was rendered for another visitor than the session's
 * (browser/testdata/protocol.json, visitor.failed).
 */
export const visitorText = "visitor changed";

/**
 * otherVisitor reports the server's refusal of an act of another visitor's
 * page: 412 with the word "changed". Where a guard that handed the act on said
 * "gone", that word is the answer's, and nothing tells the refusal from a 412
 * the application chose: it fails with its status, and the page does what the
 * guard asked (sessionGone.js).
 */
const otherVisitor = (response) => response.status === 412 && response.headers.get(sessionHeader) === "changed";

/**
 * staleAnswer reports the server's answer to a request of another build:
 * 412 naming the server's build. A 412 an application chose (cx.Fail)
 * names none, and the refusal of another visitor's page is none.
 */
export const staleAnswer = (response) => response.status === 412 && response.headers.get(pageHeader) !== null && !otherVisitor(response);

/**
 * refusalText is what x.Failed() shows for an answer that is not a
 * success: staleText for a stale page's, visitorText for another visitor's,
 * else "status N".
 */
export const refusalText = (response) => {
  if (staleAnswer(response)) return staleText;
  return otherVisitor(response) ? visitorText : `status ${response.status}`;
};

/**
 * reloadWindow is how long a reload counts for a loop stop (staleStop,
 * goneStop).
 */
const reloadWindow = 60_000; // ms

const reported = new WeakSet(); // windows with a report

/**
 * reloads holds, per window, the one decision about reloading the stale
 * page: a promise of true when it goes, false when it stays (the visitor
 * kept it at a leave guard's question, or the loop stop refused). Every
 * stale answer awaits it, so requests in flight together, and those sent
 * after the reload began, share it.
 */
const reloads = new WeakMap();

const report = (view, message) => {
  if (reported.has(view)) return;
  reported.add(view);
  console.error(`templstack: ${message}`);
};

/**
 * recentReloads returns the times of the tab's reloads kept under key within
 * the window.
 */
const recentReloads = (storage, now, key) => {
  let times = [];
  try {
    times = JSON.parse(storage.getItem(key) ?? "[]");
  } catch {
    // Not ours, or damaged: no recent reload counts.
  }
  return Array.isArray(times) ? times.filter((t) => typeof t === "number" && now - t < reloadWindow) : [];
};

/**
 * A loop stop: the key that holds, in sessionStorage, the times of this
 * tab's recent reloads, how many within reloadWindow it allows, and what
 * it reports when it refuses (nothing for null). staleStop is a stale
 * page's: more reloads, of whatever builds, mean they do not help (the old
 * page came back from a cache, or a load balancer alternates servers of two
 * builds during a rolling deploy): the runtime stops rather than reload in
 * a loop.
 */
const staleStop = {
  key: "templstack.staleReloads",
  max: 2,
  noStorage: "the page is of an older build and cannot reload safely without sessionStorage; reload it",
  tooMany: (n) => `the page is still of an older build after it reloaded ${n} times within a minute; reload it`,
};

/**
 * goneStop is the loop stop of a page whose start-up module failed to load:
 * one reload a minute. When it refuses, the failure's own report is the
 * one.
 */
const goneStop = { key: "templstack.goneReloads", max: 1, noStorage: null, tooMany: () => null };

/**
 * mayReload reports whether the page of view may reload under stop, and
 * records the reload: not without sessionStorage, not beyond stop.max within
 * a minute.
 */
export const mayReload = (view, stop) => {
  const refuse = (message) => {
    if (message !== null) report(view, message);
    return false;
  };
  try {
    const storage = view.sessionStorage ?? null;
    if (storage === null) return refuse(stop.noStorage);
    const now = Date.now();
    const times = recentReloads(storage, now, stop.key);
    if (times.length >= stop.max) return refuse(stop.tooMany(times.length));
    storage.setItem(stop.key, JSON.stringify([...times, now]));
    return true;
  } catch {
    return refuse(stop.noStorage);
  }
};

/**
 * unrecord takes back the last reload recorded under stop: the visitor kept
 * the page.
 */
const unrecord = (view, stop) => {
  try {
    const storage = view.sessionStorage;
    storage.setItem(stop.key, JSON.stringify(recentReloads(storage, Date.now(), stop.key).slice(0, -1)));
  } catch {
    // Nothing recorded, or nothing to undo.
  }
};

/**
 * stoppedAfter is how long a page that started its reload may still be
 * there before the load counts as stopped by the visitor.
 */
const stoppedAfter = 10_000; // ms

/**
 * gone resolves to true when the page of view goes (pagehide), to false when
 * it is still there after stoppedAfter: the visitor stopped the load. A
 * window without events (a test's) only goes.
 */
const gone = (view) => {
  const { promise, resolve } = Promise.withResolvers();
  if (typeof view.addEventListener !== "function") return promise;
  view.addEventListener("pagehide", () => resolve(true), { once: true });
  setTimeout(() => resolve(false), stoppedAfter);
  return promise;
};

/**
 * decide reloads the page of view once, if the loop stop allows, and
 * resolves to whether it goes: false when the visitor kept it at the leave
 * guard's question or stopped the load.
 */
const decide = async (view, reload, stop = staleStop) => {
  if (!mayReload(view, stop)) return false;
  if (await reload()) return gone(view);
  unrecord(view, stop);
  return false;
};

/**
 * shown resolves once document is visible: a hidden page does not reload
 * in the background.
 */
export const shown = (document) => {
  const { promise, resolve } = Promise.withResolvers();
  const check = () => {
    if (get(document, "visibilityState") === "hidden") return;
    unlisten(document, "visibilitychange", check);
    resolve();
  };
  listen(document, "visibilitychange", check);
  check();
  return promise;
};

/**
 * goneReloads holds, per document, the one decision about reloading it for
 * a start-up module that failed to load.
 */
const goneReloads = new WeakMap();

/**
 * reloadForGone reloads document once when a module it starts with
 * (exprs.js, pages.js, the navigation module, a code module of the page
 * that was not refused: refusedCode in code.js) failed to load: the server
 * runs another runtime, after a deploy that upgraded the framework, or
 * serves other expressions or pages, whose content names differ from those
 * the page announces. It goes
 * through the leave guard and a loop stop of one reload a minute; a hidden
 * page waits until it is shown; a page whose document load is under way
 * (documentLoad.js) is leaving anyway and does not reload. Every failed
 * module shares the one decision, which resolves to whether the page goes.
 */
export const reloadForGone = (document, reload) => {
  const view = get(document, "defaultView");
  if (view === null || view === undefined) return Promise.resolve(false);
  if (!goneReloads.has(document)) {
    goneReloads.set(
      document,
      shown(document).then(() => documentLoadPending() === null && decide(view, reload, goneStop)),
    );
  }
  return goneReloads.get(document);
};

/**
 * answerListeners holds, per window, the listener an answer of the server
 * tells: live.js may connect again at once after a successful one, and
 * makes its connection again when one says the session changed.
 */
const answerListeners = new WeakMap(); // window -> fn

/**
 * onServerAnswer sets the listener called as fn(response, ok, byNews, unled) on each answer
 * to a request of the runtime in view, ok for a 2xx one, and on each page of
 * its build fetched in place, ok whatever its status; byNews and unled
 * those of its request (askedBy).
 */
export const onServerAnswer = (view, fn) => answerListeners.set(view, fn);

/** livePath is the address of the live connection (liveConnection.js). */
export const livePath = "/_templstack/live";

/** ofLive reports whether response is the live connection's own answer. */
export const ofLive = (response) => response.url?.endsWith(livePath) === true;

/**
 * sessionChanged reports whether response says that its request started or
 * ended the session (X-Templstack-Live: reconnect, ui/cookie.go). On the
 * live connection's own answer the header tells of its checks: acting on it
 * would loop.
 */
export const sessionChanged = (response) => response?.headers.get("X-Templstack-Live") === "reconnect" && !ofLive(response);

/**
 * sessionWord returns what response says of the session: a guard's "gone"
 * (ui.SessionGone), or "gone refresh" when the page is to fetch itself again;
 * the framework's "changed" when it is another visitor's than the one the
 * request names (visitor.js); or null. An answer of 500 or more knows nothing
 * of the session.
 */
export const sessionWord = (response) => {
  const word = response?.status < 500 ? response.headers.get(sessionHeader) : null;
  return sessionWords.includes(word) ? word : null;
};

/**
 * bringsOther reports whether response, the answer to a request of a part,
 * brought another visitor's content: a read says so. Not a refused act, which
 * brings nothing, nor the live connection's answer, whose frames do
 * (sessionGone.js otherFrame).
 */
const bringsOther = (response) => response.ok && !ofLive(response) && sessionWord(response) === "changed";

/**
 * reading returns fetch marking its requests as reads, member reads of their
 * init: a shard's, a resource's, the live connection's own, a restarting
 * stream's, the abort of uploads begun. The server serves those of another
 * visitor's page, and marks the answer. Any other request is an act, one
 * nobody marked too: staleFetch sends none for a page with another visitor's
 * content. The fetch of a page does not go through staleFetch.
 */
export const reading = (fetch) => (url, init) => fetch(url, { ...init, reads: true });

/**
 * The causes of a request, two bits: 1, its redirect is not followed
 * (follows); 2, its answer is no news of a session change (muted). Of several
 * causes a bit stands when all have it: they join with &, from news for none
 * yet.
 *
 * - led: anything but the others: the visitor's act in this tab, a part's own
 *   schedule, a frame the server sent, a lost live connection made again.
 * - unled: it follows from another tab's news, but its answer may tell of a
 *   change of its own.
 * - retold: this tab's own session change, which every tab was told of.
 * - news: another tab's news of a session change.
 */
export const [led, unled, retold, news] = [0, 1, 2, 3];

/** follows reports whether the redirect of a request of cause navigates the page. */
export const follows = (cause) => (cause & unled) === 0;

/** muted reports whether the answer to a request of cause is no news of its own. */
export const muted = (cause) => (cause & retold) !== 0;

/**
 * askedBy returns fetch marking its requests with cause, members byNews (its
 * bit muted) and unled (not followed) of their init: staleFetch tells the
 * listeners of their answers so.
 */
export const askedBy = (fetch, cause) => (cause === led ? fetch : (url, init) => fetch(url, { ...init, byNews: muted(cause), unled: !follows(cause) }));

const bindings = new WeakMap(); // document -> the causes of the answers being put in place

/**
 * bindingBy runs bind, which puts an answer to a request of cause in place in
 * node's document, or in node, a document: until the update its values make is
 * over, bindingCause(node) gives that cause to what is asked for, by the
 * content or by an Effect.
 */
export const bindingBy = (node, cause, bind) => {
  if (cause === led) {
    bind();
    return;
  }
  const doc = ownerDocument(node) ?? node;
  if (!bindings.has(doc)) bindings.set(doc, []);
  const causes = bindings.get(doc);
  causes.push(cause);
  try {
    bind();
  } finally {
    // The update bind caused was queued before this (reactive.js flush).
    queueMicrotask(() => causes.splice(causes.indexOf(cause), 1));
  }
};

/** bindingCause returns the cause of what is asked for in node's document now: led but in bindingBy. */
export const bindingCause = (node) => {
  const causes = (node !== null && bindings.get(ownerDocument(node) ?? node)) || [];
  return causes.length === 0 ? led : causes.reduce((all, cause) => all & cause);
};

const unfollowed = new WeakSet(); // the parts a report named

/**
 * notFollowed reports, once per part and in development mode, that the
 * redirect to to, the answer to a request another tab's news caused, was not
 * followed (a guard sends an anonymous visitor to the login). part is an
 * object that stands for the part of the page that asked, label its name.
 */
export const notFollowed = (part, label, to, dev) => {
  if (!dev || unfollowed.has(part)) return;
  unfollowed.add(part);
  console.error(`templstack: ${label}: an answer asked for a navigation to ${to}, but a session change in another tab caused the request, not the visitor; not followed: the content stays`);
};

const sessionListeners = new WeakMap(); // window -> fn

/**
 * onSessionChange sets the listener called as fn() on each answer
 * onServerAnswer tells of that says the session changed (sessionNews.js).
 */
export const onSessionChange = (view, fn) => sessionListeners.set(view, fn);

const sessionAnswerListeners = new WeakMap(); // window -> fn

/**
 * onSessionAnswer sets the listener called as fn(response, mayRefresh) on each
 * answer onServerAnswer tells of (sessionGone.js); mayRefresh whether the page
 * may fetch itself again for it. Not for a request another tab's news led to,
 * or a live connection made as the server ended the one before (unled), nor
 * where the answer already leads elsewhere: a page's fetch, whose navigation
 * goes where the guard says, or a redirect that is followed. The live
 * connection's own is not.
 */
export const onSessionAnswer = (view, fn) => sessionAnswerListeners.set(view, fn);

const redirects = (response) => response.status === 204 && response.headers.get("X-Templstack-Redirect") !== null && !ofLive(response);

/**
 * serverAnswered tells view's listeners of response, a success when ok;
 * onSessionChange's not for one to a request byNews. to is what it
 * answers: a request of the page's "part"s, the fetch of a "page", or one
 * "ahead" of a visit, whose guard says nothing of the page on screen.
 */
export const serverAnswered = (view, response = null, ok = true, byNews = false, unled = false, to = "page") => {
  answerListeners.get(view)?.(response, ok, byNews, unled);
  if (!byNews && sessionListeners.has(view) && sessionChanged(response)) sessionListeners.get(view)();
  if (to !== "ahead") sessionAnswerListeners.get(view)?.(response, to === "part" && !unled && !redirects(response));
};

/**
 * staleFetch wraps fetch for the runtime's requests of a page of build
 * (null: none announced, nothing added): such a request carries the build,
 * and the tag of the visitor the page acts for (visitor.js).
 * Its 412 answer naming another build reloads the page through reload(),
 * which resolves to false when the visitor kept the page at a leave guard's
 * question; the request then never settles, so the code waiting on it does
 * not go on and no failure shows before the page goes. A kept stale page is
 * asked once: its requests then fail, as staleText. view is the page's
 * window; each answer tells its listener (onServerAnswer).
 * An act (what reading did not mark) of a page with another visitor's
 * content is not sent: its answer is the server's refusal, made here. The
 * server cannot tell: an application's name for its visitor is the same after
 * a renewal.
 */
export const staleFetch = (fetch, build, view, reload) => async (url, init = {}) => {
  if (build === null || view === null || init.headers?.["X-Templstack-Request"] !== "1") return fetch(url, init);
  if (!init.reads && visitorMixed(view)) return new Response(null, { status: 412, headers: { [sessionHeader]: "changed" } });
  const visitor = visitorSent(view);
  const headers = { ...init.headers, [pageHeader]: build, ...(visitor === null ? {} : { [visitorHeader]: visitor }) };
  const response = await fetch(url, { ...init, headers });
  visitorAnswered(view, visitor, response, { content: bringsOther(response), moved: sessionChanged(response) });
  serverAnswered(view, response, response.ok, init.byNews, init.unled, "part");
  if (!staleAnswer(response)) return response;
  const current = response.headers.get(pageHeader);
  if (current === build) return response;
  if (!reloads.has(view)) reloads.set(view, decide(view, reload));
  if (await reloads.get(view)) return Promise.withResolvers().promise;
  return response;
};
