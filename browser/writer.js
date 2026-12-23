// Who writes a signal, for a write of a render key (navigateMove.js):
//
// - a field the visitor types text in: it shows the value already, so the
//   page may lag behind it;
// - anything else: the write is a move to another page, the visitor's when
//   it is made while an event of theirs is handled, a script's otherwise (a
//   timer, an effect, code after an await, an event a script dispatched).
//   What a handler writes after its await is still of its run (asRun), which
//   may go on with the visitor's move it made before.

import { get, has, localName } from "./dom.js";
import { checked, lagsBehind, typeOf } from "./entered.js";
import { beneath, runFirst, whenFlushed } from "./reactive.js";

let typing = null; // the field typed in, until the update is over
let gesture = null; // the visitor's event being handled
let control = null; // the control whose choice is being handled
let run = null; // the run of the handler whose code runs

/** bound stands for the field of a two-way binding as a writer: it shows the signal. */
export const bound = Symbol("bound field");

/**
 * scriptable are the events a script makes the browser fire as trusted
 * without an act of the visitor's: form.requestSubmit() and form.reset(), a
 * details or a popover it opens or closes, and document.execCommand with
 * the clipboard. A focus, a scroll or a dialog's close are no gesture at
 * all, and el.click() is not trusted.
 */
const scriptable = new Set(["submit", "reset", "toggle", "beforetoggle", "copy", "cut", "paste"]);

/** gestures are the events a visitor's act makes. */
const gestures = new Set([...scriptable, "click", "dblclick", "auxclick", "contextmenu", "keydown", "keypress", "keyup", "beforeinput", "input", "change", "pointerdown", "pointerup", "mousedown", "mouseup", "touchstart", "touchend", "drop"]);

/**
 * isGesture reports whether event is the visitor's: trusted, and one a
 * script can make too only soon after an act of theirs (the browser's user
 * activation), or while the handler of another event of theirs runs.
 */
const isGesture = ({ type, isTrusted }) => {
  if (isTrusted !== true || !gestures.has(type)) return false;
  return !scriptable.has(type) || gesture !== null || globalThis.navigator?.userActivation?.isActive === true;
};

/** controlOf returns the control whose choice event tells, or null. */
const controlOf = ({ type, target = null }) => {
  if (target === null || !has(target, "localName") || !["input", "select"].includes(localName(target)) || lagsBehind(target)) return null;
  return type === "input" || type === "change" || (type === "click" && checked.has(typeOf(target))) ? target : null;
};

/**
 * duringEvent runs fn, a listener of event, as the visitor's when event is
 * (isGesture): until it returns, so nothing it does after an await, nor a
 * delayed handler but one of a choice (choiceOf), is. An event a script
 * dispatches meanwhile is the script's.
 */
export const duringEvent = (event, fn) => {
  const outer = [gesture, control];
  gesture = isGesture(event) ? event : null;
  control = controlOf(event);
  try {
    return fn();
  } finally {
    [gesture, control] = outer;
  }
};

/** asRun runs fn, a handler's code until its first await, as the code of the run given, which sees no value other code only attempts. */
export const asRun = (mine, fn) => {
  const outer = run;
  run = mine;
  try {
    return beneath(fn);
  } finally {
    run = outer;
  }
};

/**
 * continued returns promise, which the code running now awaits next: what
 * that code writes as it goes on, until it awaits again, is of the same run.
 * This listener is the promise's first, so it runs right before that code;
 * its microtask, right after.
 */
export const continued = (promise) => {
  const mine = run;
  if (mine === null) return promise;
  const goesOn = () => {
    runFirst(); // what other code attempted, over by now, is taken back
    run = mine;
    queueMicrotask(() => {
      if (run === mine) run = null;
    });
  };
  promise.then(goesOn, goesOn);
  return promise;
};

/**
 * byField runs fn as the write of the field el (or bound), null for a
 * handler of anything but typing. What the effects it causes write in the
 * same update counts as the field's too; what a handler writes after it
 * awaited does not.
 */
export const byField = (el, fn) => {
  typing = el;
  if (el !== null) whenFlushed(() => (typing = null));
  return fn();
};

/** byBinding runs fn, the write of the two-way binding of el: typed text is the field's; a choice is a move. */
export const byBinding = (el, fn) => {
  if (lagsBehind(el)) return byField(bound, fn);
  const outer = [typing, control];
  [typing, control] = [null, el];
  try {
    return fn();
  } finally {
    [typing, control] = outer;
  }
};

/** correcting runs fn, a binding's write of what its control made of the value it was given: no move, the control shows it. */
export const correcting = (fn) => {
  const outer = typing;
  typing = bound;
  try {
    return fn();
  } finally {
    typing = outer;
  }
};

/** writer returns who writes now: { typing, gesture, control, run }, each or null. */
export const writer = () => ({ typing, gesture, control, run });

/**
 * fieldOf returns the field the visitor types text in, whose input or
 * change event is, or null: a script's event is none, nor a control that is
 * chosen from, nor a number's.
 */
export const fieldOf = (event) => {
  const el = event.target ?? null;
  if (event.isTrusted !== true || !["input", "change"].includes(event.type) || el === null || !has(el, "localName")) return null;
  return lagsBehind(el) || isEditable(el) ? el : null;
};

/**
 * choiceOf returns event, input or change, as its handler's writes need it
 * (duringEvent), a delayed handler's too, when the visitor made it in a
 * control that is chosen from: what the handler writes is that control's
 * move. Null for any other.
 */
export const choiceOf = ({ type, isTrusted, target }) => (isTrusted === true && ["input", "change"].includes(type) && controlOf({ type, target }) !== null ? { type, isTrusted, target } : null);

/** isEditable reports whether el is or is in editable content. */
export const isEditable = (el) => has(el, "isContentEditable") && get(el, "isContentEditable") === true;
