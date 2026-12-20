// The built-in service worker (design of add-service-worker, decision 4).
// The worker ui.ServiceWorker serves imports the build module and calls
// serve(self, build). It precaches the build's files and the application's
// listed ones, serves those from its cache, and nothing else: pages,
// procedure calls, shard requests, streams and page fetches go to the
// network as without a worker. It answers no request to a path of the
// build's network list, so the browser makes it itself.
//
// The runtime's modules keep their names across builds, so they are served
// from the cache only to a page of this worker's build: a navigation whose
// answer names that build in X-Templstack-Page adds its client to a set. A
// page of a newer build, loaded while this worker still controls the tab,
// gets its modules from the network; a worker restarted with an empty set
// only makes requests.

const pageHeader = "X-Templstack-Page";

/**
 * prefix starts the name of every cache of the built-in worker; activation
 * deletes the others with it, never another cache of the origin.
 */
export const prefix = "templstack-";

/**
 * maxClients bounds the set of clients of this build: when full it is
 * emptied, which costs requests, never a wrong file.
 */
const maxClients = 256;

/**
 * refusal returns why a public file's answer may not be cached, or "": it
 * must be a plain answer of a static file, not a page, a redirect or
 * anything private or varying with the visitor's credentials.
 */
export const refusal = (response) => {
  const control = response.headers.get("Cache-Control") ?? "";
  const vary = response.headers.get("Vary") ?? "";
  if (!response.ok) return `status ${response.status}`;
  if (response.redirected) return "redirected";
  if (response.headers.get(pageHeader) !== null) return "a page";
  if (/\b(no-store|private)\b/i.test(control)) return `Cache-Control: ${control}`;
  if (/\b(cookie|authorization)\b|\*/i.test(vary)) return `Vary: ${vary}`;
  return "";
};

/**
 * precache fills the cache name with the build's files, each fetched with
 * its integrity, and the public files, each checked. Any failure removes
 * the cache and fails, naming the path.
 */
const precache = async (scope, name, { buildFiles, runtimeFiles, publicFiles, integrity }) => {
  const cache = await scope.caches.open(name);
  const put = async (path, check, init) => {
    const response = await scope.fetch(path, { cache: "no-cache", ...init }).catch((error) => {
      throw new Error(`templstack: ${path} cannot be precached: ${error.message}`);
    });
    const reason = check(response);
    if (reason !== "") throw new Error(`templstack: ${path} cannot be precached: ${reason}`);
    await cache.put(path, response);
  };
  const ok = (response) => (response.ok ? "" : `status ${response.status}`);
  try {
    await Promise.all([
      ...[...buildFiles, ...runtimeFiles].map((path) => put(path, ok, { integrity: integrity[path] ?? "" })),
      // Without cookies: a public file is the same for every visitor, and
      // one that answers per visitor must not land in a shared cache. Past
      // the HTTP cache too, which is not keyed by credentials: a 304 would
      // hand over a body stored from a request with cookies. Fetched once
      // per build.
      ...publicFiles.map((path) => put(path, refusal, { cache: "no-store", credentials: "omit" })),
    ]);
  } catch (error) {
    console.error(error.message);
    await scope.caches.delete(name);
    throw error;
  }
};

/**
 * removeOthers deletes the caches of other builds.
 */
const removeOthers = async (scope, name) => {
  for (const key of await scope.caches.keys()) {
    if (key.startsWith(prefix) && key !== name) await scope.caches.delete(key);
  }
};

/**
 * networkPath returns the address's path as an entry of the network list
 * names it: decoded, %2F too, as Go's URL.Path, which the server serves
 * (a handler may serve /clean%75p as /cleanup), and without a trailing
 * slash, the root aside; "" for a malformed escape, which the server
 * refuses. It matches every address a decodeURI reading would, since an
 * entry holds no %.
 */
const networkPath = (pathname) => {
  try {
    return decodeURIComponent(pathname).replace(/(.)\/$/, "$1");
  } catch {
    return "";
  }
};

/**
 * serve installs the built-in worker's listeners on scope, the worker's
 * global scope, for build, the build module's exports.
 */
export const serve = (scope, build) => {
  const name = prefix + build.version;
  const anyPage = new Set([...build.buildFiles, ...build.publicFiles]);
  const thisBuild = new Set(build.runtimeFiles);
  // Paths left to the network, matched with or without a trailing slash.
  const network = new Set(build.network);
  const clients = new Set();

  const navigate = async (event) => {
    const response = (await event.preloadResponse) ?? (await scope.fetch(event.request));
    if (event.resultingClientId && response.headers.get(pageHeader) === build.version) {
      if (clients.size >= maxClients) clients.clear();
      clients.add(event.resultingClientId);
    }
    return response;
  };

  // match by name, not open: open would create the cache again after the
  // next build's worker deleted it.
  const fromCache = async (path, request) => (await scope.caches.match(path, { cacheName: name })) ?? scope.fetch(request);

  scope.addEventListener("install", (event) => {
    event.waitUntil(precache(scope, name, build).then(() => scope.skipWaiting()));
  });
  scope.addEventListener("activate", (event) => {
    event.waitUntil(
      (async () => {
        await removeOthers(scope, name);
        await scope.registration.navigationPreload?.enable();
      })(),
    );
  });
  scope.addEventListener("fetch", (event) => {
    const { request } = event;
    if (request.method !== "GET") return;
    const url = new URL(request.url);
    // A page whose answer resets the site (Clear-Site-Data) unregisters and
    // stops this worker: answering its navigation, it would never finish.
    if (network.has(networkPath(url.pathname))) return;
    if (request.mode === "navigate") {
      event.respondWith(navigate(event));
      return;
    }
    // A request that asks for a fresh copy (cache mode other than default)
    // gets one.
    if (url.origin !== scope.location.origin || url.search !== "" || request.cache !== "default" || request.headers.has("Range")) return;
    const path = url.pathname;
    if (anyPage.has(path) || (thisBuild.has(path) && clients.has(event.clientId))) event.respondWith(fromCache(path, request));
  });
};
