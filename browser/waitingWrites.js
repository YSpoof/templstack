import { call, get, has, hasAttribute, listen as addListener, localName, ownerDocument, watch } from "./dom.js";
import { pressElsewhere } from "./press.js";
import { flushNow } from "./reactive.js";
import { duringEvent } from "./writer.js";

/**
 * pendingWrites holds, per field bound with Lazy or Debounce, the function
 * that makes its waiting write at once and reports whether the field held
 * one (model.js). A handler of the field, and any handler while the field
 * has the focus or its write waits for a press (parked), makes it before it
 * runs, so it reads what the visitor typed.
 */
export const pendingWrites = new WeakMap();

/**
 * held holds, per field with a waiting write (Lazy, Debounce), { make,
 * timer, event }: make, the write of its binding, the debounce's timer and
 * the event it waits since, as whose write it is made (writer.js). The
 * field shows what is typed, whatever the signal shows meanwhile (a layer
 * that ends). A new binding of the field to the same target takes the write
 * over (model.js claimTarget, listenWrites).
 */
export const held = new WeakMap();

/** release ends the wait of waiting, a write of the field el, which holds it no more. */
export const release = (el, waiting) => {
  clearTimeout(waiting.timer);
  if (held.get(el) !== waiting) return;
  held.delete(el);
  unpark(el);
};

/**
 * parked holds, per document, the fields whose waiting write is due and waits
 * only for the end of a press on another element (ripen).
 */
const parked = new WeakMap();

/** inLink reports whether event comes from inside a link. */
const inLink = (event) => pathOf(event).some((node) => has(node, "localName") && ["a", "area"].includes(localName(node)) && hasAttribute(node, "href"));

/**
 * watchLeaving has what leaves the page of document without a handler make its
 * waiting writes first, so the page is up to date as it is left: a click on a
 * link, for the leave guard and the address, those parked; a form's
 * submission, for its hidden fields, that of the focused field too, whose
 * form's own listener (model.js listenWrites) a listener of the page on the
 * document may keep from the event; and the end of the document, those parked.
 */
export const watchLeaving = (document) => {
  if (parked.has(document)) return;
  parked.set(document, new Set());
  const flush = () => settleParked(document);
  watchOwned(document, ["click"], (event) => inLink(event) && flush(), forever);
  watchOwned(document, ["submit"], (event) => {
    if (!flushPending(document)) return;
    keepHandlers(event);
    settle();
  }, forever);
  get(document, "defaultView")?.addEventListener?.("pagehide", flush, { capture: true });
};

/** park has the write of the field el wait for a press, and reports whether it did not yet. */
const park = (el) => {
  watchLeaving(ownerDocument(el));
  if (isParked(el)) return false;
  parked.get(ownerDocument(el)).add(el);
  return true;
};

/** unpark ends the wait of el for a press; isParked reports whether it goes on. */
export const unpark = (el) => parked.get(ownerDocument(el))?.delete(el);
const isParked = (el) => parked.get(ownerDocument(el))?.has(el) === true;

/**
 * flushParked makes the parked writes of the fields of document that counts
 * accepts, in the order they were due, and reports whether there was one.
 * One of them makes no other (landing): the newest of a signal comes last.
 */
export const flushParked = (document, counts = () => true) => {
  if (landing) return false;
  const fields = [...(parked.get(document) ?? [])].filter(counts);
  if (fields.length === 0) return false;
  if (handling !== null) keepHandlers(handling);
  for (const el of fields) pendingWrites.get(el)?.();
  return true;
};

/** settleParked makes the parked writes of document and what follows from them. */
export const settleParked = (document) => flushParked(document) && settle();

/**
 * settle makes what follows from waiting writes just made, at once: the page's
 * bindings, blocks and effects, which are no act of the event under way.
 */
const settle = () => {
  settling = true;
  try {
    duringEvent({ type: "" }, flushNow);
  } finally {
    settling = false;
  }
};
let settling = false;

/** isSettling reports whether what follows from waiting writes is being made, before the handlers of the event run. */
export const isSettling = () => settling;

/**
 * flushPending makes the waiting writes of the focused field of document and
 * the parked ones, of the fields counts accepts, and reports whether there
 * was one: what was typed counts from here on, for a handler or a page left.
 */
