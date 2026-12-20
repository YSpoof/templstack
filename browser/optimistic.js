// Runs of handlers and Effect functions, and when their optimistic layers
// end (add-optimistic, design decision 4): once the run has ended, after the
// update that applies its last writes, and once every shard request pending
// at that moment has ended. The page then goes from the guess straight to
// what the run wrote, or what a shard render brought.

import { listen } from "./dom.js";
import { createRun, endLayeredRuns, endRun, whenFlushed } from "./reactive.js";

/**
 * instances holds the request lives of the document's bound shard instances.
 * A document shows one page at a time, and a handler knows its owner, not
 * its page: the snapshot is the document's.
 */
const instances = new Set();

/**
 * requestLife returns the request life of one shard instance, owned by
 * owner: queued() where the instance becomes pending, sent(promise) where it
 * sends, with the promise that settles when the request has ended
 * (answered, failed, refused, not sent, or aborted by a newer one); sent
 * returns that promise; dropped() where the instance stops waiting without
 * sending (a change covered by the request under way, or by the content
 * shown): the request queued() stood for ends with the one under way, at
 * once without one. A request still pending when owner is released has ended.
 */
export const requestLife = (owner) => {
  let queued = null; // the request pending and not sent yet
  let underWay = null; // the request sent and not ended yet
  const life = { waiting: () => (queued ?? underWay)?.promise ?? null };
  instances.add(life);
  owner.onDispose(() => {
    instances.delete(life);
    queued?.resolve();
    underWay?.resolve();
  });
  return {
    queued() {
      queued ??= Promise.withResolvers();
    },
    sent(promise) {
      const mine = queued ?? Promise.withResolvers();
      queued = null;
      underWay = mine;
      const ended = () => {
        mine.resolve();
        if (underWay === mine) underWay = null;
      };
      Promise.resolve(promise).then(ended, ended);
      return promise;
    },
    dropped() {
      queued?.resolve(underWay?.promise);
      queued = null;
    },
  };
};

/**
 * waitLimit is how long layers wait for the shard requests of their moment,
 * in milliseconds: a request that never answers must not keep every guess
 * of the page for ever. The runtime reports a stuck effect after as long.
 */
const waitLimit = 30_000;

/**
 * settled resolves once every promise of pending has settled, or after
 * waitLimit.
 */
const settled = (pending) => {
  const { promise, resolve } = Promise.withResolvers();
  const timer = pending.length === 0 ? null : setTimeout(resolve, waitLimit);
  Promise.all(pending).then(() => {
    clearTimeout(timer);
    resolve();
  });
  return promise;
};

/**
 * withRun starts one handler invocation or Effect execution: start(run)
 * calls it with its run and returns its result, a promise when it awaits.
 * withRun returns that result. When it has settled and the update after it
 * is over, the run's layers end once the shard requests pending then have
 * ended; a run without a layer ends at once, with nothing to wait for.
 */
export const withRun = (start) => {
  const run = createRun();
  const ended = () => {
    if (run.signals.size === 0) return;
    whenFlushed(() => {
      const pending = [...instances].map((life) => life.waiting()).filter((p) => p !== null);
      settled(pending).then(() => endRun(run));
    });
  };
  try {
    const result = start(run);
    if (typeof result?.then === "function") result.then(ended, ended);
    else ended();
    return result;
  } catch (error) {
    ended();
    throw error;
  }
};

/**
 * restoredFrom ends every layer when view shows its page again from the
 * back-forward cache: the runs that set them were frozen with the page and
 * may never end.
 */
export const restoredFrom = (view) =>
  listen(view, "pageshow", (event) => {
    if (event.persisted === true) endLayeredRuns();
  });

if (typeof window !== "undefined") restoredFrom(window);
