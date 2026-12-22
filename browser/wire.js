// The wire format: decoding the captures the server wrote into the page
// (design decision 7 of add-first-page and its later additions) and encoding
// values sent back. Procedure calls are procedure.js's.

import { procedure } from "./procedure.js";
import { form } from "./form.js";
import { resource } from "./resource.js";
import { bookkeeping, computed, effect, readsAny, readsRuntimeState, readsUnrendered, runtimeState, signal, untracked } from "./reactive.js";
import { decodeRef } from "./refs.js";
import { refreshShards } from "./shardRefresh.js";
import { bindSignal, followsAddress } from "./urlState.js";
import { bindStorage, storageKinds, storedOf } from "./storageState.js";
import { isIdentity, isReference, reportSkipped, tableEntry } from "./signalTable.js";

/**
 * check throws an error with message unless ok. A message built from the
 * value checked is given as a function that builds it, called only on
 * failure: checks run for every value and marker a page decodes.
 */
export const check = (ok, message) => {
  if (!ok) throw new Error(typeof message === "function" ? message() : message);
};

/**
 * reference is the form of an expression reference, key.index. Keys are
 * lower-case hexadecimal, so the HTML parser's lowercasing of attribute names
 * leaves a reference intact.
 */
export const reference = /^[0-9a-f]+\.[0-9]+$/;

// ---------------------------------------------------------------------------
// Types
//
// A capture's type is written as a descriptor:
//
//   type  = "i" | "f" | "t" | "b"           int, float64, string, bool
//         | "?" ( "i" | "f" | "t" | "b" )    optional value (*int, ...): null or the scalar
//         | "[" type "]"                     slice
//         | "{" [ field { "," field } ] "}"  struct, fields in declaration order
//         | "s" type                         signal or derived value holding type
//         | "p"                              procedure
//         | "r"                              element reference (refs.js)
//         | "h"                              shard
//         | "F"                              form (form.js)
//         | "q"                              resource (resource.js)
//   field = name ":" type
//
// Parsed, a type is { kind } with kind one of i f t b, or { kind: "slice",
// element }, { kind: "struct", fields: [[name, type], ...] }, { kind:
// "signal", value } (value null: the payload entry says), { kind:
// "procedure" }, { kind: "ref" }, { kind: "shard" }, { kind: "form" },
// { kind: "resource" }, { kind: "optional", value } (value a scalar's).

const scalarKinds = new Set(["i", "f", "t", "b"]);
export const isScalarType = (type) => scalarKinds.has(type.kind);

/**
 * A field name is a Go identifier, the server's rule (go/token's
 * IsIdentifier): a letter or underscore, then letters, decimal digits and
 * underscores, in any script ("a²" is not one: ² is a number, not a decimal
 * digit), and not a keyword.
 */
const goKeywords = new Set(
  "break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var".split(" "),
);
const identifier = /^[\p{L}_][\p{L}\p{Nd}_]*$/u;
const isFieldName = (name) => identifier.test(name) && !goKeywords.has(name);

/**
 * maxDepth is how many slices and structs may nest, as the server allows.
 */
export const maxDepth = 8;

/**
 * parseAt reads one type of text from index i and returns it with the index
 * after it. Signals, procedures, element references, shards, forms and
 * resources exist only at the top of a capture's type. depth counts the
 * slices and structs around it.
 */
