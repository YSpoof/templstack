// A fake window for the History driver: history, location, scrolling, fetch
// and DOMParser are stand-ins, so the tests that use it check the runtime's
// own bookkeeping, not what a browser does. The browser test covers the real
// thing.
import { settle as aTurn } from "./taskEnd.mjs";
import { setTimeout as sleep } from "node:timers/promises";
import { install } from "../navigate.js";
import { runtimeUrl } from "../ownScript.js";
import { visitorShown } from "../visitor.js";
import { asPage, fakeFetch, h, makeDocument, testBuild } from "./fakeDom.mjs";

export const origin = "https://site.test";

/** settle lets what a navigation started run: a fetch, its parse, the swap. */
export const settle = async () => {
  for (let i = 0; i < 5; i++) await aTurn();
};

/** quiet silences console.error and console.warn for the test t. */
export const quiet = (t) => {
  const originals = { error: console.error, warn: console.warn };
  console.error = () => {};
  console.warn = () => {};
  t.after(() => Object.assign(console, originals));
};

/**
 * heads gives pages under some folders a stylesheet: the same file, written
 * relative under /docs/ and absolute under /other/. The runtime does not
 * look at it: the digests decide.
 */
export const heads = { "/docs/": "s.css", "/other/": "/docs/s.css" };
/**
 * digests gives pages under some folders another head digest than the
 * others' (testHead).
 */
export const testHead = "head1";
/**
 * null: no digest. /twoHeads/ has a second own script with another digest,
 * /bodyScript/ one in its body with the same digest, as content could place.
 */
export const digests = { "/bare/": "head2", "/noHead/": null };
const digestOf = (path) => {
  const found = Object.entries(digests).find(([folder]) => path.startsWith(folder));
  return found === undefined ? testHead : found[1];
};
const ownScript = (digest) => h("script", { src: runtimeUrl, "data-templstack-build": testBuild, ...(digest === null ? {} : { "data-templstack-head": digest }) });

/**
 * page builds a document for path: a heading, links to the given paths and
 * an element with the id "x", without whitespace between elements.
 */
export const page = (path, links = ["/a", "/b", "/c", "/docs/b", "/other/c"]) => {
  const doc = makeDocument(
    h(
      "html",
      { lang: path },
      h(
        "head",
        {},
        ownScript(digestOf(path)),
        path.startsWith("/twoHeads/") ? [ownScript("head9")] : [],
        Object.entries(heads)
          .filter(([folder]) => path.startsWith(folder))
          .map(([, href]) => h("link", { rel: "stylesheet", href })),
      ),
      h("body", { class: path }, path.startsWith("/bodyScript/") ? [ownScript(testHead)] : [], h("h1", {}, path), ...links.map((to) => h("a", { href: to, id: `to${to}` })), h("p", { id: "x" })),
    ),
  );
  doc.title = `Title ${path}`; // each page its own
  return doc;
};


/**
 * fakeWindow returns a window whose history holds entries of { url, state }.
 * back and forward fire popstate in a later task, as browsers do.
 */
export const fakeWindow = (path) => {
  const entries = [{ url: origin + path, state: null }];
  let index = 0;
  const listeners = new Map();
  /**
   * URLs resolve against the document's base, as browsers resolve them.
   */
  const base = () => window.document?.baseURI ?? entries[index].url;
  const window = {
    scrollX: 0,
    scrollY: 0,
    scrolls: [],
    loads: [],
    navigator: {},
    CustomEvent: class {
      constructor(type, init) {
        this.type = type;
        this.detail = init.detail;
      }
    },
    /**
     * scrollTo fires scroll in a later task, as browsers do; the listener
     * reads the position live.
     */
    scrollTo(x, y) {
      window.scrollX = x;
      window.scrollY = y;
      window.scrolls.push([x, y]);
      setImmediate(() => window.fire("scroll", {}));
    },
    addEventListener(type, listener) {
      listeners.set(type, [...(listeners.get(type) ?? []), listener]);
    },
    removeEventListener(type, listener) {
      listeners.set(type, (listeners.get(type) ?? []).filter((l) => l !== listener));
    },
    listens: (type) => (listeners.get(type) ?? []).length > 0,
    fire(type, event) {
      for (const listener of listeners.get(type) ?? []) listener(event);
    },
    location: {
      get href() {
        return entries[index].url;
      },
      get pathname() {
        return new URL(this.href).pathname;
      },
      get search() {
        return new URL(this.href).search;
      },
      origin,
      /**
       * A document load hides the page once the destination answers:
       * pagehide in a later task, unless the test holds it (holdUnload).
       */
      assign: (url) => window.loads.push(["assign", String(url)]) && window.unloads(),
      replace: (url) => window.loads.push(["replace", String(url)]) && window.unloads(),
      reload: () => window.loads.push(["reload", entries[index].url]) && window.unloads(),
    },
    holdUnload: false,
    unloads() {
      if (!window.holdUnload) setTimeout(() => window.fire("pagehide", { persisted: false }));
    },
    /**
     * followFragment plays the browser following a fragment link of the
     * shown page: a new entry without state, made without pushState, then
     * popstate.
     */
    followFragment(hash) {
      entries.splice(index + 1, Infinity, { url: new URL(hash, entries[index].url).href, state: null });
      index++;
      window.fire("popstate", { state: null });
    },
    /**
     * pushState and replaceState sit on the prototype, as on History, so a
     * test can call them past the runtime's wrappers.
     */
    history: Object.create(
      {
        pushState(state, _, url) {
          entries.splice(index + 1, Infinity, { url: new URL(url, base()).href, state: structuredClone(state) });
          index++;
        },
        replaceState(state, _, url) {
          // As a browser past its quota of calls: the test sets failReplace.
          if (window.failReplace) throw new DOMException("too many calls", "SecurityError");
          entries[index] = { url: url ? new URL(url, base()).href : entries[index].url, state: structuredClone(state) };
        },
      },
      Object.getOwnPropertyDescriptors({
        scrollRestoration: "auto",
        entries,
        get index() {
          return index;
        },
        get state() {
          return entries[index].state;
        },
        go(delta) {
          index += delta;
          setImmediate(() => window.fire("popstate", { state: entries[index].state }));
        },
        back: () => window.history.go(-1),
        forward: () => window.history.go(1),
      }),
    ),
  };
  return window;
};

