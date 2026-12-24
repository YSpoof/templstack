// The query of a URL that holds URL state (urlState.js): the values read from
// it and written to it by the rules both sides share (testdata/query.json,
// limits.json), and which navigations change only URL state.

import { decodeValue, encodeValue, parseValueType } from "./wireValues.js";

/**
 * queryValueBytes is the longest value, in bytes of decoded UTF-8, read
 * from a query or written to one (testdata/limits.json).
 */
export const queryValueBytes = 1024;

// ---------------------------------------------------------------------------
// Text forms (testdata/query.json): the server's rule (internal/render/query.go).

const utf8 = new TextEncoder();
/**
 * ignoreBOM keeps a leading byte order mark, as the server's unescape does.
 */
const strict = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true });
/** plain is ASCII text without "%". */
const plain = /^[\x00-\x24\x26-\x7f]*$/;

/**
 * decoded returns a query part with "+" as a space and escapes as UTF-8, or
 * null for a malformed escape or invalid UTF-8. A URL's query is ASCII, and
 * as long as the server lets it be: ASCII without an escape is its own
 * text, and an ASCII character its own byte, without a call for each.
 */
const decoded = (part) => {
  if (plain.test(part)) return part.replaceAll("+", " ");
  const bytes = [];
  for (let i = 0; i < part.length; i++) {
    const code = part.charCodeAt(i);
    if (code === 0x25) {
      const hex = part.slice(i + 1, i + 3);
      if (!/^[0-9A-Fa-f]{2}$/.test(hex)) return null;
      bytes.push(parseInt(hex, 16));
      i += 2;
    } else if (code === 0x2b) bytes.push(32);
    else if (code < 0x80) bytes.push(code);
    else bytes.push(...utf8.encode(part[i]));
  }
  try {
    return strict.decode(new Uint8Array(bytes));
  } catch {
    return null;
  }
};

/**
 * pairs returns the pairs of a query (without "?") as { text, key, value },
 * key and value decoded, null for a pair skipped by the rule: a malformed
 * escape, invalid UTF-8 or a ";". Empty parts are left out.
 */
const pairs = (query) =>
  query
    .split("&")
    .filter((text) => text !== "")
    .map((text) => {
      const at = text.indexOf("=");
      const key = decoded(at < 0 ? text : text.slice(0, at));
      const value = decoded(at < 0 ? "" : text.slice(at + 1));
      const skipped = text.includes(";") || key === null || value === null;
      return { text, key: skipped ? null : key, value: skipped ? null : value };
    });

/**
 * queryValue returns the value of the one pair whose key is key, or null
 * when there is none or several, or it exceeds queryValueBytes.
 */
const queryValue = (query, key) => {
  const found = pairs(query).filter((pair) => pair.key === key);
  return found.length === 1 && utf8.encode(found[0].value).length <= queryValueBytes ? found[0].value : null;
};

/**
 * valueOf reads text as a value of the scalar type typeText ("t", "i", "f",
 * "b"), or returns undefined when text is not in its form.
 */
const valueOf = (typeText, text) => {
  switch (typeText) {
    case "t":
      return text;
    case "b":
      if (text === "true") return true;
      return text === "false" ? false : undefined;
    default:
      try {
        return decodeValue(parseValueType(typeText), text);
      } catch {
        return undefined;
      }
  }
};

/**
 * readQuery returns the value of key in query (without "?") as a value of
 * typeText, or initial.
 */
export const readQuery = (query, key, typeText, initial) => {
  const text = queryValue(query, key);
  const value = text === null ? undefined : valueOf(typeText, text);
  return value === undefined ? initial : value;
};

/**
 * readFlag reads a presence flag (QueryFlag): whether query (without "?")
 * holds key, whatever its value; false where queryValue finds none (several
 * pairs, a value over the limit).
 */
export const readFlag = (query, key) => queryValue(query, key) !== null;

/**
 * valueText returns the text form of a value of typeText.
 */
export const valueText = (typeText, value) => String(encodeValue(parseValueType(typeText), value));