const parseAt = (text, i, top, depth = 0) => {
  const c = text[i];
  if (scalarKinds.has(c)) return [{ kind: c }, i + 1];
  if (c === "?" && scalarKinds.has(text[i + 1])) return [{ kind: "optional", value: { kind: text[i + 1] } }, i + 2];
  if ((c === "[" || c === "{") && depth === maxDepth) throw new Error(`more than ${maxDepth} levels of slices and structs`);
  if (c === "[") {
    const [element, j] = parseAt(text, i + 1, false, depth + 1);
    check(text[j] === "]", () => `"]" expected at ${j}`);
    return [{ kind: "slice", element }, j + 1];
  }
  if (c === "{") {
    const fields = [];
    let j = i + 1;
    if (text[j] === "}") return [{ kind: "struct", fields }, j + 1];
    for (;;) {
      const colon = text.indexOf(":", j);
      check(colon > j, () => `field name expected at ${j}`);
      const name = text.slice(j, colon);
      check(isFieldName(name), () => `bad field name ${JSON.stringify(name)}`);
      check(!fields.some(([n]) => n === name), () => `field ${name} twice`);
      const [type, k] = parseAt(text, colon + 1, false, depth + 1);
      fields.push([name, type]);
      if (text[k] === "}") return [{ kind: "struct", fields }, k + 1];
      check(text[k] === ",", () => `"," or "}" expected at ${k}`);
      j = k + 1;
    }
  }
  if (top && c === "s") {
    const [value, j] = parseAt(text, i + 1, false);
    return [{ kind: "signal", value }, j];
  }
  if (top && c === "p") return [{ kind: "procedure" }, i + 1];
  if (top && c === "r") return [{ kind: "ref" }, i + 1];
  if (top && c === "h") return [{ kind: "shard" }, i + 1];
  if (top && c === "F") return [{ kind: "form" }, i + 1];
  if (top && c === "q") return [{ kind: "resource" }, i + 1];
  throw new Error(`type expected at ${i}`);
};

const parsed = new Map(); // descriptor text -> type, [top, text] apart
const parse = (text, top) => {
  // Checked before the cache, whose key would read ["i"] as "i".
  check(typeof text === "string", () => `type descriptor expected, got ${JSON.stringify(text)}`);
  const cacheKey = `${top ? "capture" : "value"} ${text}`;
  if (!parsed.has(cacheKey)) {
    const [type, end] = parseAt(text, 0, top);
    check(end === text.length, () => `unexpected ${JSON.stringify(text.slice(end))} after the type`);
    parsed.set(cacheKey, type);
  }
  return parsed.get(cacheKey);
};

/**
 * parseCaptureType reads the type of a capture; parseValueType the type of a
 * value, which is a scalar, a slice or a struct only.
 */
export const parseCaptureType = (text) => parse(text, true);
export const parseValueType = (text) => parse(text, false);

/**
 * captureTypes reads the types of an expression table entry: an array of
 * descriptors, or in the older form a string of one-letter codes, where "s"
 * is a signal whose value type its payload entry gives.
 */
const captureTypes = (types) => {
  if (Array.isArray(types)) return types.map(parseCaptureType);
  check(typeof types === "string", "malformed expression table entry");
  return [...types].map((code) => (code === "s" ? { kind: "signal", value: null } : parseCaptureType(code)));
};

/**
 * Numbers travel only in the canonical form both sides write and the server
 * reads (render.parseInt and parseFloat): an int without leading zeros, sign
 * on zero or plus, inside 64 bits; a float64 as JavaScript's String writes
 * it, "-0" for negative zero.
 */
const intForm = /^(0|-?[1-9][0-9]*)$/;
export const isIntText = (v) => intForm.test(v) && BigInt.asIntN(64, BigInt(v)) === BigInt(v);
export const isFloatText = (v) => v !== "" && numberText(Number(v)) === v;

/** isPlainObject reports whether v is a plain object: of Object.prototype or of no prototype. */
export const isPlainObject = (v) => {
  if (typeof v !== "object" || v === null || Array.isArray(v)) return false;
  const proto = Object.getPrototypeOf(v);
  return proto === Object.prototype || proto === null;
};

/**
 * structOf returns the struct v of type with each field's value converted,
 * in declaration order. fromEntries makes own properties even of a name
 * like __proto__.
 */
const structOf = (type, v, convert) =>
  Object.fromEntries(
    type.fields.map(([name, field]) => {
      check(Object.hasOwn(v, name), () => `field ${name} missing`);
      return [name, convert(field, v[name])];
    }),
  );

/**
 * decodeValue reads an encoded value of type. Numbers travel as strings
 * because JSON numbers lose 64-bit integers and cannot say NaN. It is
 * strict: a missing or extra field, a wrong JSON type or an int outside 64
 * bits is an error. Structs and slices come out frozen, so code that
 * mutates one fails loudly; translated code never does.
 */