/**
 * setup installs navigation on page path. Fetched HTML is the path; the fake
 * DOMParser builds that path's page.
 * pageHeader marks a response a test sends itself as a page of the test
 * build.
 */
export const pageHeader = { "X-Templstack-Page": testBuild };

/**
 * everyPage is a page list that holds every path of up to two segments.
 */
export const everyPage = ["/", "/{}", "/{}/{}"];

/**
 * patterns is the page list, by default everyPage; setup waits until it has
 * loaded. Responses are pages of the test build unless answer says
 * otherwise (asPage). build is what the page's framework script announces,
 * null for nothing.
 * before(window) runs before the runtime installs: the application's own
 * start, say. start(body, token, refresh), when given, binds each page
 * shown in place, as the runtime's boot does.
 */
export const setup = async (t, path = "/a", { answer = (r) => [200, "text/html", new URL(r.url).pathname], patterns = everyPage, build = testBuild, before, head, start } = {}) => {
  const window = fakeWindow(path);
  before?.(window);
  const doc = page(path);
  if (build === null) doc.querySelector("script").removeAttribute("data-templstack-build");
  else doc.querySelector("script").setAttribute("data-templstack-build", build);
  // head null: the page announces no head digest.
  if (head === null) doc.querySelector("script").removeAttribute("data-templstack-head");
  doc.defaultView = window;
  window.document = doc;
  visitorShown(doc); // as the runtime's boot
  const { fetch, requests } = fakeFetch(asPage(answer));
  const originals = { fetch: globalThis.fetch, DOMParser: globalThis.DOMParser };
  globalThis.fetch = fetch;
  globalThis.DOMParser = class {
    parseFromString(text) {
      return page(text);
    }
  };
  t.after(() => Object.assign(globalThis, originals));
  const started = [];
  const navigated = [];
  doc.addEventListener("templstack:navigate", (event) => navigated.push(new URL(event.detail.url).pathname));
  install(
    doc,
    (body, token, refresh) => {
      started.push(body);
      start?.(body, token, refresh);
    },
    Promise.resolve(patterns),
  );
  await aTurn();
  const click = (id, fields = {}) => {
    const event = { type: "click", target: doc.getElementById(id), button: 0, defaultPrevented: false, ...fields };
    event.preventDefault = () => (event.defaultPrevented = true);
    event.stopPropagation = () => (event.cancelBubble = true);
    doc.dispatchEvent(event);
    if (!event.cancelBubble) window.fire("click", event);
    return event;
  };
  const path_ = () => new URL(window.location.href).pathname + new URL(window.location.href).hash;
  return { window, doc, requests, started, navigated, click, path: path_, history: window.history };
};

/**
 * fragment stands for the browser following a fragment link of the shown
 * page: a new entry without state, then popstate.
 */
export const fragment = (window, hash) => window.followFragment(hash);

/**
 * hover rests the pointer on the link id long enough for a prefetch.
 */
export const hover = async (doc, id) => {
  doc.dispatchEvent({ type: "pointerover", target: doc.getElementById(id) });
  await sleep(150);
};
/**
 * press sends the pointerdown of a primary press on the element id: a
 * mouse's unless fields say otherwise.
 */
export const press = (doc, id, fields = {}) => doc.dispatchEvent({ type: "pointerdown", target: doc.getElementById(id), button: 0, pointerType: "mouse", ...fields });
export const paths = (requests) => requests.map((r) => new URL(r.url).pathname);
export const listed = ["/a", "/b", "/c", "/docs/b"];

/**
 * appEntries makes entries the way application code does, then goes back
 * to the first of them and lets what that popstate started run.
 */
export const appEntries = async (window, ...paths) => {
  for (const path of paths) window.history.pushState({ app: path }, "", path);
  const { promise, resolve } = Promise.withResolvers();
  window.addEventListener("popstate", resolve);
  window.history.go(1 - paths.length);
  await promise;
  window.removeEventListener("popstate", resolve);
  await settle();
};
