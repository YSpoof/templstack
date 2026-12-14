// The removing service worker (design of add-service-worker, decision 7).
// ui.Assets serves it at the worker's path when no ui.ServiceWorker wrapper
// answers there: a browser that holds a worker of an earlier deploy finds
// it at its next update check (every navigation), installs it, and it
// deletes the origin's caches and unregisters itself. A failing update
// check would keep the old worker for good; this one leaves nothing.

/**
 * remove installs the removing worker's listeners on scope, the worker's
 * global scope.
 */
export const remove = (scope) => {
  scope.addEventListener("install", (event) => event.waitUntil(scope.skipWaiting()));
  scope.addEventListener("activate", (event) => {
    event.waitUntil(
      (async () => {
        // Every cache, not only the built-in worker's: an author's worker
        // names its caches freely.
        for (const key of await scope.caches.keys()) await scope.caches.delete(key);
        await scope.registration.unregister();
      })(),
    );
  });
};
