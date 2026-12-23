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
 * released meanwhile: the page for a handler's run, the part of the page
 * for an Effect's. The error is the one a procedure call stops its run with
 * (disposed: reportFailure reports nothing), so code after the wait never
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
 * binding of owner's part of the page: an Effect or a trigger the new
 * content runs again. Each run of the binding carries it as run.timers.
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
 * timers is released first: the page for a handler's, the part of the page
 * for an Effect's. A timer still pending from the same site, the call's
 * number in the binding's code, is replaced, so a check that goes away
 * after a moment waits again after a second click; other sites and other
 * bindings keep theirs. The holder is known to its owner only while a timer
 * is pending: a page that lives long keeps nothing of the bindings of
 * contents rendered since.
 */
export const after = (run, site, ms, fn) => {
  const timers = run.timers;
  if (timers.owner.disposed) return;
  timers.pending ??= new Map();
  const pending = timers.pending;
  if (pending.size === 0) timers.forget = timers.owner.onDispose(() => pending.forEach((timer) => clearTimeout(timer)));
  clearTimeout(pending.get(site));
  const timer = setTimeout(() => {
    pending.delete(site);
    if (pending.size === 0) timers.forget();
    try {
      fn();
    } catch (error) {
      // A read still waiting for a resource stops it, as a handler.
      if (isNotYet(error)) stoppedWaiting("the function of ui.After", error);
      else console.error("templstack: the function of ui.After failed", error);
    }
  }, ms);
  timers.pending.set(site, timer);
};

/**
 * keyed holds, per owner of run's timers, the holder of its ui.AfterKeyed
 * timers: one for every binding of the owner, so the page's handlers share
 * a key; an Effect's part of the page has its own.
 */
const keyed = new WeakMap(); // owner -> holder

/**
 * afterKeyed is after with key, a string, as the site of a holder the owner
 * of run's timers shares among its bindings: a call replaces the pending
 * timer of the key from any of them. The owner's release cancels it, as
 * for after.
 */
export const afterKeyed = (run, key, ms, fn) => {
  const owner = run.timers.owner;
  if (!keyed.has(owner)) keyed.set(owner, timersOf(owner));
  after({ timers: keyed.get(owner) }, key, ms, fn);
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
