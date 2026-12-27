// Two-way bindings: data-ts-model="[SIGNAL]" or, on a radio button,
// data-ts-model="[SIGNAL, VALUE]", or for the field of a row,
// data-ts-model="[SIGNAL, KEY, FIELD]", or for the field of a struct,
// data-ts-model="[SIGNAL, [FIELD]]" (keyedModel.js). The signal follows the
// field's live state and the field follows the signal, from the first run on.
// A details element binds a bool to its open state.

import { text } from "./expr.js";
import { call, get, getAttribute, has, hasAttribute, htmlNamespace, isMoving, localName, ownerDocument } from "./dom.js";
import { decodeSignal, liveEntry, own, signalInfo } from "./wire.js";
import { check, decodeValue, isScalarType } from "./wireValues.js";
import { isReference, reportSkipped, tableEntry } from "./signalTable.js";
import { clearLayers, hasLayers, untracked } from "./reactive.js";
import { clickedAsFound, flushFocused, flushHeld, flushParked, held, isAsFound, listenOwned, pendingWrites, release, ripen, unpark, watchLeaving } from "./handlers.js";
import { fieldTarget, keyedTarget } from "./keyedModel.js";
import { parseModelOptions } from "./options.js";
import { checked, takesTyping, typeOf } from "./entered.js";
import { watchPress } from "./press.js";
import { byBinding, correcting, duringEvent } from "./writer.js";
import { noteWritten, showDefault, showsChoice } from "./morphChoice.js";

export const isHtml = (el) => (get(el, "namespaceURI") ?? htmlNamespace) === htmlNamespace;

const textTypes = new Set(["text", "search", "email", "url", "tel", "password", "date", "time", "datetime-local", "month", "week", "color"]);

const parseInt64 = (s) => {
  if (!/^-?[0-9]+$/.test(s)) return undefined;
  const n = BigInt(s);
  return BigInt.asIntN(64, n) === n ? n : undefined;
};

const parseFloat64 = (s) => {
  const n = s.trim() === "" ? NaN : Number(s);
  return Number.isFinite(n) ? n : undefined;
};

/** formOf returns the form of the field el, or null: an element without one, or one that is no field. */
const formOf = (el) => (has(el, "form") ? get(el, "form") : null);

/** The signal that holds the optimistic layers of s: the one a view of a field writes into. */
const layered = (s) => s.source ?? s;

/**
 * input writes what the visitor typed or chose into s, which ends its
 * optimistic layers (add-optimistic): the field must not show a guess while
 * the visitor types.
 */
const input = (s, value, el) => {
  setValue(s, value, el);
  clearLayers(layered(s));
};

/**
 * setValue writes value into s, as its field el (writer.js), and leaves its
 * layers: a click that may still be cancelled. A write of s that waits, for
 * el's press or in the focused field, is older, and made first.
 */
const setValue = (s, value, el) => {
  flushOf(s, el);
  byBinding(el, () => s.set(value));
};

/**
 * flushOf makes, on el's page, the writes of the signal of s that wait for a
 * press (ripen), and that of another field bound to s that kept the focus
 * while el was used, as it does when a finger moves a slider.
 */
const flushOf = (s, el) => {
  const document = ownerDocument(el);
  flushParked(document, (field) => boundTo.get(field)?.root === layered(s));
  flushFocused(document, (field) => field !== el && boundTo.get(field)?.s === s);
};

/**
 * clicking counts, per signal, the clicks on its checkboxes and radios whose
 * outcome is not known yet (see afterClick); followers holds, per signal, the
 * functions that write it into its fields.
 */
const clicking = new WeakMap();
const followers = new WeakMap();

/**
 * boundTo holds, per field, the target of its latest binding: { s, root, id,
 * rendered }: what it writes (the signal, or the view its bindings share of a
 * row or field), the signal, the row and field the view writes, and for a
 * select the value its options were marked for (renderedFor).
 */
const boundTo = new WeakMap();

/**
 * renderedFor returns the value the last render of the select el, bound
 * two-way, wrote it with: the option that holds it is marked selected by the
 * framework (rx/ref OptionValueRef, blockRender.js chosen), not by its author.
 * noteRendered records the value of a render that left the binding (rows,
 * morphChoice.js holder).
 */
export const renderedFor = (el) => boundTo.get(el)?.rendered;
export const noteRendered = (el, value) => {
  const target = boundTo.get(el);
  if (target !== undefined) target.rendered = value;
};

