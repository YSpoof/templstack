// Fakes of the time-limit tests of shards, resources, forms, direct-upload
// hooks, code modules and page refreshes: a counting fake clock, a fetch
// whose answer's body never ends, and a count of abort listeners.
import { clock } from "./taskEnd.mjs";

/**
 * timers turns the mock timers on and counts the timers set and not yet
 * cleared or run: live(ms) those of ms milliseconds, all() every one.
 */
export const timers = (t) => {
  clock(t);
  const set = globalThis.setTimeout;
  const clear = globalThis.clearTimeout;
  const live = new Map();
  const counting = (fn, ms, ...rest) => {
    const id = set(
      (...args) => {
        live.delete(id);
        fn(...args);
      },
      ms,
      ...rest,
    );
    live.set(id, ms);
    return id;
  };
  globalThis.setTimeout = counting;
  globalThis.clearTimeout = (id) => {
    live.delete(id);
    clear(id);
  };
  t.after(() => {
    if (globalThis.setTimeout === counting) {
      globalThis.setTimeout = set;
      globalThis.clearTimeout = clear;
    }
  });
  return { live: (ms) => [...live.values()].filter((v) => v === ms).length, all: () => live.size };
};

/**
 * hangingBody returns a fetch that answers every request at once with
 * status 200, type and headers, and a body that never ends: its text()
 * rejects only when the request's signal aborts. requests holds each
 * request's init.
 */
export const hangingBody = (type, headers = {}) => {
  const requests = [];
  const fetch = (url, init) => {
    const body = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => body.reject(new DOMException("aborted", "AbortError")));
    requests.push(init);
    const get = (name) => {
      const lower = name.toLowerCase();
      if (lower === "content-type") return type;
      return Object.entries(headers).find(([key]) => key.toLowerCase() === lower)?.[1] ?? null;
    };
    return Promise.resolve({ url: "", ok: true, status: 200, redirected: false, headers: { get }, text: () => body.promise, json: () => body.promise });
  };
  return { fetch, requests };
};

/**
 * abortListeners counts, per signal, the abort listeners added and not
 * removed until the test ends: of(signal) for one, total() for all.
 */
export const abortListeners = (t) => {
  const listeners = new Map(); // signal -> Set of functions
  AbortSignal.prototype.addEventListener = function (type, fn, options) {
    if (type === "abort") listeners.set(this, (listeners.get(this) ?? new Set()).add(fn));
    return EventTarget.prototype.addEventListener.call(this, type, fn, options);
  };
  AbortSignal.prototype.removeEventListener = function (type, fn, options) {
    if (type === "abort") listeners.get(this)?.delete(fn);
    return EventTarget.prototype.removeEventListener.call(this, type, fn, options);
  };
  t.after(() => {
    delete AbortSignal.prototype.addEventListener;
    delete AbortSignal.prototype.removeEventListener;
  });
  return { of: (signal) => listeners.get(signal)?.size ?? 0, total: () => [...listeners.values()].reduce((n, set) => n + set.size, 0) };
};
