// The Navigation API driver's fake window, shared by its tests: a fake
// navigation object that plays the browser's part. It fires navigate, runs
// the precommit handler, commits (changes the address), then runs the
// handler.
import { setImmediate as settle } from "node:timers/promises";
import { install } from "../navigate.js";
import { runtimeUrl } from "../ownScript.js";
import { visitorShown } from "../visitor.js";
import { asPage, fakeFetch, h, makeDocument, testBuild } from "./fakeDom.mjs";

export const origin = "https://site.test";

/**
 * microtasks lets the queued microtasks run, chains of them too, as the
 * browser's checkpoint after an event listener does, and no task: a timer
 * set meanwhile still waits.
 */
const microtasks = async () => {
  for (let turn = 0; turn < 100; turn++) await null;
};
export const heads = { "/other/": "other.css" };
/**
 * tokens gives some pages a token on their framework script.
 */
export const tokens = { "/b": "BBBBBBBBBBBBBBBBBBBBBBBBBB", "/rel": "RRRRRRRRRRRRRRRRRRRRRRRRRR" };
/**
 * relative gives some pages a framework script with a relative src.
 */
export const relative = new Set(["/rel"]);
/**
 * hostile gives some pages sanitized user HTML in a noscript element: a
 * second announcement and a forged marker, elements only to a parser with
 * scripting off. Their text holds the noscript tag (pageText), so navigation
 * loads them as documents.
 */
export const hostile = new Set(["/evil", "/evilPlain"]);

/**
 * pageText is the fake text of the page at path, which the fake DOMParser
 * reads back: the path, and for a hostile page its noscript tag.
 */
const pageText = (path) => (hostile.has(path) ? `${path}<noscript>` : path);

/**
 * page builds a document for path, with a marked link to /b, an ordinary
 * link to /c and the element "x".
 */
export const page = (path) =>
  makeDocument(
    h(
      "html",
      { lang: path },
      h(
        "head",
        {},
        Object.entries(heads)
          .filter(([folder]) => path.startsWith(folder))
          .map(([, href]) => h("link", { rel: "stylesheet", href })),
        // The framework's script, the same on every page; some announce a
        // token on it.
        h("script", {
          src: relative.has(path) ? "runtime.js" : runtimeUrl,
          "data-templstack-build": testBuild,
          "data-templstack-head": path.startsWith("/other/") ? "otherHead" : "head1",
          ...(Object.hasOwn(tokens, path) ? { "data-templstack-token": tokens[path] } : {}),
        }),
      ),
      h(
        "body",
        { class: path },
        h("h1", {}, path),
        h("a", { href: "/b", id: "toB" }),
        h("a", { href: "/c", id: "toC", "data-templstack-reload": "" }),
        h("p", { id: "x" }),
        hostile.has(path)
          ? h(
              "noscript",
              {},
              h("script", { src: runtimeUrl, "data-templstack-token": "EVILEVILEVILEVILEVILEVILEV" }),
              h("button", { id: "forged", "data-ts-ab.0": 'e click [[0,"i","0"]]' }),
            )
          : [],
      ),
    ),
  );

/**
 * fakeApiWindow is a window with the Navigation API. precommit says whether
 * it has precommit handlers; sourceElement whether its navigate event has
 * that property.
 */
