// Leaving a page in place (add-leave-hook): the event templstack:leave and
// the leave handlers (on.Leave, a trigger) of the page on screen. Navigation
// calls leavePage once per leave, after the leave guards let it go, and
// holds the swap until the wait it returns has ended.

import { call, get } from "./dom.js";

/**
 * leaveLimit is how long a navigation waits for the leave handlers, in
 * milliseconds; after it the navigation goes on and their calls are left to
 * finish on their own.
 */
export const leaveLimit = 2000;

/**
 * handlers holds the leave handlers of each document: each a function that
 * starts one run and returns its promise (or nothing), registered while its
 * element's part of the page lives.
 */
const handlers = new WeakMap();

/**
 * addLeave registers start as a leave handler of document while owner
 * lives.
 */
export const addLeave = (document, start, owner) => {
  if (!handlers.has(document)) handlers.set(document, new Set());
  const set = handlers.get(document);
  set.add(start);
  owner.onDispose(() => set.delete(start));
};

/**
 * leavePage dispatches templstack:leave on document with the destination
 * url, then starts every leave handler of the page together. It returns a
 * promise that resolves once they have all settled or leaveLimit has passed,
 * or null when there is none. A handler's failure is its own (reported by
 * its run): it ends its part of the wait like a success.
 */
export const leavePage = (document, url) => {
  const window = get(document, "defaultView");
  call(document, "dispatchEvent", new window.CustomEvent("templstack:leave", { detail: { url: url.href } }));
  const runs = [...(handlers.get(document) ?? [])].map((start) => start());
  if (runs.length === 0) return null;
  const { promise, resolve } = Promise.withResolvers();
  const timer = setTimeout(resolve, leaveLimit);
  Promise.allSettled(runs).then(() => {
    clearTimeout(timer);
    resolve();
  });
  return promise;
};
