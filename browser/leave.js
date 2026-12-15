// Leaving a page in place (add-leave-hook): the event templstack:leave and
// the leave handlers (on.Leave, a trigger) of the page on screen. Navigation
// starts the leave once per leave, after the leave guards let it go and
// before the destination is fetched, and holds the swap until its wait has
// ended. A page may ask for its leave work to end before the fetch
// (add-leave-before-fetch): a handler with on.BeforeFetch, or a listener
// that held the event.

import { call, get } from "./dom.js";
import { holding } from "./shardHold.js";

/**
 * leaveLimit is how long a navigation waits for the leave work, in
 * milliseconds, from the start of the leave; after it the navigation goes on
 * and their calls are left to finish on their own.
 */
export const leaveLimit = 2000;

/**
 * handlers holds the leave handlers of each document: { start, beforeFetch },
 * start a function that starts one run and returns its promise (or nothing),
 * registered while its element's part of the page lives.
 */
const handlers = new WeakMap();

/**
 * addLeave registers start as a leave handler of document while owner
 * lives; beforeFetch says the destination is fetched after it.
 */
export const addLeave = (document, start, owner, beforeFetch = false) => {
  if (!handlers.has(document)) handlers.set(document, new Set());
  const set = handlers.get(document);
  const handler = { start, beforeFetch };
  set.add(handler);
  owner.onDispose(() => set.delete(handler));
};

/**
 * within returns a promise that resolves once every one of runs has settled
 * or leaveLimit has passed, or null when there is none.
 */
const within = (runs) => {
  if (runs.length === 0) return null;
  const { promise, resolve } = Promise.withResolvers();
  const timer = setTimeout(resolve, leaveLimit);
  Promise.allSettled(runs).then(() => {
    clearTimeout(timer);
    resolve();
  });
  return promise;
};

/**
 * createLeave returns the leave of document for url, in two steps.
 * announce() dispatches templstack:leave with the destination url and hold
 * (shardHold.js), once; when the page asked for its leave work first (a
 * bound handler with beforeFetch, or a held event) it starts the handlers
 * at once. start() announces if that has not happened, then starts every
 * leave handler of the page together, once. Both return { before, all }:
 * all ends once every handler and held promise has settled, before once
 * those of the work first have, each at the latest after leaveLimit; before
 * is null when the fetch does not wait. A call made while the event is
 * dispatched or the handlers start (a listener or handler that navigates)
 * gets a before that ends once that is over. A handler's failure is its own
 * (reported by its run): it ends its part of the wait like a success.
 */
export const createLeave = (document, url, dev) => {
  const before = Promise.withResolvers();
  const all = Promise.withResolvers();
  let state = "new"; // then dispatching, announced, starting, started
  let held = [];
  let first = false;
  const waits = () => {
    const waiting = first || state === "dispatching" || state === "starting";
    return { before: waiting ? before.promise : null, all: all.promise };
  };
  const start = () => {
    announce();
    if (state !== "announced") return waits();
    state = "starting";
    const runs = [...(handlers.get(document) ?? [])].map(({ start, beforeFetch }) => ({ run: start(), beforeFetch }));
    state = "started";
    before.resolve(within([...held, ...runs.filter((r) => r.beforeFetch).map((r) => r.run)]));
    all.resolve(within([...held, ...runs.map((r) => r.run)]));
    return waits();
  };
  const announce = () => {
    if (state !== "new") return waits();
    state = "dispatching";
    const window = get(document, "defaultView");
    const late = "templstack: hold() called after templstack:leave was dispatched; ignored";
    held = holding(document, "templstack:leave", dev, late, (hold) =>
      call(document, "dispatchEvent", new window.CustomEvent("templstack:leave", { detail: { url: url.href, hold } })),
    );
    first = held.length > 0 || [...(handlers.get(document) ?? [])].some((handler) => handler.beforeFetch);
    state = "announced";
    return first ? start() : waits();
  };
  return { announce, start };
};
