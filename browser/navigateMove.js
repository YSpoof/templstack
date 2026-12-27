// A move: a write of a render key that no one typed (writer.js), a Set in a
// click's handler, a select's choice, a timer's. It is a navigation to the
// address with the key written, as a link to it, and nothing else: the page
// on screen goes on with its own value until the next page is shown
// (navigateWritten.js), so nothing it does meanwhile, on.Leave or a Save, is
// done for the next one, and a move that is not made leaves nothing to undo.
// The code that wrote reads its value until it returns (reactive.js
// attempt); no marker shows it.
//
// The visitor's move, written while an event of theirs is handled, asks the
// leave guard and discards what a link discards. A script's never asks and
// never discards: it is made when nothing entered would be lost, else
// dropped. The two never become one, nor does either become one with a
// choice that is still being made (picker.js), whose move waits for its end.

import { get, watch } from "./dom.js";
import { dated, typeOf, unread } from "./entered.js";
import { isKeyed, isLeft, isMade, noteChoices, putBack } from "./picker.js";
import { attempt, beforeBindings, sameValue, takeBack, whenFlushed } from "./reactive.js";
import { addressOf, behind, flushWrites, put, rendersAs, setMover, settledOf, stateSignals } from "./urlState.js";

/**
 * createMoves takes the moves of document for createWritten: shows() is
 * whether pages are shown in place, null while decided, a promise, is not
 * settled; navigating() whether a navigation is under way; underWay() the
 * move under way, as make took it, or null, and cancel() ends it;
 * rendered() the address of the page on screen; mayLeave() the leave guard's
 * question of a link; loss() what a script's move would lose
 * (renderHold.js); loops the brake; make(move) makes the move { url, base,
 * visitor, keys, values, controls, runs } to url from the address base. It
 * returns drop(left), which forgets the moves not started and the choice
 * being made, and says so for a page left with them; choosing(), the control of that choice or null; and refused(keys,
 * lost), told when a script's move is not made.
 */
