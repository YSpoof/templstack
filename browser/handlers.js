// Event handlers: the listener of a handler marker on its element, the
// element's window or its document, owned by the element's part of the page.

import { call, get, getAttribute, has, listen as addListener, localName, ownerDocument, textNode } from "./dom.js";
import { check } from "./wireValues.js";
import { joinLiveEvent } from "./live.js";
import { keysMatch, parseHandlerOptions } from "./options.js";
import { withRun } from "./optimistic.js";
import { timersOf } from "./device.js";
import { isNotYet, stoppedWaiting } from "./reactive.js";
import { asRun, byField, choiceOf, duringEvent, fieldOf } from "./writer.js";

/**
 * eventView is what a handler with a ui.Event parameter receives: a snapshot
 * taken when the event fires, as the Go value is fixed. A handler may await a
 * procedure while bindings rewrite the input. It reads the element the
 * handler is attached to, not the one the event started on: a click on a
 * span inside a button must not read the span. el is null for a handler on
 * the window or the document, which has no element to read.
 */
export const eventView = (el, event) => {
  /**
   * Read through the prototypes: on a form, a control named "value" would
   * stand in for the property.
   */
  const value = el !== null && has(el, "value") ? String(get(el, "value") ?? "") : "";
  const checked = el !== null && has(el, "checked") && get(el, "checked") === true;
  const key = typeof event.key === "string" ? event.key : "";
  const pointerType = typeof event.pointerType === "string" ? event.pointerType : "";
  /**
   * e.Detail() gives a text detail only (add-app-events); any other is
   * read by rx.DetailOf alone, against a type (appEvents.js detailOf).
   */
  const sent = event.detail;
  const detail = typeof sent === "string" ? sent : "";
  // rx.Dispatch sends from here: currentTarget is null once dispatch ends.
  const target = el ?? event.currentTarget ?? null;
  // Its path now, should an update remove it while the handler awaits.
  const path = startPath(target, event);
  // The event's target in the tree of the handler's listener (a shadow
  // root's host): it changes as the event travels on, so it is read now,
  // and matched when the handler asks.
  const started = event.target ?? null;
  const view = { value: () => value, checked: () => checked, key: () => key, detail: () => detail, rawDetail: () => sent, pointerType: () => pointerType, target, path };
  view.targetMatches = (selector) => matched(started, el, selector) !== null;
  view.targetData = (selector, name) => {
    const match = matched(started, el, selector);
    return (match !== null && getAttribute(match, `data-${name}`)) || "";
  };
  /**
   * A toggle event says the new state; a <details> of an engine without
   * ToggleEvent only has its open property, read when first asked, as the
   * scroll and size are, so other handlers never read it.
   */
  let open = null;
  view.open = () => (open ??= typeof event.newState === "string" ? event.newState === "open" : el !== null && has(el, "open") && get(el, "open") === true);
  let box = null;
  for (const name of geometry) {
    view[name] = () => {
      box ??= readGeometry(el);
      return box[name];
    };
  }
  let at = null;
  for (const name of pointer) {
    view[name] = () => {
      at ??= readPointer(event);
      return at[name];
    };
  }
  let held = null;
  for (const name of modifiers) {
    view[name] = () => {
      held ??= readModifiers(event);
      return held[name];
    };
  }
  return view;
};

/**
 * modifiers are the properties a handler reads from its event as booleans:
 * the modifier keys held while a key or pointer event fired.
 */
const modifiers = ["ctrlKey", "shiftKey", "altKey", "metaKey"];

/**
 * readModifiers reads all of modifiers from event at once, false for one
 * that is not the boolean true (a change event has none).
 */
const readModifiers = (event) => Object.fromEntries(modifiers.map((name) => [name, event[name] === true]));

/**
 * pointer are the properties a handler reads from its event as rounded
 * ints: the position and the buttons of a mouse or pointer event.
 */
const pointer = ["clientX", "clientY", "pageX", "pageY", "button", "buttons"];

