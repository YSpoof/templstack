// When a shard instance asks the server (design of add-shard-options): the
// load of a deferred or lazy shard, the delay of a debounced one, the timer
// of a polled one. The request itself is bindShard's (runtime.js); this
// module only decides when to queue it. Every timer, listener and observer
// it creates is released with the instance's owner.

import { get, listen, nextSibling, nodeType, ownerDocument, unlisten } from "./dom.js";

const elementNode = 1;

/**
 * lazyMargin is how near the viewport a lazy shard's fallback has to come.
 */
const lazyMargin = "200px";

/**
 * pollLimits bound the wait an answer's X-Templstack-Poll names, in
 * milliseconds, as the shared table does (ui.PollIn clamps to them); zero
 * stops polling.
 */
export const pollLimits = { pollMinMs: 1000, pollMaxMs: 86_400_000 };

const pollForm = /^(0|[1-9][0-9]{0,7})$/;

/**
 * pollHeaderOf returns an answer's X-Templstack-Poll, null for none.
 */
export const pollHeaderOf = (response) => response.headers.get("X-Templstack-Poll");

/**
 * maxDoublings is how often a polled shard's wait doubles after failures in
 * a row: at most 8 times its interval.
 */
const maxDoublings = 3;

/**
 * firstElement returns the first element between the comments start and
 * end, or null.
 */
const firstElement = (start, end) => {
  for (let n = nextSibling(start); n !== null && n !== end; n = nextSibling(n)) {
    if (nodeType(n) === elementNode) return n;
  }
  return null;
};

/**
 * shardTiming returns the schedule of one instance. words are its marker's
 * (readShardMarker); queue() asks for a request through the ordinary fetch,
 * quiet() for one that leaves navigation's prefetched pages (a load, a poll);
 * wait(on) marks the instance pending while a debounced change waits; idle()
 * reports whether no request is queued or under way. It gives back:
 * changed(), a signal argument changed; now(), a refresh; bound(), at the end
 * of binding; ended(ok, status, poll), the instance's latest request ended,
 * with its answer's status (0 for none) and X-Templstack-Poll (null for
 * none); pushed(done), a frame of a live shard, done called when the
 * request it caused ended (at once when it caused none). label names the
 * instance in reports; underWay() reports a request under way and none
 * queued.
 */