export const createMoves = (document, { shows, decided, navigating, underWay, cancel, rendered, mayLeave, loss, loops, make, dev }) => {
  // The moves written and not started, the visitor's and a script's, and the
  // choice being made in control, each a wanted() or null.
  let asked = { visitor: null, script: null };
  let choice = null;
  let timer = null;
  let tried = new Set(); // the signals to take back
  const told = new Set(); // what development mode said of dropped moves
  noteChoices(document);

  /** wanted is a new move: the values written, by key, the controls that wrote them and the runs of their handlers. */
  const wanted = (control = null) => ({ control, values: new Map(), controls: new Set(), runs: new Set(), at: Date.now() });

  /** add gives move what more holds, whose values are newer. It returns move. */
  const add = (move, more) => {
    more.values.forEach((value, key) => move.values.set(key, value));
    for (const el of more.controls) move.controls.add(el);
    for (const run of more.runs) move.runs.add(run);
    return move;
  };

  /** ask adds more to the move not started of the visitor or of a script. */
  const ask = (visitor, more) => {
    const who = visitor ? "visitor" : "script";
    asked[who] = add(asked[who] ?? wanted(), more);
  };

  const schedule = () => {
    clearTimeout(timer);
    timer = setTimeout(start, 0);
  };

  const settle = () => {
    for (const s of tried) takeBack(s);
    tried = new Set();
    if (asked.visitor !== null || asked.script !== null) schedule();
  };

  /** made ends the choice being made: its move is the visitor's, or a script's for an event of its own. */
  const made = (visitor) => {
    ask(visitor, choice);
    choice = null;
    schedule();
  };
  // Each input of the control tells its choice anew, or none: a number
  // field that was emptied. These run after the
  // choice is noted (noteChoices), before the control's own listeners.
  const on = (type, run) => watch(document, [type], (event) => event.target === choice?.control && run(event), { passive: true });
  on("input", () => (choice = null));
  on("change", (event) => isKeyed(event.target) || made(event.isTrusted === true));
  on("focusout", ({ target }) => dated.has(typeOf(target)) && isLeft(target) && made(true));
  on("keydown", (event) => event.key === "Enter" && event.isTrusted === true && dated.has(typeOf(event.target)) && made(true));

  /** ownOf returns the visitor's move of the handler run that writes after an await, or null: it goes on with it (writer.js continued). */
  const ownOf = (run, current) => (run === null ? null : ([choice, asked.visitor, current?.visitor ? current : null].find((move) => move?.runs.has(run)) ?? null));

  setMover(document, ({ key, entry, signals, next, gesture, control, run }) => {
    if (shows() === false) return false;
    if (control !== null && unread(control)) {
      // A date with a part deleted, "5e" in a number: no choice, and the
      // control goes on showing it.
      if (choice?.control === control) choice = null;
      return true;
    }
    const current = underWay();
    const own = gesture === null ? ownOf(run, current) : null;
    const visitor = gesture !== null || own !== null;
    const others = visitor ? [choice, asked.visitor, asked.script, current] : [asked.script, current?.visitor === false ? current : null];
    const shown = sameValue(settledOf(entry), next) && rendersAs(rendered(), key, entry, next);
    if (shown && !others.some((move) => move?.values.has(key))) return true;
    const write = wanted();
    write.values.set(key, next);
    if (control !== null) write.controls.add(control);
    if (run !== null) write.runs.add(run);
    if (control !== null && gesture !== null && !isMade(control, gesture)) choice = add(choice?.control === control ? choice : wanted(control), write);
    else if (own !== null && own === choice) add(choice, write);
    else {
      if (control !== null && choice?.control === control) made(visitor);
      if (own !== null && own === current) {
        // One move, and one request: started before the one under way goes on.
        asked.visitor ??= add(wanted(), current);
        whenFlushed(start);
      }
      ask(visitor, write);
    }
    for (const s of signals) {
      attempt(s, next);
      tried.add(s);
    }
    beforeBindings(settle);
    return true;
  });

  /** start starts the moves asked for, in a task after the code that wrote them, as a click's navigation. */
  const start = () => {
    clearTimeout(timer);
    if (shows() === null) {
      decided.then(() => (asked.visitor ?? asked.script) !== null && schedule());
      return;
    }
    const { visitor, script } = asked;
    asked = { visitor: null, script: null };
    if (visitor !== null) go(visitor, true);
    if (script !== null) go(script, false);
  };

  /** go makes move, or says why not. */
  const go = (move, visitor) => {
    const write = () => move.values.forEach((value, key) => put(stateSignals(document, "q").get(key).signal, value));
    if (!shows()) {
      write();
      return;
    }
    for (const el of move.controls) putBack(el);
    if (navigating()) {
      dropped([...move.values.keys()], visitor, "a navigation is under way");
      return;
    }
    flushWrites(document);
    const base = addressOf(document);
    const url = addressOf(document, move.values);
    const current = underWay();
    if (!visitor && current?.visitor === true) {
      dropped([...move.values.keys()], false, "a move of the visitor's is under way, and the page is left for it");
      return;
    }
    const keys = behind(document, rendered(), url);
    if (keys.length === 0) {
      // Of the page on screen: nothing to render.
      if (current !== null) cancel();
      write();
      return;
    }
    if (current !== null && current.url.href === url.href && (current.visitor || !visitor)) return;
    if (!loops.passes(true, move.at, keys, url.pathname)) return;
    const lost = visitor ? null : loss();
    if (visitor ? mayLeave() : lost === null) {
      make({ ...move, url, base, visitor, keys });
      return;
    }
    if (lost !== null) refused(keys, lost);
    loops.ended();
  };

  /** dropped says in development mode that a write of keys was dropped, once per page and reason. */
  const dropped = (keys, visitor, why, el = null) => {
    const { pathname } = rendered();
    const name = JSON.stringify([pathname, keys, why]);
    if (!dev || told.has(name)) return;
    told.add(name);
    const whose = visitor ? "that an event of the visitor's made" : "that no event of the visitor's made";
    console.warn(`templstack: a write of ${keys.map((key) => JSON.stringify(key)).join(", ")} ${whose} was dropped: ${why}`, ...(el === null ? [] : [el]));
  };
  const refused = (keys, { what, el }) => dropped(keys, false, `to render ${rendered().pathname} again would lose something of the visitor's: ${what}`, el);

  return {
    drop: (left = false) => {
      for (const [who, move] of Object.entries(asked)) if (left && move !== null) dropped([...move.values.keys()], who === "visitor", "another page was shown before");
      clearTimeout(timer);
      asked = { visitor: null, script: null };
      choice = null;
    },
    choosing: () => (choice !== null && get(choice.control, "isConnected") ? choice.control : null),
    refused,
  };
};