export const fakeApiWindow = (path, { precommit, sourceElement, site = origin, checkpoint = false }) => {
  // The history: entries with a key and a URL; href is the current one's.
  let made = 0;
  const entries = [{ key: "k0", url: site + path }];
  let index = 0;
  const current = () => entries[index];
  const setHref = (url) => (entries[index] = { ...entries[index], url });
  const listeners = [];
  const changeListeners = [];
  const changed = () => {
    for (const listener of changeListeners) listener({});
  };
  /**
   * pushEntry adds an entry after the current one, dropping those forward.
   */
  const pushEntry = (url) => {
    entries.splice(index + 1, Infinity, { key: `k${++made}`, url });
    index++;
  };
  const windowListeners = new Map();
  let underWay = null; // the controller of the intercepted navigation whose handler runs
  let precommitting = null; // the controller of the one whose precommit handler runs
  const window = {
    loads: [],
    replaced: [],
    /**
     * Window events (pageshow): fire hands an event to the listeners.
     */
    addEventListener(type, listener) {
      windowListeners.set(type, [...(windowListeners.get(type) ?? []), listener]);
    },
    removeEventListener(type, listener) {
      windowListeners.set(type, (windowListeners.get(type) ?? []).filter((l) => l !== listener));
    },
    listens: (type) => (windowListeners.get(type) ?? []).length > 0,
    fire(type, event) {
      for (const listener of windowListeners.get(type) ?? []) listener(event);
    },
    navigator: {},
    CustomEvent: class {
      constructor(type, init) {
        this.type = type;
        this.detail = init.detail;
      }
    },
    NavigateEvent: class {
      intercept() {}
    },
    NavigationPrecommitController: precommit ? class {} : undefined,
    entries,
    location: {
      get href() {
        return current().url;
      },
      get pathname() {
        return new URL(this.href).pathname;
      },
      get search() {
        return new URL(this.href).search;
      },
      origin: new URL(site).origin,
      /**
       * A document load hides the page once the destination answers:
       * pagehide in a later task, unless the test holds it (holdUnload).
       */
      assign: (url) => window.loads.push(["assign", String(url)]) && window.unloads(),
      replace: (url) => window.loads.push(["replace", String(url)]) && window.unloads(),
      reload: () => window.loads.push(["reload", current().url]) && window.unloads(),
    },
    holdUnload: false,
    unloads() {
      underWay?.abort(new DOMException("Navigation was aborted", "AbortError"));
      if (!window.holdUnload) setTimeout(() => window.fire("pagehide", { persisted: false }));
    },
    history: {
      state: null,
      replaceState(state, _, url) {
        // As browsers: a navigate event of type replace from a script, which
        // the driver does not intercept; the address changes after it.
        if (url !== undefined && url !== null) window.go({ url: new URL(url, current().url).href, navigationType: "replace", sourceElement: null, cancelable: false, stateUpdate: true });
        if (url !== undefined && url !== null) setHref(new URL(url, current().url).href);
        window.replaced.push(current().url);
        changed();
      },
      /**
       * pushState is the application's: a same-document entry, not
       * intercepted.
       */
      pushState(state, _, url) {
        pushEntry(new URL(url, current().url).href);
        changed();
      },
      /**
       * back is the browser's: the traversal navigation.back makes.
       */
      back() {
        window.navigation.back();
      },
    },
    navigation: {
      transition: null,
      /**
       * Its index, as the browser gives one, kept on the entry itself.
       */
      get currentEntry() {
        return Object.assign(current(), { index });
      },
      get canGoBack() {
        return index > 0;
      },
      /**
       * navigate plays navigation.navigate: a push or replace from a
       * script, with info.
       */
      navigate(url, { history = "auto", info } = {}) {
        return promised(window.go({ url, navigationType: history === "auto" ? undefined : history, info, sourceElement: null }));
      },
      /**
       * back plays navigation.back: a traversal to the entry before the
       * current one.
       */
      back() {
        return promised(window.go({ url: entries[index - 1].url, navigationType: "traverse", key: entries[index - 1].key, cancelable: false }));
      },
      /**
       * forward plays navigation.forward: a traversal to the entry after
       * the current one.
       */
      forward() {
        return promised(window.go({ url: entries[index + 1].url, navigationType: "traverse", key: entries[index + 1].key, cancelable: false }));
      },
      addEventListener(type, listener) {
        if (type === "navigate") listeners.push(listener);
        if (type === "currententrychange") changeListeners.push(listener);
      },
    },
    /**
     * stop plays the Stop button: the navigation under way ends, and no other
     * takes its place.
     */
    stop(controller) {
      window.navigation.transition = null;
      controller.abort();
    },
    /**
     * go plays one navigation: fields override the event's defaults. It
     * returns what happened.
     */
    async go(fields, controller = new AbortController()) {
      let options = null;
      const scrolls = [];
      const url = new URL(fields.url, current().url).href;
      const event = {
        canIntercept: true,
        hashChange: false,
        downloadRequest: null,
        formData: null,
        cancelable: true,
        signal: controller.signal,
        intercept: (o) => (options = o),
        /**
         * A cancelled navigation goes nowhere: the browser commits nothing.
         */
        preventDefault: () => (event.defaultPrevented = true),
        scroll: () => scrolls.push(window.document.body.getAttribute("class")),
        ...fields,
        // As browsers: a navigation of no set history kind (a link's, or
        // navigate's "auto") replaces the entry of the URL on screen, the
        // fragment included, and adds one for any other URL.
        navigationType: fields.navigationType ?? (url === current().url ? "replace" : "push"),
        destination: { url, key: "", index: -1 },
      };
      /**
       * A traversal goes to an existing entry: the one with fields.key, or
       * the nearest with that URL; an unknown one is made up after the
       * current entry.
       */
      let to = -1;
      if (event.navigationType === "traverse") {
        to = fields.key !== undefined ? entries.findIndex((e) => e.key === fields.key) : nearest(event.destination.url);
        if (to < 0) {
          entries.splice(index + 1, 0, { key: `unknown${++made}`, url: event.destination.url });
          to = index + 1;
        }
        event.destination = { ...entries[to], index: to };
      }
      if (sourceElement) event.sourceElement = fields.sourceElement ?? null;
      else delete event.sourceElement;
      // As Chrome: a new navigation aborts the one under way, committed or
      // not, in the task of its own navigate event, before dispatching it.
      // The microtasks of the abort's listeners run while the aborted
      // navigation is still the transition; then the transition is gone, and
      // the microtasks queued since (a fetch rejection) run after the first
      // navigate listener, while the address is still the aborted one's.
      // An address change of the application (stateUpdate) aborts only a
      // navigation that has not committed.
      const ongoing = fields.stateUpdate ? precommitting : (precommitting ?? underWay);
      if (ongoing !== null) {
        ongoing.abort(new DOMException("Navigation was aborted", "AbortError"));
        await microtasks();
        window.navigation.transition = null;
      }
      for (const listener of listeners) listener(event);
      if (ongoing !== null) await microtasks();
      if (event.defaultPrevented) return { intercepted: false, prevented: true };
      // As Chrome: the microtasks the listeners queued run before the
      // browser calls the handlers (checkpoint).
      if (checkpoint && options !== null) await microtasks();
      const commit = (url) => {
        if (event.navigationType === "traverse") index = to;
        else if (event.navigationType === "push") pushEntry(url);
        else setHref(url);
        changed();
      };
      if (options === null) {
        // The browser goes there itself within the document.
        if (event.navigationType === "traverse" && event.canIntercept) commit(event.destination.url);
        return { intercepted: false };
      }
      let target = event.destination.url;
      // As browsers: the transition exists from the interception on.
      const finished = Promise.withResolvers();
      finished.promise.catch(() => {}); // browsers mark it handled
      const transition = { finished: finished.promise };
      window.navigation.transition = transition;
      const cancel = (error) => {
        finished.reject(error);
        if (window.navigation.transition === transition) window.navigation.transition = null;
        return { intercepted: true, options, cancelled: error };
      };
      if (options.precommitHandler) {
        let redirect = null;
        precommitting = controller;
        try {
          // As browsers: redirect is for a push or a replace only.
          await options.precommitHandler({
            redirect: (url) => {
              if (event.navigationType !== "push" && event.navigationType !== "replace") throw new DOMException("redirect() of a " + event.navigationType, "InvalidStateError");
              redirect = url;
            },
          });
        } catch (error) {
          return cancel(error);
        } finally {
          if (precommitting === controller) precommitting = null;
        }
        if (controller.signal.aborted) return cancel(controller.signal.reason);
        if (redirect) target = new URL(redirect, current().url).href;
      }
      underWay = controller;
      commit(target);
      try {
        await options.handler();
        // A document load started meanwhile aborted it, as browsers do.
        controller.signal.throwIfAborted();
        finished.resolve();
      } catch (error) {
        finished.reject(error);
        return { intercepted: true, options, failed: error };
      } finally {
        if (window.navigation.transition === transition) window.navigation.transition = null;
        if (underWay === controller) underWay = null;
      }
      await settle();
      return { intercepted: true, options, scrolls };
    },
  };
  /**
   * promised plays the promises of a navigation a script starts, from what
   * go returns: committed rejects when it was cancelled before it
   * committed, finished also when it failed. Neither is marked handled, as
   * in browsers: the driver must handle both.
   */
  const promised = (done) => {
    const aborted = (result) => result.cancelled ?? (result.prevented ? new DOMException("Navigation was aborted", "AbortError") : null);
    const committed = done.then((result) => {
      if (aborted(result) !== null) throw aborted(result);
    });
    const finished = done.then((result) => {
      if (result.failed || aborted(result) !== null) throw result.failed ?? aborted(result);
    });
    return { committed, finished };
  };
  /**
   * nearest returns the index of the entry with url closest to the current
   * one, or -1.
   */
  const nearest = (url) => {
    let best = -1;
    entries.forEach((e, i) => {
      if (e.url === url && i !== index && (best < 0 || Math.abs(i - index) < Math.abs(best - index))) best = i;
    });
    return best;
  };
  return window;
};

