// The built-in service worker and the removing one (add-service-worker),
// driven through a fake worker scope.
import { test } from "node:test";
import assert from "node:assert/strict";
import { refusal, serve } from "../workerCache.js";
import { remove } from "../workerRemove.js";

const origin = "https://site.test";

const build = {
  version: "b1",
  buildFiles: ["/_templstack/styles-abc.css"],
  publicFiles: ["/icon.svg"],
  network: ["/cleanup", "/account/sign-out"],
  runtimeFiles: ["/_templstack/runtime-abc/runtime.js", "/_templstack/runtime-abc/exprs.js"],
  integrity: { "/_templstack/styles-abc.css": "sha256-s", "/_templstack/runtime-abc/runtime.js": "sha256-r", "/_templstack/runtime-abc/exprs.js": "sha256-e" },
};

// fakeCaches is a CacheStorage over a Map of Maps.
const fakeCaches = (initial = []) => {
  const store = new Map(initial.map((name) => [name, new Map()]));
  return {
    store,
    async open(name) {
      if (!store.has(name)) store.set(name, new Map());
      const entries = store.get(name);
      return {
        put: async (path, response) => void entries.set(path, response),
        match: async (path) => entries.get(path),
      };
    },
    match: async (path, { cacheName }) => store.get(cacheName)?.get(path),
    keys: async () => [...store.keys()],
    delete: async (name) => store.delete(name),
  };
};

// fakeScope is a worker global scope: listeners by type, a fetch answering
// from answers (path → function of the init), calls recorded.
const fakeScope = (answers = {}, initial = []) => {
  const listeners = {};
  const scope = {
    listeners,
    fetches: [],
    skipped: 0,
    preload: 0,
    unregistered: 0,
    location: { origin },
    caches: fakeCaches(initial),
    addEventListener: (type, listener) => void (listeners[type] = listener),
    skipWaiting: async () => void scope.skipped++,
    registration: {
      navigationPreload: { enable: async () => void scope.preload++ },
      unregister: async () => (scope.unregistered++, true),
    },
    clients: {
      claim: () => assert.fail("clients.claim must not be called"),
    },
    fetch: async (input, init) => {
      const path = typeof input === "string" ? input : new URL(input.url).pathname;
      scope.fetches.push({ path, init });
      const answer = answers[path];
      if (answer === undefined) throw new TypeError("network refused");
      return answer(init);
    },
  };
  return scope;
};

const file = (body, headers = {}) => () => new Response(body, { headers });
const allFiles = () => ({
  "/_templstack/styles-abc.css": file("css"),
  "/_templstack/runtime-abc/runtime.js": file("runtime"),
  "/_templstack/runtime-abc/exprs.js": file("exprs"),
  "/icon.svg": file("svg", { "Content-Type": "image/svg+xml" }),
});

// lifecycle runs an extendable event and returns its waitUntil promise.
const lifecycle = (scope, type) => {
  let wait = Promise.resolve();
  scope.listeners[type]({ waitUntil: (p) => void (wait = p) });
  return wait;
};

// fetchEvent dispatches a fetch event and returns the promise it answered
// with, or null when it did not answer.
const fetchEvent = (scope, request, extra = {}) => {
  let answered = null;
  scope.listeners.fetch({ request, clientId: "", resultingClientId: "", preloadResponse: Promise.resolve(undefined), ...extra, respondWith: (p) => void (answered = p) });
  return answered;
};

const get = (path, init) => new Request(origin + path, init);
const navigation = (path) => ({ method: "GET", mode: "navigate", url: origin + path, headers: new Headers() });

const captureErrors = (t) => {
  const calls = [];
  t.mock.method(console, "error", (...args) => calls.push(args.join(" ")));
  return calls;
};

