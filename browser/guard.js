// The leave guard (add-navigation-hooks): a ConfirmLeave marker, kind g,
// guards the page while its part of the page lives and its condition is
// true. Navigation asks the visitor (mayLeave) before a navigation in place
// and suspends the guard (suspendGuard) before every document load it
// starts; a document unload meanwhile gets the browser's own dialog through
// beforeunload.

import { get, ownerDocument, precedes } from "./dom.js";
import { beneath, isNotYet, untracked } from "./reactive.js";
import { bind, liveEntry, own } from "./wire.js";
import { check } from "./wireValues.js";

/**
 * registries holds the guards of each document: guards, each { el, message,
 * read, on } with on the condition as last seen; suspended while a document
 * load the runtime started is under way; listening while the beforeunload
 * listener is on the window.
 */
const registries = new WeakMap();

const registryOf = (document) => {
  if (!registries.has(document)) {
    const registry = { guards: new Set(), suspended: false, listening: false };
    registry.unload = (event) => {
      if (registry.suspended || guardMessage(document) === null) return;
      event.preventDefault();
      event.returnValue = "";
    };
    registries.set(document, registry);
  }
  return registries.get(document);
};

/**
 * update keeps the beforeunload listener on the window exactly while a guard
 * is true and the guard is not suspended: in some browsers a page with such
 * a listener never enters the back-forward cache.
 */
const update = (document, registry) => {
  const window = get(document, "defaultView");
  const want = window !== null && !registry.suspended && [...registry.guards].some((guard) => guard.on);
  if (want === registry.listening) return;
  registry.listening = want;
  if (want) window.addEventListener("beforeunload", registry.unload);
  else window.removeEventListener("beforeunload", registry.unload);
};

/**
 * holds reports whether guard's condition is true now, read without
 * subscribing to it. A condition that fails guards nothing; one that waits
 * for a resource's answer keeps the value it last had (off before one).
 */
const holds = (guard) => {
  try {
    return beneath(() => untracked(guard.read)) === true;
  } catch (error) {
    return isNotYet(error) && guard.on;
  }
};

/**
 * trueGuard returns the first guard of document, in document order, whose
 * condition is true now and whose owner counts (counts(owner): every guard
 * by default), or null.
 */
export const trueGuard = (document, counts = () => true) => {
  let first = null;
  for (const guard of registries.get(document)?.guards ?? []) {
    if (counts(guard.owner) && holds(guard) && (first === null || precedes(guard.el, first.el))) first = guard;
  }
  return first;
};

/** guardMessage returns the message of trueGuard's guard, or null. */
export const guardMessage = (document, counts) => trueGuard(document, counts)?.message ?? null;

/**
 * mayLeave reports whether a navigation may replace the part of the page of
 * document whose guards count (counts, as guardMessage takes it): no such
 * guard is true, or the visitor confirmed its message.
 */
export const mayLeave = (document, counts) => {
  const message = guardMessage(document, counts);
  return message === null || get(document, "defaultView").confirm(message) === true;
};

const wakeEvents = ["pointerdown", "keydown"];

/**
 * suspendGuard stops the beforeunload dialog of document until resumeGuard:
 * the runtime starts a document load the visitor confirmed already, or one
 * that must happen because the address moved or the server redirected.
 * Trusted input on the page (wakeEvents: a pointer press, a key) resumes it:
 * the document stayed, after a download, a 204 or a load the visitor stopped.
 */
export const suspendGuard = (document) => {
  const registry = registryOf(document);
  registry.suspended = true;
  update(document, registry);
  const window = get(document, "defaultView");
  if (window === null || registry.wake !== undefined) return;
  registry.wake = (event) => event.isTrusted === true && resumeGuard(document);
  for (const type of wakeEvents) window.addEventListener(type, registry.wake, true);
};

/**
 * resumeGuard lifts suspendGuard: a navigation in place starts, or the page
 * came back from the back-forward cache.
 */
export const resumeGuard = (document) => {
  const registry = registryOf(document);
  registry.suspended = false;
  const window = get(document, "defaultView");
  if (registry.wake !== undefined && window !== null) {
    for (const type of wakeEvents) window.removeEventListener(type, registry.wake, true);
  }
  registry.wake = undefined;
  update(document, registry);
};

/**
 * bindGuard binds the marker data-ts-REF="g leave PAYLOAD" of el: the
 * payload holds the condition's captures and, last, the message; in a
 * render in the browser it is @N, a live entry (blockMarkers.js guard) that
 * holds the message beside the captures.
 */
export const bindGuard = (el, name, payload, ref, ctx) => {
  let message, spec;
  try {
    check(name === "leave", `a guard is named leave, not ${JSON.stringify(name)}`);
    if (payload.startsWith("@")) {
      message = liveEntry(ctx, ref, payload).message;
      spec = `${ref} ${payload}`;
    } else {
      const entries = JSON.parse(payload);
      check(Array.isArray(entries) && typeof entries.at(-1) === "string", "the guard's payload does not end with its message");
      message = entries.at(-1);
      spec = `${ref} ${JSON.stringify(entries.slice(0, -1))}`;
    }
  } catch (error) {
    console.error(`templstack: binding ${ref} skipped`, error);
    return;
  }
  const document = ownerDocument(el);
  if (document === null) return;
  bind(spec, ctx, (ref, fn, captures) => {
    const registry = registryOf(document);
    const guard = { el, owner: ctx.owner, message, read: () => fn(...captures), on: false };
    registry.guards.add(guard);
    own(
      ctx,
      () => {
        guard.on = fn(...captures) === true;
        update(document, registry);
      },
      ref,
    );
    ctx.owner.onDispose(() => {
      registry.guards.delete(guard);
      update(document, registry);
    });
  });
};
