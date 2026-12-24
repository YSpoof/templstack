// What holds back the render after a write of a render key
// (navigateWritten.js; docs/urlstatewrites.md, "Writing a render key"). The render
// replaces a part of the page, the page region or the body, while the
// visitor works in it: it waits for what is under way there (wait), and one
// that a field's write asked for is not made when something entered there
// would be lost. Such a render keeps what a link that changes the key keeps,
// URL state, stored values and the States regionState.js keeps, the
// snapshots the next page renders with the same value (snapshot.js), and the
// text of the field the visitor is in (carryView.js). A script's move
// (navigateMove.js) is not made either when something would be lost; it
// keeps no snapshot, as a link.

import { onWork, workOf } from "./busy.js";
import { inPart, placeOf, shownBy } from "./carryView.js";
import { call, get, getAttribute, has, listen, localName, parentNode, unlisten } from "./dom.js";
import { edited, lagsBehind, takesTyping, typeOf, unread } from "./entered.js";
import { trueGuard } from "./guard.js";
import { keepAttribute, keepsWhole, keyOf } from "./keep.js";
import { bindingOf, isHeld } from "./model.js";
import { onUpdate, sameValue, settled, untracked, within } from "./reactive.js";
import { isStored } from "./reactiveReads.js";
import { regionOf } from "./region.js";
import { keptSignals, viewStates } from "./regionState.js";
import { tableSnapshots, tableStates } from "./signalTable.js";
import { keepsSnapshot, snapshotLoss } from "./snapshot.js";
import { sharedOf, stateSignals } from "./urlState.js";
import { inScope, signalInfo } from "./wire.js";
import { decodeValue } from "./wireValues.js";
import { isEditable } from "./writer.js";

/**
 * idle is how long the render waits for a composition, or for a field whose
 * text is not complete, without an event of it, in ms.
 */
export const idle = 2000;
/** pressLimit is how long it waits for a pointer held down, whose end may never be told, in ms. */
const pressLimit = 10_000;
/** slowWork is how long a call holds a render before development mode names it, in ms. */
const slowWork = 2000;

const noFields = new Set();

/** released are the events that end a press: a select whose list opened may tell no pointerup. */
const released = ["pointerup", "pointercancel", "click", "change"];

/** enterless are the inputs nothing is entered into. */
const enterless = new Set(["hidden", "button", "submit", "reset", "image"]);

/** fieldsIn returns the fields of part (inPart) of document, in document order. */
const fieldsIn = (document, part) => [...call(get(document, "body"), "querySelectorAll", "input, select, textarea")].filter((el) => inPart(part, el));

/** keptAround returns the whole kept element that holds el, or null. */
const keptAround = (el) => {
  for (let node = el; node !== null; node = parentNode(node)) if (keepsWhole(node)) return node;
  return null;
};

/** changed reports whether the bound field el holds another value than the server gave it, or a write its signal has not got yet. */
const changed = (el, { kind, root, pick, radioValue }) => {
  const value = pick(untracked(() => settled(root)));
  if (kind === "radio" && value !== radioValue) return false;
  const { type, initial } = signalInfo.get(root);
  return isHeld(el) || !sameValue(value, pick(decodeValue(type, initial)));
};

/**
 * createHold returns what may hold back the render of the page of document,
 * for its part part (inPart: a region's { start, end }, null for the body).
 * writing holds the fields that wrote the key, null for a move no field
 * wrote. choosing() is the control a choice is being made in, whose move
 * waits for its end (navigateMove.js), or null. dev is development mode.
 *
 * - wait(part) is a promise of the end of what is under way there, null for
 *   nothing: a procedure call or a submission, which the render would abort;
 *   an input method that composes text; a pointer held down, whose click
 *   would be lost; and in the focused field a number that is not complete
 *   ("1e", "1."), until its next input, until it loses the focus, or for
 *   idle ms.
 * - loss(part, writing) is what the visitor would lose whatever the server
 *   answers, { what, el }, or null: a leave guard of the part is true; a
 *   file chosen, text in a field without a binding or in editable content,
 *   but in a field shownBy puts back; a choice being made; for a move, an
 *   edited snapshot; the focus of a field that cannot be
 *   found again (carryView.js placeOf), where the next keys would go
 *   nowhere.
 * - comingLoss(part, page, keep, writing) is that for page, the prepared
 *   page, with keep what noteKeep noted (regionState.js), and the values of
 *   the fields bound to a State the render does not keep, and an edited
 *   snapshot it does not keep (snapshot.js snapshotLoss).
 * - lossByLeaving(part, writing) is what a move to another page, or a load
 *   of the document, would lose.
 * - watch(on) is told whether a render is held back: while one is, retry is
 *   called after what may take the reason away, an update of the page, an
 *   event of a field, a click, a focus lost, and with true at the end of a
 *   call or a submission.
 */