/** isHeld reports whether the field el holds a waiting write (Lazy, Debounce). */
export const isHeld = (el) => held.has(el);

/**
 * claimTarget records that el is bound to target now, before the binding
 * shows anything. A waiting write of el held for another target is not this
 * binding's (an unkeyed list pairs its rows by position, so a row's field
 * may now be another row's; a field may be bound to another record): it
 * leaves the field, so the field shows its new target, and the released
 * binding makes it into its own target (listenWrites).
 */
const claimTarget = (el, { s, root, id }, rendered) => {
  const before = boundTo.get(el);
  boundTo.set(el, { s, root, id, rendered });
  const waiting = held.get(el);
  if (waiting !== undefined && (before?.root !== root || before.id !== id)) release(el, waiting);
};

/** shows adds write to the followers of s while ctx's owner lives. */
const shows = (s, write, ctx) => {
  if (!followers.has(s)) followers.set(s, new Set());
  followers.get(s).add(write);
  ctx.owner.onDispose(() => followers.get(s).delete(write));
};

/**
 * choosing returns the checkbox or radio button whose click made the writes
 * that waited for it (handlers.js clickedAsFound), or null. The render that
 * follows comes before its choice is read, by its binding or a handler of its
 * change: what is checked stays as the click left it until that is over.
 */
export const choosing = () => {
  const clicked = clickedAsFound();
  return clicked !== null && checked.has(typeOf(clicked)) ? clicked : null;
};

/**
 * follow makes the field's property name show show(value) whenever the
 * signal changes, written only when it differs. While a click on a field of
 * the signal is under way the fields are left alone: the browser may still
 * put the click back; so are the boxes a render binds while one is chosen
 * (choosing), until the click is over. With corrects the
 * control may change what it is given (a range input moves a value into min
 * and max, and the empty text becomes its default): the signal follows what
 * the control shows, unless it shows a guess (add-optimistic); the run this
 * causes finds the text equal. A select has rules of its own (writeSelect).
 */
const follow = (el, name, s, ctx, show, corrects = false) => {
  const write = () => {
    if (held.has(el)) return;
    const next = show(untracked(() => s.get()));
    if (localName(el) === "select") {
      writeSelect(el, next);
      return;
    }
    if (el[name] === next) return;
    el[name] = next;
    if (corrects && el[name] !== next && !hasLayers(layered(s))) correcting(() => s.set(el[name]));
  };
  shows(s, write, ctx);
  own(ctx, () => {
    s.get();
    if (clicking.get(s)) return;
    if (name !== "checked" || choosing() === null) write();
    else setTimeout(() => ctx.owner.disposed || clicking.get(s) || write(), 0); // afterClick writes it then
  }, "data-ts-model");
};

/**
 * boundValues holds, per select, the value its binding last had, or the
 * visitor's choice wrote. A render that keeps the select binds it anew: the
 * value is then the one before.
 */
const boundValues = new WeakMap();

/**
 * writeSelect writes value, its binding's, two-way or one way (bind.js), into
 * the select el. Where no option holds it, the select shows what a page loaded
 * now does (showDefault), but for an option the browser restored or the
 * visitor chose (showsChoice), which stays at the first binding and while the
 * value is the same; the signal stays as it is. A multiple select, which only a
 * one-way binding writes, is left alone then, and shows none for a new value.
 */
export const writeSelect = (el, value) => {
  const before = boundValues.get(el);
  boundValues.set(el, value);
  const values = Array.from(call(el, "querySelectorAll", "option"), optionValue);
  const multiple = hasAttribute(el, "multiple");
  if (values.length > 0 && !values.includes(value)) {
    if ((before === undefined || before === value) && (multiple || showsChoice(el))) return;
    if (!multiple) {
      showDefault(el);
      return;
    }
  }
  if (el.value !== value) el.value = value;
  if (!multiple) noteWritten(el); // also the visitor's choice of that option before
};

/** optionValue is the value of an option: its value attribute, else its text stripped and collapsed. */
export const optionValue = (option) => getAttribute(option, "value") ?? get(option, "textContent").split(/[\t\n\f\r ]+/).filter((part) => part !== "").join(" ");

