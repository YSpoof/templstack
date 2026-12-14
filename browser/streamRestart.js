// Restarting streams (add-lasting-streams): Each of a stream declared with
// ui.Restart starts it again after it ends or fails, after a wait that
// grows while attempts keep failing. The request of one attempt and the
// policy's turn are procedure.js's; this module decides when to ask again.

import { get, listen, unlisten } from "./dom.js";

/**
 * restartTiming: the first wait, the ceiling it doubles up to, how long an
 * answer has to stay open to bring the wait back to the first, and the
 * span the wait after the server's end is spread over, so the pages of a
 * restarted server do not all come back in the same second.
 */
const restartTiming = { firstMs: 1000, ceilingMs: 30_000, openMs: 30_000, downMs: 5000 };

/**
 * refused reports an answer status that asking again will not change: a
 * 4xx other than 408 and 429, the rule of a polled shard (shardTiming.js).
 */
const refused = (status) => status >= 400 && status < 500 && status !== 408 && status !== 429;

/**
 * waitAfter returns the wait after n attempts in a row that did not stay
 * open, with a random part of at most a tenth, so the pages a server's
 * restart cut off do not come back in step.
 */
const waitAfter = (n) => {
  const wait = Math.min(restartTiming.firstMs * 2 ** n, restartTiming.ceilingMs);
  return wait + Math.floor(Math.random() * (wait / 10));
};

/**
 * pause resolves after ms, and not before doc is shown when it is hidden
 * then, or at once when signal aborts.
 */
const pause = (ms, doc, signal) => {
  const { promise, resolve } = Promise.withResolvers();
  const hidden = () => doc !== null && get(doc, "visibilityState") === "hidden";
  let elapsed = false;
  let timer = null;
  const done = () => {
    clearTimeout(timer);
    if (doc !== null) unlisten(doc, "visibilitychange", shown);
    signal.removeEventListener("abort", done);
    resolve();
  };
  const shown = () => {
    if (elapsed && !hidden()) done();
  };
  if (signal.aborted) {
    resolve();
    return promise;
  }
  signal.addEventListener("abort", done);
  if (doc !== null) listen(doc, "visibilitychange", shown);
  timer = setTimeout(() => {
    elapsed = true;
    shown();
  }, ms);
  return promise;
};

/**
 * restarting runs attempt(opened) until the stream stops for good, and
 * returns the answer of an attempt that redirects. attempt makes one
 * request; it calls opened when the answer is a stream. halted() gives the
 * stop error of an Each no longer wanted; signal aborts with it. busy is
 * the page's busy count of the Each, { on, off }; failed(text) sets
 * Failed(); announce(error) dispatches templstack:error, once for each run
 * of failed attempts. A failure that stops for good is thrown, marked
 * announced when its run was announced already; the function's own error
 * and a stop are thrown as they are. The end of the server (a ["shutdown"]
 * frame) is no failure: the stream starts again quietly, after a wait
 * spread over restartTiming.downMs.
 */
export const restarting = async ({ attempt, halted, signal, doc, busy, failed, announce }) => {
  let n = 0;
  let quiet = false; // a failure of this run of failures was announced
  for (;;) {
    let openedAt = null;
    let down = false; // the attempt ended with the server's end
    try {
      const answer = await attempt(() => {
        openedAt = Date.now();
        busy.off();
        failed("");
        quiet = false;
      });
      if (answer.redirect !== undefined) return answer;
    } catch (error) {
      if (error?.short === undefined || halted()) throw error;
      if (refused(error.status)) throw Object.assign(error, { announced: quiet });
      down = error.serverEnded === true;
      if (!down) {
        failed(error.short);
        if (!quiet) announce(error);
        quiet = true;
      }
    }
    busy.off();
    if (down || (openedAt !== null && Date.now() - openedAt >= restartTiming.openMs)) n = 0;
    const wait = down ? Math.floor(Math.random() * restartTiming.downMs) : waitAfter(n++);
    await pause(wait, doc, signal);
    const stop = halted();
    if (stop) throw stop;
    busy.on();
  }
};