export const decodeValue = (type, v) => {
  switch (type.kind) {
    case "i": {
      // Only the canonical form, as the server reads ints: no leading zeros,
      // no sign on zero, no plus.
      check(typeof v === "string" && intForm.test(v), () => `int expected, got ${JSON.stringify(v)}`);
      const n = BigInt(v);
      // Translated code assumes every int is inside the signed 64-bit range,
      // which holds every int of at most 18 digits.
      if (v.length > 18) check(BigInt.asIntN(64, n) === n, () => `int out of 64-bit range: ${v}`);
      return n;
    }
    case "f":
      check(typeof v === "string" && isFloatText(v), () => `float64 expected, got ${JSON.stringify(v)}`);
      return Number(v);
    case "t":
      check(typeof v === "string", () => `string expected, got ${JSON.stringify(v)}`);
      return v;
    case "optional":
      return v === null ? null : decodeValue(type.value, v);
    case "b":
      check(typeof v === "boolean", () => `bool expected, got ${JSON.stringify(v)}`);
      return v;
    case "slice":
      check(Array.isArray(v), () => `slice expected, got ${JSON.stringify(v)}`);
      return Object.freeze(v.map((element) => decodeValue(type.element, element)));
    case "struct": {
      check(isPlainObject(v), () => `struct expected, got ${JSON.stringify(v)}`);
      const names = Object.keys(v);
      check(names.length === type.fields.length, () => `struct fields ${JSON.stringify(names)} do not match the type`);
      return Object.freeze(structOf(type, v, decodeValue));
    }
  }
  throw new Error(`a value cannot have type ${type.kind}`);
};

/**
 * decodeTyped reads a result as an answer carries it, [TYPE, value]: a
 * procedure call's, a resource set's.
 */
export const decodeTyped = (pair) => {
  check(Array.isArray(pair) && pair.length === 2, "not [TYPE, value]");
  return decodeValue(parseValueType(pair[0]), pair[1]);
};

/**
 * numberText writes a float64 so that the server reads back exactly it.
 * String() covers NaN and the infinities but writes -0 as "0".
 */
const numberText = (n) => (Object.is(n, -0) ? "-0" : String(n));

/**
 * int64Text writes an int, which has to fit Go's int: translated code keeps
 * ints inside 64 bits, so a larger one is a bug that must not reach the
 * server.
 */
const int64Text = (v) => {
  check(BigInt.asIntN(64, v) === v, () => `int ${v} is outside the signed 64-bit range`);
  return v.toString();
};

/**
 * wellFormed replaces lone surrogates with U+FFFD, because the server
 * refuses strings that are not valid UTF-8.
 */
const loneSurrogate = /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/g;
const wellFormed = (s) => (typeof s.toWellFormed === "function" ? s.toWellFormed() : s.replace(loneSurrogate, "\uFFFD"));

/**
 * encodeValue writes a value of type in the encoded form. It reads the value
 * only; nothing is changed.
 */
export const encodeValue = (type, v) => {
  switch (type.kind) {
    case "i":
      check(typeof v === "bigint", () => `int expected, got ${typeof v}`);
      return int64Text(v);
    case "f":
      check(typeof v === "number", () => `float64 expected, got ${typeof v}`);
      return numberText(v);
    case "t":
      check(typeof v === "string", () => `string expected, got ${typeof v}`);
      return wellFormed(v);
    case "b":
      check(typeof v === "boolean", () => `bool expected, got ${typeof v}`);
      return v;
    case "optional":
      return v === null ? null : encodeValue(type.value, v);
    case "slice":
      check(Array.isArray(v), "slice expected");
      return v.map((element) => encodeValue(type.element, element));
    case "struct":
      check(isPlainObject(v), "struct expected");
      return structOf(type, v, encodeValue);
  }
  throw new Error(`a value cannot have type ${type.kind}`);
};

