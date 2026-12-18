// The rules of navigation in place, as pure functions: which path is a page
// of the application (the page list of pages.js), which link is followed in
// place or fetched ahead, and which redirect destination has an admitted
// form. Both drivers apply them through createPages (navigatePage.js).

import { parseUrl } from "./dom.js";
import { withoutHash } from "./prefetch.js";

/**
 * segments returns the segments of a path: none for the root.
 */
export const segments = (path) => (path === "/" ? [] : path.slice(1).split("/"));

/**
 * formless returns pathname without its final slash, the root's aside: the
 * route handler serves the other form of a page's address as the route's,
 * or redirects it to the tree's form (navigateView.js addressOf).
 */
export const formless = (pathname) => (pathname !== "/" && pathname.endsWith("/") ? pathname.slice(0, -1) : pathname);

/**
 * decoded returns text (a path segment, a fragment) percent-decoded, or as
 * written when its escapes are malformed.
 */
export const decoded = (text) => {
  try {
    return decodeURIComponent(text);
  } catch {
    return text;
  }
};

/**
 * unreserved matches a character of RFC 3986 that a canonical path never
 * escapes.
 */
const unreserved = /^[A-Za-z0-9._~-]$/;

/**
 * canonicalSegment returns a path segment in the normal form of RFC 3986:
 * escapes in upper case, an escape of an unreserved character decoded, but
 * an escaped "." or ".." kept escaped, data as the server reads it. A
 * malformed escape stays as written (the server answers it with 400).
 */
const canonicalSegment = (segment) => {
  const normal = segment.replace(/%[0-9A-Fa-f]{2}/g, (escape) => {
    const character = String.fromCharCode(parseInt(escape.slice(1), 16));
    return unreserved.test(character) ? character : escape.toUpperCase();
  });
  return (normal === "." || normal === "..") && normal !== segment ? "%2E".repeat(normal.length) : normal;
};

/**
 * canonicalPath returns the one spelling of an escaped path that the server
 * answers, redirecting every other (templstackCanonical of the generated
 * handler, canonicalPath in ui/rules.go; browser/testdata/canonical.json
 * pins them): each segment canonical, then the path cleaned as ServeMux
 * cleans it: rooted, without dot segments or repeated slashes, keeping a
 * trailing slash.
 */
export const canonicalPath = (path) => {
  const kept = [];
  for (const segment of path.split("/").map(canonicalSegment)) {
    if (segment === "..") kept.pop();
    else if (segment !== "" && segment !== ".") kept.push(segment);
  }
  const clean = `/${kept.join("/")}`;
  return path.endsWith("/") && clean !== "/" ? `${clean}/` : clean;
};

/**
 * covers reports whether the decoded segments of a path match pattern: "/"
 * for the root, literal segments, "{}" for exactly one non-empty segment,
 * and a last segment "{...}" for the path before it and every path below
 * it, each further segment non-empty ("/{...}" covers every path, the root
 * included). Segments compare one by one, so "/posts/" (an empty last
 * segment) and "/posts/1/edit" are not "/posts/{}".
 */
const covers = (path, pattern) => {
  const want = segments(pattern);
  const rest = want.at(-1) === "{...}";
  const fixed = rest ? want.slice(0, -1) : want;
  if (rest ? path.length < fixed.length : path.length !== fixed.length) return false;
  if (!fixed.every((part, i) => (part === "{}" ? path[i] !== "" : part === path[i]))) return false;
  return path.slice(fixed.length).every((part) => part !== "");
};

/**
 * ranks returns how specific pattern is at each of length path segments: 2
 * for a literal segment, 1 for "{}", 0 for the segments a final "{...}"
 * covers.
 */
const ranks = (pattern, length) => {
  const want = segments(pattern);
  const fixed = want.at(-1) === "{...}" ? want.slice(0, -1) : want;
  const result = fixed.map((part) => (part === "{}" ? 1 : 2));
  while (result.length < length) result.push(0);
  return result;
};

/**
 * moreSpecific orders two entries that cover the same path of length
 * segments, the more specific first, as the standard mux decides: segment by
 * segment a literal before "{}" before "{...}"; then a pattern without
 * "{...}" before one with it; then, for the same pattern, the "!" entry.
 */
const moreSpecific = (length) => (a, b) => {
  const pa = a.replace(/^!/, "");
  const pb = b.replace(/^!/, "");
  const ra = ranks(pa, length);
  const rb = ranks(pb, length);
  for (let i = 0; i < length; i++) if (ra[i] !== rb[i]) return rb[i] - ra[i];
  const restA = pa.endsWith("{...}");
  const restB = pb.endsWith("{...}");
  if (restA !== restB) return restA ? 1 : -1;
  return Number(b.startsWith("!")) - Number(a.startsWith("!"));
};

