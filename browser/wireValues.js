// The values of the wire format: the type descriptors of captures, and the
// encoded form of a value, read and written (design decision 7 of
// add-first-page and its later additions). Signals and expressions are
// wire.js's. The server's side is internal/render/values.go.

/**
 * check throws an error with message unless ok. A message built from the
 * value checked is given as a function that builds it, called only on
 * failure: checks run for every value and marker a page decodes.
 */
export const check = (ok, message) => {
  if (!ok) throw new Error(typeof message === "function" ? message() : message);
};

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
 * handleKinds are the kinds written as one letter that exist only at the
 * top of a capture's type.
 */
const handleKinds = new Map([["p", "procedure"], ["r", "ref"], ["h", "shard"], ["F", "form"], ["q", "resource"]]);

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
  if (top && handleKinds.has(c)) return [{ kind: handleKinds.get(c) }, i + 1];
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
 * Numbers travel only in the canonical form both sides write and the server
 * reads (render.parseInt and parseFloat): an int without leading zeros, sign
 * on zero or plus, inside 64 bits; a float64 as JavaScript's String writes
 * it, "-0" for negative zero.
 */
const intForm = /^(0|-?[1-9][0-9]*)$/;
/**
 * intLength is the length of the longest int of 64 bits,
 * "-9223372036854775808". A longer text is refused by its length: it may be
 * the visitor's (an address, a storage key), and parsing it costs time that
 * grows with it.
 */
const intLength = 20;
export const isIntText = (v) => !(v.length > intLength) && intForm.test(v) && BigInt.asIntN(64, BigInt(v)) === BigInt(v);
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
      check(v.length <= intLength, () => `int out of 64-bit range: ${v.slice(0, 40)}...`);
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
 * storedNumbers returns the parsed JSON v of type, which another script
 * wrote (a storage key, an event's detail), with every bare number turned
 * into the wire's text: a safe integer where an int is declared, a finite
 * number where a float64 is, at any depth of slices and structs, optional
 * values included. Anything else is left as it is, for decodeValue to
 * accept or refuse; writes keep the wire's strings.
 */
export const storedNumbers = (type, v) => {
  if (type.kind === "optional") return storedNumbers(type.value, v);
  if (type.kind === "i" && Number.isSafeInteger(v)) return String(v);
  if (type.kind === "f" && Number.isFinite(v)) return encodeValue(type, v);
  if (type.kind === "slice" && Array.isArray(v)) return v.map((element) => storedNumbers(type.element, element));
  if (type.kind !== "struct" || typeof v !== "object" || v === null || Array.isArray(v)) return v;
  const fields = new Map(type.fields);
  return Object.fromEntries(Object.entries(v).map(([name, field]) => [name, fields.has(name) ? storedNumbers(fields.get(name), field) : field]));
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
