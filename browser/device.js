// Browser calls of handlers (add-browser-abilities): the clipboard
// (ui.CopyText), timers of a handler's part of the page (ui.After),
// vibration (ui.Vibrate) and messages to the page's service worker
// (ui.PostToWorker). Each does nothing, and throws nothing, where the
// browser lacks the ability.

/**
 * copyText writes text to the clipboard and resolves to whether it did:
 * false without navigator.clipboard (a page that is not a secure context)
 * or when the browser refuses the write, as without a user activation.
 */
export const copyText = async (text) => {
  try {
    await globalThis.navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
};

/**
 * timersOf returns the holder of the timers ui.After starts from one
 * binding of owner's part of the page: a handler's listener, a trigger or
 * an effect. Each run of the binding carries it as run.timers.
 */
export const timersOf = (owner) => ({ owner, pending: null });

/**
 * after runs fn once, ms milliseconds from now, unless the part of the page
 * of run's binding is released first. A timer still pending from the same
 * site, the call's number in the binding's code, is replaced, so a check
 * that goes away after a moment waits again after a second click; other
 * sites and other bindings keep theirs.
 */
export const after = (run, site, ms, fn) => {
  const timers = run.timers;
  if (timers.owner.disposed) return;
  if (timers.pending === null) {
    const pending = (timers.pending = new Map());
    timers.owner.onDispose(() => pending.forEach((timer) => clearTimeout(timer)));
  }
  clearTimeout(timers.pending.get(site));
  const timer = setTimeout(() => {
    timers.pending.delete(site);
    try {
      fn();
    } catch (error) {
      console.error("templstack: the function of ui.After failed", error);
    }
  }, ms);
  timers.pending.set(site, timer);
};

/**
 * vibrate vibrates with pattern, milliseconds of vibration and pause in
 * turn. Without navigator.vibrate, or when it throws, nothing happens; a
 * browser that refuses (no user activation yet) returns false, also
 * nothing.
 */
export const vibrate = (pattern) => {
  try {
    globalThis.navigator?.vibrate?.(pattern);
  } catch {
    // Refused: nothing happens.
  }
};

/**
 * postToWorker posts message to the active worker of the page's service
 * worker registration once it is ready, so also before the worker controls
 * the page (a first load); without navigator.serviceWorker, or where
 * reading it throws (storage blocked), nothing happens.
 */
export const postToWorker = (message) => {
  try {
    globalThis.navigator?.serviceWorker?.ready.then((registration) => registration.active?.postMessage(message));
  } catch {
    // No service worker for this page: nothing happens.
  }
};