/**
 * matchesPage reports whether pathname (as URL gives it) is a page of
 * patterns. Among the entries that cover it, page patterns and "!" entries
 * (paths that are never pages: an endpoint beside a page pattern, say
 * /posts/feed beside /posts/{}), the most specific decides, as the server's
 * mux serves the most specific pattern. One final slash, not the root's, is
 * left out (formless): the patterns have none, and the server answers a
 * page's address in the form its tree chose, redirecting the other, so
 * /posts/ and /posts are both the page /posts. A path in another spelling than its canonical
 * one, which the server redirects, and one with a segment that is an
 * escaped slash alone, which names nothing there (the mux would take it for
 * the end of the path), are no page: they load as documents.
 */
export const matchesPage = (pathname, patterns) => {
  if (canonicalPath(pathname) !== pathname || segments(pathname).includes("%2F")) return false;
  const path = segments(formless(pathname)).map(decoded);
  const covering = patterns.filter((p) => covers(path, p.replace(/^!/, "")));
  if (covering.length === 0) return false;
  const [decides] = covering.sort(moreSpecific(path.length));
  return !decides.startsWith("!");
};

/**
 * isPattern reports whether p is a well-formed page pattern: "/", or
 * non-empty segments that are literal text without braces, "{}", or, as the
 * last one only, "{...}"; with a leading "!" for paths that are never pages.
 */
const isPattern = (p) => {
  if (typeof p !== "string") return false;
  const pattern = p.startsWith("!") ? p.slice(1) : p;
  if (!pattern.startsWith("/")) return false;
  const parts = segments(pattern);
  return parts.every((part, i) => {
    if (part === "{}") return true;
    if (part === "{...}") return i === parts.length - 1;
    // As the server's rule (checkPagePattern in ui/pages.go): no braces in a
    // literal segment, and no "." or "..", which name no page.
    return part !== "" && part !== "." && part !== ".." && !part.includes("{") && !part.includes("}");
  });
};

/**
 * isPageList reports whether value is what pages.js exports: a list of
 * well-formed patterns, or null for a program that registered none (then
 * links load as documents: trying them would request a destination that is
 * not a page twice, and a single-use download or an export would not survive
 * that). A list with one malformed pattern is malformed as a whole.
 */
export const isPageList = (value) => value === null || (Array.isArray(value) && value.every(isPattern));

/**
 * namesViews reports whether a page list names pages a navigation renders
 * in the browser: pages, its patterns, are a list, and views, the pages.js
 * export of that name (pattern -> view module name), holds one at least.
 * Only then the view navigation (navigateView.js) is made.
 */
export const namesViews = (pages, views) => Array.isArray(pages) && views !== null && typeof views === "object" && Object.keys(views).length > 0;

/**
 * followsInPlace reports whether a navigation to link is shown in place,
 * whatever started it. link holds href (an absolute URL), reload (whether
 * the link or an ancestor carries data-templstack-reload), preload ("off" when
 * the link or an ancestor carries data-templstack-preload="off", else the
 * value of the nearest data-templstack-preload among them, or null),
 * rel (the attribute's value), download (the attribute is present) and
 * target (its own, or the first base element's when it has none); location
 * holds the current href; patterns is the page list: a list of patterns, or
 * null when the program registered none and undefined until it has loaded,
 * both meaning documents. Everything else is left to the browser.
 */
export const followsInPlace = (link, location, patterns) => {
  // Never guess: without a list, links load as documents.
  if (!Array.isArray(patterns)) return false;
  // An exclusion cannot be undone below it: data inside an excluded part of
  // the page could carry the attribute too.
  if (link.reload || link.download || !["", "_self"].includes(link.target.toLowerCase())) return false;
  if (link.rel.toLowerCase().split(/[\t\n\f\r ]+/).includes("external")) return false;
  const url = parseUrl(link.href);
  const current = parseUrl(location.href);
  if (!url || !current || url.origin !== current.origin) return false;
  if (url.protocol !== "http:" && url.protocol !== "https:") return false;
  // The origin leaves the user and password out, and the browser refuses to
  // give an entry an address in which they differ (pushState throws).
  if (url.username !== current.username || url.password !== current.password) return false;
  if (differsOnlyInFragment(url, current)) return false;
  return matchesPage(url.pathname, patterns);
};

/**
 * shouldHandle reports whether a click on link is navigated in place: an
 * uncancelled click of the primary button without modifier keys, on a link
 * followsInPlace accepts.
 */
export const shouldHandle = (event, link, location, patterns) => {
  if (event.defaultPrevented || event.button !== 0) return false;
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return false;
  return followsInPlace(link, location, patterns);
};