export const createHold = (document, dev, choosing, retry) => {
  let composing = null; // { el, at }
  let pointed = null; // the number field whose text ends in a decimal point
  const typed = new WeakMap(); // number field -> its value at its last input
  let actedAt = -Infinity; // when a key was pressed or a field changed last
  let pressed = null; // { el, at }: the element a pointer is held on
  let edits = []; // the editable elements the visitor changed
  let watching = false; // whether a render is held back
  let later = null; // the timer of the retry
  let ended = false; // whether a call or a submission ended before it
  const slow = new Set(); // the pages development mode named a call of
  const on = (types, run) => types.forEach((type) => listen(document, type, run, { capture: true, passive: true }));
  on(["compositionstart", "compositionupdate"], (event) => (composing = { el: event.target, at: Date.now() }));
  on(["compositionend"], () => (composing = null));
  on(["pointerdown"], (event) => (pressed = event.button === 0 ? { el: event.target, at: Date.now() } : null));
  on(released, () => (pressed = null));
  on(["keydown"], () => (actedAt = Date.now()));
  on(["input"], (event) => {
    const el = event.target;
    actedAt = Date.now();
    pointed = null;
    if (event.isTrusted === true && isEditable(el) && !edits.includes(el)) edits = [...edits.filter((e) => get(e, "isConnected")), el];
    if (!has(el, "value") || typeOf(el) !== "number") return;
    // A number field shows "1." and says its value is 1: only its events
    // tell the point, typed or uncovered by a deletion.
    const value = get(el, "value");
    const uncovered = event.inputType === "deleteContentBackward" && typed.get(el)?.slice(0, -1) === `${value}.`;
    if (uncovered || (typeof event.data === "string" && /[.,\u066b]$/.test(event.data))) pointed = el;
    typed.set(el, value);
  });
  /** look has retry called once what runs now is over. */
  const look = (work = false) => {
    if (!watching) return;
    ended ||= work;
    later ??= setTimeout(() => {
      const work = ended;
      later = null;
      ended = false;
      retry(work);
    }, 0);
  };
  on(["input", "change", "click", "focusout", "reset"], () => look());
  onUpdate(() => look());
  onWork(document, () => look(true));

  /** next returns a promise of the next event of types, or of ms ms without one. */
  const next = (types, ms) => {
    const { promise, resolve } = Promise.withResolvers();
    const done = () => {
      clearTimeout(timer);
      for (const type of types) unlisten(document, type, done, { capture: true });
      resolve();
    };
    const timer = setTimeout(done, ms);
    for (const type of types) listen(document, type, done, { capture: true, passive: true });
    return promise;
  };

  /** counts returns what tells the owners of part. */
  const counts = (part) => {
    const region = part === null ? null : regionOf(document);
    return (owner) => region === null || within(owner, region.owner);
  };

  /**
   * workEnds returns a promise of the end of the work of the owners mine
   * accepts, a task after the last ended: its code runs on first, and may
   * start another. Development mode names one that takes long.
   */
  const workEnds = (mine) => {
    const { promise, resolve } = Promise.withResolvers();
    const { pathname } = new URL(get(document, "defaultView").location.href);
    const timer = !dev || slow.has(pathname) ? null : setTimeout(() => {
      slow.add(pathname);
      console.warn(`templstack: a write of a render key of ${pathname} waits to render the page until ${workOf(document, mine).join(", ")} ends`);
    }, slowWork);
    const stop = onWork(document, () => {
      if (workOf(document, mine).length > 0) return;
      stop();
      clearTimeout(timer);
      setTimeout(resolve, 0);
    });
    return promise;
  };

  /** incomplete reports whether the focused field el shows a number that is not whole yet. */
  const incomplete = (el) => pointed === el || (typeOf(el) === "number" && unread(el));

  const wait = (part) => {
    const mine = counts(part);
    if (workOf(document, mine).length > 0) return workEnds(mine);
    const left = (at, limit) => at + limit - Date.now();
    if (composing !== null && left(composing.at, idle) > 0 && inPart(part, composing.el)) return next(["compositionend"], left(composing.at, idle));
    if (pressed !== null && left(pressed.at, pressLimit) > 0 && inPart(part, pressed.el)) return next(released, left(pressed.at, pressLimit));
    const el = get(document, "activeElement");
    if (el === null || !inPart(part, el) || !incomplete(el) || left(actedAt, idle) <= 0) return null;
    return next(["input", "keydown", "focusout"], left(actedAt, idle));
  };

  /** isBoundTo reports whether root is the signal of entry e, or one that mirrors it. */
  const isBoundTo = ({ signal }, root) => root === signal || sharedOf.get(root) === signal;

  /** snapshotIn is what part would lose of its snapshots, as lossIn tells it; coming as snapshotLoss takes it. */
  const snapshotIn = (part, coming) => {
    const lost = snapshotLoss(document, counts(part), coming);
    if (lost === null) return null;
    const el = fieldsIn(document, part).find((field) => isBoundTo(lost, bindingOf(field)?.root)) ?? null;
    return { what: `what was entered into the snapshot ${JSON.stringify(lost.key)}`, el };
  };

  /**
   * lossIn is what part would lose, with the elements left out that stays
   * accepts, in a kept element, the bound fields that covered(el, binding)
   * accepts and the unbound ones put back (restored(el)), and what
   * snapshots() says of the snapshots.
   */
  const lossIn = (part, stays, covered, restored, snapshots) => {
    const guard = trueGuard(document, counts(part));
    if (guard !== null) return { what: "a leave guard is true", el: guard.el };
    const chosen = choosing();
    if (chosen !== null && inPart(part, chosen)) return { what: "a choice that is still being made", el: chosen };
    const focused = get(document, "activeElement");
    for (const el of fieldsIn(document, part)) {
      const type = typeOf(el);
      if (enterless.has(type) || stays(el)) continue;
      const binding = bindingOf(el);
      if (type === "file") {
        if (get(el, "files")?.length > 0) return { what: "a file chosen in a field", el };
      } else if ((el !== focused || type !== "number") && (unread(el) || (binding?.kind === "number" && get(el, "value") === ""))) return { what: "what a field shows that its type does not take", el };
      else if (binding === undefined) {
        if (edited(el) && !restored(el)) return { what: "what was entered into a field without a binding", el };
      } else if (changed(el, binding) && !covered(el, binding)) return { what: "the value of a field bound to a State that starts again", el };
    }
    const text = edits.find((el) => get(el, "isConnected") && inPart(part, el) && !stays(el));
    return text === undefined ? snapshots() : { what: "edited text", el: text };
  };

  /** focusLoss is the focus of a field that takes text and cannot be found again. */
  const focusLoss = (part) => {
    const el = get(document, "activeElement");
    if (el === null || !inPart(part, el) || keptAround(el) !== null) return null;
    return (isEditable(el) || takesTyping(el)) && placeOf(document, el) === null ? { what: "the focus of a field that cannot be told from another (give it an id)", el } : null;
  };

  /** isBound reports whether root is URL state ("q") or a snapshot ("s"); outlives whether the address or the storage holds it. */
  const isBound = (kind, root) => [...stateSignals(document, kind).values()].some((e) => isBoundTo(e, root));
  const outlives = (root) => isBound("q", root) || isStored(root);
  /** isUnmade reports whether el holds back a choice (Lazy, Debounce) that is still being made: digits typed so far name another record. */
  const isUnmade = (el, root) => isHeld(el) && !lagsBehind(el) && isBound("q", root);
  /**
   * keepsEntered reports whether the snapshot root is bound to, if any,
   * shows after the render what the field el holds, its waiting write
   * included; coming as snapshotLoss takes it.
   */
  const keepsEntered = (el, root, part, coming) => {
    const [key, e] = [...stateSignals(document, "s")].find(([, e]) => isBoundTo(e, root)) ?? [null];
    return key !== null && (!isHeld(el) || keepsSnapshot(key, e, counts(part), coming));
  };

  const loss = (part, writing) => {
    const move = writing === null;
    const covered = (el, { root }) => !isUnmade(el, root) && (!move || !isHeld(el) || !isBound("s", root) || keepsEntered(el, root, part, null));
    return lossIn(part, (el) => keptAround(el) !== null, covered, (el) => shownBy(document, el, writing ?? noFields) !== null, () => (move ? snapshotIn(part, null) : null)) ?? focusLoss(part);
  };

  const comingLoss = (part, { next: coming, token, view = null }, keep, writing) => {
    const snapshots = view?.snapshots ?? tableSnapshots([get(coming, "body")], token);
    const same = writing === null ? null : snapshots; // a move keeps none
    let kept = part === null || keep === null ? new Set() : null; // no State is kept across a body swap
    const isKept = (root) => {
      kept ??= new Set(keptSignals({ ...keep, dev: false }, view === null ? tableStates([get(coming, "body")], token) : viewStates(view.prepared.signals)).values());
      return kept.has(root);
    };
    const marks = [...call(coming, "querySelectorAll", `[${keepAttribute}]`)];
    const stays = (el) => {
      const around = keptAround(el);
      return around !== null && marks.some((mark) => keyOf(mark) === keyOf(around));
    };
    const covered = (el, { root }) => (outlives(root) && !isUnmade(el, root)) || keepsEntered(el, root, part, same) || (part !== null && !inScope(signalInfo.get(root).id, "0")) || isKept(root);
    return lossIn(part, stays, covered, (el) => (shownBy(document, el, writing ?? noFields)?.find(coming) ?? null) !== null, () => snapshotIn(part, same)) ?? focusLoss(part);
  };

  return {
    wait,
    loss,
    comingLoss,
    lossByLeaving: (part, writing) => lossIn(part, () => false, (el, { root }) => outlives(root), (el) => writing?.has(el) === true, () => snapshotIn(part, null)),
    watch: (on) => (watching = on),
  };
};