test("install precaches the build's files with their integrity and the public files, then skips waiting", async () => {
  const scope = fakeScope(allFiles());
  serve(scope, build);
  await lifecycle(scope, "install");
  const cached = scope.caches.store.get("templstack-b1");
  assert.deepEqual([...cached.keys()].sort(), ["/_templstack/runtime-abc/exprs.js", "/_templstack/runtime-abc/runtime.js", "/_templstack/styles-abc.css", "/icon.svg"]);
  const init = Object.fromEntries(scope.fetches.map(({ path, init }) => [path, init]));
  assert.deepEqual(init["/_templstack/runtime-abc/runtime.js"], { cache: "no-cache", integrity: "sha256-r" });
  assert.deepEqual(init["/_templstack/styles-abc.css"], { cache: "no-cache", integrity: "sha256-s" });
  // A public file must not depend on who is signed in: fetched without
  // cookies, and past the HTTP cache (audit finding 5), which is not keyed by
  // credentials: a 304 would hand over a body stored with cookies.
  assert.deepEqual(init["/icon.svg"], { cache: "no-store", credentials: "omit" });
  assert.equal(scope.skipped, 1);
});

test("a public file that is a page fails the install, removes the cache and names the path", async (t) => {
  const errors = captureErrors(t);
  const scope = fakeScope({ ...allFiles(), "/icon.svg": file("<html>", { "X-Templstack-Page": "b1" }) });
  serve(scope, build);
  await assert.rejects(lifecycle(scope, "install"), /\/icon\.svg cannot be precached: a page/);
  assert.equal(scope.caches.store.has("templstack-b1"), false);
  assert.equal(scope.skipped, 0);
  assert.deepEqual(errors, ["templstack: /icon.svg cannot be precached: a page"]);
});

test("a build file of another content (integrity) or a refused request fails the install", async (t) => {
  captureErrors(t);
  const scope = fakeScope({ ...allFiles(), "/_templstack/runtime-abc/runtime.js": () => Promise.reject(new TypeError("integrity mismatch")) });
  serve(scope, build);
  await assert.rejects(lifecycle(scope, "install"), /\/_templstack\/runtime-abc\/runtime\.js cannot be precached: integrity mismatch/);
  assert.equal(scope.caches.store.has("templstack-b1"), false);
});

test("refusal: only a plain static answer may be cached", () => {
  const answer = (status, headers = {}, redirected = false) => ({ ok: status >= 200 && status < 300, status, redirected, headers: new Headers(headers) });
  assert.equal(refusal(answer(200, { "Cache-Control": "public, max-age=60", Vary: "Accept-Encoding" })), "");
  assert.equal(refusal(answer(404)), "status 404");
  assert.equal(refusal(answer(200, {}, true)), "redirected");
  assert.equal(refusal(answer(200, { "X-Templstack-Page": "b1" })), "a page");
  assert.equal(refusal(answer(200, { "Cache-Control": "no-store" })), "Cache-Control: no-store");
  assert.equal(refusal(answer(200, { "Cache-Control": "Private, max-age=0" })), "Cache-Control: Private, max-age=0");
  assert.equal(refusal(answer(200, { Vary: "Accept-Encoding, Cookie" })), "Vary: Accept-Encoding, Cookie");
  assert.equal(refusal(answer(200, { Vary: "*" })), "Vary: *");
  assert.equal(refusal(answer(200, { Vary: "Authorization" })), "Vary: Authorization");
});

test("activate deletes the caches of other builds only, enables navigation preload, claims nothing", async () => {
  const scope = fakeScope({}, ["templstack-b0", "templstack-b1", "myapp-1"]);
  serve(scope, build);
  await lifecycle(scope, "activate");
  assert.deepEqual([...scope.caches.store.keys()].sort(), ["myapp-1", "templstack-b1"]);
  assert.equal(scope.preload, 1);
});

test("activate without navigation preload", async () => {
  const scope = fakeScope({}, ["templstack-b0"]);
  scope.registration.navigationPreload = undefined;
  serve(scope, build);
  await lifecycle(scope, "activate");
  assert.deepEqual([...scope.caches.store.keys()], []);
});

