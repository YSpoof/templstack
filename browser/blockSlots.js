import { text } from "./expr.js";
import { browserRefId } from "./refs.js";
import { signal } from "./reactive.js";
import { registryKey, signalInfo, varied } from "./wire.js";
import { encodeValue, parseValueType } from "./wireValues.js";

/**
 * makeState makes the signal of a State call of a body the browser renders,
 * with identity id, under which ctx.signals holds it, or null for none.
 */
const makeState = (ctx, id, typeText, initial) => {
  const type = parseValueType(typeText);
  const s = signal(initial);
  signalInfo.set(s, { id, type, typeText, initial: encodeValue(type, initial) });
  if (id !== null) ctx.signals.set(registryKey(id), s);
  return s;
};

/**
 * pageSlots keeps the state of a page view's render (blockPage.js): each
 * State, Ref and Derived call, of the page, a block or a row, takes the
 * next identity of the page region's scope in render order, "0:N" from 0,
 * as the server's region numbers them (internal/render/scope.go), so a
 * region the view renders binds as the server's does; a State made inside
 * a body of an if, a for or a switch case (vary) is varied (wire.js), as
 * the server's member k lists it unknown. The scopes do nothing, so path is
 * unknown; ids returns the identities of the State and Ref calls so
 * far, those a block's end comment lists.
 */
export const pageSlots = (ctx) => {
  const ids = [];
  let count = 0;
  let varying = 0; // the bodies of an if, a for or a switch case under way (vary)
  const next = () => `0:${count++}`;
  const listed = () => {
    const id = next();
    ids.push(id);
    return id;
  };
  return {
    state(typeText, initial) {
      const s = makeState(ctx, listed(), typeText, initial);
      if (varying > 0) varied.add(s);
      return s;
    },
    vary: (by) => (varying += by),
    ref: listed,
    derived: next,
    enter() {},
    leave() {},
    enterCall() {},
    leaveCall() {},
    path: () => undefined,
    ids: () => ids,
  };
};

/**
 * blockState keeps the signals of the State calls of a block's body, and
 * the identities of its Ref calls, across its renders. A slot is the path
 * of the call, the names of the scopes around it, and its ordinal there: a
 * scope is a branch, a loop or a call site, named by the generator uniquely
 * in its function (internal/templgen/blockjs.go scope), or a row of a loop,
 * named by its key. adopt holds the identities the server's end
 * comment listed, State's and Ref's in call order, for the first render
 * only: each State then takes the signal the server's markers declared, or
 * creates it under that identity, and each Ref the identity. A row first
 * made in the browser gets a signal of its own, with no identity, and a ref
 * identity of the browser's (refs.js browserRefId); a slot no render
 * reached is dropped. A Derived takes no identity: nothing adopts one.
 *
 * An Effect is told apart by its path, the scopes of a slot and those that
 * enterCall opened, which name no slot: the generator writes them where it
 * sees an Effect and no State, not even one behind a component value.
 */
export const blockState = (ctx) => {
  let slots = new Map();
  let next = null; // the slots of the run under way
  let path = [];
  let calls = []; // an Effect's path (b.effect): path, index rows marked, with the scopes of enterCall
  let counts = new Map();
  let adopt = null;
  const make = (id, typeText, initial) => makeState(ctx, id, typeText, initial);
  const enterCall = (key, index = false) => calls.push(index ? `#${text(key).slice(1)}` : text(key));
  const leaveCall = () => calls.pop();
  // nextSlot returns the slot of the next call: its path and ordinal there.
  // The path as JSON: a row's key is data, and may hold any separator.
  const nextSlot = () => {
    const at = JSON.stringify(path);
    const n = counts.get(at) ?? 0;
    counts.set(at, n + 1);
    return `${at}#${n}`;
  };
  return {
    /** begin starts a run; ids are the identities to adopt, or null. */
    begin(ids) {
      next = new Map();
      path = [];
      calls = [];
      counts = new Map();
      adopt = ids === null ? null : [...ids];
    },
    /** end keeps the slots of a run that completed. */
    end() {
      slots = next;
    },
    /** signals returns the signals of the last run that completed. */
    signals: () => [...slots.values()].filter((s) => signalInfo.has(s)),
    enter(key, index) {
      path.push(text(key));
      enterCall(key, index);
    },
    leave() {
      path.pop();
      leaveCall();
    },
    enterCall,
    leaveCall,
    /** path returns the path of an Effect called now, "" outside any scope. */
    path: () => (calls.length === 0 ? "" : JSON.stringify(calls)),
    state(typeText, initial) {
      const slot = nextSlot();
      let s = slots.get(slot);
      if (adopt !== null) {
        const id = adopt.shift() ?? null;
        const declared = id === null ? undefined : ctx.signals.get(registryKey(id));
        s = declared !== undefined && signalInfo.get(declared)?.typeText === typeText ? declared : make(id, typeText, initial);
      } else if (signalInfo.get(s)?.typeText !== typeText) {
        s = make(null, typeText, initial);
      }
      next.set(slot, s);
      return s;
    },
    ref() {
      const slot = nextSlot();
      let kept = slots.get(slot);
      if (adopt !== null) kept = { ref: adopt.shift() ?? browserRefId(ctx) };
      else if (kept?.ref === undefined) kept = { ref: browserRefId(ctx) };
      next.set(slot, kept);
      return kept.ref;
    },
    derived: () => null,
  };
};
