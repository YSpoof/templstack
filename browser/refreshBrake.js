// The brake against a page that refreshes itself again and again
// (add-refresh-page): a carried write or an on.Mount handler that calls a
// procedure answering cx.RefreshPage, or quick clicks on a button whose
// procedure refreshes. Shaped as an effect's (effectMarker.js).
// And the brake against a page that renders itself again by writing its own
// render key (loopBrake).

import { listen } from "./dom.js";

const gap = 1000; // ms
const run = 5;

/**
 * brake returns { ask, drop } for refresh(...args), which returns a
 * promise. ask(...args) refreshes: a refresh that starts within gap ms of
 * the end of the one before is one more in a row; from the sixth in a row
 * on they run at most one per gap, said once, and those asked for meanwhile
 * make one. A pause longer than gap starts the count again. drop forgets a
 * refresh held back (a navigation shows a fresh page).
 */
export const brake = (refresh) => {
  let inRow = 0;
  let slowed = false;
  let lastStart = -Infinity;
  let lastEnd = -Infinity;
  let held = null; // the timer of the refresh held back
  const drop = () => {
    clearTimeout(held);
    held = null;
  };
  const ask = (...args) => {
    if (held !== null) return undefined;
    const now = Date.now();
    inRow = now - lastEnd <= gap ? inRow + 1 : 1;
    if (inRow <= run) slowed = false;
    else {
      if (!slowed) console.error("templstack: more than five page refreshes in a row; slowed to one per second");
      slowed = true;
      const wait = lastStart + gap - now;
      if (wait > 0) {
        inRow--; // counted again when it runs
        held = setTimeout(() => {
          held = null;
          ask(...args);
        }, wait);
        return undefined;
      }
    }
    lastStart = now;
    return refresh(...args).finally(() => (lastEnd = Date.now()));
  };
  return { ask, drop };
};

const loopGap = 1100; // ms: a second, and what a timer of one is late
const loopRuns = 5;
/** acts are the events of a visitor that acts on the page. */
const acts = ["keydown", "pointerdown", "input", "change", "paste"];

/**
 * loopBrake stops the renders of a page that writes its own render key
 * again and again (a mount or an effect that never settles, two keys that
 * correct each other), which would ask the server once a second for as long
 * as the page is open. passes(fresh, at, keys, pathname) reports whether a
 * render for a write of keys of the page at pathname may start. Only a new
 * write (fresh) counts, not one asked for again. After loopRuns in a row,
 * each of a change made (at) within loopGap ms of the end of the render
 * before (ended(), also of a move declined or dropped) and without an act of the visitor between them (trusted:
 * a script's events are none), it does not, said once per page, until the
 * next act, which calls resume(), or a navigation (reset()). The change's
 * time counts, not its write's, which the address's own pace delays up to a
 * second: a page that shows the next slide every three seconds is no loop.
 */
export const loopBrake = (document, resume) => {
  let inRow = 0;
  let acted = true;
  let stopped = false;
  let endedAt = -Infinity;
  let said = null; // the page said last
  const reset = () => {
    inRow = 0;
    acted = true;
    stopped = false;
  };
  const act = (event) => {
    if (event.isTrusted !== true) return;
    const waited = stopped;
    reset();
    if (waited) resume();
  };
  for (const type of acts) listen(document, type, act, { capture: true, passive: true });
  return {
    reset,
    ended: () => (endedAt = Date.now()),
    passes(fresh, at, keys, pathname) {
      if (stopped || !fresh) return !stopped;
      inRow = !acted && at - endedAt <= loopGap ? inRow + 1 : 1;
      acted = false;
      if (inRow <= loopRuns) return true;
      stopped = true;
      if (said !== pathname) console.error(`templstack: the page ${pathname} writes its render key ${keys.map((key) => JSON.stringify(key)).join(", ")} again after each render (a mount or an effect that never settles): it is rendered no more for a write until the visitor acts on it`);
      said = pathname;
      return false;
    },
  };
};