// installed returns a scope whose worker has installed build b1.
const installed = async () => {
  const scope = fakeScope(allFiles());
  serve(scope, build);
  await lifecycle(scope, "install");
  scope.fetches.length = 0;
  return scope;
};

test("runtime modules come from the cache only for a page of this build", async () => {
  const scope = await installed();
  scope.fetch = async (input) => {
    scope.fetches.push(input);
    return new Response("<html>", { headers: { "X-Templstack-Page": input.url.endsWith("/new") ? "b2" : "b1" } });
  };
  const page = await fetchEvent(scope, navigation("/"), { resultingClientId: "c1" });
  assert.equal(page.headers.get("X-Templstack-Page"), "b1");
  await fetchEvent(scope, navigation("/new"), { resultingClientId: "c2" });
  assert.equal(scope.fetches.length, 2, "navigations go to the network");

  const own = await fetchEvent(scope, get("/_templstack/runtime-abc/runtime.js"), { clientId: "c1" });
  assert.equal(await own.text(), "runtime");
  assert.equal(fetchEvent(scope, get("/_templstack/runtime-abc/runtime.js"), { clientId: "c2" }), null, "a page of build b2");
  assert.equal(fetchEvent(scope, get("/_templstack/runtime-abc/runtime.js"), { clientId: "unknown" }), null, "a page the worker did not see");
  // The plain path is not listed: the worker does not answer it.
  assert.equal(fetchEvent(scope, get("/_templstack/runtime.js"), { clientId: "c1" }), null, "the plain path");
});

test("build and public files come from the cache for any page", async () => {
  const scope = await installed();
  assert.equal(await (await fetchEvent(scope, get("/_templstack/styles-abc.css"), { clientId: "x" })).text(), "css");
  assert.equal(await (await fetchEvent(scope, get("/icon.svg"))).text(), "svg");
  assert.equal(scope.fetches.length, 0);
});

test("a listed file missing from the cache comes from the network", async () => {
  const scope = await installed();
  scope.caches.store.get("templstack-b1").delete("/icon.svg");
  scope.fetch = async () => new Response("fresh");
  assert.equal(await (await fetchEvent(scope, get("/icon.svg"))).text(), "fresh");
});

test("a request after the cache was deleted goes to the network and does not create the cache again", async () => {
  const scope = await installed();
  scope.caches.store.delete("templstack-b1"); // the next build's worker activated
  scope.fetch = async () => new Response("fresh");
  assert.equal(await (await fetchEvent(scope, get("/icon.svg"))).text(), "fresh");
  assert.equal(scope.caches.store.has("templstack-b1"), false);
});

test("a request that asks for a fresh copy is not answered from the cache", async () => {
  const scope = await installed();
  for (const cache of ["no-cache", "reload", "no-store", "force-cache"]) {
    assert.equal(fetchEvent(scope, get("/icon.svg", { cache })), null, cache);
  }
  assert.notEqual(fetchEvent(scope, get("/icon.svg", { cache: "default" })), null);
});

test("the navigation preload answer is used and recorded", async () => {
  const scope = await installed();
  const preload = new Response("<html>", { headers: { "X-Templstack-Page": "b1" } });
  assert.equal(await fetchEvent(scope, navigation("/"), { resultingClientId: "c9", preloadResponse: Promise.resolve(preload) }), preload);
  assert.equal(scope.fetches.length, 0);
  assert.notEqual(fetchEvent(scope, get("/_templstack/runtime-abc/exprs.js"), { clientId: "c9" }), null);
});

