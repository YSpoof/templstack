// What a page announces on the framework's own script element: the token of its
// markers, and the build, the digests and the settings it was rendered with.

import { call, get, getAttribute, parseUrl } from "./dom.js";

// ---------------------------------------------------------------------------
// The page's token
//
// Each render announces a random token on the framework's script element,
// data-templstack-token, and starts every marker it writes with it, attributes
// and comments alike. A marker an attacker slipped into the page (an
// attribute name the template took from a user, data-* attributes or
// comments kept in sanitized HTML) cannot know the token, and is ignored.

/**
 * runtimeUrl is the URL of this runtime, without query and fragment. Only
 * the script element that loaded it announces the token; other elements,
 * which a page's data may add, do not count.
 */
const withoutQuery = (url) => {
  const plain = new URL(url);
  plain.search = "";
  plain.hash = "";
  return plain.href;
};
export const runtimeUrl = withoutQuery(new URL("./runtime.js", import.meta.url));

const closedDocuments = new WeakSet();

/**
 * baseOf returns the base URL of doc as if it were at url: its first base
 * element's href resolved against url, or url.
 */
const baseOf = (doc, url) => {
  const base = call(doc, "querySelector", "base[href]");
  return (base !== null && parseUrl(getAttribute(base, "href"), url)?.href) || url;
};

/**
 * ownScripts returns the framework's own script elements in doc, those
 * whose src is this runtime. The src is resolved against the document's own
 * URL and, separately, against its base, since a base element anywhere in
 * the document (data can put one in the body) changes the base; either match
 * counts. url is the document's address (navigation passes the fetched
 * page's), runtime this runtime's URL.
 */
const ownScripts = (doc, { url = get(doc, "URL"), runtime = runtimeUrl } = {}) => {
  const bases = [url, url === get(doc, "URL") ? get(doc, "baseURI") : baseOf(doc, url)];
  const own = (src) =>
    bases.some((base) => {
      const resolved = parseUrl(src, base);
      return resolved !== null && withoutQuery(resolved) === runtime;
    });
  return Array.from(call(doc, "querySelectorAll", "script[src]")).filter((el) => own(getAttribute(el, "src")));
};

/**
 * announcements returns the distinct values doc's own script elements carry
 * in the attribute name, null for one without it. options are ownScripts'
 * (url: the document's address).
 */
const announcements = (doc, options, name) => new Set(ownScripts(doc, options).map((el) => getAttribute(el, name)));

/**
 * readToken returns the token doc announces on the framework's own script
 * element (ownScripts takes the options), or null when no marker may count:
 * every page the server renders announces one. It fails closed.
 */
export const readToken = (doc, options) => {
  const announced = announcements(doc, options, "data-templstack-token");
  const [token] = announced;
  if (announced.size === 1 && token !== null && token !== "") return token;
  if (announced.size > 1 || token === "") {
    // The token itself stays out of the console.
    console.error("templstack: the page announces conflicting tokens; markers are ignored");
    return null;
  }
  // No own announcement (a module URL that was redirected, say, or a page
  // the server did not render). Said once per document, also in production:
  // otherwise a page that binds nothing gives no hint why. The token stays
  // out of the message.
  if (!closedDocuments.has(doc)) {
    closedDocuments.add(doc);
    console.error("templstack: the runtime did not find its own script element; nothing was bound");
  }
  return null;
};

/**
 * soleAnnouncement returns the one value doc's own script elements announce
 * in the attribute name, or null when there is none or several disagree.
 */
const soleAnnouncement = (doc, options, name) => {
  const announced = announcements(doc, options, name);
  const [value] = announced;
  return announced.size === 1 ? value : null;
};

/**
 * readBuild returns the build of the program that rendered doc, or null
 * when there is none or an empty one. Navigation shows a fetched page in
 * place only when the response names this build in X-Templstack-Page.
 */
export const readBuild = (doc, options) => soleAnnouncement(doc, options, "data-templstack-build") || null;

/** contentNamed are the files the server names by their content, by plain name. */
const contentNamed = new Map([
  ["exprs.js", { attribute: "data-templstack-exprs", form: /^exprs-[0-9a-f]{24}\.js$/ }],
  ["pages.js", { attribute: "data-templstack-pages", form: /^pages-[0-9a-f]{24}\.js$/ }],
]);

