// What the computation running now has read of the signals (reactive.js),
// and the kinds of signals it asks for: the runtime's own state of a page
// and storage signals.

import { nodeOf, running, sameValue, untracked } from "./reactive.js";

/**
 * reads reports whether the computation running now has read a node for
 * which wanted is true, directly or through computeds.
 */
const reads = (wanted) => {
  const visited = new Set();
  const visit = (node) => {
    for (const source of node.sources) {
      if (wanted(source)) return true;
      if (source.kind === "computed" && !visited.has(source)) {
        visited.add(source);
        if (visit(source)) return true;
      }
    }
    return false;
  };
  return running !== null && visit(running);
};

/**
 * readsAny reports whether the computation running now has read one of the
 * signals in targets, directly or through computeds.
 */
export const readsAny = (targets) => {
  const wanted = new Set(Array.from(targets, (s) => nodeOf.get(s)));
  return reads((node) => wanted.has(node));
};

/**
 * runtimeState marks signal s as the runtime's own state of a page (a
 * form's, a procedure's, a shard's), which only the browser knows: the
 * server renders it at rest, the value s is made with. It returns s.
 */
const runtimeNodes = new WeakMap(); // node -> [signal, its value at rest]
export const runtimeState = (s) => {
  runtimeNodes.set(nodeOf.get(s), [s, untracked(() => s.get())]);
  return s;
};

/**
 * readsRuntimeState reports whether the computation running now has read a
 * signal of runtimeState, directly or through computeds; with moved, only
 * one whose value is no longer its value at rest.
 */
export const readsRuntimeState = (moved = false) =>
  reads((node) => {
    const entry = runtimeNodes.get(node);
    return entry !== undefined && (!moved || !sameValue(untracked(() => entry[0].get()), entry[1]));
  });

/**
 * storedState marks signal s as a storage signal (storageState.js), whose
 * value the browser read from storage: the server rendered its initial
 * value. It returns s.
 */
const storedNodes = new WeakSet();
export const storedState = (s) => {
  storedNodes.add(nodeOf.get(s));
  return s;
};

/** isStored reports whether s is a storage signal (storedState). */
export const isStored = (s) => storedNodes.has(nodeOf.get(s));

/**
 * readsUnrendered reports whether the computation running now has read,
 * directly or through computeds, a value the server did not render: a
 * signal that shows an optimistic layer, or one of storedState.
 */
export const readsUnrendered = () => reads((node) => node.layers?.length > 0 || storedNodes.has(node));

/**
 * observed reports whether signal s is read by a live effect, directly or
 * through computeds: a computed that no effect reads any more keeps its
 * sources, but shows nothing.
 */
export const observed = (s) => {
  const visited = new Set();
  const live = (node) => {
    for (const reader of node.subscribers) {
      if (reader.kind === "effect") return true;
      if (!visited.has(reader)) {
        visited.add(reader);
        if (live(reader)) return true;
      }
    }
    return false;
  };
  return live(nodeOf.get(s));
};