/**
 * queryText form-encodes text: ASCII letters, digits and *-._ as they are,
 * a space as "+", every other byte percent-encoded; null for text longer
 * than queryValueBytes, which is not written.
 */
export const queryText = (text) => {
  const bytes = utf8.encode(text);
  if (bytes.length > queryValueBytes) return null;
  let out = "";
  for (const b of bytes) {
    const c = String.fromCharCode(b);
    if (/[A-Za-z0-9*\-._]/.test(c)) out += c;
    else if (c === " ") out += "+";
    else out += `%${b.toString(16).toUpperCase().padStart(2, "0")}`;
  }
  return out;
};

/**
 * writeQuery returns query (without "?") with key set to text, already
 * form-encoded: the first pair of key keeps its place, later ones go, and
 * it is appended when absent; null removes every pair of key. Other pairs
 * keep their text and order.
 */
export const writeQuery = (query, key, text) => {
  const out = [];
  let placed = text === null;
  for (const pair of pairs(query)) {
    if (pair.key !== key) out.push(pair.text);
    else if (!placed) {
      out.push(`${queryText(key)}=${text}`);
      placed = true;
    }
  }
  if (!placed) out.push(`${queryText(key)}=${text}`);
  return out.join("&");
};

/**
 * writeFlag returns query with the presence flag key set to on: true leaves
 * a query that reads true as it is (?add=1 stays) and writes key= otherwise;
 * false removes every pair of key.
 */
export const writeFlag = (query, key, on) => {
  if (!on) return writeQuery(query, key, null);
  return readFlag(query, key) ? query : writeQuery(query, key, "");
};

// ---------------------------------------------------------------------------
// Navigations that change only URL state (testdata/urlstate.json)

/**
 * otherPairs returns the pairs of query (without "?") whose key is none of
 * keys, as the server reads them (by key, the values of one key in their
 * order): each decoded and encoded again, ordered by key, joined. Two
 * queries that decode to the same pairs, in another order among keys or
 * with other escapes, give the same text; a pair skipped by the rule keeps
 * its own.
 */
const otherPairs = (query, keys) =>
  pairs(query)
    .filter((pair) => !keys.includes(pair.key))
    .map((pair) => (pair.key === null ? { key: pair.text, text: pair.text } : { key: encodeURIComponent(pair.key), text: `${encodeURIComponent(pair.key)}=${encodeURIComponent(pair.value)}` }))
    .sort((a, b) => (a.key > b.key) - (a.key < b.key))
    .map((pair) => pair.text)
    .join("&");

/**
 * onlyUrlState reports whether a navigation from current to destination
 * (URLs) changes only URL state of keys: the same origin and path, no
 * fragment, another URL, and the same other pairs (otherPairs).
 */
export const onlyUrlState = (destination, current, keys) => {
  if (keys.length === 0 || destination.origin !== current.origin || destination.pathname !== current.pathname) return false;
  if (destination.href.includes("#") || destination.href === current.href) return false;
  return otherPairs(destination.search.slice(1), keys) === otherPairs(current.search.slice(1), keys);
};

/**
 * withoutUrlState returns url as a string without its fragment and without
 * the pairs of keys, its other pairs as otherPairs gives them: the page a
 * URL names, whatever its URL state, for what is fetched and rendered.
 */
export const withoutUrlState = (url, keys) => {
  const page = new URL(url.href.replace(/#.*$/, ""));
  const query = otherPairs(page.search.slice(1), keys);
  page.search = query === "" ? "" : `?${query}`;
  return page.href;
};

/**
 * entryAddress returns url as a string without its fragment, its pairs as
 * text and in order: the address of a history entry, by which the History
 * driver notes the application's entries. Two addresses whose pairs differ
 * in order are two entries.
 */
export const entryAddress = (url) => {
  const page = new URL(url.href.replace(/#.*$/, ""));
  const query = pairs(page.search.slice(1))
    .map((pair) => pair.text)
    .join("&");
  page.search = query === "" ? "" : `?${query}`;
  return page.href;
};
