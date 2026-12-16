// The runtime's marks on the application's elements (add-pending-state):
// data-templstack-pending on the link being followed and on the html element
// during a navigation in place (navigatePage.js), and aria-current="page" on
// links to the page on screen (this module).

import { call, get, getAttribute, hasAttribute, localName, ownerDocument, parseUrl, removeAttribute, setAttribute } from "./dom.js";

const currentAttribute = "data-templstack-current";

// ---------------------------------------------------------------------------
// Marks
//
// The runtime sets a mark only on an element that lacks the attribute, and
// records it. It removes only the marks it recorded, and only while they
// still hold the value it wrote: an attribute the application wrote, or
// changed after the runtime set it, is never touched.

const owned = new Map(); // attribute name -> WeakSet of the elements marked

const ownedOf = (name) => {
  if (!owned.has(name)) owned.set(name, new WeakSet());
  return owned.get(name);
};

/**
 * setMark sets name to value on el, unless el carries name already.
 */
export const setMark = (el, name, value) => {
  if (hasAttribute(el, name)) return;
  setAttribute(el, name, value);
  ownedOf(name).add(el);
};

/**
 * clearMark removes the mark name with value that setMark set on el.
 */
export const clearMark = (el, name, value) => {
  const marked = ownedOf(name);
  if (!marked.has(el)) return;
  marked.delete(el);
  if (getAttribute(el, name) === value) removeAttribute(el, name);
};

/**
 * ownsMark reports whether el carries the mark name that setMark set. A
 * shard update (morph.js) keeps such a mark on a kept element.
 */
export const ownsMark = (el, name) => owned.get(name)?.has(el) === true;

/**
 * forgetMark drops the record of the mark name on el: the attribute is now
 * the application's, written by a shard update from the server's answer.
 */
export const forgetMark = (el, name) => {
  owned.get(name)?.delete(el);
};

// ---------------------------------------------------------------------------
// Current links

/**
 * segmentsOf returns the percent-decoded segments of a path, as matchesPage
 * decodes them: a malformed escape stays as written. The empty segment after
 * a final slash, not the root's, is left out, as matchesPage leaves the
 * slash out: /posts/ and /posts are one page, in the form its tree chose.
 */
const segmentsOf = (pathname) => {
  const parts = pathname.slice(1).split("/");
  if (parts.length > 1 && parts.at(-1) === "") parts.pop();
  return parts.map((segment) => {
    try {
      return decodeURIComponent(segment);
    } catch {
      return segment;
    }
  });
};

/**
 * pageAt prepares location, the address of the page on screen, for reach:
 * its parsed form and its decoded segments, which no link changes.
 */
const pageAt = (location) => {
  const here = parseUrl(location);
  return { here, have: here === null ? [] : segmentsOf(here.pathname) };
};

/**
 * reach returns how url, a link's parsed address, points at the page
 * prepared by pageAt: "exact" at its path, "prefix" at a path it is under
 * by whole segments ("/" covers every path), or null: not a URL, another
 * origin, not http(s), with "#", or elsewhere. A final slash is left out of
 * both paths; the query is ignored.
 */
const reach = (url, page) => {
  const { here, have } = page;
  if (url === null || here === null || url.href.includes("#") || url.origin !== here.origin) return null;
  if (url.protocol !== "http:" && url.protocol !== "https:") return null;
  const want = segmentsOf(url.pathname);
  const under = want.length <= have.length && want.every((segment, i) => segment === have[i]);
  if (under && want.length === have.length) return "exact";
  return under || url.pathname === "/" ? "prefix" : null;
};

/**
 * covers reports whether a link that reaches the page so is current in
 * mode: an exact link in both modes, one above it in prefix mode only; any
 * other mode is "off".
 */
const covers = (reached, mode) => {
  if (reached === "exact") return mode === "exact" || mode === "prefix";
  return reached === "prefix" && mode === "prefix";
};

/**
 * isCurrent reports whether a link to href (as written, resolved against
 * location) points at the page at location, the rule the table
 * testdata/current.json pins: an http(s) URL of location's origin without
 * "#", whose path is location's path ("exact") or a prefix of it by whole
 * segments ("prefix"; "/" covers every path), a final slash left out of
 * both. The query is ignored; any other mode is "off".
 */
export const isCurrent = (href, location, mode) => covers(reach(parseUrl(href, location), pageAt(location)), mode);

/**
 * modeOf returns how el matches: "off" when el or an ancestor carries
 * data-templstack-current="off", else the value of the nearest one that
 * carries the attribute, "exact" without one. Any value other than exact
 * and prefix counts as off.
 */
export const modeOf = (el) => {
  if (call(el, "closest", `[${currentAttribute}=off]`) !== null) return "off";
  const found = call(el, "closest", `[${currentAttribute}]`);
  const mode = found === null ? "exact" : getAttribute(found, currentAttribute);
  return mode === "exact" || mode === "prefix" ? mode : "off";
};

/**
 * isLink reports whether el is an a or area element with href, in HTML or
 * in SVG.
 */
const isLink = (el) => (localName(el) === "a" || localName(el) === "area") && hasAttribute(el, "href");

/**
 * shownAt holds, per document, the address of the page being shown in
 * place while its body is bound: the address bar may still show the URL
 * before a redirect then (navigateApi.js fixes it once the navigation is
 * done).
 */
const shownAt = new WeakMap();

/**
 * showing runs bind with url as the address of document's page.
 */
export const showing = (document, url, bind) => {
  shownAt.set(document, url);
  try {
    bind();
  } finally {
    shownAt.delete(document);
  }
};

/**
 * pageOf returns what a marking pass needs of document and no link changes:
 * the page on screen, and the base its links' relative hrefs resolve
 * against.
 */
const pageOf = (document) => {
  const shown = shownAt.get(document);
  /**
   * Without a base element of its own, the document's base is the address
   * bar's URL, which may still be the one before a redirect: a relative
   * href resolves against the page being shown instead.
   */
  const base = shown !== undefined && call(document, "querySelector", "base[href]") === null ? shown : get(document, "baseURI");
  return { ...pageAt(shown ?? get(document, "URL")), base };
};

/**
 * markLinks marks every link of document's body for the page on screen as
 * markCurrent does, in one pass: after a navigation that replaced the page
 * region alone, the links of the layouts kept on screen.
 */
export const markLinks = (document) => {
  const pass = {};
  for (const el of call(get(document, "body"), "querySelectorAll", "a[href], area[href]")) markCurrent(el, pass);
};

/**
 * markCurrent sets aria-current="page" on el when it is a link to the page
 * on screen, and removes the one it set when it no longer is. Anything else
 * is left alone. A pass over many links (runtime.js walk) hands every call
 * the same pass object, which holds the page after the first link, so the
 * document is read once per pass, not once per link; a call without one is
 * a pass of its own.
 */
export const markCurrent = (el, pass = {}) => {
  if (!isLink(el)) return;
  // An element always has an owner document; only a document has none.
  pass.page ??= pageOf(ownerDocument(el));
  // Its address is parsed once; its mode, two lookups up the tree, is read
  // only for a link that points at the page or above it: few on a page.
  const reached = reach(parseUrl(getAttribute(el, "href"), pass.page.base), pass.page);
  if (reached !== null && covers(reached, modeOf(el))) setMark(el, "aria-current", "page");
  else clearMark(el, "aria-current", "page");
};
