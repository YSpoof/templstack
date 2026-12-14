/**
 * Keyed bindings: data-ts-model="[SIGNAL, KEY, FIELD]" binds a field to the
 * field FIELD of the row of a slice signal whose Key field equals KEY. The
 * models of model.js take the view this module returns as they take a
 * signal.
 */

import { check, decodeSignal, isIntText, isScalarType, signalInfo } from "./wire.js";
import { untracked } from "./reactive.js";

const zeros = { i: 0n, f: 0, t: "", b: false };
const names = { i: "int", f: "float64", t: "string", b: "bool" };

/**
 * The views, per slice signal, then per key and field: one view, with the
 * count of the bindings that own it, for the bindings of a pair. A view goes
 * with its last binding.
 */
const views = new WeakMap();

/**
 * liveViews returns how many views the slice signal rows has.
 */
export const liveViews = (rows) => views.get(rows)?.size ?? 0;

/**
 * view returns the signal-like object over the field of the first row of rows
 * with the key. Reads show the row's field, the field's zero value for a key
 * no row has. A write builds a new slice with that one row replaced and sets
 * rows with it; a write to a key no row has is dropped. The optimistic layers
 * are the slice signal's.
 */
const view = (rows, key, field, zero, ctx) => {
  const find = (list) => list.find((row) => row.Key === key);
  let reported = false;
  return {
    slice: rows,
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
        // back for another row). The key stays out of the report.
        if (ctx.dev && !reported) console.error("templstack: a keyed binding writes to a key that no row has; the write is dropped");
        reported = true;
        return;
      }
      if (Object.is(row[field], next)) return;
      const changed = Object.freeze({ ...row, [field]: next });
      rows.set(Object.freeze(list.map((r) => (r === row ? changed : r))));
    },
  };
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
  if (!views.has(rows)) views.set(rows, new Map());
  const shared = views.get(rows);
  const id = JSON.stringify([keyType.kind, keyText, field]);
  if (!shared.has(id)) shared.set(id, { view: view(rows, key, field, zeros[fieldType.kind], ctx), owners: 0 });
  const held = shared.get(id);
  held.owners++;
  ctx.owner.onDispose(() => {
    if (--held.owners > 0) return;
    shared.delete(id);
    if (shared.size === 0) views.delete(rows);
  });
  return { s: held.view, kind: fieldType.kind, what: `${names[fieldType.kind]} field` };
};