export const flushPending = (document, counts = () => true) => {
  const made = flushParked(document, counts);
  return flushFocused(document, counts) || made;
};

/** flushFocused is flushPending for the focused field alone. A parked write makes none (landing): what is typed there is newer. */
export const flushFocused = (document, counts) => {
  if (landing) return false;
  const focused = has(document, "activeElement") ? get(document, "activeElement") : null;
  return focused !== null && counts(focused) && pendingWrites.get(focused)?.() === true;
};

/**
 * flushHeld makes the waiting write of the field el, if it holds one, and
 * reports whether it did.
 */
export const flushHeld = (el) => {
  const waiting = held.get(el);
  if (waiting === undefined) return false;
  const outer = landing;
  landing = isParked(el);
  release(el, waiting);
  try {
    duringEvent(waiting.event, () => waiting.make());
  } finally {
    landing = outer;
  }
  return true;
};
let landing = false; // whether a parked write is being made: one that was not is newer than those parked

/** pressWriteLimit bounds how long a write waits for a press, in ms. */
const pressWriteLimit = 1000;

/**
 * ripen makes the waiting write of the field el, which is due. While a press
 * is held on another element, which took the focus from el, a block that
 * reads the signal would move or remove what is pressed, and its click would
 * be lost: the write is made as the first handler runs (flushPending), so the
 * click's reads it, else as the press ends, or at the limit.
 */
export const ripen = (el) => {
  const ends = pressElsewhere(el);
  if (ends === null) {
    flushHeld(el);
    return;
  }
  const waiting = held.get(el);
  if (park(el)) {
    clearTimeout(waiting.timer);
    waiting.timer = setTimeout(() => flushHeld(el), pressWriteLimit);
  }
  ends.then(() => {
    if (isParked(el) && held.get(el) === waiting) ripen(el);
  });
};

/**
 * handling is the event whose listener runs. asFound is one that made waiting
 * writes, which render what they feed before its other handlers run: its
 * handlers stay those the page had, so each runs once, also of a part
 * rendered again or gone meanwhile (listenOwned). found counts those events.
 */
let handling = null;
let asFound = null;
let found = 0;
const keepHandlers = (event) => {
  if (asFound !== event) found++;
  asFound = event;
  setTimeout(() => {
    if (asFound === event) asFound = null;
  }, 0);
};

/** isAsFound reports whether event made waiting writes and is under way (asFound). */
export const isAsFound = (event) => event === asFound;

/** clickedAsFound returns what the click asFound was made on, or null. */
export const clickedAsFound = () => (asFound?.type === "click" ? (pathOf(asFound)[0] ?? asFound.target) : null);

/** forever is the owner of what lives as long as its document. */
const forever = { disposed: false, onDispose: () => null };

/**
 * listenOwned adds listener for each event type, with the options of
 * addEventListener (capture, passive), and removes it when owner is
 * disposed, or once the event under way is over (asFound). It returns the
 * function that removes it earlier. What listener writes until it returns is
 * the visitor's when the event is (writer.js).
 */
export const listenOwned = (el, types, listener, owner, options = {}) => {
  let removed = false;
  const late = asFound === null ? 0 : found; // the event this listener came too late for
  const guarded = (event) => {
    // Removal does not stop a dispatch already under way.
    if (removed || (event === asFound ? late === found : owner.disposed)) return;
    const outer = handling;
    handling = event;
    try {
      duringEvent(event, () => listener(event));
    } finally {
      handling = outer;
    }
  };
  for (const type of types) addListener(el, type, guarded, options);
  const remove = () => {
    removed = true;
    for (const type of types) call(el, "removeEventListener", type, guarded, options);
  };
  const forget = owner.onDispose(() => (asFound === null ? remove() : setTimeout(remove, 0)));
  // Removed early (once): the owner need not keep the remover.
  return () => {
    forget?.();
    remove();
  };
};

/** watchOwned is listenOwned for the bookkeeping of document's events, heard on the window (dom.js watch). */
export const watchOwned = (document, types, listener, owner) => watch(document, types, listener, {}, (target, types, run, options) => listenOwned(target, types, run, owner, options));

/**
 * pathOf returns the composed path of event, or none where the event has
 * no composedPath.
 */
export const pathOf = (event) => (typeof event.composedPath === "function" ? event.composedPath() : []);