/**
 * back plays a script's navigation.back() on window, as tests do: its
 * promises reject when the traversal fails, so both are handled here; the
 * test reads the outcome from the page.
 */
export const back = (window) => {
  const { committed, finished } = window.navigation.back();
  committed.catch(() => {});
  finished.catch(() => {});
};

/**
 * setup installs the driver on page path of a fake window. answer may
 * answer each fetch; by default the HTML is the path, which the fake
 * DOMParser builds into that path's page.
 * patterns is the page list, by default every path of up to two segments;
 * waits until it has loaded.
 * build is what the page's framework script announces, null for nothing.
 * start(body, token, refresh, region), when given, binds each page shown in
 * place, as the runtime's boot does.
 * ignoreAbort leaves an aborted request pending (fakeFetch): the test fails
 * it when it chooses.
 * pageOf builds the document of a path in place of page; boot(doc), when
 * given, binds the first page before the driver is installed.
 * checkpoint runs the microtasks the navigate event's listeners queued
 * before the browser calls the handlers, as Chrome does; without it the
 * handlers start in the listeners' turn.
 * navigation is the options of install ({ views, importView }: the view
 * navigation), undefined for none.
 */
export const setup = async (t, { path = "/a", precommit = true, sourceElement = true, answer, site, patterns = ["/", "/{}", "/{}/{}"], build = testBuild, start, ignoreAbort = false, pageOf = page, boot, checkpoint = false, navigation } = {}) => {
  const window = fakeApiWindow(path, { precommit, sourceElement, site, checkpoint });
  const doc = pageOf(path);
  if (build === null) doc.querySelector("script").removeAttribute("data-templstack-build");
  doc.defaultView = window;
  window.document = doc;
  visitorShown(doc); // as the runtime's boot
  const { fetch, requests } = fakeFetch(asPage(answer ?? ((r) => [200, "text/html", pageText(new URL(r.url).pathname)])), { ignoreAbort });
  const originals = { fetch: globalThis.fetch, DOMParser: globalThis.DOMParser, warn: console.warn };
  globalThis.fetch = fetch;
  globalThis.DOMParser = class {
    parseFromString(text) {
      return pageOf(text.replace(/<noscript>$/, ""));
    }
  };
  const warnings = [];
  console.warn = (...args) => warnings.push(args);
  t.after(() => {
    globalThis.fetch = originals.fetch;
    globalThis.DOMParser = originals.DOMParser;
    console.warn = originals.warn;
  });
  const started = [];
  const startTokens = [];
  const announced = [];
  doc.addEventListener("templstack:navigate", (event) => announced.push(event.detail));
  boot?.(doc);
  const driver = install(
    doc,
    (body, token, refresh, region = null) => {
      started.push(body);
      startTokens.push(token);
      return start?.(body, token, refresh, region);
    },
    Promise.resolve(patterns),
    navigation,
  );
  await settle();
  const path_ = () => new URL(window.location.href).pathname;
  return { window, doc, requests, started, startTokens, announced, warnings, driver, path: path_ };
};

export const link = (doc, id) => doc.getElementById(id);
