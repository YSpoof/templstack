// Effects written by the user: <!--ts! COMPUTE APPLY [[...], [...]]-->. The
// compute expression gives a value and is tracked; the apply expression
// gives a function of that value, run untracked, possibly asynchronous. The
// server rendered the page from the same state, so apply is not called at
// start, only after a change that gives a value other than the one apply
// last saw. Calls never overlap: changes during an awaited call collapse into
// one more call with the latest value.

import { parentNode, precedes } from "./dom.js";
import { reportFailure, startPath } from "./handlers.js";
import { withRun } from "./optimistic.js";
import { afterBindings, isNotYet, outdated, runLimit, running, sameValue, untracked } from "./reactive.js";
import { liveEntry, own, payloadScope, reference, resolve } from "./wire.js";
import { check } from "./wireValues.js";
import { reportSkipped } from "./signalTable.js";
import { timersOf } from "./device.js";

/**
 * noStartValue stands for an effect's value before one has computed; it
 * equals no value an expression gives.
 */
const noStartValue = Symbol("no start value");

/**
 * decodePairs reads the payload [[...], [...]] of the effect's two
 * expressions: each function with its captures.
 */
const decodePairs = (computeRef, applyRef, text, ctx) => {
  const payload = JSON.parse(text);
  check(Array.isArray(payload) && payload.length === 2, "payload must hold two capture arrays");
  // One payload: a short reference in the second part may name a derived
  // value the first declared.
  const scope = payloadScope();
  return [resolve(computeRef, payload[0], ctx, scope), resolve(applyRef, payload[1], ctx, scope)];
};

/**
 * bound holds, per marker comment, the effect last bound there: { refs,
 * handOver }. A block that renders again stops the effects of a row whose
 * captures changed and binds them anew in one go (blockRows.js, rerender.js),
 * and the morph keeps the comment. handOver() gives what the new effect goes
 * on from: owed, whether a source of the old one's value changed since its
 * function was last asked, a change that would be lost with it; seen, the
 * value the function last saw; the count of its own calls; and under, the
 * promise of a call still awaited, or null. The comment is matched as the
 * morph matches it: among rows without a key that shift, an effect may go on
 * from a neighbour's value, when something that one read changed too.
 */
const bound = new WeakMap();

/**
 * takeOver returns what the effect bound at anchor before hands over to the
 * one of the references refs bound there now, or null. Only a render of a
 * block in the browser (live) goes on from it: what a shard's answer or a
 * page shows is the server's, the start of its effects.
 */
const takeOver = (anchor, refs, live) => {
  const last = bound.get(anchor);
  bound.delete(anchor);
  return live && last?.refs === refs ? last.handOver() : null;
};