/**
 * listenWrites runs write, which sets the signal from the field's text (or
 * the text it is given), on events.
 * With options the write on input waits: lazy until change, debounce until
 * the delay after the last input. A waiting write is made at once by change
 * and blur, but for a press elsewhere (ripen), before a handler of el runs
 * (pendingWrites) and in the capture phase of the submit of the
 * field's form, before any submit handler: on the form, whose submit in a
 * shadow tree the window is not told of, and on the window (watchLeaving). The field shows what is typed
 * meanwhile. A shard or block rendered again disposes its content before
 * the morph keeps the field: the field's new binding to the same target
 * takes the waiting write over, with the rest of its wait, so the write
 * reaches the new content's effects as a change. A write no binding takes
 * over (the field is gone, bound no more or bound elsewhere) is made into
 * its own target once the update is bound.
 */
const listenWrites = (el, ctx, write, events, options) => {
  if (options === null) {
    listenOwned(el, events, () => write(), ctx.owner);
    return;
  }
  watchPress(ownerDocument(el));
  const hold = (event) => {
    watchLeaving(ownerDocument(el));
    const waiting = held.get(el) ?? { timer: undefined };
    held.set(el, Object.assign(waiting, { make: write, event }));
    return waiting;
  };
  if (held.has(el)) held.get(el).make = write;
  const flush = () => flushHeld(el);
  pendingWrites.set(el, flush);
  ctx.owner.onDispose(() => {
    if (pendingWrites.get(el) === flush) pendingWrites.delete(el);
    const waiting = held.get(el);
    if (waiting?.make !== write) return;
    // The update binds its content in this task: a microtask finds the
    // write taken over, or makes it with the text typed, which the field's
    // new binding may have replaced by its own value meanwhile.
    const typed = el.value;
    queueMicrotask(() => {
      if (waiting.make !== write) return;
      release(el, waiting);
      duringEvent(waiting.event, () => write(typed));
    });
  });
  listenOwned(el, ["input"], (event) => {
    const waiting = hold(event);
    unpark(el); // typed on: it waits anew
    clearTimeout(waiting.timer);
    if (options.debounce) waiting.timer = setTimeout(() => ripen(el), options.debounce);
  }, ctx.owner);
  listenOwned(el, ["change"], (event) => {
    if (isMoving()) return; // the blur that follows decides
    hold(event);
    ripen(el);
  }, ctx.owner);
  // A text typed and undone tells no change: due as the field is left, it is
  // not made over what is typed next. A window that loses the focus leaves it.
  // So does a move of the field, which has the focus back after the render.
  const left = () => {
    if (held.has(el) && get(ownerDocument(el), "activeElement") !== el) ripen(el);
  };
  listenOwned(el, ["blur"], () => (isMoving() ? queueMicrotask(left) : left()), ctx.owner);
  const form = formOf(el);
  if (form) listenOwned(form, ["submit"], flush, ctx.owner, { capture: true });
};

/**
 * Each model returns read, which writes the field's state into the signal
 * (followReset).
 */
const textModel = (el, s, ctx, options) => {
  // A number or range input corrects what is written to it.
  const type = getAttribute(el, "type")?.toLowerCase();
  follow(el, "value", s, ctx, (v) => v, type === "number" || type === "range");
  const read = (typed = el.value) => {
    input(s, typed, el);
    if (localName(el) !== "select") return;
    // A handler may take the choice back before any effect saw it.
    boundValues.set(el, typed);
    noteWritten(el); // the signal holds the choice now
    // A select the runtime emptied (form.js) shows an option again, once every
    // event of that was read; where the signal was empty before, no effect
    // runs that would.
    if (get(el, "selectedOptions").length > 0) return;
    queueMicrotask(() => {
      if (!ctx.owner.disposed) writeSelect(el, untracked(() => s.get()));
    });
  };
  listenWrites(el, ctx, read, ["input", "change"], options);
  return read;
};

/**
 * Checkboxes and radios update on click too: the element's state is new
 * when click handlers run, before change fires, so a handler for click on
 * the same element sees the signal updated. The change that follows writes
 * the same value, which notifies nobody. A click whose default is prevented
 * (by any listener, also one that runs later) has its state put back by the
 * browser when the dispatch ends. So until a task after the click the fields
 * are left alone; then a prevented click gives the signal the state put
 * back, and any other leaves the fields showing the signal (a handler may
 * have set it). Signal and box agree in the end; readers run once more only
 * for a prevented click.
 *
 * A handler that reads the signal during a click that is then cancelled
 * sees the clicked value, which is about to be put back.
 *
 * When the field's owner is disposed before that task, the click ends at
 * once and writes nothing into the signal: its part of the page is gone. Not
 * by the render of the writes that waited for the click (isAsFound), which
 * leaves the click its outcome.
 *
 * A click ends the signal's optimistic layers only once it sticks: until
 * then it writes the value and the guess still shows (a click handler reads
 * the guess). A cancelled click over a guess gives the value back and
 * leaves the box as the browser put it back, showing the guess.
 * update(put, changed) writes the field's state with put(s, value, el);
 * changed is true for a change event.
 */
