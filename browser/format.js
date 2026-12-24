// The twins of package format (format/*.go) and of the standard calls an
// expression maps to them (strings.ToUpper and ToLower, url.QueryEscape and
// PathEscape, templ.URL): each gives Go's text for the same arguments,
// checked on browser/testdata/format.json and on format's generated
// differential. A Go int is a BigInt here. No Intl, no locale, no time zone:
// every name and separator is a literal of both sides.

import { caseRanges } from "./caseTable.js";

/**
 * wellFormed replaces lone surrogates with U+FFFD: the string Go receives
 * for this one through the wire (wireValues.js), so the result is Go's for it.
 */
const loneSurrogate = /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/g;
const wellFormed = (s) => (typeof s.toWellFormed === "function" ? s.toWellFormed() : s.replace(loneSurrogate, "�"));

const monthsPT = ["janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"];
const monthsShortPT = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];
const weekdaysPT = ["domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"];
const monthsEN = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
const monthsShortEN = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const weekdaysEN = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

const maxOffset = 840n; // minutes, ±14:00
const minLocal = -62135596800000n; // 0001-01-01T00:00:00.000
const maxLocal = 253402300799999n; // 9999-12-31T23:59:59.999
const offsetMs = maxOffset * 60000n;

const pad = (n, width) => String(n).padStart(width, "0");

/**
 * zone is Z for offset 0, else ±hh:mm.
 */
const zone = (offset) => {
  if (offset === 0) return "Z";
  const sign = offset < 0 ? "-" : "+";
  const minutes = Math.abs(offset);
  return sign + pad(Math.trunc(minutes / 60), 2) + ":" + pad(minutes % 60, 2);
};

/**
 * format.Date: the local time ms + offset minutes, read from the UTC fields
 * of a Date, which ECMAScript defines by arithmetic on the proleptic
 * Gregorian calendar, as Go's time does. |local| < 2^53, so Number is exact.
 */
export const date = (ms, layout, offset) => {
  if (offset < -maxOffset || offset > maxOffset || ms < minLocal - offsetMs || ms > maxLocal + offsetMs) return "";
  const local = ms + offset * 60000n;
  if (local < minLocal || local > maxLocal) return "";
  const t = new Date(Number(local));
  const year = pad(t.getUTCFullYear(), 4);
  const month = t.getUTCMonth();
  const day = t.getUTCDate();
  const mm = pad(month + 1, 2);
  const dd = pad(day, 2);
  const hm = pad(t.getUTCHours(), 2) + ":" + pad(t.getUTCMinutes(), 2);
  const hms = hm + ":" + pad(t.getUTCSeconds(), 2);
  switch (layout) {
    case "isoDate":
      return `${year}-${mm}-${dd}`;
    case "isoDateTime":
      return `${year}-${mm}-${dd}T${hms}${zone(Number(offset))}`;
    case "dmy":
      return `${dd}/${mm}/${year}`;
    case "dmyHM":
      return `${dd}/${mm}/${year} ${hm}`;
    case "mdy":
      return `${mm}/${dd}/${year}`;
    case "hm":
      return hm;
    case "hms":
      return hms;
    case "dateLongPT":
      return `${day} de ${monthsPT[month]} de ${year}`;
    case "dateShortPT":
      return `${day} ${monthsShortPT[month]} ${year}`;
    case "monthYearPT":
      return `${monthsPT[month]} de ${year}`;
    case "weekdayPT":
      return weekdaysPT[t.getUTCDay()];
    case "dateLongEN":
      return `${monthsEN[month]} ${day}, ${year}`;
    case "dateShortEN":
      return `${monthsShortEN[month]} ${day}, ${year}`;
    case "monthYearEN":
      return `${monthsEN[month]} ${year}`;
    case "weekdayEN":
      return weekdaysEN[t.getUTCDay()];
  }
  return "";
};

/**
 * The group and decimal separators of each style. A Map: a style is any
 * string, so "toString" must not reach a prototype.
 */
const separators = new Map([
  ["pt", [".", ","]],
  ["en", [",", "."]],
  ["plain", ["", "."]],
]);
const maxPlaces = 18n;

/**
 * digitsText writes the decimal digits of a magnitude as places decimals in
 * a style, with a minus when negative and some digit is not zero.
 */
const digitsText = (digits, places, negative, style) => {
  const found = separators.get(style);
  if (found === undefined) return "";
  const [group, point] = found;
  if (digits.length <= places) digits = "0".repeat(places + 1 - digits.length) + digits;
  const whole = digits.slice(0, digits.length - places);
  let out = negative && /[1-9]/.test(digits) ? "-" : "";
  for (let i = 0; i < whole.length; i++) {
    if (i > 0 && (whole.length - i) % 3 === 0) out += group;
    out += whole[i];
  }
  return places > 0 ? out + point + digits.slice(whole.length) : out;
};

const magnitude = (n) => (n < 0n ? -n : n).toString();

/**
 * format.Decimal: units / 10^places by digit work on the BigInt.
 */
export const decimal = (units, places, style) => {
  if (places < 0n || places > maxPlaces) return "";
  return digitsText(magnitude(units), Number(places), units < 0n, style);
};

/**
 * format.Number: the digits grouped by three.
 */
export const number = (n, style) => decimal(n, 0n, style);