/**
 * encodeArgument writes a procedure argument by its JavaScript value alone,
 * since the browser does not know the parameter types: an int is a BigInt,
 * a float64 a number, a slice an array and a struct a plain object, written
 * field by field in its own key order, a nil optional value null. The
 * server decodes by its types.
 */
export const encodeArgument = (v) => {
  if (v === null) return null;
  switch (typeof v) {
    case "bigint":
      return int64Text(v);
    case "number":
      return numberText(v);
    case "string":
      return wellFormed(v);
    case "boolean":
      return v;
  }
  if (Array.isArray(v)) return v.map(encodeArgument);
  if (isPlainObject(v)) return Object.fromEntries(Object.entries(v).map(([name, field]) => [name, encodeArgument(field)]));
  throw new Error(`cannot send a value of type ${typeof v}`);
};

// ---------------------------------------------------------------------------
// Signals and computeds

/**
 * signalInfo holds the identity and value type of every signal created from
 * a payload, so its value can be sent back to the server in the same form,
 * and the encoded value the server gave it, the one it was created with or
 * one a shard's new render set that is no echo of the value its request
 * sent: { id, type, typeText, initial }.
 */
export const signalInfo = new WeakMap();

/**
 * seedKeys holds, for each State a page view declared ($.seed), { keys,
 * site }: the keys of URL state its seed reads, none for a constant seed,
 * or null when the generator could not tell, and the place of its call: a
 * navigation that changes a render key keeps its value unless one of them
 * changed, from a State of the same site (regionState.js).
 */
export const seedKeys = new WeakMap();

/**
 * varied holds the States a page view made inside a body of an if, a for
 * or a switch case (blockRender.js pageSlots vary): unknown, whatever their
 * seed, never kept (regionState.js), as the server's member k lists them.
 */
export const varied = new WeakSet();

/**
 * registryKey keys the registry by the identity's JSON text, so the number 2
 * and the string "2" stay apart.
 */
export const registryKey = (id) => JSON.stringify(id);

/**
 * A signal's identity (isIdentity, signalTable.js). A shard instance is its
 * place among the shards of each level: 1, 2.1, ..., after "0." in the page
 * region (region.js).
 */
export const instanceForm = /^(0\.)?[1-9][0-9]{0,5}(\.[1-9][0-9]{0,5}){0,7}$/;
export { isIdentity };
const checkId = (id) => check(isIdentity(id), () => `bad identity ${JSON.stringify(id)}`);

/**
 * inScope reports whether identity id was declared inside shard instance or
 * inside a shard nested in it: "INSTANCE:n" or "INSTANCE.m:n".
 */
export const inScope = (id, instance) =>
  typeof id === "string" && (id.startsWith(`${instance}:`) || id.startsWith(`${instance}.`));

/**
 * redeclaration describes the content of a shard rendered again: identities
 * of its scope may be declared anew, once each. sent holds the values the
 * request carried, identity text -> [TYPE, value].
 * kept lists the signals whose browser value won over a different value the
 * server rendered, so the new content can be brought to the browser's value.
 * region marks the page region's new content (region.js startRegion): its
 * scope is declared anew whole, and a signal of the layouts it captures
 * whose browser value differs from the one its entry declares is kept too.
 */
export const redeclaration = (instance, sent, region = false) => ({ instance, sent, region, done: new Set(), kept: new Set() });

/**
 * readsKept reports whether the binding running now read, directly or
 * through computeds, a signal that shows an optimistic layer
 * (add-optimistic) or a storage signal (add-storage-signals), whose value
 * the server never knows, or, in a shard's new content, a signal whose browser
 * value was kept over a different value the server rendered there (in a
 * new page region, a layout's signal whose browser value moved), or the
 * runtime's own state of the page (runtimeState: a form's, a procedure's, a
 * shard's), which the server rendered at rest: anywhere once it moved from
 * rest (a shard's load that started before the binding's first run). Such a
 * binding writes on its first run when what the server rendered differs.
 */