/**
 * prefetches reports whether link may be fetched ahead (prefetch.js decides
 * on which trigger): its preload is not off, it is followed in place, and
 * it does not lead to the URL on screen, whose click must get a fresh page.
 * createPages also leaves out a link that changes only URL state
 * (add-url-state), for which nothing is fetched, and does not fetch on a
 * press one whose route a view may render (navigateView.js covers), whose
 * click sends the view's request.
 */
export const prefetches = (link, location, patterns) =>
  link.preload !== "off" &&
  followsInPlace(link, location, patterns) &&
  withoutHash(new URL(link.href)) !== withoutHash(new URL(location.href));

/**
 * maxDestination is the length in bytes of the longest destination the rule
 * accepts, as written (MaxDestination in internal/render/redirect.go): a
 * longer header is one that browsers or proxies may refuse. A printable
 * destination has one byte per character.
 */
export const maxDestination = 4096;
/**
 * printable is printable ASCII without the backslash: no space, no control
 * character, nothing a header carries as other bytes than written.
 */
const printable = /^[\x21-\x5b\x5d-\x7e]*$/;
/**
 * absoluteForm is an absolute URL: the scheme in lower case, a host (a
 * name, or an IPv6 address in brackets) without user information, an
 * optional port (its digits the first group, at most 65535: a browser
 * refuses a URL with a larger one), then nothing or a path, query or
 * fragment.
 */
const absoluteForm = /^https?:\/\/(?:[A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(?::([0-9]{1,5}))?(?:[/?#].*)?$/;

/**
 * destinationForm is the form rule of redirect destinations, the server's
 * RedirectForm in internal/render/redirect.go, which the shared table
 * browser/testdata/redirects.json pins for both: "path" for a path that
 * starts with exactly one "/", "absolute" for an absolute http or https URL,
 * "refused" for anything else. Which origins are admitted is the server's
 * business; the browser never sees the list.
 */
export const destinationForm = (to) => {
  if (typeof to !== "string" || to.length > maxDestination || !printable.test(to)) return "refused";
  if (to.startsWith("/")) return to.startsWith("//") ? "refused" : "path";
  const absolute = absoluteForm.exec(to);
  return absolute !== null && (absolute[1] === undefined || Number(absolute[1]) <= 65535) ? "absolute" : "refused";
};

/**
 * checkDestination returns { url, form } for the destination to of a
 * navigation, resolved against base, or null when it is refused, which is
 * reported in the console. An absolute URL is accepted only when external
 * says so: a redirect answer, whose origin the server admitted, or a
 * constant of the application's code. A destination of an accepted form
 * that the browser does not parse (an IPv6 host the form admits, say) is
 * refused too, so this never throws. A URL in place of the text is an
 * address the runtime read itself (the page's own, at the boot of an
 * ssr=false page), not one the application or the server names: of base's
 * origin, it is a path, whatever the form rule makes of its text (a
 * backslash in its query, its length).
 */
export const checkDestination = (to, base, external) => {
  if (to instanceof URL && to.origin === parseUrl(base)?.origin) return { url: to, form: "path" };
  const form = destinationForm(to);
  const url = parseUrl(to, base);
  if (form !== "refused" && url !== null && (form !== "absolute" || external)) return { url, form };
  const why = form === "absolute" && url !== null ? "is an absolute URL, which only a constant destination may be" : "is not a path that starts with one / or an absolute http(s) URL";
  console.error(`templstack: navigation to ${JSON.stringify(to)} refused: it ${why}`);
  return null;
};

/**
 * differsOnlyInFragment reports whether url leads to the current document,
 * where the browser scrolls to the fragment itself, or leaves it for the
 * same URL without the fragment, which browsers load as a document. A link to
 * exactly the current URL without fragment reloads it in place.
 */
export const differsOnlyInFragment = (url, current) =>
  withoutHash(url) === withoutHash(current) && (url.href !== current.href || url.href.includes("#"));

/**
 * movesWithinPage reports whether going to url from current unloads
 * nothing: the same URL apart from fragments, and url has one (an empty one
 * included). The same URL without a fragment loads a document.
 */
export const movesWithinPage = (url, current) => withoutHash(url) === withoutHash(current) && url.href.includes("#");

/**
 * fragmentId returns the element id a URL's hash ("#a%20b") names. A
 * malformed escape is taken as written instead of failing the navigation.
 */
export const fragmentId = (hash) => decoded(hash.replace(/^#/, ""));

/**
 * usesNavigationApi reports whether window can intercept navigations
 * through the Navigation API. Without it, window.navigation may be a frame
 * the page named navigation, whose members throw when it is of another
 * origin: that is no API.
 */
export const usesNavigationApi = (window) => {
  try {
    return typeof window.navigation?.addEventListener === "function" && typeof window.NavigateEvent?.prototype?.intercept === "function";
  } catch {
    return false;
  }
};
