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
 * the ends handed over to a navigation (handOver), the work among the
 * requests (countRequest) by its end, and what is told of its ends (onWork).
 */
const counts = new WeakMap(); // document -> { count, timer, handed, work, told }

const stateOf = (doc) => {
  let state = counts.get(doc);
  if (state === undefined) counts.set(doc, (state = { count: 0, timer: null, handed: new Set(), work: new Map(), told: new Set() }));
  return state;
};

/**
 * countRequest counts one request of the page of node, a document or a node
 * in it, from now. It returns the function that ends the count; calling it
 * again does nothing. owner is given for work of the visitor's, a procedure
 * call or a form's submission with its uploads: the part of the page whose
 * release aborts it, with name, what development mode calls it (workOf).
 */
export const countRequest = (node, owner = null, name = "") => {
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
    if (state.work.delete(end)) for (const fn of [...state.told]) fn();
    if (--state.count > 0) return;
    clearTimeout(state.timer);
    state.timer = null;
    const root = get(doc, "documentElement");
    if (root !== null) clearMark(root, busyAttribute, "");
  };
  if (owner !== null) state.work.set(end, { owner, name });
  return end;
};

/**
 * workOf returns the names of the work of doc under way (countRequest) that
 * belongs to a part of the page counts(owner) accepts.
 */
export const workOf = (doc, counts) => [...stateOf(doc).work.values()].filter(({ owner }) => counts(owner)).map(({ name }) => name);

/** onWork calls fn at the end of each work of doc; it returns what stops it. */
export const onWork = (doc, fn) => {
  const { told } = stateOf(doc);
  told.add(fn);
  return () => told.delete(fn);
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
