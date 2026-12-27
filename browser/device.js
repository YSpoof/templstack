// Browser calls of handlers (add-browser-abilities, add-browser-calls-two):
// the clipboard (ui.CopyText, ui.CopyTextOf), timers of a handler's page or an Effect's
// part of it (ui.After, ui.AfterKeyed), vibration (ui.Vibrate), messages to the page's
// service worker (ui.PostToWorker) and leaving fullscreen
// (ui.ExitFullscreen). Each does nothing, and throws nothing, where the
// browser lacks the ability.

import { call, get, has } from "./dom.js";
import { isNotYet, stoppedWaiting } from "./reactive.js";
import { textOf } from "./refs.js";
import { continued } from "./writer.js";

/**
 * awaitRun awaits promise for run, the run of a handler, a trigger or an
 * Effect function, and throws when the owner of the run's timers was
 * released meanwhile: the page for a handler's run, the function's life for
 * an Effect's (effectMarker.js lifeOf). The error is the one a procedure call stops its run with
 * (disposed: handlers.js reportFailure reports nothing), so code after the wait never
 * navigates, dispatches, writes or acts on an element for a page that was
 * left. Every browser call that translated code awaits must go through it;
 * browser/test/handler.pagebounds.test.mjs pins them. The code after it is
 * still of its run (writer.js continued).
 */
export const awaitRun = (run, promise) => {
  const awaited = async () => {
    const value = await promise;
    if (run.timers.owner.disposed) throw Object.assign(new Error("templstack: the run's page part was released"), { disposed: true });
    return value;
  };
  return continued(awaited());
};

/**
 * copyText writes text to the clipboard for run and resolves to whether it
 * did: false without navigator.clipboard (a page that is not a secure
 * context) or when the browser refuses the write, as without a user
 * activation. It stops run as awaitRun does. For ui.CopyTextOf text is a
 * ref's object, whose element's text is read now (refs.js textOf): false
 * without an element in the page.
 */
export const copyText = (run, text) => awaitRun(run, writeClipboard(typeof text === "string" ? text : textOf(text)));

const writeClipboard = async (text) => {
  if (text === null) return false;
  try {
    await globalThis.navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
};

/**
 * timersOf returns the holder of the timers ui.After starts from one
 * binding, which end with owner: a trigger's part of the page, or the life
 * of an Effect's function (effectMarker.js lifeOf). Each run of the binding carries it as run.timers.
 */
export const timersOf = (owner) => ({ owner, pending: null, forget: null });

/**
 * pageTimers returns the holder of the timers of the handler or trigger ref
 * on el, whose runs belong to page (handler-runs-to-its-end): one per
 * element, reference and page, so a render that keeps el binds the handler
 * anew with the same holder, and a second click restarts the pending timer
 * of the same call site as within one render. An element the render
 * replaced is another element, with timers of its own.
 */
const byElement = new WeakMap(); // el -> ref -> holder
export const pageTimers = (el, ref, page) => {
  if (!byElement.has(el)) byElement.set(el, new Map());
  const holders = byElement.get(el);
  if (holders.get(ref)?.owner !== page) holders.set(ref, timersOf(page));
  return holders.get(ref);
};

/**
 * after runs fn once, ms milliseconds from now, unless the owner of run's
 * timers is released first: the page for a handler's, the function's life
 * for an Effect's (effectMarker.js lifeOf), the part of the page for a
 * trigger's. A timer still pending from the same site, the call's number in
 * the binding's code, is replaced, so a check that goes away after a moment
 * waits again after a second click; other sites and other bindings keep
 * theirs. The holder is known to its owner only while a timer is pending: a
 * page that lives long keeps nothing of the bindings of contents rendered
 * since.
 */
export const after = (run, site, ms, fn) => startTimer(run.timers, site, ms, fn);

const startTimer = (timers, site, ms, fn, fired = () => {}) => {
  if (timers.owner.disposed) return;
  timers.pending ??= new Map();
  const pending = timers.pending;
  if (pending.size === 0) timers.forget = timers.owner.onDispose(() => pending.forEach((timer) => clearTimeout(timer)));
  clearTimeout(pending.get(site));
  const timer = setTimeout(() => {
    dropTimer(timers, site);
    fired();
    try {
      fn();
    } catch (error) {
      // A read still waiting for a resource stops it, as a handler.
      if (isNotYet(error)) stoppedWaiting("the function of ui.After", error);
      else console.error("templstack: the function of ui.After failed", error);
    }
  }, ms);
  pending.set(site, timer);
};

/** dropTimer clears the timer pending from site, if any. */
const dropTimer = (timers, site) => {
  const { pending } = timers;
  if (!pending?.has(site)) return;
  clearTimeout(pending.get(site));
  pending.delete(site);
  if (pending.size === 0) timers.forget();
};

/**
 * keyed holds, per part of the page, the holder of the timer pending for
 * each key of ui.AfterKeyed: every binding of the part shares its keys, the
 * page's handlers the page's. An Effect's part is the one it is bound in
 * now.
 */
const keyed = new WeakMap(); // owner -> key -> holder

/**
 * moveKeys gives the part to, bound anew in place of from, the keys of from,
 * whose Effects' timers go on.
 */
export const moveKeys = (from, to) => {
  if (keyed.has(from)) keyed.set(to, keyed.get(from));
};

/**
 * afterKeyed is after with key, a string, as the site, which the bindings
 * of run's part of the page share: a call replaces the pending timer of the
 * key from any of them. The release that cancels run's timers cancels it.
 */
export const afterKeyed = (run, key, ms, fn) => {
  const { timers } = run;
  const part = timers.owner.part ?? timers.owner;
  if (part.disposed) return;
  if (!keyed.has(part)) keyed.set(part, new Map());
  const holders = keyed.get(part);
  if (holders.has(key)) dropTimer(holders.get(key), key);
  holders.set(key, timers);
  startTimer(timers, key, ms, fn, () => holders.delete(key));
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

/**
 * exitFullscreen leaves fullscreen while an element of the page's document
 * is in it; exitFullscreen rejects otherwise. A refusal is swallowed, as
 * is a document without fullscreen. The members are the document's
 * prototype's: a named element of the page cannot stand in for them.
 */
export const exitFullscreen = () => {
  const doc = globalThis.document;
  if (doc === undefined || !has(doc, "fullscreenElement") || (get(doc, "fullscreenElement") ?? null) === null) return;
  call(doc, "exitFullscreen")?.then?.(undefined, () => {});
};