/**
 * readPointer reads all of pointer from event at once, 0 for one that is
 * not a finite number (a keyboard event has none).
 */
const readPointer = (event) =>
  Object.fromEntries(
    pointer.map((name) => {
      const value = event[name];
      return [name, BigInt(Number.isFinite(value) ? Math.round(value) : 0)];
    }),
  );

/**
 * geometry are the scroll and size properties a handler reads from its
 * element, as rounded ints.
 */
const geometry = ["scrollLeft", "scrollTop", "scrollWidth", "scrollHeight", "clientWidth", "clientHeight"];

/**
 * readGeometry reads all of geometry from el at once, 0 for a property el
 * lacks or a missing el. The event view calls it on the first ask only:
 * reading them may force a layout, which a handler that never asks must
 * not pay on every event.
 */
const readGeometry = (el) =>
  Object.fromEntries(geometry.map((name) => [name, BigInt(el !== null && has(el, name) ? Math.round(Number(get(el, name)) || 0) : 0)]));

/**
 * pendingWrites holds, per field bound with Lazy or Debounce, the function
 * that makes its waiting write at once and reports whether the field held
 * one (model.js). A handler of the field, and any handler while the field
 * has the focus, makes it before it runs, so it reads what the visitor
 * typed.
 */
export const pendingWrites = new WeakMap();

/**
 * listenOwned adds listener for each event type, with the options of
 * addEventListener (capture, passive), and removes it when owner is
 * disposed. It returns the function that removes it earlier. What listener
 * writes until it returns is the visitor's when the event is (writer.js).
 */
export const listenOwned = (el, types, listener, owner, options = {}) => {
  let removed = false;
  const guarded = (event) => {
    // Removal does not stop a dispatch already under way.
    if (!owner.disposed && !removed) duringEvent(event, () => listener(event));
  };
  for (const type of types) addListener(el, type, guarded, options);
  const remove = () => {
    removed = true;
    for (const type of types) call(el, "removeEventListener", type, guarded, options);
  };
  const forget = owner.onDispose(remove);
  // Removed early (once): the owner need not keep the remover.
  return () => {
    forget?.();
    remove();
  };
};

/**
 * reportFailure runs fn and reports a throw or a rejected promise, which
 * must not go unhandled, as a failure of the handler ref.
 */
export const reportFailure = (ref, fn) => {
  // A call or browser call stopped because its run's page was left (or
  // the part of an Effect's), dropped or replaced by its policy, or
  // answered with a redirect, stops the handler there; not a failure. A
  // read of a derived value still waiting for a resource's answer stops it
  // too, after its earlier writes: a handler cannot wait for it. The value
  // is asked for, and the author told once (stoppedWaiting).
  const report = (error) => {
    if (isNotYet(error)) stoppedWaiting(`handler ${ref}`, error);
    else if (!error?.disposed && !error?.redirected) console.error(`templstack: handler ${ref} failed`, error);
  };
  try {
    const result = fn();
    if (typeof result?.then === "function") return result.then(undefined, report);
  } catch (error) {
    report(error);
  }
  return undefined;
};

/**
 * handlerTargets gives, per kind of handler marker, what the handler
 * listens on: e its element, w the window of the element's document, d that
 * document. The marker stays on the element, whose part of the page owns
 * the listener.
 */
export const handlerTargets = {
  e: (el) => el,
  w: (el) => get(ownerDocument(el), "defaultView"),
  d: (el) => ownerDocument(el),
};

/**
 * pathOf returns the composed path of event, or none where the event has
 * no composedPath.
 */
const pathOf = (event) => (typeof event.composedPath === "function" ? event.composedPath() : []);

/**
 * startPath is the path from node upward when a handler starts, which
 * rx.Dispatch falls back on (appEvents.js): the event's composed path from
 * node on while it fires, else node's ancestors read now (a synthetic start,
 * a trigger's run). The view or run that holds it releases it with itself,
 * so a removed subtree lives no longer than the handler's run.
 */