const afterClick = (el, s, update, owner) => (event) => {
  flushOf(s, el);
  /**
   * The value before the click: a cancelled click on a radio of a group
   * where none was checked leaves no radio to say so.
   */
  const before = untracked(() => s.value());
  if (event.type !== "click") {
    update(input, event.type === "change");
    return;
  }
  const guessed = hasLayers(layered(s));
  update(setValue);
  clicking.set(s, (clicking.get(s) ?? 0) + 1);
  const timer = setTimeout(() => {
    stop();
    clicking.set(s, clicking.get(s) - 1);
    if (event.defaultPrevented) {
      // Of the click, so it takes back the move the click asked for.
      duringEvent(event, () => {
        s.set(before);
        if (!guessed) update(setValue);
      });
    } else clearLayers(layered(s));
    for (const write of followers.get(s) ?? []) write();
  }, 0);
  const stop = owner.onDispose(() => {
    if (isAsFound(event)) return;
    clearTimeout(timer);
    clicking.set(s, clicking.get(s) - 1);
    for (const write of followers.get(s) ?? []) write();
  });
};

const checkboxModel = (el, s, ctx) => {
  follow(el, "checked", s, ctx, (v) => v);
  const update = (put) => put(s, el.checked === true, el);
  listenOwned(el, ["click", "change"], afterClick(el, s, update, ctx.owner), ctx.owner);
  return () => update(input);
};

/**
 * A details element's open state is a bool. toggle fires a task after any
 * change of it, also the runtime's own write, and one event stands for
 * several changes in one task: the state is read when it fires, and written
 * only when it differs from what the signal shows, so the runtime's own
 * write, and a guess shown (add-optimistic), write nothing.
 *
 * A shard rendered again disposes its content before the morph keeps the
 * element, maybe between the visitor's click and its toggle: the state is
 * read then, while the element is in the page, so the new binding shows it
 * (as a checkbox's click writes at once). shown is the state the runtime
 * last wrote or read: only a state that differs from it is the visitor's, so
 * an element that merely lags the signal (a click on a field of the signal
 * under way, an effect not yet flushed) writes nothing back.
 */
const detailsModel = (el, s, ctx) => {
  let shown = el.open;
  follow(el, "open", s, ctx, (v) => (shown = v));
  const read = () => {
    shown = el.open;
    if (shown !== untracked(() => s.get())) input(s, shown, el);
  };
  listenOwned(el, ["toggle"], read, ctx.owner);
  ctx.owner.onDispose(() => {
    if (get(el, "isConnected") === true && el.open !== shown) read();
  });
  return read;
};

/**
 * radioGroups holds, per signal, its radio buttons and their values.
 */
const radioGroups = new WeakMap();

const radioModel = (value) => (el, s, ctx) => {
  follow(el, "checked", s, ctx, (v) => v === value);
  if (!radioGroups.has(s)) radioGroups.set(s, new Map());
  const group = radioGroups.get(s);
  group.set(el, value);
  ctx.owner.onDispose(() => group.delete(el));
  // A click put back re-checks the radio that was checked before, without
  // an event: the group's checked radio gives the value. A change with none
  // checked, which only a script sends (the runtime that unchecks a
  // sensitive group, form.js), empties the signal.
  const update = (put, changed = false) => {
    let none = true;
    for (const [radio, v] of group) {
      if (!radio.checked) continue;
      put(s, v, radio);
      none = false;
    }
    if (none && changed) put(s, "", el);
  };
  listenOwned(el, ["click", "change"], afterClick(el, s, update, ctx.owner), ctx.owner);
  return () => update(input);
};

/**
 * A number field shows the signal's text form, except while the visitor is
 * typing in it and the text already means the signal's value: "1.50" stays
 * as typed. Text that is empty or not a number leaves the signal alone.
 */
