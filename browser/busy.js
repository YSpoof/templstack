// The page-wide mark of the runtime's requests (add-runtime-events):
// data-templstack-busy on the html element once requests have been under way
// without a break for busyDelay ms, until none is, so CSS can show a bar. A
// request that ends sooner shows nothing. Navigation in place has its own
// mark, data-templstack-pending (navigatePage.js).

import { get } from "./dom.js";
import { documentOf } from "./appEvents.js";
import { clearMark, setMark } from "./current.js";

export const busyAttribute = "data-templstack-busy";
export const busyDelay = 200; // ms

/**
 * The count of each document: requests under way, the timer of the mark,
 * and the ends handed over to a navigation (handOver).
 */
const counts = new WeakMap(); // document -> { count, timer, handed }

const stateOf = (doc) => {
  let state = counts.get(doc);
  if (state === undefined) counts.set(doc, (state = { count: 0, timer: null, handed: new Set() }));
  return state;
};

/**
 * countRequest counts one request of the page of node, a document or a node
 * in it, from now. It returns the function that ends the count; calling it
 * again does nothing.
 */
export const countRequest = (node) => {
  const doc = documentOf(node);
  const state = stateOf(doc);
  if (state.count++ === 0) {
    state.timer = setTimeout(() => {
      state.timer = null;
      const root = get(doc, "documentElement");
      if (root !== null) setMark(root, busyAttribute, "");
    }, busyDelay);
  }
  let ended = false;
  const end = () => {
    if (ended) return;
    ended = true;
    state.handed.delete(end);
    if (--state.count > 0) return;
    clearTimeout(state.timer);
    state.timer = null;
    const root = get(doc, "documentElement");
    if (root !== null) clearMark(root, busyAttribute, "");
  };
  return end;
};

/**
 * handOver passes the count of a request that follows a redirect to the
 * navigation in place it starts: end runs once the navigation's own mark is
 * on the html element (navigationMarked), in the same task, so the two marks
 * neither show together nor leave a gap. The request's own end, when the
 * navigation is over sooner, still ends it.
 */
export const handOver = (node, end) => stateOf(documentOf(node)).handed.add(end);

/**
 * navigationMarked is told by the navigation that its mark is on the html
 * element of doc: the counts handed over to it end.
 */
export const navigationMarked = (doc) => {
  const { handed } = stateOf(doc);
  const ends = [...handed];
  handed.clear();
  for (const end of ends) end();
};