export const readsKept = (ctx) => {
  if (readsUnrendered() || readsRuntimeState(true)) return true;
  const r = ctx.redeclaration;
  return r !== undefined && ((!r.region && readsRuntimeState()) || (r.kept.size > 0 && readsAny(r.kept)));
};

/**
 * redeclares reports whether this declaration of id is the first one of a
 * rendered-again shard's scope, which may replace what the registry holds.
 */
const redeclares = (ctx, id) => {
  const r = ctx.redeclaration;
  if (r === undefined || !inScope(id, r.instance) || r.done.has(id)) return false;
  r.done.add(id);
  return true;
};

/**
 * sameEncoded compares two encoded values. Encodings write struct fields in
 * declaration order, so equal values have equal JSON text.
 */
export const sameEncoded = (a, b) => JSON.stringify(a) === JSON.stringify(b);

/**
 * decodeSignal reads [id, TYPE, value]. The first occurrence of an identity
 * creates the signal; later ones reuse it and ignore their value, so the
 * format needs no ordering rules. One exception: in the new content of a
 * shard rendered again, the server's declaration of a signal of the shard's
 * scope wins, unless the browser's value changed while the request was under
 * way; then the browser's value stays.
 * declared, when given, is the value type the expression expects; the
 * entry's type must be the same. A reference [id] reads its entry in the
 * signal table of the render (signalTable.js), on every reference, so the
 * type is checked each time; the registry creates the signal once.
 * A storage signal's declaration returns the page's storage signal
 * (storageState.js), which every declaration of its area and key shares.
 */
export const decodeSignal = (entry, ctx, declared = null) => {
  // A live payload (liveEntry) passes the signal itself; JSON cannot.
  if (signalInfo.has(entry)) return entry;
  const s = declareSignal(entry, ctx, declared);
  return storedOf.get(s) ?? s;
};

const declareSignal = (entry, ctx, declared, stored = false) => {
  if (isReference(entry)) return declareSignal(tableEntry(ctx, entry[0]), ctx, declared);
  // The entries of URL state, snapshots and storage signals carry a fourth
  // member, the binding (urlState.js, storageState.js).
  if (Array.isArray(entry) && entry.length === 4) {
    const storage = storageKinds.includes(entry[3]?.[0]);
    return (storage ? bindStorage : bindSignal)(declareSignal(entry.slice(0, 3), ctx, declared, storage), entry[3], ctx);
  }
  check(Array.isArray(entry) && entry.length === 3, () => `signal expected, got ${JSON.stringify(entry)}`);
  const [id, typeText, value] = entry;
  checkId(id);
  const type = parseValueType(typeText);
  if (declared !== null) check(sameEncoded(type, declared), () => `signal of ${typeText} where another type is expected`);
  const key = registryKey(id);
  const existing = ctx.signals.get(key);
  // The first declaration of the identity in a rendered-again shard's scope.
  const anew = existing !== undefined && redeclares(ctx, id);
  // A new identity, or one of the scope that the server now declares with
  // another type (or that was a derived value), or that is or was a storage
  // signal's declaration, whose own signal is never sent nor set, so it
  // could only be kept and asked for again: a new signal, for the new
  // content. The old one stays with its old readers until they go.
  if (existing === undefined || (anew && (signalInfo.get(existing)?.typeText !== typeText || stored || storedOf.has(existing)))) {
    const s = signal(decodeValue(type, value));
    signalInfo.set(s, { id, type, typeText, initial: value });
    ctx.signals.set(key, s);
    return s;
  }
  check(signalInfo.has(existing), () => `identity ${key} is a derived value, not a signal`);
  // Never a value of one type in a signal of another.
  check(signalInfo.get(existing).typeText === typeText, () => `identity ${key} was declared with another type`);
  if (anew) {
    const sent = ctx.redeclaration.sent[id];
    const now = untracked(() => encodeValue(type, existing.value()));
    const fresh = decodeValue(type, value);
    const echo = sent?.[0] === typeText && sameEncoded(sent[1], value);
    if (sent?.[0] === typeText && sameEncoded(sent[1], now)) existing.set(fresh);
    else if (!sameEncoded(now, value)) ctx.redeclaration.kept.add(existing);
    // The server's value, unless it echoes what the request sent: a value
    // the visitor typed stays the visitor's (add-refresh-page).
    if (!echo) signalInfo.get(existing).initial = value;
  } else if (ctx.redeclaration?.region && !inScope(id, ctx.redeclaration.instance) && !sameEncoded(untracked(() => encodeValue(type, existing.value())), value) && !followsAddress(existing, ctx)) {
    // A new page region's marker over a layout's signal whose browser value
    // moved since the layout was rendered: its binding writes on its first
    // run (readsKept). Not URL state, which the swap sets from the address
    // the server rendered the region for.
    ctx.redeclaration.kept.add(existing);
  }
  return existing;
};