const numberModel = (code) => (el, s, ctx, options) => {
  const parse = code === "i" ? parseInt64 : parseFloat64;
  // Emptied (emptyField), the field shows its signal's zero, which it gets.
  const zero = code === "i" ? 0n : 0;
  const empty = () => {
    el.value = text(zero);
    input(s, zero, el);
  };
  empties.set(el, empty);
  ctx.owner.onDispose(() => {
    if (empties.get(el) === empty) empties.delete(el);
  });
  const show = () => {
    const value = untracked(() => s.get());
    const doc = ownerDocument(el);
    const typing = doc !== null && get(doc, "activeElement") === el && Object.is(parse(el.value), value);
    if (typing || held.has(el) || el.value === text(value)) return;
    el.value = text(value);
    // The control may correct what it was given, to fit its step, min or
    // max. The signal follows what the control shows; the run this causes
    // finds the text equal and writes nothing. A guess shown is not
    // corrected into the value (add-optimistic).
    const shown = parse(el.value);
    if (shown !== undefined && !Object.is(shown, value) && !hasLayers(layered(s))) correcting(() => s.set(shown));
  };
  shows(s, show, ctx);
  own(ctx, () => {
    s.get();
    show();
  }, "data-ts-model");
  const write = (typed = el.value) => {
    const value = parse(typed);
    if (value !== undefined) input(s, value, el);
  };
  listenWrites(el, ctx, write, takesTyping(el) ? ["input"] : ["input", "change"], options);
  return write;
};

/**
 * empties holds, per field whose model refuses an empty field (a number or
 * range input over a number: empty text leaves its signal alone), how its
 * latest binding empties it.
 */
const empties = new WeakMap();

/**
 * emptyField gives the bound field el the empty state of a model that
 * refuses an empty field, its signal's zero (0, or 0n for a big integer),
 * the field and the signal alike, and reports whether it did: the runtime
 * empties a sensitive field after a 422 in place (form.js), whose signal
 * must not keep what was sent.
 */
export const emptyField = (el) => {
  const empty = empties.get(el);
  empty?.();
  return empty !== undefined;
};

/**
 * followReset makes the signal follow a reset of the field's form (the
 * runtime's after a stay, a reset button, a script's form.reset()): the
 * browser resets the fields without an input event, after the reset
 * event's listeners ran, and a microtask may run between them, so the
 * field is read a task later.
 */
const followReset = (el, read, ctx) => {
  const form = formOf(el);
  if (form === null) return;
  listenOwned(form, ["reset"], () => setTimeout(() => {
    if (!ctx.owner.disposed) read();
  }, 0), ctx.owner);
};

/**
 * modelFor returns the kind of the two-way binding for el and a signal of
 * code, with its setup, or null when the combination has none.
 */
const modelFor = (el, code, radioValue) => {
  const tag = isHtml(el) ? localName(el) : "";
  const type = tag === "input" ? (getAttribute(el, "type") ?? "text").toLowerCase() : "";
  if (radioValue !== undefined) return type === "radio" && code === "t" ? ["radio", radioModel(radioValue)] : null;
  // A multiple select has a list of values, not one string.
  if (tag === "select" && hasAttribute(el, "multiple")) return null;
  // A string also takes a number or range input: the text the browser reports.
  if (code === "t" && (tag === "textarea" || tag === "select" || textTypes.has(type) || type === "number" || type === "range")) return ["text", textModel];
  if (code === "b" && type === "checkbox") return ["checkbox", checkboxModel];
  if (code === "b" && tag === "details") return ["details", detailsModel];
  if ((code === "i" || code === "f") && (type === "number" || type === "range")) return ["number", numberModel(code)];
  return null;
};

/**
 * pageBindings holds, per page owner, the two-way bindings of its page:
 * what a refresh of the page carries (carry.js). A binding is
 * { el, kind, code, radioValue, root, pick, write, dev }: kind names its
 * model, code its value type; its value is pick(v) of the value v of the
 * signal root, the server's from root's server value (wire.js signalInfo);
 * id names the row or field of root it shows, "" for root itself;
 * write(value) writes as the visitor's input does; show() gives the fields
 * of root's what the signal shows; shown() is what el should show.
 */
const pageBindings = new WeakMap();

/** bindingOf returns the two-way binding of the field el, undefined for none. */
const bindings = new WeakMap();
export const bindingOf = (el) => bindings.get(el);

/**
 * twoWayBindings returns the two-way bindings of the page of owner page.
 */
export const twoWayBindings = (page) => [...(pageBindings.get(page) ?? [])];

/**
 * keepBinding records the binding of el, kind, to the value pick(v) of the
 * signal root, written through s, while ctx's owner lives.
 */