export const startPath = (node, event = {}) => {
  const path = pathOf(event);
  const at = path.indexOf(node);
  if (at >= 0) return path.slice(at);
  const chain = [];
  for (let n = node ?? null; n !== null; n = has(n, "parentNode") ? (get(n, "parentNode") ?? null) : null) chain.push(n);
  return chain;
};

/**
 * inside reports whether event comes from el or from inside it, also from
 * inside a shadow root, whose host stands as the target (composedPath).
 */
const inside = (el, event) => pathOf(event).includes(el) || call(el, "contains", event.target);

/**
 * textless are the types of an <input> that take no typed text.
 */
const textless = new Set(["checkbox", "radio", "button", "submit", "reset", "range", "color", "file", "image"]);

/**
 * matched is the element e.TargetMatches(selector) matches, and whose data
 * e.TargetData reads, or null: target, the event's target as the handler's
 * listener saw it (the host of an open shadow root the event came from), or
 * the parent element of a text node, or the nearest of its ancestors that
 * matches selector, below el, which does not count; with el null (a window
 * or document handler) every ancestor counts. Members come from the
 * prototypes. A selector the browser cannot parse throws, so the handler
 * fails.
 */
const matched = (target, el, selector) => {
  const node = target !== null && has(target, "nodeType") && get(target, "nodeType") === textNode ? get(target, "parentNode") : target;
  if (node === null || !has(node, "closest")) return null;
  const match = call(node, "closest", selector);
  return match !== null && (el === null || (match !== el && call(el, "contains", match) === true)) ? match : null;
};

/**
 * typing reports whether event comes from where the visitor types: the
 * first node of its composed path (a field inside an open shadow root),
 * else its target, is an <input> of a type that takes text, a <textarea>, a
 * <select> or editable content. An input of another namespace (<math>) has
 * no type: no field. Members come from the prototypes: an element named
 * isContentEditable cannot pass for editable content.
 */
const typing = (event) => {
  const node = pathOf(event)[0] ?? event.target ?? null;
  if (node === null || !has(node, "localName")) return false;
  switch (localName(node)) {
    case "textarea":
    case "select":
      return true;
    case "input":
      return has(node, "type") && !textless.has(get(node, "type"));
  }
  return has(node, "isContentEditable") && get(node, "isContentEditable") === true;
};

/**
 * passes reports whether event passes the filters of options for a handler
 * of el, in this order: self (the target is el), notEditable (the event
 * does not come from where the visitor types), outside (the event does not
 * come from el or inside it, while el is in the document and shown) and
 * keys.
 */
const passes = (options, el, event) => {
  if (options.self && event.target !== el) return false;
  if (options.notEditable && typing(event)) return false;
  if (options.outside) {
    const shown = !has(el, "checkVisibility") || call(el, "checkVisibility") === true;
    if (get(el, "isConnected") !== true || !shown || inside(el, event)) return false;
  }
  return !options.keys || keysMatch(options.keys, event);
};

/**
 * waiting holds, per control the visitor chooses from, the delayed handlers
 * its last input may have left waiting: each a function that runs its handler
 * now when the last event was that control's.
 */
const waiting = new WeakMap();

/** runWaiting runs the delayed handlers that wait for the control el, whose choice is made (picker.js). */
export const runWaiting = (el) => waiting.get(el)?.forEach((early) => early(el));

/**
 * delayed returns run wrapped by the delay of options: debounce runs it
 * once the events stopped for the delay, with the last event's snapshot;
 * throttle runs it at once, then at most once per delay, with one more run
 * at the end of a delay in which events came, with the latest snapshot. A
 * pending run is dropped when owner is disposed, and made at once by the
 * end of the choice it is for (runWaiting).
 */
