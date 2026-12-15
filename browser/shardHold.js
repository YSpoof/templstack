// Holding a shard's update (add-shard-hold): templstack:beforeshard comes
// before a shard answer that changes the page is applied, and a listener
// may make the update wait with detail.hold(promise), as a pointer held on
// a control inside the shard does.

import { announce, documentOf } from "./appEvents.js";

/**
 * holdLimit (ms) bounds how long the held promises may delay an update.
 */
export const holdLimit = 5000;

/**
 * lateReported holds the documents where a late hold() was reported: once
 * each.
 */
const lateReported = new WeakSet();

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
  const held = [];
  let open = true;
  const hold = (value) => {
    if (!open) {
      const doc = documentOf(node);
      if (dev && !lateReported.has(doc)) {
        lateReported.add(doc);
        console.error(`templstack: shard ${name}: hold() called after templstack:beforeshard was dispatched; ignored`);
      }
      return;
    }
    if (typeof value?.then === "function") held.push(value);
  };
  announce(node, "templstack:beforeshard", { name, instance, hold });
  open = false;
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
