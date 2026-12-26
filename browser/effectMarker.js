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
import { moveKeys, timersOf } from "./device.js";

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
 * bound holds, per marker comment, the effect last bound there: { ref,
 * path, handOver }, which a keyed row holds too (blockRows.js bindRow): path
 * tells its call in the row, and handOver is null when it hands over nothing,
 * or did. A block that renders again stops the effects of a row whose
 * captures changed and binds them anew in one go (blockRows.js, rerender.js),
 * and the morph keeps the comment. handOver() gives what the new effect goes
 * on from: owed, whether a source of the old one's value changed since its
 * function was last asked, a change that would be lost with it; seen, the
 * value the function last saw; the count of its own calls; under, the
 * promise of a call still awaited, or null; and life, the function's
 * (lifeOf), or null when it is over or ends with the old binding: it goes on
 * only in the same keyed row (sameRow).
 * In a keyed row the new effect goes on from the one its own call made.
 * Elsewhere the comment tells, matched as the morph matches it: among rows
 * without a key that shift, an effect may go on from a neighbour's value,
 * when something that one read changed too.
 */
const bound = new WeakMap();

/**
 * lifeOf returns the life of an effect's function: what it awaits (a
 * procedure's call or stream, procedure.js; a browser call, device.js
 * awaitRun) and its timers last as long. It is an owner of their cleanups
 * that ends with part, the owner the effect is bound in: a row, or another
 * part of the page. The effect bound anew in the same keyed row moves it to
 * its own owner (bindIn), so that a call still awaited runs to its end, with
 * the captures it started with, and a pending timer fires, for as long as
 * the row stays. The render disposes the old owner and binds the new one in one go:
 * no code that awaits sees the life ended between, and the cleanups, which
 * cannot tell before the render is over, wait for a microtask. Once they
 * ran it is over for good. wrote() is told what the function writes, by
 * whichever binding's captures.
 */
const lifeOf = () => {
  const cleanups = new Set();
  const end = () => {
    if (!life.part.disposed) return;
    life.ended = true;
    for (const fn of cleanups) fn();
    cleanups.clear();
  };
  const life = {
    part: null,
    wrote: null,
    ended: false,
    get disposed() {
      return life.part.disposed;
    },
    onDispose(fn) {
      if (life.disposed) fn();
      else cleanups.add(fn);
      return () => cleanups.delete(fn);
    },
    bindIn(part) {
      if (life.part !== null) moveKeys(life.part, part);
      life.part = part;
      part.onDispose(() => {
        if (cleanups.size > 0) queueMicrotask(end);
      });
    },
  };
  // ui.After finds the function's timers on each run.
  life.timers = timersOf(life);
  return life;
};

/**
 * rowOf returns the keyed row ctx's owner binds (blockRows.js bindRow), or
 * null: outside such a row, also in a shard or a block inside it.
 */
const rowOf = (ctx) => (ctx.row?.owner === ctx.owner ? ctx.row : null);

/**
 * sameRow reports whether two rows of rowOf are one: the same key, shown by
 * the same element. Elsewhere the comment an effect is bound at tells only a
 * place, where a render may show another component's effect.
 */
const sameRow = (a, b) => a !== null && b !== null && a.node === b.node && a.key === b.key;

/**
 * takeOver returns what effect, about to be bound at anchor in row, goes on
 * from, or null: what the effect the row finds hands over, outside keyed rows
 * the one bound at anchor before, when it has the same references. Only a
 * render of a block in the browser (live) goes on from it: what a shard's
 * answer or a page shows is the server's, the start of its effects.
 */
const takeOver = (anchor, effect, live, row) => {
  const here = bound.get(anchor);
  bound.set(anchor, effect);
  const last = row === null ? here : row.before(effect, here);
  if (!live || last?.ref !== effect.ref) return null;
  const { handOver } = last;
  last.handOver = null;
  return handOver?.(row) ?? null;
};

export const bindEffect = (anchor, spec, ctx) => {
  const [computeRef, applyRef = ""] = spec.split(" ", 2);
  try {
    check(reference.test(computeRef) && reference.test(applyRef), "the effect needs two references");
    const text = spec.slice(computeRef.length + applyRef.length + 2);
    const live = text.startsWith("@");
    const refs = `${computeRef} ${applyRef}`;
    const row = rowOf(ctx);
    const entry = live ? liveEntry(ctx, refs, text) : null;
    const effect = { ref: refs, path: entry?.path, handOver: null };
    const last = takeOver(anchor, effect, live, row);
    const owed = last?.owed ? last : null;
    const [[compute, computeCaptures], [makeApply, applyCaptures]] = live ? entry.pairs : decodePairs(computeRef, applyRef, text, ctx);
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
    // In a keyed row bound anew, the function that still awaits a call from
    // before goes on, and writes for this effect.
    const life = last?.life ?? lifeOf();
    life.bindIn(ctx.owner);
    life.wrote = () => (ownWrite = changesValue());
    const ownCapture = (capture) => {
      // A procedure's calls and streams stop the function when its life ends.
      if (typeof capture?.forLife === "function") return capture.forLife(life);
      if (typeof capture?.set !== "function" || typeof capture?.get !== "function") return capture;
      return {
        get: () => capture.get(),
        set: (next) => {
          capture.set(next);
          life.wrote();
        },
        optimistic: (next, run) => {
          capture.optimistic(next, run);
          life.wrote();
        },
      };
    };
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
    // An effect bound anew goes on with the count.
    let { madeOwnChange, ownCalls, slowed, lastCallAt } = last ?? { madeOwnChange: false, ownCalls: 0, slowed: false, lastCallAt: -Infinity };
    let timer = null;
    // Registered before the effect: it is asked before it stops.
    ctx.owner.onDispose(() => {
      clearTimeout(timer);
      if (node !== null && outdated(node)) moved = true;
    });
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
        run.timers = life.timers;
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
    effect.handOver = (next) => ({ owed: !first && moved, seen, madeOwnChange: madeOwnChange || ownWrite, ownCalls, slowed, lastCallAt, under, life: !life.ended && sameRow(row, next) ? life : null });
  } catch (error) {
    reportSkipped(`templstack: binding ${computeRef} skipped`, error);
  }
};