const keepBinding = (el, kind, code, radioValue, { s, root, id, pick }, ctx) => {
  const binding = { el, kind, code, radioValue, root, id, pick, write: (value) => input(s, radioValue ?? value, el), show: () => followers.get(s)?.forEach((write) => write()), shown: () => untracked(() => s.get()), dev: ctx.dev === true };
  bindings.set(el, binding);
  // The whole page's (ctx.top inside the page region, region.js): a
  // refresh carries the layouts' values and the region's.
  const page = ctx.top ?? ctx.page;
  if (page === undefined) return; // bound outside a page
  if (!pageBindings.has(page)) pageBindings.set(page, new Set());
  const kept = pageBindings.get(page);
  kept.add(binding);
  ctx.owner.onDispose(() => kept.delete(binding));
};

/**
 * waits reports whether the field el writes its signal while the visitor
 * types, the fields where Lazy and Debounce apply: a text or number input,
 * a textarea. A checkbox, a radio button or a select writes on one act.
 */
const waits = (el) => {
  const tag = localName(el);
  const type = (getAttribute(el, "type") ?? "text").toLowerCase();
  return tag === "textarea" || (tag === "input" && type !== "checkbox" && type !== "radio");
};

/** plainTarget decodes the payload [SIGNAL] or [SIGNAL, VALUE]: the signal, its type code when a field can show it, and the radio button's value. */
const plainTarget = ([entry, radioValue], ctx) => {
  check(radioValue === undefined || typeof radioValue === "string", "a radio button's value must be a string");
  const s = decodeSignal(entry, ctx);
  const { type, typeText } = signalInfo.get(s);
  // Two-way bindings hold scalars only; a struct or slice has no field to
  // show it.
  return { s, root: s, id: "", pick: (value) => value, kind: isScalarType(type) ? type.kind : null, what: `${typeText} signal`, radioValue };
};

/**
 * targetOf decodes the payload by its form: [SIGNAL, KEY, FIELD] has three
 * members, [SIGNAL, [FIELD]] a list in the second place, where a radio
 * button's value is a string.
 */
const targetOf = (payload, ctx) => {
  if (payload.length === 3) return keyedTarget(payload, ctx);
  if (Array.isArray(payload[1])) return fieldTarget(payload, ctx);
  return plainTarget(payload, ctx);
};

/**
 * renderedValue returns the value the render that wrote payload had for
 * target: that of its entry, or the signal's own in a render in the browser.
 */
const renderedValue = ([entry], { root, pick }, ctx) => {
  if (entry === root) return pick(untracked(() => root.get()));
  const [, , value] = isReference(entry) ? tableEntry(ctx, entry[0]) : entry;
  return pick(decodeValue(signalInfo.get(root).type, value));
};

/**
 * bindModel binds data-ts-model's value: PAYLOAD, or PAYLOAD OPTIONS. The
 * payload is JSON and ends with ], which no option holds; in a render in the
 * browser it is @N, a live entry (wire.js liveEntry) whose model holds the
 * signal itself.
 */
export const bindModel = (el, value, ctx) => {
  try {
    const live = value.startsWith("@");
    const jsonSpace = value.endsWith("]") ? -1 : value.lastIndexOf(" ");
    const space = live ? value.indexOf(" ") : jsonSpace;
    const options = space < 0 ? null : parseModelOptions(value.slice(space + 1));
    const text = space < 0 ? value : value.slice(0, space);
    const payload = live ? liveEntry(ctx, "model", text).model : JSON.parse(text);
    check(Array.isArray(payload) && payload.length >= 1 && payload.length <= 3, "payload must be [signal], [signal, value], [signal, [field]] or [signal, key, field]");
    const target = targetOf(payload, ctx);
    const { s, kind: code, what, radioValue } = target;
    const model = code === null ? null : modelFor(el, code, radioValue);
    const type = getAttribute(el, "type");
    check(model !== null, `no two-way binding of a ${what} to ${localName(el)}${type ? ` type=${type}` : ""}`);
    check(options === null || waits(el), "Lazy and Debounce apply to text and number fields");
    const [kind, setup] = model;
    claimTarget(el, target, localName(el) === "select" ? renderedValue(payload, target, ctx) : undefined);
    followReset(el, setup(el, s, ctx, options), ctx);
    keepBinding(el, kind, code, radioValue, target, ctx);
  } catch (error) {
    reportSkipped("templstack: binding data-ts-model skipped", error);
  }
};
