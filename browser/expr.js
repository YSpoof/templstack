// Helpers called by translated Go: reactive expressions, handlers, a
// template's statements and function values. Each one reproduces a Go rule
// that plain JavaScript does not follow. A Go integer of any type is a BigInt
// here, always inside its type's range (intN, uintN).

export { detailOf, dispatch } from "./appEvents.js";
export { byID } from "./refs.js";
export { after, afterKeyed, copyText, exitFullscreen, postToWorker, vibrate } from "./device.js";
export { date, decimal, fixed, money, number, pathEscape, plural, queryEscape, toLower, toUpper, upperFirst, url } from "./format.js";
// URL state in a page view (blockIsland.js) and in its reads ($q, the query);
// render is true for a render key, shared for a handle's Use (urlState.js
// queryWords).
export { readFlag, readQuery } from "./urlQuery.js";
export const query = (b, key, typeText, initial, render = false, shared = false) => b.query(key, typeText, initial, render, shared);
export const queryFlag = (b, key, render = false, shared = false) => b.queryFlag(key, render, shared);
import { documentLoadPending } from "./documentLoad.js";
import { untracked } from "./reactive.js";
import { seedKeys } from "./wire.js";

/**
 * peek is s.Peek() translated: what s.get() reads, an optimistic layer
 * included, without subscribing the effect, computed or block that runs it.
 */
export const peek = (s) => untracked(() => s.get());

/**
 * seed marks s, the signal of a State a page view declares, with the keys
 * of URL state its seed reads: an array, empty for a constant seed, or null
 * for a seed the generator could not classify; and with site, the place of
 * its call, "" for the latter (internal/templgen statekeys.go). It returns
 * s.
 */
export const seed = (s, keys, site = "") => {
  seedKeys.set(s, { keys, site });
  return s;
};

/**
 * forms holds the forms and raw HTML of renders in the browser
 * (formRender.js) once it loaded: a module of generated code that writes a
 * form or raw HTML imports it (ui/assets.go builderImports), so an application
 * without them never loads it.
 */
let forms = null;

/** registerForms is called by formRender.js as it loads. */
export const registerForms = (methods) => {
  forms = methods;
};

/**
 * formMethods returns the builder's methods of a render with ctx that write
 * forms and raw HTML (formRender.js formMethods), none before it loaded.
 */
export const formMethods = (ctx, esc) => forms?.formMethods(ctx, esc) ?? {};

/** rendersForms reports whether formRender.js loaded: only then does anything read what a failed submission gives back. */
export const rendersForms = () => forms !== null;

/** formValues is f.Values(initial) translated (formRender.js formValues). */
export const formValues = (form, initial, typeText) => forms.formValues(form, initial, typeText);

/** formAt is f.At(key) translated (formRender.js formAt). */
export const formAt = (form, key) => forms.formAt(form, key);

/**
 * fileURLs holds, by identity, the addresses of the files of sets that the
 * loaded modules of generated code registered ($.files).
 */
const fileURLs = new Map();

/**
 * files records the addresses of table, { ID: URL }: a module of generated
 * code that names files calls it as it loads, with the addresses the server
 * wrote of those files alone (ui/fileurls.go).
 */
export const files = (table) => {
  for (const [id, url] of Object.entries(table)) fileURLs.set(id, url);
};

/**
 * file is SET.URL(NAME) translated: the address of the file whose identity
 * is id, as the server's URL gives it. An identity no module registered
 * throws: the code was generated against another program.
 */
export const file = (id) => {
  const url = fileURLs.get(id);
  if (url === undefined) throw new Error(`templstack: the file ${id} is not registered: generate every package in one run`);
  return url;
};

/**
 * Panic is thrown where Go panics. Its message is the Go panic message.
 */
export class Panic extends Error {
  name = "Panic";
}

/**
 * panic(msg) of a string: the statement throws, so it is a function.
 */
export const panic = (msg) => {
  throw new Panic(msg);
};

/**
 * *p of an optional value, null or its scalar: nil panics as in Go.
 */
