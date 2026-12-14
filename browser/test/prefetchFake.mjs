// A fake IntersectionObserver for the prefetch tests: show and hide report
// elements entering and leaving the viewport to every observer watching
// them.
import { Element } from "./fakeDom.mjs";

/**
 * The fake DOM has no matches: a focus is the keyboard's (:focus-visible)
 * while focusVisible.value is true.
 */
export const focusVisible = { value: true };
Element.prototype.matches = function (selector) {
  if (selector !== ":focus-visible") throw new Error(`fake DOM: matches(${selector}) not supported`);
  return focusVisible.value;
};

export const fakeObservers = () => {
  const made = [];
  class Observer {
    constructor(callback) {
      this.callback = callback;
      this.targets = new Set();
      made.push(this);
    }
    observe(el) {
      this.targets.add(el);
    }
    unobserve(el) {
      this.targets.delete(el);
    }
  }
  const report = (isIntersecting, elements) => {
    for (const observer of made) {
      const entries = elements.filter((el) => observer.targets.has(el)).map((target) => ({ target, isIntersecting }));
      if (entries.length > 0) observer.callback(entries);
    }
  };
  return {
    Observer,
    watches: (el) => made.some((observer) => observer.targets.has(el)),
    show: (...elements) => report(true, elements),
    hide: (...elements) => report(false, elements),
  };
};