export const bindEffect = (anchor, spec, ctx) => {
  const [computeRef, applyRef = ""] = spec.split(" ", 2);
  try {
    check(reference.test(computeRef) && reference.test(applyRef), "the effect needs two references");
    const text = spec.slice(computeRef.length + applyRef.length + 2);
    const live = text.startsWith("@");
    const refs = `${computeRef} ${applyRef}`;
    const last = takeOver(anchor, refs, live);
    const owed = last?.owed ? last : null;
    const [[compute, computeCaptures], [makeApply, applyCaptures]] = live ? liveEntry(ctx, refs, text).pairs : decodePairs(computeRef, applyRef, text, ctx);
    // The function's signal captures are its own: their writes are recorded
    // for this effect, from wherever in the function they come (before or
    // after any await). A handler or another effect has its own captures,
    // so their writes never count here. A write is recorded only when it
    // leaves the watched value other than at its last evaluation: a write
    // of the value a signal holds, or one the value does not show (a list
    // behind a derived count > 0, a status the value does not read), is no
    // change of the effect's own. ownWrite says whether the function's
    // writes since that evaluation changed the value; every evaluation
    // clears it.
    let ownWrite = false;
    // A value that waits for a resource after the write is a change: it
    // will differ once its answer lands.
    const changesValue = () => {
      try {
        return !sameValue(untracked(() => compute(...computeCaptures)), latest);
      } catch (error) {
        return isNotYet(error);
      }
    };
    const ownCapture = (capture) =>
      typeof capture?.set === "function" && typeof capture?.get === "function"
        ? {
            get: () => capture.get(),
            set: (next) => {
              capture.set(next);
              ownWrite = changesValue();
            },
            optimistic: (next, run) => {
              capture.optimistic(next, run);
              ownWrite = changesValue();
            },
          }
        : capture;
    const apply = makeApply(...applyCaptures.map(ownCapture));
    check(typeof apply === "function", "apply expression did not give a function");

    // seen is the value apply last saw, or the one at start. When the start
    // evaluation throws (browser and server disagree), there is no start
    // value: the first value that computes later counts as a change. An
    // evaluation that throws later changes nothing: latest keeps the last
    // good value, and the failure is reported by the effect. An effect bound
    // anew that is owed a change (takeOver) has started already: its first
    // value is compared with the one the function last saw.
    let first = owed === null;
    let latest = owed === null ? noStartValue : owed.seen; // a nil value is null
    let seen = latest;
    // moved says that something the value expression read changed since the
    // function was last asked; node is the effect that evaluates it.
    let moved = !first;
    let node = null;
    let busy = false;
    let under = null; // the promise of the call awaited
    // A function that changes the value its effect watches calls itself
    // again. In one update the run limit stops that; an async function's next
    // call comes in a later update, so the effect counts its calls in a row
    // whose function changed that value itself. A change is the function's
    // own when the function wrote one of its own signal captures (see
    // ownCapture above) that the value expression reads. Only a call whose function made no own change
    // resets the count; an outside change does not. From runLimit own calls
    // in a row on, the effect is slowed to one call per second, said once,
    // until a call makes no own change. Whatever the guard does, the latest
    // value is always handled: a later call is always scheduled for it.
    // An effect that is owed a change goes on with the count.
    let { madeOwnChange, ownCalls, slowed, lastCallAt } = owed ?? { madeOwnChange: false, ownCalls: 0, slowed: false, lastCallAt: -Infinity };
    let timer = null;
    // Registered before the effect: it is asked before it stops.
    ctx.owner.onDispose(() => {
      clearTimeout(timer);
      if (node !== null && outdated(node)) moved = true;
    });
    // ui.After finds the effect's timers on each run.
    const timers = timersOf(ctx.owner);
    /**
     * wait keeps the function from being called until the call promise is of
     * settles, this effect's or the one's bound here before, and then calls
     * it when something changed meanwhile.
     */
    const wait = (promise) => {
      busy = true;
      under = promise;
      promise.finally(() => {
        busy = false;
        under = null;
        if (moved || !sameValue(latest, seen)) afterBindings(task);
      });
    };
    /**
     * call runs the function once, with the value computed in this update.
     * An async function is not called again until it settles; a change
     * meanwhile calls it once more after that, with the latest value, in a
     * later update.
     */
    const call = () => {
      if (busy || timer !== null || ctx.owner.disposed) return;
      moved = false;
      if (sameValue(latest, seen)) return;
      ownCalls = madeOwnChange ? ownCalls + 1 : 0;
      madeOwnChange = false;
      if (ownCalls < runLimit) slowed = false;
      else {
        if (!slowed) console.error(`templstack: effect ${computeRef} keeps changing the value it watches; slowed to one run per second`);
        slowed = true;
        const delay = lastCallAt + 1000 - Date.now();
        if (delay > 0) {
          ownCalls--; // counted again when the call happens
          madeOwnChange = true;
          moved = true;
          timer = setTimeout(() => {
            timer = null;
            call();
          }, delay);
          return;
        }
      }
      lastCallAt = Date.now();
      seen = latest;
      const value = seen;
      busy = true;
      const result = withRun((run) => {
        run.timers = timers;
        // rx.Dispatch sends from the element the marker stands in, or from
        // its path at the start once an update removed it.
        run.target = parentNode(anchor);
        run.path = startPath(run.target);
        return reportFailure(applyRef, () => untracked(() => apply(value, run)));
      });
      if (result === undefined) {
        busy = false;
        return;
      }
      // A promise that never settles would block the effect silently.
      const stuck = setTimeout(
        () => console.error(`templstack: effect ${computeRef}: its function has not finished after 30 seconds; the effect stays blocked until it does`),
        30_000,
      );
      result.finally(() => clearTimeout(stuck));
      wait(result);
    };
    // The function runs after the bindings of the same update, so it sees
    // the page updated; effects run in document order (their comments').
    const task = {
      anchor,
      before: (other) => precedes(anchor, other.anchor),
      run: call,
    };
    if (last !== null && last.under !== null) wait(last.under);
    own(
      ctx,
      () => {
        node = running;
        const isFirst = first;
        moved = !isFirst;
        // An evaluation that waits for a resource leaves the effect at its
        // start: its first value, from the page or from the answer, is the
        // start value, with no call. One that fails starts it without one.
        try {
          latest = compute(...computeCaptures);
        } catch (error) {
          if (!isNotYet(error)) first = false;
          throw error;
        }
        first = false;
        const wroteOwn = ownWrite;
        ownWrite = false;
        if (isFirst) seen = latest;
        else {
          // Changed by the function's own writes since the last evaluation.
          if (wroteOwn && !sameValue(latest, seen)) madeOwnChange = true;
          afterBindings(task);
        }
      },
      computeRef,
    );
    bound.set(anchor, {
      refs,
      handOver: () => ({ owed: !first && moved, seen, madeOwnChange: madeOwnChange || ownWrite, ownCalls, slowed, lastCallAt, under }),
    });
  } catch (error) {
    reportSkipped(`templstack: binding ${computeRef} skipped`, error);
  }
};
