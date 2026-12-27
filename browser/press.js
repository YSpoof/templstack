// The press a pointer holds on the page, one per document. What would replace
// a part of the page under it waits for its end, so the click is not lost: a
// shard's answer (shardHold.js) and the render after a write of a render key
// (renderHold.js). So does the write of the field the press took the focus
// from, whose readers may move what is pressed (model.js).
//
// A press starts on a primary pointerdown of the main button, without Ctrl,
// which opens a menu on macOS. It ends as its pointer goes up or is cancelled,
// as a menu opens, as the window loses the focus, and as the pressed element
// itself changes its value: a range input under the pointer, a select. Chrome
// tells no pointerup for a button that went up with a select's list open when
// a key closes the list with nothing chosen. So a press also ends as a key
// goes down, and as its pointer moves without a button.

import { call, get, has, listen, ownerDocument, precedes } from "./dom.js";

/** pressLimit bounds a press, whose end may never be told, in ms. */
const pressLimit = 10_000;

/** clickWait is how long after its pointerup the click of a finger or a pen may come, in ms. */
const clickWait = 350;

/** modifiers are the keys held during a click, which end no press. */
const modifiers = new Set(["Shift", "Control", "Alt", "AltGraph", "Meta"]);

/**
 * inPart reports whether node is in part of its document: a range
 * { start, end } (a page region), with a null end all that comes after start,
 * or the body for null.
 */
export const inPart = (part, node) => part === null || (precedes(part.start, node) && (part.end === null || precedes(node, part.end)));

const rootOf = (node) => (has(node, "getRootNode") ? call(node, "getRootNode") : null);

/** isUnder reports whether el, or the host of a shadow tree around it, is in part. */
const isUnder = (part, el) => {
  if (part === null) return true;
  const root = rootOf(part.start);
  let node = el;
  while (rootOf(node) !== root) {
    const own = rootOf(node);
    if (!has(own, "host")) return false;
    node = get(own, "host");
  }
  return inPart(part, node);
};

/** targetOf returns the element an event happened on, also in an open shadow tree. */
const targetOf = (event) => (typeof event.composedPath === "function" ? event.composedPath()[0] : undefined) ?? event.target;

/**
 * createPress returns the press that event, a pointerdown, starts. over() runs
 * as it ends, and ended resolves then.
 *
 * A mouse's click comes in the task of its pointerup, with microtasks between,
 * and a click on a bound checkbox sets a timer (model.js afterClick) that must
 * find the page as the click left it: so the press ends two tasks after the
 * release. A finger's click comes in a task of its own, or not at all.
 */
const createPress = (event, over) => {
  const { promise, resolve } = Promise.withResolvers();
  const until = Date.now() + pressLimit;
  let timer;
  const end = () => {
    clearTimeout(timer);
    over();
    resolve();
  };
  const endIn = (ms, run = end) => {
    clearTimeout(timer);
    timer = setTimeout(run, ms);
  };
  const press = {
    el: targetOf(event),
    pointerId: event.pointerId,
    ended: promise,
    released: false,
    awaitsClick: false,
    end,
    /** release ends the press once what the release dispatches has run. */
    release: () => {
      press.released = true;
      press.awaitsClick = false;
      endIn(0, () => endIn(0));
    },
    /** lift is the release of a pointer whose click may come later. */
    lift: () => {
      press.released = true;
      press.awaitsClick = true;
      endIn(clickWait);
    },
    /** holds reports whether the press goes on, and has it end at its limit. */
    holds: () => {
      if (press.released) return true;
      const left = until - Date.now();
      if (left > 0) endIn(left);
      return left > 0;
    },
  };
  return press;
};

const watched = new WeakMap(); // document -> { press }, null for none

/**
 * watchPress follows the presses on document, from its first call on. It
 * listens on the window, whose capture phase comes before the document's: a
 * listener of the page on the document that stops an event hides it from
 * nothing here. A document without a window is listened to itself.
 */
export const watchPress = (document) => {
  if (watched.has(document)) return;
  const state = { press: null };
  watched.set(document, state);
  /** held returns the press under way, null for none and for one let go already. */
  const held = () => (state.press?.released === false ? state.press : null);
  const view = get(document, "defaultView");
  const target = has(view, "addEventListener") ? view : document;
  // Not what a script dispatches on the window itself, which is on no element.
  const on = (types, run) => types.forEach((type) => listen(target, type, (event) => event.target !== view && run(event), { capture: true, passive: true }));
  on(["pointerdown"], (event) => {
    if (event.isPrimary === false) return;
    held()?.end();
    if (event.button !== 0 || event.ctrlKey === true) return;
    const press = createPress(event, () => {
      if (state.press === press) state.press = null;
    });
    state.press = press;
  });
  on(["pointerup", "pointercancel"], (event) => {
    const press = held();
    if (press === null || press.pointerId !== event.pointerId) return;
    if (event.type === "pointerup" && ["touch", "pen"].includes(event.pointerType)) press.lift();
    else press.release();
  });
  // Not a script's click, which a touchend handler may make before the finger's own.
  on(["click"], (event) => event.isTrusted !== false && state.press?.awaitsClick && state.press.release());
  on(["contextmenu"], () => held()?.release());
  // Not the repeats of a key that was down before the press.
  on(["keydown"], (event) => event.repeat !== true && !modifiers.has(event.key) && held()?.release());
  // The button went up earlier, so no click is to come: over at once.
  on(["pointermove"], (event) => {
    const press = held();
    if (press !== null && event.buttons === 0 && press.pointerId === event.pointerId) press.end();
  });
  on(["input", "change"], (event) => held()?.el === targetOf(event) && held().release());
  // Not in the capture phase, which would hear every element lose the focus.
  view?.addEventListener?.("blur", () => held()?.release(), { passive: true });
};

/**
 * endOf returns a promise of the end of the press held on an element of
 * document that counts accepts, null for none. One on an element that left
 * the page holds nothing: its click is lost already.
 */
const endOf = (document, counts) => {
  const press = watched.get(document)?.press ?? null;
  return press !== null && get(press.el, "isConnected") === true && counts(press.el) && press.holds() ? press.ended : null;
};

/** pressEnds is endOf for a press held on something in part (inPart) of document. */
export const pressEnds = (document, part) => endOf(document, (el) => isUnder(part, el));

/** pressElsewhere is endOf for a press held on another element than field. */
export const pressElsewhere = (field) => endOf(ownerDocument(field), (el) => el !== field);
