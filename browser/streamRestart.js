// Restarting streams (add-lasting-streams): Each of a stream declared with
// ui.Restart starts it again after it ends or fails, after a wait that
// grows while attempts keep failing. The request of one attempt and the
// policy's turn are procedure.js's; this module decides when to ask again.

import { get, listen, unlisten } from "./dom.js";
import { backoff, finalStatus } from "./liveRetry.js";
import { led, retold, unled as newsLed } from "./stale.js";

/**
 * restartTiming: the first wait and the ceiling it doubles up to, with a
 * random part of at most a tenth (liveRetry.js backoff), so the pages a
 * server's restart cut off do not come back in step; how long an answer
 * has to stay open to bring the wait back to the first; and the span the
 * wait after the server's end is spread over, so the pages of a restarted
 * server do not all come back in the same second.
 */
const restartTiming = { wait: { first: 1000, max: 30_000 }, openMs: 30_000, downMs: 5000 };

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
 * markWhileShown returns a mark that hiding doc clears: { get, set, end },
 * end once it is of no more use. It is never set on a hidden page.
 */
const markWhileShown = (doc) => {
  let marked = false;
  const hidden = () => doc !== null && get(doc, "visibilityState") === "hidden";
  const changed = () => (marked &&= !hidden());
  if (doc !== null) listen(doc, "visibilitychange", changed);
  return {
    get: () => marked,
    set: (on) => (marked = on && !hidden()),
    end: () => doc !== null && unlisten(doc, "visibilitychange", changed),
  };
};

/**
 * restarting runs attempt(opened, causeNow) until the stream stops for good, and
 * returns the answer of an attempt that redirects, with unled: whether it is
 * not followed, as another tab's news led to it (stale.js): to the first
 * attempt (unled), and none opened since, or to the end of the live connection
 * the last open one rode (an error's cutByNews), while the page stayed shown and
 * that function tells that no loss came since: either would have cut the stream
 * without the news. attempt makes one
 * request; it calls opened when the answer is a stream; causeNow() is, as
 * it sends, its cause: not followed as above, and muted when
 * the attempt before it ended with an error byNews (its own
 * answer told of a session change, which ended it: liveStreams.js) and the
 * page stayed shown since: this one's answer is then no news of a change
 * (stale.js muted), or tabs would call each other in a loop. halted()
 * gives the stop error of an Each no longer wanted; signal aborts with it. busy is
 * the page's busy count of the Each, { on, off }; failed(text) sets
 * Failed(); announce(error) dispatches templstack:error, once for each run
 * of failed attempts. A failure that stops for good is thrown, marked
 * announced when its run was announced already; the function's own error
 * and a stop are thrown as they are. The end of the server (a ["shutdown"]
 * frame) is no failure: the stream starts again quietly, after a wait
 * spread over restartTiming.downMs; nor is the planned end of the live
 * connection an attached stream rode (its reconnect, the page hidden), after
 * which it starts again once the page is shown: at once after an attempt
 * that stayed open restartTiming.openMs, else after the growing wait.
 */
export const restarting = async (stream) => {
  const [byNews, cutByNews] = [markWhileShown(stream.doc), markWhileShown(stream.doc)];
  try {
    return await run(stream, byNews, cutByNews);
  } finally {
    byNews.end();
    cutByNews.end();
  }
};

const run = async ({ attempt, unled, halted, signal, doc, busy, failed, announce }, byNews, cutByNews) => {
  let firstUnled = unled; // until an attempt opened
  let stands = () => false; // of the error that set cutByNews
  const notLed = () => firstUnled || (cutByNews.get() && stands());
  const causeNow = () => (byNews.get() ? retold : led) | (notLed() ? newsLed : led);
  let n = 0;
  let quiet = false; // a failure of this run of failures was announced
  for (;;) {
    let openedAt = null;
    let down = false; // the attempt ended with the server's end
    let planned = false; // the attempt ended with its live connection's planned end
    try {
      const answer = await attempt(() => {
        openedAt = Date.now();
        firstUnled = false;
        cutByNews.set(false);
        busy.off();
        failed("");
        quiet = false;
      }, causeNow);
      byNews.set(false);
      if (answer.redirect !== undefined) return { ...answer, unled: notLed() };
    } catch (error) {
      byNews.set(error?.byNews === true);
      if (error?.cutByNews !== undefined) {
        cutByNews.set(true);
        stands = error.cutByNews;
      }
      if (error?.short === undefined || halted()) throw error;
      if (finalStatus(error.status)) throw Object.assign(error, { announced: quiet });
      down = error.serverEnded === true;
      planned = error.planned === true;
      if (!down && !planned) {
        failed(error.short);
        if (!quiet) announce(error);
        quiet = true;
      }
    }
    busy.off();
    const lasted = openedAt !== null && Date.now() - openedAt >= restartTiming.openMs;
    if (down || lasted) n = 0;
    // A planned end restarts at once only after an attempt that lasted:
    // one whose own start ends its connection (a session started anew at
    // each attach) would loop.
    let wait = 0;
    if (down) wait = Math.floor(Math.random() * restartTiming.downMs);
    else if (!planned || !lasted) wait = backoff(restartTiming.wait, n++);
    await pause(wait, doc, signal);
    const stop = halted();
    if (stop) throw stop;
    busy.on();
  }
};
