/**
 * Bindings to a field of a signal's value: data-ts-model="[SIGNAL, KEY,
 * FIELD]" binds a form field to the field FIELD of the row of a slice signal
 * whose Key field equals KEY, and data-ts-model="[SIGNAL, [FIELD]]" to the
 * field FIELD of the struct a signal holds. The models of model.js take the
 * view this module returns as they take a signal; root is the signal and
 * pick(value) the view's value in a value of it.
 */

import { decodeSignal, signalInfo } from "./wire.js";
import { check, isIntText, isScalarType } from "./wireValues.js";
import { untracked } from "./reactive.js";

export const zeros = { i: 0n, f: 0, t: "", b: false };
const names = { i: "int", f: "float64", t: "string", b: "bool" };

/**
 * The views of each signal, by key and field for a row, by field for a
 * struct: one view per field, shared by its bindings and counted by them. A
 * view goes with its last binding.
 */
const views = new WeakMap();

/**
 * liveViews returns how many views the signal s has.
 */
export const liveViews = (s) => views.get(s)?.size ?? 0;

/**
 * sharedView returns the view of s named id, which make builds for its first
 * binding. The binding of ctx owns it until ctx's owner is disposed; then a
 * view without bindings is released (view.released). model.js keys its
 * followers and clicks by the view, so the bindings of one field share it.
 */
const sharedView = (s, id, make, ctx) => {
  if (!views.has(s)) views.set(s, new Map());
  const shared = views.get(s);
  if (!shared.has(id)) shared.set(id, { view: make(), owners: 0 });
  const held = shared.get(id);
  held.owners++;
  ctx.owner.onDispose(() => {
    if (--held.owners > 0) return;
    held.view.released = true;
    shared.delete(id);
    if (shared.size === 0) views.delete(s);
  });
  return held.view;
};

/**
 * rowOf returns the first row of list whose Key is key, or undefined. A list
 * a signal holds is never changed in place (decoded values are frozen, and
 * translated code and a view's write make a new one for every change), so
 * its rows are indexed once, for every binding and render that reads it: a
 * scan per read would be quadratic in the rows.
 */
const indexes = new WeakMap(); // list -> Key -> its first row
export const rowOf = (list, key) => {
  let index = indexes.get(list);
  if (index === undefined) {
    index = new Map();
    for (const row of list) if (!index.has(row.Key)) index.set(row.Key, row);
    indexes.set(list, index);
  }
  return index.get(key);
};

/**
 * rowView returns the signal-like object over the field of the first row of
 * rows with the key. Reads show the row's field, the field's zero value for a
 * key no row has. A write builds a new slice with that one row replaced and
 * sets rows with it; a write to a key no row has is dropped. The optimistic
 * layers are those of rows, the view's source.
 */
const rowView = (rows, key, field, zero, ctx) => {
  const find = (list) => rowOf(list, key);
  let reported = false;
  const view = {
    source: rows,
    released: false,
    get() {
      const row = find(rows.get());
      return row === undefined ? zero : row[field];
    },
    value() {
      const row = find(rows.value());
      return row === undefined ? zero : row[field];
    },
    set(next) {
      const list = untracked(() => rows.value());
      const row = find(list);
      if (row === undefined) {
        // The row is gone; the write is dropped, not added (the key may come
        // back for another row). The key stays out of the report. A released
        // view's write is the waiting text of a field whose row an update
        // removed (model.js listenWrites): it has nowhere to go.
        if (ctx.dev && !reported && !view.released) console.error("templstack: a keyed binding writes to a key that no row has; the write is dropped");
        reported = true;
        return;
      }
      if (Object.is(row[field], next)) return;
      const changed = Object.freeze({ ...row, [field]: next });
      rows.set(Object.freeze(list.map((r) => (r === row ? changed : r))));
    },
  };
  return view;
};

/**
 * keyedTarget decodes the payload [SIGNAL, KEY, FIELD] and returns the view
 * of the field and its type code. It throws, without the values in its
 * message, when the signal is not a slice of structs with a Key of type int
 * or string, the key does not read as that type, or the field names no scalar
 * field other than Key.
 */
export const keyedTarget = ([entry, keyText, field], ctx) => {
  const rows = decodeSignal(entry, ctx);
  const { type } = signalInfo.get(rows);
  check(type.kind === "slice" && type.element.kind === "struct", "a keyed binding needs a signal of a slice of structs");
  const fields = new Map(type.element.fields);
  const keyType = fields.get("Key");
  check(keyType !== undefined && (keyType.kind === "i" || keyType.kind === "t"), "the rows of a keyed binding need a Key of type int or string");
  check(typeof keyText === "string" && (keyType.kind === "t" || isIntText(keyText)), "the key of a keyed binding does not read as the type of Key");
  check(typeof field === "string" && field !== "Key" && fields.has(field), "a keyed binding needs a field of the row other than Key");
  const fieldType = fields.get(field);
  check(isScalarType(fieldType), "a keyed binding needs a field that holds a string, bool, int or float64");
  const key = keyType.kind === "i" ? BigInt(keyText) : keyText;
  const id = JSON.stringify([keyType.kind, keyText, field]);
  const zero = zeros[fieldType.kind];
  const pick = (list) => rowOf(list, key)?.[field] ?? zero;
  return { s: sharedView(rows, id, () => rowView(rows, key, field, zero, ctx), ctx), root: rows, id, pick, kind: fieldType.kind, what: `${names[fieldType.kind]} field` };
};

/**
 * fieldView returns the signal-like object over the field of the struct s
 * holds. A write sets s to a copy of the struct with that one field changed;
 * a write of the value the field holds changes nothing. s is the view's
 * source: it holds the optimistic layers.
 */
const fieldView = (s, field) => ({
  source: s,
  get: () => s.get()[field],
  value: () => s.value()[field],
  set(next) {
    const value = untracked(() => s.value());
    if (Object.is(value[field], next)) return;
    s.set(Object.freeze({ ...value, [field]: next }));
  },
});

/**
 * fieldTarget decodes the payload [SIGNAL, [FIELD]] and returns the view of
 * the field and its type code. It throws, without the field's name in its
 * message, when the signal does not hold a struct, the list does not hold
 * one string, or the field names no scalar field of the struct.
 */
export const fieldTarget = ([entry, path], ctx) => {
  const s = decodeSignal(entry, ctx);
  const { type } = signalInfo.get(s);
  check(type.kind === "struct", "a field binding needs a signal of a struct");
  check(path.length === 1 && typeof path[0] === "string", "a field binding names one field");
  const [field] = path;
  const fieldType = new Map(type.fields).get(field);
  check(fieldType !== undefined, "a field binding needs a field of the struct");
  check(isScalarType(fieldType), "a field binding needs a field that holds a string, bool, int or float64");
  return { s: sharedView(s, field, () => fieldView(s, field), ctx), root: s, id: field, pick: (value) => value[field], kind: fieldType.kind, what: `${names[fieldType.kind]} field` };
};