export const deref = (p) => {
  if (p === null) throw new Panic("runtime error: invalid memory address or nil pointer dereference");
  return p;
};

/**
 * Go integers wrap around at 64 bits in two's complement.
 */
const wrap = (x) => BigInt.asIntN(64, x);

export const add = (a, b) => wrap(a + b);
export const sub = (a, b) => wrap(a - b);
export const mul = (a, b) => wrap(a * b);
export const neg = (a) => wrap(-a);

/**
 * The other integer types: a result of the 64-bit helpers, or a converted
 * value, reduced to a signed or unsigned type of bits bits, as Go wraps.
 */
export const intN = (bits, x) => BigInt.asIntN(bits, x);
export const uintN = (bits, x) => BigInt.asUintN(bits, x);

/**
 * Go panics on integer division by zero. BigInt would throw a RangeError.
 */
const divisor = (b) => {
  if (b === 0n) throw new Panic("runtime error: integer divide by zero");
  return b;
};

/**
 * BigInt division truncates toward zero like Go. MinInt64 / -1 leaves the
 * range and wraps back to MinInt64, as in Go.
 */
export const div = (a, b) => wrap(a / divisor(b));
export const rem = (a, b) => a % divisor(b);

/**
 * float64(i): the nearest float64, ties to even.
 */
export const float = (a) => Number(a);

/**
 * len(s) counts UTF-8 bytes. JavaScript's length counts UTF-16 units.
 */
const encoder = new TextEncoder();
export const len = (s) => BigInt(encoder.encode(s).length);

/**
 * Go orders strings by byte, which for UTF-8 is code point order. UTF-16
 * units order surrogates (code points from U+10000) below U+E000..U+FFFF, so
 * this moves the two ranges before comparing.
 */
const rank = (unit) => {
  if (unit < 0xd800) return unit;
  return unit < 0xe000 ? unit + 0x2000 : unit - 0x800;
};

/**
 * cmp returns a negative number, zero or a positive number as a sorts before,
 * equal to or after b.
 */
export const cmp = (a, b) => {
  const shared = Math.min(a.length, b.length);
  for (let i = 0; i < shared; i++) {
    const x = a.charCodeAt(i);
    const y = b.charCodeAt(i);
    if (x !== y) return rank(x) - rank(y);
  }
  return a.length - b.length;
};

/**
 * rx.If: a function call, so both values are evaluated, as in Go.
 */
export const cond = (c, a, b) => (c ? a : b);

/**
 * rx.Format: the text shown for a value. For a float64 the form is defined as
 * what JavaScript prints, and Go reproduces it; a BigInt prints in decimal.
 */
export const text = (v) => String(v);

// Structs are plain objects keyed by field name and slices are arrays. The
// translated code never changes either, so sharing one stands in for Go's
// copy. Every helper below returns a new object or array.

/**
 * len(s) of a slice.
 */
export const length = (s) => BigInt(s.length);

/**
 * Go's message for an index out of range.
 */
const checkIndex = (s, i) => {
  if (i < 0n) throw new Panic(`runtime error: index out of range [${i}]`);
  if (i >= s.length) throw new Panic(`runtime error: index out of range [${i}] with length ${s.length}`);
  return Number(i);
};

/**
 * s[i]
 */
export const index = (s, i) => s[checkIndex(s, i)];

/**
 * == on structs: field by field, so a not-a-number field is unequal and
 * negative zero equals zero, as in Go.
 */
export const equal = (a, b) => {
  if (typeof a !== "object") return a === b;
  for (const key of Object.keys(a)) {
    if (!equal(a[key], b[key])) return false;
  }
  return true;
};

/**
 * A copy of object with the field at path set to value: the assignment
 * object.path = value.
 */
export const put = (value, object, key, ...rest) => ({
  ...object,
  [key]: rest.length === 0 ? value : put(value, object[key], ...rest),
});

/**
 * rx.Append and the builtin append (both give a new array), rx.With and
 * rx.Without.
 */
