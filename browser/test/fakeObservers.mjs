// Fake IntersectionObserver and ResizeObserver for node tests. install()
// puts them on globalThis until the test ends; intersect and resize report
// a change of an element to the observers that watch it.

const live = new Set();

class FakeObserver {
  #callback;
  watched = new Set();
  options = new Map();

  constructor(callback) {
    this.#callback = callback;
    live.add(this);
  }

  observe(el, options) {
    this.watched.add(el);
    this.options.set(el, options);
  }

  disconnect() {
    this.watched.clear();
    live.delete(this);
  }

  report(entries) {
    this.#callback(entries, this);
  }
}

class IntersectionObserver extends FakeObserver {}
class ResizeObserver extends FakeObserver {}

/**
 * install puts the fakes on globalThis and takes them away after t.
 */
export const install = (t) => {
  const saved = { IntersectionObserver: globalThis.IntersectionObserver, ResizeObserver: globalThis.ResizeObserver };
  Object.assign(globalThis, { IntersectionObserver, ResizeObserver });
  t.after(() => {
    Object.assign(globalThis, saved);
    live.clear();
  });
};

/**
 * observing counts the live observers of kind that watch el.
 */
export const observing = (kind, el) => [...live].filter((o) => o instanceof kind && o.watched.has(el)).length;

/**
 * observedWith returns the options each live observer of kind watches el
 * with.
 */
export const observedWith = (kind, el) => [...live].filter((o) => o instanceof kind && o.watched.has(el)).map((o) => o.options.get(el));

/**
 * intersect reports el in (true) or out of the viewport.
 */
export const intersect = (el, isIntersecting) => {
  for (const o of [...live]) if (o instanceof IntersectionObserver && o.watched.has(el)) o.report([{ target: el, isIntersecting }]);
};

/**
 * resize gives el a size and reports it.
 */
export const resize = (el, width, height) => {
  el.fakeSize = [width, height];
  for (const o of [...live]) if (o instanceof ResizeObserver && o.watched.has(el)) o.report([{ target: el }]);
};

export { IntersectionObserver, ResizeObserver };

/**
 * FakeIntersectionObserver stands for IntersectionObserver: a test installs
 * it as globalThis.IntersectionObserver and calls intersect() to report the
 * observed targets as near the viewport. instances lists every one made.
 */
export class FakeIntersectionObserver {
  static instances = [];
  targets = [];
  connected = true;

  constructor(callback, options) {
    this.callback = callback;
    this.options = options;
    FakeIntersectionObserver.instances.push(this);
  }

  observe(target) {
    this.targets.push(target);
  }

  disconnect() {
    this.connected = false;
    this.targets = [];
  }

  intersect(isIntersecting = true) {
    if (this.connected) this.callback(this.targets.map((target) => ({ target, isIntersecting })));
  }
}