/**
 * holdScoped declares the table's shard-state entries no marker referred
 * to: every shard's for a page (instance ""), the instance's and its nested
 * shards' for an answer, by decodeSignal's rules. A failing entry is
 * reported and skipped.
 */
export const holdScoped = (ctx, instance) => {
  const state = ctx.signalTable;
  if (state.problem !== null) return;
  for (const entry of state.signals.values()) {
    const [id, typeText] = entry;
    if (typeText === "=" || typeof id !== "string" || (instance !== "" && !inScope(id, instance))) continue;
    try {
      decodeSignal(entry, ctx);
    } catch (error) {
      reportSkipped(`templstack: signal ${id} of the signal table skipped`, error);
    }
  }
};

/**
 * payloadScope tracks the derived values of one payload: open while their
 * captures are decoded (one capturing itself is an error, not endless
 * recursion), declared once written in full, which a short reference needs.
 */
export const payloadScope = () => ({ open: new Set(), declared: new Set() });

/**
 * decodeComputed reads [id, "=", REF, PAYLOAD]: the value of expression REF
 * applied to the captures in PAYLOAD. One computed per identity, first
 * declaration wins, as for signals.
 */
const decodeComputed = (entry, ctx, scope) => {
  check(entry.length === 4, () => `computed expected, got ${JSON.stringify(entry)}`);
  const [id, , ref, payload] = entry;
  checkId(id);
  const key = registryKey(id);
  // A computed of a rendered-again shard's scope is defined anew with the
  // captures the server wrote this time.
  if (ctx.signals.has(key) && !redeclares(ctx, id)) {
    check(!signalInfo.has(ctx.signals.get(key)), () => `identity ${key} is a signal, not a derived value`);
    scope.declared.add(key);
    // Its payload was decoded by an earlier marker, but this payload may
    // refer to the derived values nested in it by short references.
    markDeclared(ref, payload, ctx, scope);
    return ctx.signals.get(key);
  }
  check(!scope.open.has(key), () => `computed ${key} captures itself`);
  scope.open.add(key);
  const [fn, types] = lookup(ref, ctx.table);
  const captures = decodeCaptures(payload, types, ctx, scope);
  const c = computed(() => fn(...captures), `computed ${ref}`);
  ctx.signals.set(key, c);
  scope.open.delete(key);
  scope.declared.add(key);
  return c;
};

/**
 * markDeclared walks the full entries nested in a registered derived value's
 * payload and marks those that are registered derived values as declared in
 * this payload, without decoding or redefining anything.
 */
const markDeclared = (ref, payload, ctx, scope) => {
  let types;
  try {
    [, types] = lookup(ref, ctx.table);
  } catch {
    return;
  }
  if (!Array.isArray(payload)) return;
  payload.forEach((entry, i) => {
    if (types[i]?.kind !== "signal" || !Array.isArray(entry) || entry.length !== 4 || entry[1] !== "=") return;
    const key = registryKey(entry[0]);
    const found = ctx.signals.get(key);
    if (found === undefined || signalInfo.has(found)) return;
    scope.declared.add(key);
    markDeclared(entry[2], entry[3], ctx, scope);
  });
};

/**
 * knownComputed reads [id, "="], the short form of a derived value declared
 * in full earlier in the same payload, left to right and depth first, the
 * order the server writes. Nothing else: not one of another payload.
 */
