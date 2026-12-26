// Holding a shard's update (add-shard-hold): templstack:beforeshard comes
// before a shard answer that changes the page is applied, and a listener
// may make the update wait with detail.hold(promise), as a pointer held on
// something inside or after the shard does by itself (press.js).
// templstack:leave (leave.js) holds the same way.

import { announce, documentOf } from "./appEvents.js";
import { pressEnds } from "./press.js";

/**
 * holdLimit (ms) bounds how long the held promises and the presses may delay
 * an update, together.
 */
export const holdLimit = 5000;

/**
 * lateReported holds, per document, the names of the events whose late
 * hold() was reported there: once each.
 */
const lateReported = new WeakMap();

/**
 * holding dispatches event name on doc through dispatch(hold) and returns
 * the thenables a listener passed to hold during the dispatch, any number
 * of them; any other value is ignored. A hold() after the dispatch does
 * nothing, and is reported with late once per document and event when dev
 * is set.
 */
export const holding = (doc, name, dev, late, dispatch) => {
  const held = [];
  let open = true;
  dispatch((value) => {
    if (open) {
      if (typeof value?.then === "function") held.push(value);
      return;
    }
    if (!dev) return;
    if (!lateReported.has(doc)) lateReported.set(doc, new Set());
    const reported = lateReported.get(doc);
    if (reported.has(name)) return;
    reported.add(name);
    console.error(late);
  });
  open = false;
  return held;
};

/**
 * holdShard dispatches templstack:beforeshard for the update of shard name,
 * instance instance, which the comment start begins, with detail { name,
 * instance, hold }. It returns null when no listener held a thenable during
 * dispatch and no pointer is held on something that comes after start, in the
 * shard or after it, where the update would move it: the caller applies the
 * update in the same task. Otherwise a promise that resolves once every held
 * promise settled (fulfilled or rejected) and no press is left there, one
 * begun meanwhile included, or once holdLimit passed, or signal,
 * the request's, aborted (a newer request, the instance released). A hold()
 * after dispatch does nothing and is reported once per document when dev is
 * set.
 */
export const holdShard = (start, name, instance, signal, dev) => {
  const late = `templstack: shard ${name}: hold() called after templstack:beforeshard was dispatched; ignored`;
  const document = documentOf(start);
  const held = holding(document, "templstack:beforeshard", dev, late, (hold) => announce(start, "templstack:beforeshard", { name, instance, hold }));
  const press = () => pressEnds(document, { start, end: null });
  if (held.length === 0 && press() === null) return null;
  const { promise, resolve } = Promise.withResolvers();
  const timer = setTimeout(resolve, holdLimit);
  signal.addEventListener("abort", resolve, { once: true });
  const next = () => {
    const ends = press();
    if (ends === null) resolve();
    else ends.then(next);
  };
  Promise.allSettled(held).then(next);
  return promise.finally(() => {
    clearTimeout(timer);
    signal.removeEventListener("abort", resolve);
  });
};