export const delayed = (options, owner, run) => {
  const delay = options.debounce || options.throttle;
  if (!delay) return run;
  let timer = null;
  let pending = null;
  owner.onDispose(() => {
    clearTimeout(timer);
    pending = null;
  });
  const end = () => {
    clearTimeout(timer);
    timer = null;
    if (pending === null) return;
    const view = pending;
    pending = null;
    run(view);
    if (options.throttle) timer = setTimeout(end, delay);
  };
  const early = (el) => pending?.choice?.target === el && end();
  return (view) => {
    pending = view;
    if (options.throttle && timer === null) {
      end();
      return;
    }
    const el = view.choice?.target;
    if (el) waiting.set(el, (waiting.get(el) ?? new Set()).add(early));
    if (options.throttle) return;
    clearTimeout(timer);
    timer = setTimeout(end, delay);
  };
};

/**
 * listenerOptions returns the options of addEventListener for options.
 * Browsers make wheel and touch listeners of the window, the document and
 * the body passive by default, where preventDefault does nothing: prevent,
 * and active, which the generator writes for a handler that calls
 * e.PreventDefault(), ask for passive false, passive for true, and
 * otherwise the default stays.
 */
const listenerOptions = (options) => {
  const capture = options.capture === true || options.outside === true;
  if (options.prevent || options.active) return { capture, passive: false };
  return options.passive ? { capture, passive: true } : { capture };
};

/**
 * listen adds handler for the event field, TYPE or TYPE/OPTIONS, on the
 * target of kind for el, owned by owner. Only an element's own handler
 * reads the element. When the event fires, the filters come first; then
 * prevent and stop act at once, once removes the listener, and the
 * handler runs, at once or delayed; an active handler may prevent the
 * event itself. An element's handler makes the pending
 * write of a bound field of el first (pendingWrites). An outside handler
 * listens on the document in the capture phase. timers holds the ui.After
 * timers of its runs (device.js): bind.js gives the page's, which a render
 * of el's part does not cancel. A handler of a server event (the option
 * server) lists it on the page's live connection (ctx's).
 */
export const listen = (el, kind, field, ref, handler, owner, timers = timersOf(owner), ctx = null) => {
  check(typeof handler === "function", "handler expression did not give a function");
  const slash = field.indexOf("/");
  const type = slash < 0 ? field : field.slice(0, slash);
  const options = slash < 0 ? {} : parseHandlerOptions(kind, field.slice(slash + 1));
  const target = options.outside ? ownerDocument(el) : handlerTargets[kind](el);
  check(target !== null, "the element has no window");
  if (options.server) joinLiveEvent(ctx, el, type);
  const source = kind === "e" ? el : null;
  const run = delayed(options, owner, (view) => {
    // The waiting writes of el and of the focused field: a shortcut on
    // the window reads what was just typed.
    if (source !== null) pendingWrites.get(source)?.();
    const doc = ownerDocument(el);
    if (doc !== null && has(doc, "activeElement")) pendingWrites.get(get(doc, "activeElement"))?.();
    const start = () =>
      byField(view.field, () =>
        withRun((run) => {
          // ui.After finds the binding's timers on the run.
          run.timers = timers;
          return asRun(run, () => reportFailure(ref, () => handler(view, run)));
        }),
      );
    if (view.choice === null) start();
    else duringEvent(view.choice, start);
  });
  // A click whose pointerdown was inside el (a selection dragged out of a
  // field) is not a click outside.
  let downInside = false;
  if (options.outside) listenOwned(target, ["pointerdown"], (event) => (downInside = inside(el, event)), owner, { capture: true });
  const remove = listenOwned(
    target,
    [type],
    (event) => {
      const startedInside = event.type === "click" && downInside;
      if (event.type === "click") downInside = false;
      if (startedInside || !passes(options, el, event)) return;
      if (options.prevent) event.preventDefault();
      if (options.stop) event.stopPropagation();
      if (options.once) remove();
      const view = eventView(source, event);
      view.field = fieldOf(event); // the field whose input runs it, also delayed (writer.js)
      view.choice = choiceOf(event); // or the control chosen from
      // An active handler runs at once (never delayed) and reaches the live
      // event until its first await, after which the event is handled.
      if (options.active) view.preventDefault = () => event.preventDefault();
      run(view);
    },
    owner,
    listenerOptions(options),
  );
};