const knownComputed = (entry, ctx, scope) => {
  const [id] = entry;
  checkId(id);
  const key = registryKey(id);
  check(scope.declared.has(key), () => `derived value ${key} is not declared before in this payload`);
  return ctx.signals.get(key);
};

/**
 * decodeReactive reads a capture of a signal type: a signal or a computed,
 * written inline or as a reference [id] to the render's signal table, whose
 * derived entries refer to the table's other entries.
 */
const decodeReactive = (entry, ctx, scope, declared) => {
  if (isReference(entry)) {
    const full = tableEntry(ctx, entry[0]);
    return full[1] === "=" ? decodeComputed(full, ctx, scope) : decodeSignal(full, ctx, declared);
  }
  if (Array.isArray(entry) && entry[1] === "=") {
    return entry.length === 2 ? knownComputed(entry, ctx, scope) : decodeComputed(entry, ctx, scope);
  }
  return decodeSignal(entry, ctx, declared);
};

// ---------------------------------------------------------------------------
// Shard state

/**
 * shardState returns the request state of shard name for the page of ctx,
 * shared by its instances and by every expression that reads it (design
 * decision 6 of add-pending-state): pending() is true while at least one
 * instance is busy, failed() holds the text of the last request that ended
 * in failure. An instance reports with busy(on), which counts it once while
 * it is busy, and ended(text), "" for a success. Like a procedure's, the
 * state is the runtime's bookkeeping, not a read of the effect that writes
 * it.
 */
export const shardState = (name, ctx) => {
  const known = ctx.shards.get(name);
  if (known) return known;
  const busy = runtimeState(signal(0)); // instances with a request queued or under way
  const failed = runtimeState(signal(""));
  const pending = computed(() => busy.get() > 0, `shard ${name}`);
  const state = {
    pending: () => pending.get(),
    failed: () => failed.get(),
    busy: (on) => bookkeeping(() => busy.set(busy.get() + (on ? 1 : -1))),
    ended: (text) => bookkeeping(() => failed.set(text)),
  };
  ctx.shards.set(name, state);
  return state;
};

/**
 * shard returns the object translated code uses for shard name:
 * x.pending(), x.failed() and x.refresh(), which renders the shard's live
 * instances on the page again. The name comes from the payload, as a
 * procedure's (see procedure).
 */
const shard = (name, ctx) => {
  check(typeof name === "string" && name !== "", () => `shard name expected, got ${JSON.stringify(name)}`);
  const { pending, failed } = shardState(name, ctx);
  return { pending, failed, refresh: () => refreshShards(ctx, [name]) };
};

// ---------------------------------------------------------------------------
// Zero handles

/**
 * unset returns a method that throws for method of a zero handle of type:
 * acting on it fails as on the server, which panics there.
 */
const unset = (method, type) => () => {
  throw new Error(`templstack: ${method} of a zero ${type}: an options field or a variable left unset; its state reads as nothing pending and nothing failed, but it cannot act`);
};

const atRest = { pending: () => false, failed: () => "" };
const zeroForm = Object.freeze({
  ...atRest,
  name: "",
  key: "",
  errors: () => ({}),
  outcome: () => null,
  at: () => zeroForm,
  error: () => "",
  progress: () => 0,
  sent: () => 0n,
  total: () => 0n,
  // As on the server: nothing to reset, nothing to cancel.
  reset: () => {},
  cancel: () => {},
});

/**
 * zeroHandles are the objects translated code uses for a procedure or
 * stream, a shard, a resource and a form left at its Go zero value, an
 * options field a caller leaves out, which the server writes null
 * (render.Payload): their state reads as the server reads it, nothing
 * pending, nothing failed, no error, no progress; a call, a refresh and a
 * resource's value throw, naming the zero handle.
 */
const zeroHandles = {
  procedure: Object.freeze({ ...atRest, call: unset("Call", "ui.Proc"), each: unset("Each", "ui.Stream") }),
  shard: Object.freeze({ ...atRest, refresh: unset("Refresh", "ui.Shard") }),
  resource: Object.freeze({ ...atRest, get: unset("Get", "ui.Resource"), fetch: unset("Get", "ui.Resource"), refresh: unset("Refresh", "ui.Resource") }),
  form: zeroForm,
};