export const append = (s, values) => [...s, ...values];
export const replace = (s, i, value) => s.with(checkIndex(s, i), value);
export const remove = (s, i) => s.toSpliced(checkIndex(s, i), 1);

/**
 * Navigation: ui.Go(to), ui.Replace(to), ui.Back() and ui.RefreshPage() in
 * handlers and effect functions translate to go(to, false), go(to, true),
 * back() and refreshPage(). A constant absolute URL adds the argument true,
 * the only way a handler loads one; any other destination has to be a
 * path. The runtime installs
 * the page's navigation with navigateWith before it binds the page: one
 * that loads every destination as a document (navigateDocument.js), which
 * the navigation driver replaces once it loaded. Without any (a page bound
 * without the runtime's boot), a call is reported in the console and goes
 * nowhere.
 */
let navigation = null;

/**
 * navigateWith installs the navigation: an object with go(to, { replace,
 * external, redirect }), which returns a promise that resolves once the
 * destination is shown or its document load has started, to false when the
 * destination was refused, or the visitor kept the page at a leave guard's
 * question, and to "superseded" for a redirect whose page was not
 * shown, once the navigation that took its place ended, back(), backIfAny(), which goes back when the page's session
 * has an earlier entry and reports whether it did, reload({ ask }), which
 * reloads the page as a document after the guard's question (none with ask
 * false) and returns whether it goes, refresh(), which fetches the page on screen again and swaps it
 * in place keeping what the visitor entered (add-refresh-page), and
 * scrollToFragment(url), which scrolls to the element url's fragment names. redirect is
 * true for every caller that follows a server's redirect answer (a
 * procedure, a shard, a form): such a navigation never asks the leave guard
 * (add-navigation-hooks).
 */
export const navigateWith = (n) => {
  navigation = n;
};

/**
 * unavailable runs only for a page bound without the runtime's boot (node
 * tests that call start alone): boot installs a navigation first.
 */
const unavailable = () => console.error("templstack: navigation is not available on this page");

/**
 * follow goes to to with the installed navigation; the redirect answers of
 * forms, procedures and shards use it too. The promise never rejects; it
 * resolves to false when the destination was refused. When the navigation
 * started a document load, it resolves to "document" once that load
 * released the page (documentLoad.js): the caller's request stays pending
 * until then, and the redirect's events are dropped, whatever page is on
 * screen by then.
 */
export const follow = async (to, options) => {
  if (navigation === null) return unavailable();
  const before = documentLoadPending();
  const shown = await navigation.go(to, options);
  const load = documentLoadPending();
  if (load === null || load === before) return shown;
  await load;
  return "document";
};

export const go = (to, replace, external = false) => {
  follow(to, { replace, external });
};

/**
 * reloadPage reloads the page through the installed navigation (stale.js,
 * dev.js), returning whether it goes, or null without a navigation: the
 * caller then reloads itself.
 */
export const reloadPage = (options) => (navigation?.reload ? navigation.reload(options) : null);

/**
 * scrollToFragment scrolls the page on screen to the element the fragment
 * of url names, as a navigation in place does after it showed the page. It
 * reports whether there was one.
 */
export const scrollToFragment = (url) => navigation?.scrollToFragment?.(url) ?? false;

/**
 * refreshPage is ui.RefreshPage() and the answer of a procedure or a form
 * that called cx.RefreshPage. Nothing waits for it: a failure is reported.
 */
export const refreshPage = () => {
  if (navigation === null) return unavailable();
  const failed = (error) => console.error("templstack: refreshing the page failed", error);
  try {
    Promise.resolve(navigation.refresh()).catch(failed);
  } catch (error) {
    failed(error);
  }
};

export const back = () => {
  if (navigation === null) unavailable();
  else navigation.back();
};

/**
 * backOr is ui.BackOr(to): back when the navigation can tell there is an
 * earlier entry of the page's session (backIfAny goes there and says so),
 * else to to in place of the current entry, as ui.Replace.
 */
export const backOr = (to, external = false) => {
  if (navigation === null) unavailable();
  else if (navigation.backIfAny?.() !== true) go(to, true, external);
};

