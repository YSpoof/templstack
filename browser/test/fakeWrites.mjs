// Counting the attributes the runtime writes on elements of the fake DOM.
// dom.js keeps the first member it finds, so the methods are wrapped once, as
// this module loads: a mock put on the prototype in a test comes too late.

import { Element } from "./fakeDom.mjs";

let watched = new Set();
let count = 0;

for (const name of ["setAttribute", "removeAttribute", "setAttributeNS", "removeAttributeNS"]) {
  const original = Element.prototype[name];
  Element.prototype[name] = function (...args) {
    if (watched.has(this)) count++;
    return original.apply(this, args);
  };
}

/**
 * countWrites starts to count the attribute writes on elements, and returns
 * the function that ends it and gives their number.
 */
export const countWrites = (elements) => {
  watched = new Set(elements);
  count = 0;
  return () => {
    watched = new Set();
    return count;
  };
};
