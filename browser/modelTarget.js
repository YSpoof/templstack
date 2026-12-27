import { fieldTarget, keyedTarget } from "./keyedModel.js";
import { untracked } from "./reactive.js";
import { isReference, tableEntry } from "./signalTable.js";
import { decodeSignal, signalInfo } from "./wire.js";
import { check, decodeValue, isScalarType } from "./wireValues.js";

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
export const targetOf = (payload, ctx) => {
  if (payload.length === 3) return keyedTarget(payload, ctx);
  if (Array.isArray(payload[1])) return fieldTarget(payload, ctx);
  return plainTarget(payload, ctx);
};

/**
 * renderedValue returns the value the render that wrote payload had for
 * target: that of its entry, or the signal's own in a render in the browser.
 */
export const renderedValue = ([entry], { root, pick }, ctx) => {
  if (entry === root) return pick(untracked(() => root.get()));
  const [, , value] = isReference(entry) ? tableEntry(ctx, entry[0]) : entry;
  return pick(decodeValue(signalInfo.get(root).type, value));
};
