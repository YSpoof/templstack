// Counting fakes for the tests of lists of rows (blockRows.js): listeners
// added and removed on the fake DOM's nodes, with the fake's own counters of
// attribute reads (the morph's and the walk's visits) and moves. The
// listener methods are wrapped when this module loads, before dom.js first
// reads them.

import { Element, counters, moves } from "./fakeDom.mjs";

const listeners = { added: 0, removed: 0 };
const node = Object.getPrototypeOf(Element.prototype);
const { addEventListener, removeEventListener } = node;
Object.assign(node, {
  addEventListener(...args) {
    listeners.added++;
    return addEventListener.apply(this, args);
  },
  removeEventListener(...args) {
    listeners.removed++;
    return removeEventListener.apply(this, args);
  },
});

/**
 * counting returns a function that gives what changed since the call:
 * { added, removed, attributes, moves }.
 */
export const counting = () => {
  const at = { ...listeners, attributes: counters.attributes, moves: moves.count };
  return () => ({ added: listeners.added - at.added, removed: listeners.removed - at.removed, attributes: counters.attributes - at.attributes, moves: moves.count - at.moves });
};
