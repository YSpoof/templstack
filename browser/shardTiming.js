// When a shard instance asks the server (design of add-shard-options): the
// load of a deferred or lazy shard, the wait of a change (the end of its
// task, or a debounced one's delay), the timer of a polled one. The request itself is shardSend.js's; this module only
// decides when to queue it. Every timer, listener and observer
// it creates is released with the instance's owner.

import { elementNode, get, listen, nextSibling, nodeType, ownerDocument, unlisten } from "./dom.js";
import { backoff, finalStatus, readRetries, readWaits } from "./liveRetry.js";
import { bindingCause, led, news } from "./stale.js";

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
 * reread returns the answer of send(), a request that only reads (a shard's,
 * a resource's). One that got no answer, its fetch rejected with a TypeError
 * (Chrome fails the requests still connecting when a network interface of
 * the machine changes), is sent again after a wait (liveRetry.js
 * readWaits), at most readRetries times, while signal is not aborted and
 * wanted() holds; then its failure is thrown, as any other is. An answer of
 * any status is an answer: it is returned.
 */
export const reread = async (send, signal, wanted = () => true) => {
  for (let n = 0; ; n++) {
    try {
      return await send();
    } catch (error) {
      if (!(error instanceof TypeError) || n === readRetries || signal.aborted) throw error;
      await pause(backoff(readWaits, n), signal);
      if (signal.aborted || !wanted()) throw error;
    }
  }
};

/**
 * pause waits ms, or until signal aborts.
 */
const pause = (ms, signal) => {
  const { promise, resolve } = Promise.withResolvers();
  const end = () => {
    clearTimeout(timer);
    signal.removeEventListener("abort", end);
    resolve();
  };
  const timer = setTimeout(end, ms);
  signal.addEventListener("abort", end);
  return promise;
};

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
 * (readShardMarker); queue(cause) asks for a request through the ordinary fetch,
 * quiet(cause) for one that leaves navigation's prefetched pages (a load, a poll),
 * cause being stale.js's;
 * wait(on) marks the instance pending while a change waits; idle()
 * reports whether no request is queued or under way. It gives back:
 * changed(), a signal argument changed; now(), a refresh; bound(), at the end
 * of binding; ended(ok, status, poll), the instance's latest request ended,
 * with its answer's status (0 for none) and X-Templstack-Poll (null for
 * none); pushed(done, again, cause), a frame of a live shard, done called when the
 * request it caused ended or its answer is held (at once when it caused
 * none), again(cause) when one more is to follow the request under way; held(), the
 * answer of the request under way waits (shardHold.js). label names the
 * instance in reports; underWay() reports a request under way and none
 * queued; resting() reports that the request under way waits to be sent
 * again (reread); covered() reports a request queued, or the latest sent,
 * that carries the arguments' current values; dropped() reports a change's
 * wait ended for a request that covers it, with no request of its own.
 */
