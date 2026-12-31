// A page of another build (design of add-build-check): every request the
// runtime makes with X-Templstack-Request: 1 carries the page's build in
// X-Templstack-Page; the server answers one of another build with 412 and
// its own build, and the page reloads, once.

import { get, listen, unlisten } from "./dom.js";
import { documentLoadPending } from "./documentLoad.js";

const pageHeader = "X-Templstack-Page";

/**
 * staleText is what x.Failed() shows for a request of a stale page the
 * visitor kept (browser/testdata/protocol.json, stale.failed).
 */
export const staleText = "stale page";

/**
 * staleAnswer reports the server's answer to a request of another build:
 * 412 naming the server's build. A 412 an application chose (cx.Fail)
 * names none.
 */
export const staleAnswer = (response) => response.status === 412 && response.headers.get(pageHeader) !== null;

/**
 * refusalText is what x.Failed() shows for an answer that is not a
 * success: staleText for a stale page's, else "status N".
 */
export const refusalText = (response) => (staleAnswer(response) ? staleText : `status ${response.status}`);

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
const mayReload = (view, stop) => {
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
const shown = (document) => {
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
 * onServerAnswer sets the listener called as fn(response, ok, byNews) on each answer
 * to a request of the runtime in view, ok for a 2xx one, and on each page of
 * its build fetched in place, ok whatever its status; byNews for one to a
 * request askedByNews marked.
 */
export const onServerAnswer = (view, fn) => answerListeners.set(view, fn);

/** livePath is the address of the live connection (liveConnection.js). */
export const livePath = "/_templstack/live";

/**
 * sessionChanged reports whether response says that its request started or
 * ended the session (X-Templstack-Live: reconnect, ui/cookie.go). On the
 * live connection's own answer the header tells of its checks: acting on it
 * would loop.
 */
export const sessionChanged = (response) => response?.headers.get("X-Templstack-Live") === "reconnect" && !response.url?.endsWith(livePath);

/**
 * askedByNews returns fetch marking its requests as caused by a session
 * change every tab was told of (member byNews of their init), by another
 * tab's news or an answer here: their own answers are no news (staleFetch).
 */
export const askedByNews = (fetch) => (url, init) => fetch(url, { ...init, byNews: true });

const sessionListeners = new WeakMap(); // window -> fn

/**
 * onSessionChange sets the listener called as fn() on each answer
 * onServerAnswer tells of that says the session changed (sessionNews.js).
 */
export const onSessionChange = (view, fn) => sessionListeners.set(view, fn);

/**
 * serverAnswered tells view's listeners of response, a success when ok;
 * onSessionChange's not for one to a request byNews.
 */
export const serverAnswered = (view, response = null, ok = true, byNews = false) => {
  answerListeners.get(view)?.(response, ok, byNews);
  if (!byNews && sessionListeners.has(view) && sessionChanged(response)) sessionListeners.get(view)();
};

/**
 * staleFetch wraps fetch for the runtime's requests of a page of build
 * (null: none announced, nothing added): such a request carries the build.
 * Its 412 answer naming another build reloads the page through reload(),
 * which resolves to false when the visitor kept the page at a leave guard's
 * question; the request then never settles, so the code waiting on it does
 * not go on and no failure shows before the page goes. A kept stale page is
 * asked once: its requests then fail, as staleText. view is the page's
 * window; each answer tells its listener (onServerAnswer).
 */
export const staleFetch = (fetch, build, view, reload) => async (url, init = {}) => {
  if (build === null || view === null || init.headers?.["X-Templstack-Request"] !== "1") return fetch(url, init);
  const response = await fetch(url, { ...init, headers: { ...init.headers, [pageHeader]: build } });
  serverAnswered(view, response, response.ok, init.byNews);
  if (!staleAnswer(response)) return response;
  const current = response.headers.get(pageHeader);
  if (current === build) return response;
  if (!reloads.has(view)) reloads.set(view, decide(view, reload));
  if (await reloads.get(view)) return Promise.withResolvers().promise;
  return response;
};
