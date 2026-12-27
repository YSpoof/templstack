// A fake startViewTransition for the tests of view transitions, which
// models what the runtime relies on: the update runs after the old state's
// capture (a later tick, or release() when held); a new transition skips
// the running one, whose update still runs and whose finished then
// fulfills, its ready rejecting; a failing update rejects updateCallbackDone,
// ready and finished alike.
import { Document } from "./fakeDom.mjs";

/**
 * withTransitions gives doc a startViewTransition of its own (a prototype of
 * its own, so the runtime's member cache sees it) that records each call.
 * Not held, the update runs on a later tick and the animation finishes
 * right after it. Held, release() runs the update and finish() ends the
 * animation. objects false refuses the object form, as browsers without
 * types do; throws makes both forms throw. stall models a browser that
 * renders no frame, so never captures the old page: "untilSkip" calls the
 * update only once skipTransition() is called (as the standard says),
 * "never" not even then; release() still runs it, as a late browser would.
 */
export const withTransitions = (doc, { objects = true, hold = false, throws = false, stall = null } = {}) => {
  const calls = [];
  let running = null;
  class Animating extends Document {
    startViewTransition(arg) {
      if (throws || (typeof arg !== "function" && !objects)) throw new TypeError("a function is required");
      const update = typeof arg === "function" ? arg : arg.update;
      const types = typeof arg === "function" ? null : arg.types;
      const updated = Promise.withResolvers();
      const ready = Promise.withResolvers();
      const finished = Promise.withResolvers();
      ready.promise.catch(() => {});
      finished.promise.catch(() => {});
      const record = { types, ran: false, skipped: false, failed: false, updateCallbackDone: updated.promise, ready: ready.promise, finished: finished.promise };
      /**
       * runUpdate runs the update once and reports whether it succeeded.
       */
      const runUpdate = () => {
        if (record.ran) return !record.failed;
        record.ran = true;
        try {
          update();
          updated.resolve();
          return true;
        } catch (error) {
          record.failed = true;
          updated.reject(error);
          ready.reject(error);
          finished.reject(error);
          return false;
        }
      };
      record.finish = () => {
        if (running === record) running = null;
        finished.resolve();
      };
      record.release = () => {
        if (!runUpdate()) return;
        if (!record.skipped) ready.resolve();
        if (!hold || record.skipped) record.finish();
      };
      // skip ends the animation of a transition a newer one replaced: its
      // update still runs, then finished fulfills.
      record.skip = () => {
        record.skipped = true;
        ready.reject(new DOMException("skipped", "AbortError"));
        if (record.ran) record.finish();
        else setImmediate(record.release);
      };
      record.skipTransition = () => {
        record.skipCalls = (record.skipCalls ?? 0) + 1;
        if (stall !== "never" && !record.skipped) record.skip();
      };
      if (running !== null) running.skip();
      running = record;
      calls.push(record);
      if (!hold && stall === null) setImmediate(record.release);
      return record;
    }
  }
  Object.setPrototypeOf(doc, Animating.prototype);
  return calls;
};

/**
 * optIn makes the page on screen of s (a driver fake's setup) and every page
 * parsed later carry data-templstack-transition on html, with value: the
 * swap copies html's attributes from the destination.
 */
export const optIn = (s, value = "") => {
  s.doc.documentElement.setAttribute("data-templstack-transition", value);
  const parse = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new parse().parseFromString(text);
      doc.documentElement.setAttribute("data-templstack-transition", value);
      return doc;
    }
  };
};
