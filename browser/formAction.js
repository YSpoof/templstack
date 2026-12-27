// The action of a form in a render the browser makes (design-universal-forms
// 1.2): what the server's FormAction (internal/render/form.go) writes for the
// request of the same address, byte for byte (browser/testdata/
// formaction.json). The server reads the path the browser sent as Go's
// EscapedPath gives it back, and the query as written; the runtime works on
// the bytes of the address, as Go does, so a malformed escape never throws.

const assetsPath = "/_templstack/";
const hex = "0123456789ABCDEF";
const encoder = new TextEncoder();
/**
 * The bytes of the longest address a form posts to: MaxDestination in
 * internal/render/redirect.go (formaction.json holds the cases at it).
 */
const maxAddress = 4096;
/**
 * The pair of the action on a page with a longer address: the server answers
 * 414 to a submission that carries it (FormLongQuery in
 * internal/render/form.go), as to one to the address itself.
 */
const longPair = "_long=1";

/** isAlnum reports whether byte c is an ASCII letter or digit. */
const isAlnum = (c) => (c >= 0x30 && c <= 0x39) || (c >= 0x41 && c <= 0x5a) || (c >= 0x61 && c <= 0x7a);

/** codes returns the bytes of the ASCII characters of s. */
const codes = (s) => new Set([...s].map((c) => c.charCodeAt(0)));

/** The bytes Go's escape keeps in a path beside letters and digits. */
const pathKept = codes("-_.~$&+,/:;=@");
/** The bytes Go's validEncoded accepts in a path written escaped. */
const encodedKept = codes("-_.~$&+,/:;=@!'()*[]%");
/** The bytes url.QueryEscape keeps beside letters and digits. */
const queryKept = codes("-_.~");

/** hexValue returns the value of the hexadecimal digit c, -1 for none. */
const hexValue = (c) => (c === undefined ? -1 : hex.indexOf(String.fromCharCode(c).toUpperCase()));

/**
 * unescape decodes the escapes %XX of bytes, a plus as a space in a query,
 * as Go's unescape does; null for an escape that is not two hexadecimal
 * digits.
 */
const unescape = (bytes, query) => {
  const out = [];
  for (let i = 0; i < bytes.length; i++) {
    const c = bytes[i];
    if (c !== 0x25) {
      out.push(query && c === 0x2b ? 0x20 : c);
      continue;
    }
    const high = hexValue(bytes[i + 1]);
    const low = hexValue(bytes[i + 2]);
    if (high < 0 || low < 0) return null;
    out.push(high * 16 + low);
    i += 2;
  }
  return out;
};

/** escape writes bytes as text, each byte kept says no to as %XX. */
const escape = (bytes, kept) => bytes.map((c) => (kept(c) ? String.fromCharCode(c) : `%${hex[c >> 4]}${hex[c & 15]}`)).join("");

/**
 * startsWith reports whether bytes start with the ASCII text s; is, whether
 * they are it. Byte by byte: an address may hold more bytes than a call
 * takes arguments.
 */
const startsWith = (bytes, s) => bytes.length >= s.length && [...s].every((c, i) => bytes[i] === c.charCodeAt(0));
const is = (bytes, s) => bytes.length === s.length && startsWith(bytes, s);

/**
 * escapedPath returns the path the server's request holds for pathname, as
 * EscapedPath writes it: as sent when it is a valid encoding, else its
 * decoded bytes escaped again (a | or ^ the browser leaves as it is), and
 * the decoded path. A malformed escape, which the server refuses before any
 * render, keeps its bytes.
 */
const escapedPath = (pathname) => {
  const bytes = [...encoder.encode(pathname)];
  const decoded = unescape(bytes, false) ?? bytes;
  if (bytes.every((c) => isAlnum(c) || encodedKept.has(c))) return [pathname, decoded];
  return [escape(decoded, (c) => isAlnum(c) || pathKept.has(c)), decoded];
};

/**
 * queryEscape is url.QueryEscape: letters, digits and -_.~ kept, a space as
 * a plus, every other byte of the UTF-8 as %XX.
 */
export const queryEscape = (s) =>
  [...encoder.encode(s)]
    .map((c) => {
      if (isAlnum(c) || queryKept.has(c)) return String.fromCharCode(c);
      return c === 0x20 ? "+" : `%${hex[c >> 4]}${hex[c & 15]}`;
    })
    .join("");

/**
 * isFormPair reports whether pair, of a raw query, sets _form, _key or
 * _long: its key unescapes to one of them. A pair whose key does not unescape is kept.
 */
const isFormPair = (pair) => {
  const at = pair.indexOf("=");
  const key = unescape([...encoder.encode(at < 0 ? pair : pair.slice(0, at))], true);
  return key !== null && (is(key, "_form") || is(key, "_key") || is(key, "_long"));
};

/**
 * formQuery returns the pairs that name the instance key ("" for the form
 * itself) of the form name in an action, which ends with them.
 */
export const formQuery = (name, key) => `_form=${queryEscape(name)}${key === "" ? "" : `&_key=${queryEscape(key)}`}`;

/**
 * addressBytes returns the length of the address a submission is measured
 * by for its 414, as the server's addressBytes: path (ASCII, escaped) and,
 * for one, ? and query, where a space, a control character, a backslash, a #
 * and each byte that is not ASCII count as %XX.
 */
const addressBytes = (path, query) => {
  const refused = (c) => c <= 0x20 || c >= 0x7f || c === 0x5c || c === 0x23;
  const count = (n, c) => n + (refused(c) ? 3 : 1);
  return encoder.encode(query).reduce(count, path.length + (query === "" ? 0 : 1));
};

/**
 * partsOf returns the escaped path and the query without _form, _key, _long
 * and empty pairs of the page at location, or null for a path no action holds:
 * one that would name another host (// or /\) or lies below the framework's
 * files.
 */
const partsOf = (location) => {
  const [path, decoded] = escapedPath(location.pathname);
  if (startsWith(decoded, assetsPath) || path.startsWith("//") || path.startsWith("/\\")) return null;
  const pairs = location.search.replace(/^\?/, "").split("&");
  return [path, pairs.filter((pair) => pair !== "" && !isFormPair(pair)).join("&")];
};

/** written returns the action of the parts of a page (partsOf) that ends with set. */
const written = (parts, set) => {
  if (parts === null) return `?${set}`;
  const [path, query] = parts;
  return `${path}?${query === "" ? "" : `${query}&`}${set}`;
};

/** longAction returns the action on a page with an address over maxAddress. */
export const longAction = (name, key) => `?${longPair}&${formQuery(name, key)}`;

/**
 * wholeAction is formAction for an address of any length: what a server
 * writes that measured less of the address than the browser shows (a path
 * prefix stripped before it).
 */
export const wholeAction = (location, name, key) => written(partsOf(location), formQuery(name, key));

/**
 * formAction returns the action of the instance key ("" for the form
 * itself) of the form name on the page at location, an object with the
 * pathname and search of the address (window.location, a URL; in a view
 * navigation the destination's): the path as the server holds it, the
 * query's pairs without _form, _key, _long and empty pairs, then _form=NAME
 * and &_key=KEY escaped. A path that would name another host (// or /\) or
 * that lies below the framework's files gets "?_form=NAME" (and "&_key=KEY")
 * alone, an address longer than maxAddress "?_long=1&_form=NAME" (longAction),
 * as the server writes it there.
 */
export const formAction = (location, name, key) => {
  const parts = partsOf(location);
  if (parts !== null && addressBytes(...parts) > maxAddress) return longAction(name, key);
  return written(parts, formQuery(name, key));
};