export const shardTiming = ({ ctx, label, start, end, words, queue, quiet, wait, dropped = () => {}, idle, underWay, resting = () => false, covered }) => {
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
   * owed: something skipped for the debounced wait under way (a poll, a
   * frame), which trusts the wait's request to carry it. Only what nothing
   * under way carries is owed: with a request in flight (not resting), a
   * poll waits for its end and a frame is followed once after it.
   */
  let owed = false;
  let waitCause = news; // of all the wait's request carries
  const joinWait = (cause) => (waitCause &= cause);
  /**
   * inFlight reports a request under way that is not waiting to be sent
   * again: its end schedules the next poll and sends a frame's follow-up.
   */
  const inFlight = () => underWay() && !resting();
  /**
   * sendNow asks for a request that leaves after the frames that asked for
   * one more: it carries them.
   */
  const sendNow = (cause) => queue(takeAfter(cause));
  /**
   * sendWaiting sends a debounced wait's request, and the instance stays
   * pending throughout.
   */
  const sendWaiting = () => {
    clearTimeout(debounceTimer);
    debounceTimer = null;
    sendNow(waitCause);
    wait(false);
  };
  /**
   * stopWaiting ends a debounced wait: the request goes out with the latest
   * values instead.
   */
  const stopWaiting = () => {
    if (debounceTimer !== null) sendWaiting();
  };
  /**
   * endWait ends a debounced wait without a request of its own.
   */
  const endWait = () => {
    if (debounceTimer === null) return;
    clearTimeout(debounceTimer);
    debounceTimer = null;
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
   * refused: the last request was answered with a final status
   * (liveRetry.js finalStatus): no poll until a change or a refresh.
   */
  let refused = false;
  const hidden = () => doc !== null && get(doc, "visibilityState") === "hidden";
  /**
   * ask sends a poll now. A request queued or in flight schedules the next
   * poll at its end; else a debounced wait's request does, and owes it.
   */
  const ask = () => {
    if (debounceTimer === null) {
      if (idle()) quiet();
    } else if (idle() || resting()) {
      owed = true;
      joinWait(led);
    }
  };
  const poll = () => {
    pollTimer = null;
    if (hidden()) {
      due = true;
      return;
    }
    ask();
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
    ask();
  };

  /**
   * Frames of a live shard: pushDone gives back the place of the request a
   * frame caused, pushAfter asks for one more after the request under way,
   * which holds no place until its turn.
   */
  let pushDone = null;
  let pushAfter = null;
  let afterCause = news; // of pushAfter
  /**
   * takeAfter returns the cause of a request of cause that takes the place of
   * the one more the frames asked for.
   */
  const takeAfter = (cause) => {
    const both = cause & afterCause;
    pushAfter = null;
    afterCause = news;
    return both;
  };
  const endPush = () => {
    const done = pushDone;
    pushDone = null;
    done?.();
  };

  ctx.owner.onDispose(() => {
    endPush();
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
    quiet(ctx.cause ?? led);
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
      // A request already carries the new values: a refresh of the same
      // turn, or a change undone while waiting. A covered change sends
      // nothing only when nothing else was folded into its wait: one owed
      // sends the waiting request after all.
      if (covered()) {
        joinWait(bindingCause(start));
        if (owed) stopWaiting();
        else {
          endWait();
          dropped();
        }
        return;
      }
      refused = false;
      // A change waits for the end of its task (0 ms), or for its debounce:
      // every listener of the event has run by then, so their changes make
      // one request. The instance is pending from the change.
      clearTimeout(debounceTimer);
      if (debounceTimer === null) {
        owed = false;
        waitCause = news;
        wait(true);
      }
      joinWait(bindingCause(start));
      debounceTimer = setTimeout(sendWaiting, debounce ?? 0);
    },
    now: () => {
      if (unseen()) return;
      refused = false;
      const cause = bindingCause(start);
      joinWait(cause);
      if (debounceTimer !== null) stopWaiting();
      else sendNow(cause);
    },
    /**
     * ride tells whether the instance sends its request inside a
     * mutation's now (shardSend.js ride): not a lazy one not seen yet; a
     * debounced change's wait ends without a request of its own.
     */
    ride: () => {
      if (unseen()) return false;
      refused = false;
      endWait();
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
    held: endPush,
    pushed: (done, again, cause) => {
      // Nothing seen to render again, or a request queued that carries the
      // latest values: nothing more to send.
      const queued = !idle() && !underWay();
      if (ctx.owner.disposed || unseen() || queued) {
        if (queued) queue(cause);
        done();
        return;
      }
      // The request in flight may already carry the change: not aborted,
      // one more follows it, whatever the number of frames (a debounced
      // wait's request that replaces it carries them).
      if (inFlight()) {
        pushAfter = again;
        afterCause &= cause;
        done();
        return;
      }
      // Else a debounced wait's request carries it, and owes it.
      if (debounceTimer !== null) {
        owed = true;
        joinWait(cause);
        done();
        return;
      }
      // One that waits to be sent again carries nothing yet: the frame's
      // goes now, in its place, and also covers the one more an earlier
      // frame asked for.
      endPush();
      pushDone = done;
      refused = false;
      quiet(takeAfter(cause));
    },
    ended: (ok, status = 0, poll = null) => {
      endPush();
      failures = ok ? 0 : failures + 1;
      if (ok && every !== undefined) takePoll(poll);
      refused = finalStatus(status);
      polling = polling || (every !== undefined && observer === null);
      schedule();
      // Read after endPush: the place it gave back may have gone to this
      // instance, whose request then carries the frames.
      const again = pushAfter;
      again?.(takeAfter(news));
    },
  };
};
