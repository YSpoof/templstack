// The document loads the runtime starts: a destination of a redirect answer
// or of ui.Go that is not shown in place, and every fallback load. The page
// stays on screen until the destination answers, so the request that
// caused the load stays pending until the page is left (follow in expr.js
// waits for it): a second click meanwhile is the one a form or a procedure
// with the drop policy refuses, and would otherwise save twice.

/**
 * releaseDelay is how long a load keeps its request pending without the
 * page being hidden: the destination answered 204, was a download, or the
 * visitor pressed Stop, and the page stays.
 */
export const releaseDelay = 30000; // ms

let latest = null; // the release of the latest load, until it settles

/**
 * documentLoadStarted records a document load of window, started just now,
 * and returns the promise of its release: the page is hidden (pagehide, so
 * a page restored from the back-forward cache is usable), or releaseDelay
 * ms passed without it. No input releases it.
 */
export const documentLoadStarted = (window) => {
  const { promise, resolve } = Promise.withResolvers();
  const release = () => {
    clearTimeout(timer);
    window.removeEventListener("pagehide", release);
    if (latest === promise) latest = null;
    resolve();
  };
  const timer = setTimeout(release, releaseDelay);
  window.addEventListener("pagehide", release);
  latest = promise;
  return promise;
};

/**
 * documentLoadPending returns the release of the latest document load not
 * released yet, or null.
 */
export const documentLoadPending = () => latest;