test("runtime requests, other methods, ranges, queries and other origins are not answered", async () => {
  const scope = await installed();
  const unanswered = [
    get("/_templstack/call/app.save", { method: "POST", headers: { "X-Templstack-Request": "1" } }),
    get("/_templstack/shard/app.list", { method: "POST" }),
    get("/_templstack/stream/app.feed", { method: "POST" }),
    get("/other", { headers: { "X-Templstack-Navigate": "1" } }),
    // A prefetch, a GET form followed in place, a POST form the runtime sends.
    get("/other", { headers: { "X-Templstack-Navigate": "1", "X-Templstack-Prefetch": "1" } }),
    get("/search?q=a", { headers: { "X-Templstack-Navigate": "1" } }),
    get("/contact", { method: "POST", headers: { "X-Templstack-Request": "1" } }),
    get("/icon.svg", { headers: { Range: "bytes=0-9" } }),
    get("/icon.svg?v=2"),
    new Request("https://cdn.test/icon.svg"),
    get("/icon.svg", { method: "HEAD" }),
    { method: "POST", mode: "navigate", url: origin + "/form", headers: new Headers() },
  ];
  for (const request of unanswered) assert.equal(fetchEvent(scope, request, { clientId: "c1" }), null, `${request.method} ${request.url}`);
});

test("a path of the network list is left to the browser, in both slash forms and with any query", async () => {
  const scope = await installed();
  scope.fetch = async (input) => {
    scope.fetches.push(input);
    return new Response("<html>", { headers: { "X-Templstack-Page": "b1" } });
  };
  for (const path of ["/cleanup", "/cleanup/", "/cleanup?next=%2F", "/cleanup/?a=1"]) {
    assert.equal(fetchEvent(scope, navigation(path), { resultingClientId: "c1" }), null, `navigation ${path}`);
    assert.equal(fetchEvent(scope, get(path), { clientId: "c1" }), null, `GET ${path}`);
  }
  assert.equal(fetchEvent(scope, navigation("/account/sign-out/"), { resultingClientId: "c1" }), null);
  assert.equal(scope.fetches.length, 0);
  // Exact paths: no prefix, no other spelling.
  for (const path of ["/cleanup/more", "/cleanups", "/account", "/"]) {
    const answer = fetchEvent(scope, navigation(path), { resultingClientId: "c1" });
    assert.notEqual(answer, null, `navigation ${path} is answered`);
    await answer;
  }
  assert.equal(scope.fetches.length, 4);
});

test("a path of the network list is matched decoded, as the server reads it", async () => {
  const scope = await installed();
  scope.fetch = async () => new Response("<html>");
  // [address, left to the network]: decoded as Go's URL.Path, %2F included.
  const table = [
    ["/clean%75p", true],
    ["/cleanup%2F", true],
    ["/%63leanup/", true],
    ["/account%2Fsign-out", true],
    ["/clean%zzup", false], // malformed: no match; the server refuses it
    ["/cleanup%zz", false],
  ];
  for (const [path, left] of table) {
    assert.equal(fetchEvent(scope, navigation(path), { resultingClientId: "c1" }) === null, left, path);
  }
});

test("the clients of this build are forgotten when the set is full", async () => {
  const scope = await installed();
  scope.fetch = async () => new Response("<html>", { headers: { "X-Templstack-Page": "b1" } });
  for (let i = 0; i <= 256; i++) await fetchEvent(scope, navigation("/"), { resultingClientId: `c${i}` });
  assert.equal(fetchEvent(scope, get("/_templstack/runtime-abc/runtime.js"), { clientId: "c0" }), null);
  assert.notEqual(fetchEvent(scope, get("/_templstack/runtime-abc/runtime.js"), { clientId: "c256" }), null);
});

test("the removing worker skips waiting, deletes every cache and unregisters", async () => {
  const scope = fakeScope({}, ["templstack-b1", "myapp-3"]);
  remove(scope);
  await lifecycle(scope, "install");
  assert.equal(scope.skipped, 1);
  await lifecycle(scope, "activate");
  assert.deepEqual([...scope.caches.store.keys()], []);
  assert.equal(scope.unregistered, 1);
});