export const shardTiming = ({ ctx, label, start, end, words, queue, quiet, wait, idle, underWay }) => {
  const debounce = words.get("debounce");
  const every = words.get("every");
  const doc = ownerDocument(start);
  /**
   * interval is the current one: what the last successful answer's
   * X-Templstack-Poll named, else every; zero polls no more until a change,
   * a refresh or a frame of a live shard asks.
   */
  let interval = every;
  let malformedReported = false;
  const takePoll = (poll) => {
    const valid = poll !== null && pollForm.test(poll) && (poll === "0" || (Number(poll) >= pollLimits.pollMinMs && Number(poll) <= pollLimits.pollMaxMs));
    if (poll !== null && !valid && ctx.dev && !malformedReported) {
      malformedReported = true;
      console.error(`templstack: ${label}: X-Templstack-Poll ${JSON.stringify(poll.slice(0, 40))} ignored; it is 0 or whole milliseconds from ${pollLimits.pollMinMs} to ${pollLimits.pollMaxMs}`);
    }
    interval = valid ? Number(poll) : every;
  };

  let debounceTimer = null;
  /**
   * stopWaiting ends a debounced wait: the request goes out with the latest
   * values instead, and the instance stays pending throughout.
   */
  const stopWaiting = () => {
    if (debounceTimer === null) return;
    clearTimeout(debounceTimer);
    debounceTimer = null;
    queue();
    wait(false);
  };

  let observer = null;
  const stopObserving = () => {
    observer?.disconnect();
    observer = null;
  };

  // Polling: the next poll d after the last request ended, longer after
  // failures; one that comes due while the document is hidden waits for it
  // to show.
  let pollTimer = null;
  let failures = 0;
  let due = false;
  /**
   * spread is how much later than the interval the first poll comes, a
   * random part of a tenth of it, so the instances of many tabs and of one
   * page do not poll in step.
   */
  let spread = every === undefined ? 0 : Math.floor(Math.random() * (every / 10));
  let polling = false; // started: after binding, or after a load
  /**
   * refused: the last request was answered with a 4xx other than 408 and
   * 429 (signed out, gone): no poll until a change or a refresh.
   */
  let refused = false;
  const hidden = () => doc !== null && get(doc, "visibilityState") === "hidden";
  const poll = () => {
    pollTimer = null;
    if (hidden()) {
      due = true;
      return;
    }
    // A request queued or under way, or a debounced change: its end
    // schedules the next poll.
    if (idle() && debounceTimer === null) quiet();
  };
  const schedule = () => {
    clearTimeout(pollTimer);
    pollTimer = null;
    if (every === undefined || interval === 0 || !polling || refused || ctx.owner.disposed) return;
    pollTimer = setTimeout(poll, interval * 2 ** Math.min(failures, maxDoublings) + spread);
    spread = 0;
  };
  const shown = () => {
    if (!due || hidden()) return;
    due = false;
    if (idle() && debounceTimer === null) quiet();
  };

  /**
   * Frames of a live shard: pushDone ends the request a frame caused,
   * pushAfter asks for one more after the request under way.
   */
  let pushDone = null;
  let pushAfter = null;
  const endPush = () => {
    const done = pushDone;
    pushDone = null;
    done?.();
  };

  ctx.owner.onDispose(() => {
    endPush();
    pushAfter?.();
    pushAfter = null;
    clearTimeout(debounceTimer);
    debounceTimer = null;
    clearTimeout(pollTimer);
    pollTimer = null;
    stopObserving();
    if (every !== undefined && doc !== null) unlisten(doc, "visibilitychange", shown);
  });

  /**
   * loadContent asks for a deferred or lazy shard's content; polling starts
   * after it.
   */
  const loadContent = () => {
    stopObserving();
    polling = every !== undefined;
    quiet();
  };

  /**
   * observe loads a lazy shard when its fallback's first element comes near
   * the viewport; without one, or without IntersectionObserver, at once.
   */
  const observe = () => {
    const target = firstElement(start, end);
    const Observer = globalThis.IntersectionObserver;
    if (target === null || typeof Observer !== "function") {
      loadContent();
      return;
    }
    observer = new Observer(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) loadContent();
      },
      { rootMargin: lazyMargin },
    );
    observer.observe(target);
  };

  /**
   * unseen reports a lazy shard waiting for its first load: it has nothing
   * rendered to render again, so a refresh or an argument change sends
   * nothing; the load carries the values of its moment.
   */
  const unseen = () => observer !== null;

  return {
    changed: () => {
      if (unseen()) return;
      refused = false;
      if (debounce === undefined) {
        queue();
        return;
      }
      clearTimeout(debounceTimer);
      if (debounceTimer === null) wait(true);
      debounceTimer = setTimeout(() => {
        debounceTimer = null;
        queue();
        wait(false);
      }, debounce);
    },
    now: () => {
      if (unseen()) return;
      refused = false;
      if (debounceTimer !== null) stopWaiting();
      else queue();
    },
    /**
     * ride tells whether the instance sends its request inside a
     * mutation's now (runtime.js ride): not a lazy one not seen yet; a
     * debounced change's wait ends without a request of its own.
     */
    ride: () => {
      if (unseen()) return false;
      refused = false;
      if (debounceTimer !== null) {
        clearTimeout(debounceTimer);
        debounceTimer = null;
        wait(false);
      }
      return true;
    },
    bound: () => {
      if (every !== undefined && doc !== null) listen(doc, "visibilitychange", shown);
      if (words.has("defer")) loadContent();
      else if (words.has("lazy")) observe();
      else {
        polling = every !== undefined;
        schedule();
      }
    },
    pushed: (done) => {
      // Nothing seen to render again, or a request queued or waiting that
      // carries the latest values: nothing more to send.
      if (ctx.owner.disposed || unseen() || debounceTimer !== null || (!idle() && !underWay())) {
        done();
        return;
      }
      // The request under way may already carry the change: not aborted,
      // one more follows it, whatever the number of frames.
      if (underWay()) {
        if (pushAfter === null) pushAfter = done;
        else done();
        return;
      }
      endPush();
      pushDone = done;
      refused = false;
      quiet();
    },
    ended: (ok, status = 0, poll = null) => {
      endPush();
      failures = ok ? 0 : failures + 1;
      if (ok && every !== undefined) takePoll(poll);
      refused = status >= 400 && status < 500 && status !== 408 && status !== 429;
      polling = polling || (every !== undefined && observer === null);
      schedule();
      if (pushAfter !== null && !ctx.owner.disposed) {
        pushDone = pushAfter;
        pushAfter = null;
        quiet();
      }
    },
  };
};
