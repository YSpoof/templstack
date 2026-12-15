// The brake against a page that refreshes itself again and again
// (add-refresh-page): a carried write or an on.Mount handler that calls a
// procedure answering cx.RefreshPage, or quick clicks on a button whose
// procedure refreshes. Shaped as an effect's (effectMarker.js).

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
