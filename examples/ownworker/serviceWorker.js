// The application's own service worker: the README worker of
// vite-plugin-typed-sw, with the import path of templstack's build module,
// and navigation preload turned off.
// It precaches the build's content-addressed files (buildFiles) and the
// listed ones (publicFiles), serves them from the cache, and leaves every
// other request, pages included, to the network.
import { buildFiles, publicFiles, version } from "./serviceWorkerBuild.js";

const CACHE = `myapp-${version}`;
const ASSETS = [...buildFiles, ...publicFiles];

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches
      .open(CACHE)
      .then((cache) => cache.addAll(ASSETS))
      .then(() => self.skipWaiting()),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((key) => key !== CACHE).map((key) => caches.delete(key))))
      // Off, as this worker never reads event.preloadResponse: preload is a
      // setting of the registration, which the built-in worker turns on.
      .then(() => self.registration.navigationPreload?.disable())
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  if (event.request.method !== "GET") return;
  const url = new URL(event.request.url);
  if (url.origin !== location.origin || !ASSETS.includes(url.pathname)) return;
  event.respondWith(caches.match(event.request).then((cached) => cached ?? fetch(event.request)));
});