/**
 * format.Money: two decimals in the currency's form.
 */
export const money = (cents, currency) => {
  const sign = cents < 0n ? "-" : "";
  switch (currency) {
    case "brl":
      return sign + "R$ " + digitsText(magnitude(cents), 2, false, "pt");
    case "usd":
      return sign + "$" + digitsText(magnitude(cents), 2, false, "en");
  }
  return "";
};

/**
 * format.Fixed: toFixed rounds |f|'s exact value, ties to the larger
 * integer, which is half away from zero once the sign is put back; Go does
 * the same with big.Rat. It writes no exponent below 1e21.
 */
export const fixed = (f, places, style) => {
  if (Number.isNaN(f) || Math.abs(f) >= 1e21 || places < 0n || places > maxPlaces) return "";
  const p = Number(places);
  return digitsText(Math.abs(f).toFixed(p).replace(".", ""), p, f < 0, style);
};

/**
 * format.Plural: one for 1 and -1. The word is well-formed, as every twin's
 * result: Go returns the U+FFFD it received for a lone surrogate.
 */
export const plural = (n, one, other) => wellFormed(n === 1n || n === -1n ? one : other);

/**
 * The ranges of Go's unicode.CaseRanges, decoded from caseTable.js: first
 * and last code point, and the deltas to upper and to lower case, null in
 * an alternating upper/lower range.
 */
const first = [];
const last = [];
const toUpperDelta = [];
const toLowerDelta = [];
const delta = (field) => (field === "x" ? null : parseInt(field, 36));
{
  const fields = caseRanges.split(",");
  let next = 0;
  for (let i = 0; i < fields.length; i += 4) {
    const lo = next + parseInt(fields[i], 36);
    next = lo + parseInt(fields[i + 1], 36) + 1;
    first.push(lo);
    last.push(next - 1);
    toUpperDelta.push(delta(fields[i + 2]));
    toLowerDelta.push(delta(fields[i + 3]));
  }
}

/**
 * mapRune is Go's unicode.to: a binary search of the ranges, then the delta,
 * or in an alternating range the even (upper) or odd (lower) code point of
 * the pair.
 */
const mapRune = (r, deltas, odd) => {
  let a = 0;
  let b = first.length;
  while (a < b) {
    const m = (a + b) >> 1;
    if (r < first[m]) b = m;
    else if (r > last[m]) a = m + 1;
    else if (deltas[m] === null) return first[m] + (((r - first[m]) & ~1) | odd);
    else return r + deltas[m];
  }
  return r;
};

const mapString = (s, deltas, odd) => {
  let out = "";
  for (const c of wellFormed(s)) out += String.fromCodePoint(mapRune(c.codePointAt(0), deltas, odd));
  return out;
};

/**
 * strings.ToUpper and strings.ToLower: Go's simple mapping per code point,
 * never toUpperCase or toLowerCase, whose full and contextual mappings (ß to
 * SS, a final sigma) and Unicode version differ from Go's.
 */
export const toUpper = (s) => mapString(s, toUpperDelta, 0);
export const toLower = (s) => mapString(s, toLowerDelta, 1);

/**
 * format.UpperFirst: the first code point upper case, the rest as it is.
 */
export const upperFirst = (s) => {
  const w = wellFormed(s);
  if (w === "") return "";
  const r = w.codePointAt(0);
  return String.fromCodePoint(mapRune(r, toUpperDelta, 0)) + w.slice(r > 0xffff ? 2 : 1);
};

const percents = { "!": "%21", "'": "%27", "(": "%28", ")": "%29", "*": "%2A" };
const percent = (c) => percents[c];
const unescaped = (code) => String.fromCharCode(parseInt(code.slice(1), 16));

/**
 * url.QueryEscape: encodeURIComponent keeps Go's unreserved characters plus
 * ! ' ( ) *, which Go escapes; Go writes a space as +.
 */
export const queryEscape = (s) =>
  encodeURIComponent(wellFormed(s))
    .replace(/[!'()*]/g, percent)
    .replace(/%20/g, "+");

/**
 * url.PathEscape: as QueryEscape, but $ & + : = @ stay and a space is %20.
 */
export const pathEscape = (s) =>
  encodeURIComponent(wellFormed(s))
    .replace(/%(?:24|26|2B|3A|3D|40)/g, unescaped)
    .replace(/[!'()*]/g, percent);

/**
 * url is templ.URL: a value whose part before the first colon holds no slash
 * and is not one of these schemes, compared as Go's strings.EqualFold does,
 * becomes templ's failed-sanitization URL. Simple case folding maps U+017F
 * (long s) to s, which toLowerCase leaves; the other folds that reach ASCII
 * (the Kelvin sign to k) meet no letter of these schemes beyond toLowerCase.
 * A lone surrogate is U+FFFD, as for every twin that reads a string.
 */
const schemes = new Set(["http", "https", "mailto", "tel", "ftp", "ftps"]);
export const url = (value) => {
  const s = wellFormed(value);
  const colon = s.indexOf(":");
  if (colon < 0 || s.slice(0, colon).includes("/")) return s;
  return schemes.has(s.slice(0, colon).replace(/ſ/g, "s").toLowerCase()) ? s : "about:invalid#TemplFailedSanitizationURL";
};