/**
 * readContentName returns the name by its content under which doc's runtime
 * loads name, exprs.js or pages.js: the one its own script elements
 * announce in data-templstack-exprs or data-templstack-pages, exprs-X.js or
 * pages-X.js with X 24 lowercase hexadecimal digits. null for any other
 * name, when none is announced, several disagree or the value has another
 * form: the runtime loads the plain name then.
 */
export const readContentName = (doc, name, options) => {
  const file = contentNamed.get(name);
  if (file === undefined) return null;
  const announced = soleAnnouncement(doc, options, file.attribute);
  return typeof announced === "string" && file.form.test(announced) ? announced : null;
};

/**
 * readVisitor returns the tag of the visitor doc was rendered for, which
 * snapshots are kept under (snapshot.js): "" when the page names none, null
 * when there is no own script element or they disagree.
 */
export const readVisitor = (doc, options) => {
  const announced = announcements(doc, options, "data-templstack-visitor");
  const [tag] = announced;
  return announced.size === 1 ? (tag ?? "") : null;
};

/**
 * soleCarrier returns the value of the attribute name on the one own script
 * element of doc that carries it, or null: none carries it, it is empty, or
 * several carry it, whatever their values. The server writes one script
 * element of the runtime; a second one carrying the attribute (content can
 * place one in the body, with the value copied from the head) makes none
 * count.
 */
const soleCarrier = (doc, options, name) => {
  const carriers = ownScripts(doc, options).filter((el) => getAttribute(el, name) !== null);
  return carriers.length === 1 ? getAttribute(carriers[0], name) || null : null;
};

/**
 * readHead returns the digest of the head the server rendered for doc, or
 * null (soleCarrier). Navigation shows a fetched page in place only when its
 * digest and the one of the page on screen are both there and equal.
 */
export const readHead = (doc, options) => soleCarrier(doc, options, "data-templstack-head");

/**
 * readFrame returns the digest of the frame the server rendered doc with,
 * everything its body holds outside the page region (ui.PageRegion), or
 * null: a page without a region, or one whose own script elements do not
 * announce exactly one. A navigation in place replaces the region alone
 * only when the destination's digest equals the one of the page on screen.
 */
export const readFrame = (doc, options) => soleCarrier(doc, options, "data-templstack-frame");

/**
 * readFlashed reports whether one of doc's own script elements says the
 * render got a flash (data-templstack-flashed, ui.Flashed), which the next
 * render of the same address does not show.
 */
export const readFlashed = (doc, options) => [...announcements(doc, options, "data-templstack-flashed")].some((value) => value !== null);

/**
 * readDev returns the identity doc's own script elements announce in
 * data-templstack-dev ("" when it is empty), or null when the page is not in
 * development mode: no own script carries it, or several disagree.
 */
export const readDev = (doc, options) => soleAnnouncement(doc, options, "data-templstack-dev");

/**
 * readTimeCap returns the cap of every limit timer doc's own script elements
 * announce in data-templstack-timecap, as a number, NaN for a value that is
 * not digits alone, as the server writes it (policy.js capLimits refuses
 * what is not a whole number in its range), or null when none does
 * (ui/uitest CapTimeLimits, a test's option).
 */
export const readTimeCap = (doc, options) => {
  const announced = soleAnnouncement(doc, options, "data-templstack-timecap");
  if (announced === null) return null;
  return /^[0-9]+$/.test(announced) ? Number(announced) : NaN;
};

/**
 * readFrameParts returns the parts of the frame doc's own script element
 * announces in development mode (ui/frameparts.go), [[LABEL, DIGEST], ...],
 * or null.
 */
export const readFrameParts = (doc, options) => {
  try {
    return JSON.parse(soleAnnouncement(doc, options, "data-templstack-frameparts"));
  } catch {
    return null;
  }
};

/**
 * readWorker returns "" when doc's own script elements announce the service
 * worker (data-templstack-worker, ui.ServiceWorker), else null.
 */
export const readWorker = (doc, options) => soleAnnouncement(doc, options, "data-templstack-worker");