/**
 * Mapped calls of packages strings and strconv. The translated code builds
 * only valid Unicode (no string indexing or slicing), where UTF-8 and UTF-16
 * agree on prefixes, suffixes and where a match starts: both encodings are
 * self-synchronizing. Only offsets differ, which index8 converts.
 */
export const hasPrefix = (s, prefix) => s.startsWith(prefix);
export const hasSuffix = (s, suffix) => s.endsWith(suffix);
export const contains = (s, sub) => s.includes(sub);

/**
 * strings.ContainsAny: whether s holds any code point of chars.
 */
export const containsAny = (s, chars) => {
  for (const c of chars) if (s.includes(c)) return true;
  return false;
};

/** strings.TrimPrefix: s without prefix, when it starts with it. */
export const trimPrefix = (s, prefix) => (s.startsWith(prefix) ? s.slice(prefix.length) : s);

/**
 * strings.Index: the offset of the first match in UTF-8 bytes, or -1.
 */
export const index8 = (s, sub) => {
  const i = s.indexOf(sub);
  if (i < 0) return -1n;
  return len(s.slice(0, i));
};

/**
 * strings.ReplaceAll: split and join replace the matches left to right, as
 * Go does, and insert the new text as it is, where String.replaceAll would
 * read $& and $1 as patterns. An empty old string matches at the start and
 * after each code point.
 */
export const replaceAll = (s, old, now) => {
  if (old !== "") return s.split(old).join(now);
  if (s === "") return now;
  return now + Array.from(s).join(now) + now;
};

/**
 * strings.Split: an empty separator cuts between code points, as Go cuts
 * between UTF-8 sequences, and gives no element for an empty string.
 */
export const split = (s, sep) => (sep === "" ? Array.from(s) : s.split(sep));

/**
 * strings.TrimSpace removes Go's white space (unicode.IsSpace) at both ends:
 * JavaScript's trim also removes U+FEFF and keeps U+0085. Every one is a
 * single UTF-16 unit. A scan from both ends stays linear, as Go's is; a
 * regular expression anchored at the end backtracks over each run of
 * spaces inside the text.
 */
const spaces = new Set([0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x20, 0x85, 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000]);
for (let unit = 0x2000; unit <= 0x200a; unit++) spaces.add(unit);
export const trimSpace = (s) => {
  let start = 0;
  let end = s.length;
  while (start < end && spaces.has(s.charCodeAt(start))) start++;
  while (end > start && spaces.has(s.charCodeAt(end - 1))) end--;
  return s.slice(start, end);
};

export const join = (parts, sep) => parts.join(sep);

/**
 * strconv.Itoa: a BigInt prints in decimal with a leading minus.
 */
export const itoa = (n) => String(n);

/**
 * f.Name(rows, i, field) of a form: the name of a field of row i. An index
 * outside 0 to 999 (the server's render.FormRows) panics as the server's
 * Name does, without the form's name, which the expression does not hold.
 */
export const rowField = (rows, i, field) => {
  if (i < 0n || i > 999n) throw new Panic(`ui: form: Name: row ${i} is outside 0 to 999`);
  return `${rows}.${i}.${field}`;
};

/**
 * strconv.FormatBool: "true" or "false".
 */
export const formatBool = (b) => String(b);

/**
 * rx.ParseInt: ASCII digits after an optional sign, in the 64-bit range.
 * The pattern comes first: BigInt also accepts spaces, prefixes and "".
 */
const minInt = -(2n ** 63n);
const maxInt = 2n ** 63n - 1n;
export const parseInteger = (s) => {
  if (!/^[+-]?[0-9]+$/.test(s)) return { Value: 0n, OK: false };
  const n = BigInt(s);
  if (n < minInt || n > maxInt) return { Value: 0n, OK: false };
  return { Value: n, OK: true };
};

/**
 * rx.ParseDecimal: a decimal text times 10^places, in the 64-bit range
 * (browser/testdata/decimals.json, read by rx/parse_test.go too). The text
 * is trimmed of exactly space, tab, line feed, form feed and carriage
 * return (String.trim removes more), matched against the form decoding's
 * grammar, and read as digits: no float. A text over 64 UTF-16 units is
 * over 64 bytes; a shorter one over 64 bytes holds non-ASCII, which the
 * pattern refuses anyway.
 */