// ---------------------------------------------------------------------------
// Expressions

/**
 * lookup returns the expression function and its capture types for ref.
 */
export const lookup = (ref, table) => {
  check(typeof ref === "string" && reference.test(ref), () => `reference ${JSON.stringify(ref)} is not key.index`);
  const [key, index] = ref.split(".");
  const entries = Object.hasOwn(table, key) ? table[key] : undefined;
  const entry = Array.isArray(entries) ? entries[Number(index)] : undefined;
  check(Array.isArray(entry), () => `unknown reference ${ref}`);
  const [fn, types] = entry;
  check(typeof fn === "function", "malformed expression table entry");
  return [fn, captureTypes(types)];
};

/**
 * decodeCaptures reads a payload by the capture types of its expression.
 */
const decodeCaptures = (payload, types, ctx, scope = payloadScope()) => {
  check(Array.isArray(payload) && payload.length === types.length, () => `payload must be an array of ${types.length}`);
  return payload.map((value, i) => {
    if (value === null && Object.hasOwn(zeroHandles, types[i].kind)) return zeroHandles[types[i].kind];
    if (types[i].kind === "signal") return decodeReactive(value, ctx, scope, types[i].value);
    if (types[i].kind === "procedure") return procedure(value, ctx);
    if (types[i].kind === "ref") return decodeRef(isIdentity(value) ? value : null, ctx);
    if (types[i].kind === "shard") return shard(value, ctx);
    if (types[i].kind === "form") return form(value, ctx);
    if (types[i].kind === "resource") return resource(value, ctx);
    return decodeValue(types[i], value);
  });
};

/**
 * resolve returns the expression function of ref and its captures decoded
 * from payload, parsed JSON. scope is shared by the parts of one payload
 * (an effect's two capture arrays).
 */
export const resolve = (ref, payload, ctx, scope = payloadScope()) => {
  const [fn, types] = lookup(ref, ctx.table);
  return [fn, decodeCaptures(payload, types, ctx, scope)];
};

/**
 * bind resolves the marker "REF PAYLOAD" and hands it to setup. Any failure
 * is reported with the reference and the walk goes on with the next marker.
 */
export const bind = (spec, ctx, setup) => {
  const space = spec.indexOf(" ");
  const ref = space < 0 ? spec : spec.slice(0, space);
  try {
    check(space > 0, "marker has no payload");
    if (spec[space + 1] === "@") {
      const { fn, captures } = liveEntry(ctx, ref, spec.slice(space + 1));
      setup(ref, fn, captures);
      return;
    }
    // The reference first: a bad one is reported as such.
    const [fn, types] = lookup(ref, ctx.table);
    const captures = decodeCaptures(JSON.parse(spec.slice(space + 1)), types, ctx);
    setup(ref, fn, captures);
  } catch (error) {
    reportSkipped(`templstack: binding ${ref} skipped`, error);
  }
};

/**
 * liveEntry returns the entry of the live payload "@N" of the marker ref:
 * entry N of ctx.live, the list of live values a block's or a page view's
 * render in the browser made for its markers (blockRender.js), a nested
 * block's comment included. Only the walk of such a render carries
 * ctx.live; a page or a shard answer cannot name its entries.
 */
export const liveEntry = (ctx, ref, payload) => {
  check(ctx.live !== undefined, "a live payload outside a render in the browser");
  check(/^@(0|[1-9][0-9]*)$/.test(payload), "malformed live payload");
  const entry = ctx.live[Number(payload.slice(1))];
  check(entry?.ref === ref, () => `live payload ${payload} is not of ${ref}`);
  return entry;
};

/**
 * own creates an effect that belongs to ctx's owner, and returns its stop.
 */
export const own = (ctx, fn, label) => {
  const stop = effect(fn, label);
  ctx.owner.onDispose(stop);
  return stop;
};
