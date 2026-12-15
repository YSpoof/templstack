// Holding a shard's update (add-shard-hold): templstack:beforeshard comes
// before a shard answer that changes the page is applied, and a listener
// may make the update wait with detail.hold(promise), as a pointer held on
// a control inside the shard does. templstack:leave (leave.js) holds the
// same way.

import { announce, documentOf } from "./appEvents.js";

/**
 * holdLimit (ms) bounds how long the held promises may delay an update.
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
 * instance instance, whose start comment is node, with detail { name,
 * instance, hold }. It returns null when no listener held a thenable during
 * dispatch: the caller applies the update in the same task. Otherwise a
 * promise that resolves once every held promise settled (fulfilled or
 * rejected), holdLimit passed, or signal, the request's, aborted (a newer
 * request, the instance released). A hold() after dispatch does nothing and
 * is reported once per document when dev is set.
 */
export const holdShard = (node, name, instance, signal, dev) => {
  const late = `templstack: shard ${name}: hold() called after templstack:beforeshard was dispatched; ignored`;
  const held = holding(documentOf(node), "templstack:beforeshard", dev, late, (hold) => announce(node, "templstack:beforeshard", { name, instance, hold }));
  if (held.length === 0) return null;
  const { promise, resolve } = Promise.withResolvers();
  const timer = setTimeout(resolve, holdLimit);
  signal.addEventListener("abort", resolve, { once: true });
  Promise.allSettled(held).then(resolve);
  return promise.finally(() => {
    clearTimeout(timer);
    signal.removeEventListener("abort", resolve);
  });
};