const decimalPattern = /^(-)?(?:([0-9]+)(?:\.([0-9]+))?|\.([0-9]+))(?:[eE]([-+])?([0-9]+))?$/;
const decimalTrim = /^[ \t\n\f\r]+|[ \t\n\f\r]+$/g;
export const parseDecimal = (s, places) => {
  const none = { Value: 0n, OK: false };
  if (s.length > 64 || places < 0n || places > 18n) return none;
  const m = decimalPattern.exec(s.replace(decimalTrim, ""));
  if (m === null) return none;
  const [, minus, whole = "", fracAfterWhole, fracAlone, expSign, expDigits = ""] = m;
  const frac = fracAfterWhole ?? fracAlone ?? "";
  let digits = (whole + frac).replace(/^0+/, "");
  if (digits === "") return { Value: 0n, OK: true };
  const exponentDigits = expDigits.replace(/^0+/, "");
  if (exponentDigits.length > 4) return none;
  const exponent = Number(exponentDigits || "0") * (expSign === "-" ? -1 : 1);
  let shift = Number(places) + exponent - frac.length;
  if (shift >= 0) {
    if (digits.length + shift > 19) return none;
    digits += "0".repeat(shift);
  } else {
    const keep = digits.length + shift;
    if (keep <= 0 || /[^0]/.test(digits.slice(keep))) return none;
    digits = digits.slice(0, keep);
  }
  const n = minus === undefined ? BigInt(digits) : -BigInt(digits);
  if (n < minInt || n > maxInt) return none;
  return { Value: n, OK: true };
};

/**
 * make([]T, n) and make([]T, n, c): n zero values, with Go's panics for a
 * negative length and a capacity below it. The array has no capacity:
 * translated code never writes past a slice's length (transpile/slices.go).
 */
export const make = (n, zero, cap = n) => {
  if (n < 0n) throw new Panic("runtime error: makeslice: len out of range");
  if (cap < n) throw new Panic("runtime error: makeslice: cap out of range");
  return new Array(Number(n)).fill(zero);
};

/**
 * min and max: Math.min and Math.max follow Go's rules for floats (a
 * not-a-number argument wins, -0 is below 0); integers compare as BigInts,
 * strings by byte order (cmp).
 */
const before = (a, b) => (typeof a === "string" ? cmp(a, b) < 0 : a < b);
const pick = (xs, wins) => xs.reduce((m, x) => (wins(x, m) ? x : m));
export const min = (...xs) => {
  if (typeof xs[0] === "number") return Math.min(...xs);
  return pick(xs, before);
};
export const max = (...xs) => {
  if (typeof xs[0] === "number") return Math.max(...xs);
  return pick(xs, (x, m) => before(m, x));
};

/**
 * for i, r := range s: each rune of s with the offset in UTF-8 bytes where
 * it starts, as BigInts. A lone surrogate, which only a value from the
 * page can hold, is U+FFFD of three bytes: the wire and len see it so too.
 */
const utf8Width = (r) => {
  if (r < 0x80) return 1n;
  if (r < 0x800) return 2n;
  if (r < 0x10000) return 3n;
  return 4n;
};
export const runes = (s) => {
  const out = [];
  let at = 0n;
  for (const ch of s) {
    let r = ch.codePointAt(0);
    if (r >= 0xd800 && r <= 0xdfff) r = 0xfffd;
    out.push([at, BigInt(r)]);
    at += utf8Width(r);
  }
  return out;
};

/**
 * string(r) of an integer: the rune's UTF-8 text, U+FFFD for a surrogate
 * or a value outside Unicode, as in Go.
 */
export const fromRune = (r) => {
  if (r < 0n || r > 0x10ffffn || (r >= 0xd800n && r <= 0xdfffn)) return "�";
  return String.fromCodePoint(Number(r));
};
