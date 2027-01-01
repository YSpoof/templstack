// Fetching a destination for a navigation in place (navigatePage.js): the
// request of a page, the answer read as a page, a redirect or a document
// load, and the redirect answers followed in place.

import { readHead } from "./ownScript.js";
import { regionOf } from "./region.js";
import { resourceStamp } from "./resource.js";
import { serverAnswered } from "./stale.js";
import { visitorRenewed } from "./visitor.js";
import { get } from "./dom.js";

/**
 * maxRedirects is how many redirect answers one navigation follows in
 * place; after that the last destination loads as a document, where the
 * browser's own limit applies.
 */
export const maxRedirects = 10;
const redirectHeader = "X-Templstack-Redirect";
const prefetchHeader = "X-Templstack-Prefetch";
const headHeader = "X-Templstack-Head";

/**
 * asDocument marks an error as an answer that loads as a document.
 */
const asDocument = (error) => Object.assign(error, { loadsAsDocument: true });

/**
 * navigateHeaders returns the headers of a navigation's request: a
 * prefetch (priority not null) says it is one; the head digest of the
 * page on screen in document (null for none given) goes in
 * X-Templstack-Head, so the server answers a page of another head "load as
 * a document" without consuming its flash. A GET navigation and a view
 * navigation (navigateView.js) send it alike.
 */
export const navigateHeaders = (priority, document = null) => {
  const head = document === null ? null : readHead(document);
  return {
    "X-Templstack-Navigate": "1",
    ...(priority === null ? {} : { [prefetchHeader]: "1" }),
    ...(head === null ? {} : { [headHeader]: head }),
  };
};

/**
 * pageHeaders returns the headers of a navigation's request for a page
 * document (navigateHeaders) with Accept: text/html: the server answers
 * an error with its error page only to a request that asks for HTML, and
 * fetch would send *\/*. A view navigation's page data request is no such
 * request.
 */
export const pageHeaders = (priority, document = null) => ({ Accept: "text/html", ...navigateHeaders(priority, document) });

/**
 * createFetch returns what fetches pages for the navigation of document,
 * whose program announces build (null for none):
 *
 * - fetchPage(url, signal, priority) fetches url as a page. An HTTP
 *   redirect is not followed: its target is not known before it is
 *   requested (a fetch sees an opaque redirect), and it may be an endpoint
 *   that must run once (a path the page list names with "!"). A destination
 *   that answers with one loads as a document, and the browser follows the
 *   redirect once. The framework's own redirect answer, 204 with the
 *   destination in X-Templstack-Redirect and this build in
 *   X-Templstack-Page, is returned as { redirect }; it is followed by
 *   follow. priority is given for a prefetch only: the request's ("low" for
 *   a visible prefetch, which browsers without it ignore), and the request
 *   says it is one in X-Templstack-Prefetch, which a server may use to
 *   leave it out of its page views but must not answer differently: the
 *   answer is shown as the page. The one exception is a 204 without a
 *   redirect, the server's "not fetched ahead" (a page that would show a
 *   flash): the error is marked declined, and the click fetches the page.
 *   To the click's own request, a 204 with this build and no redirect is
 *   the server's "load as a document" (a page marked csr=false, or of
 *   another head than the one the request names, whose flash then waits
 *   for that load): the error is marked loadsAsDocument.
 * - pageStamp() is the resource stamp a page's fetch takes when it is
 *   sent: the resources refreshed after it keep their refresh's value over
 *   the results the page carries (region swap, resource.js).
 * - readAnswer(response, url, priority, stamp) is what fetchPage makes of
 *   the response to its request of url: { url, text, stamp, status } for a
 *   page (status: the answer's HTTP status, an error page's too),
 *   { redirect, url } for a redirect answer; it throws for anything else.
 */
export const createFetch = (document, build) => {
  const window = get(document, "defaultView");
  const { location } = window;

  const pageStamp = () => {
    const region = regionOf(document);
    return region === null ? undefined : resourceStamp(region.parent);
  };

  const readAnswer = async (response, url, priority, stamp) => {
    if (response.type === "opaqueredirect") {
      throw asDocument(new Error(`${url.href} answers with a redirect`));
    }
    const type = (response.headers.get("Content-Type") ?? "").split(";")[0].trim().toLowerCase();
    const final = new URL(response.url || url);
    const page = response.headers.get("X-Templstack-Page");
    const redirect = response.headers.get(redirectHeader);
    visitorRenewed(window, response); // whatever it is: a declined prefetch names no build
    if (build !== null && page === build) serverAnswered(window, response, true, false, false, priority === null ? "page" : "ahead");
    if (priority !== null && response.status === 204 && redirect === null) {
      throw Object.assign(new Error(`${url.href} is not fetched ahead`), { declined: true });
    }
    if (redirect !== null && response.status === 204 && build !== null && page === build && final.origin === location.origin) {
      return { redirect, url: final.href };
    }
    if (redirect === null && response.status === 204 && build !== null && page === build) {
      throw asDocument(new Error(`${url.href} loads as a document`));
    }
    // Never compare two absent values as equal: without a build of its own
    // the runtime shows nothing in place.
    if (build === null || page !== build || type !== "text/html" || final.origin !== location.origin) {
      // A download would go on otherwise. Cancelling may fail; the page is
      // loaded normally anyway.
      response.body?.cancel()?.catch(() => {});
      const why = build !== null && page === build ? type || "no type" : "not a page of this build";
      throw asDocument(new Error(`cannot show ${final.href} in place (${why})`));
    }
    return { url: final.href, text: await response.text().catch((error) => { throw Object.assign(error, { network: true }); }), stamp, status: response.status };
  };

  const fetchPage = async (url, signal, priority = null) => {
    const stamp = pageStamp();
    // An answer that never came or broke off is marked network.
    const network = (error) => {
      throw signal?.aborted || typeof error !== "object" ? error : Object.assign(error, { network: true });
    };
    const response = await fetch(url, {
      headers: pageHeaders(priority, document),
      credentials: "same-origin",
      redirect: "manual",
      signal,
      priority: priority ?? "auto",
    }).catch(network);
    return readAnswer(response, url, priority, stamp);
  };

  return { fetchPage, pageStamp, readAnswer };
};

/**
 * follow takes or fetches url with take(url, signal) and follows the
 * redirect answers it meets, at most maxRedirects of them, as long as each
 * destination is a page shown in place (route, navigateLinks.js). It
 * returns the page and the URL it is for. A destination the form rule
 * refuses ends the navigation: the error is marked refused, and nothing is
 * loaded. Any other destination loads as a document: the error is marked
 * loadsAsDocument with it as target. A take that fails has the address it
 * fetched as target: a redirect's destination that loads as a document is
 * loaded, not the address that redirected.
 */
export const follow = async (take, route, url, signal) => {
  const fetchOne = (target) =>
    take(target, signal).catch((error) => {
      error.target ??= target;
      throw error;
    });
  let target = new URL(url);
  let page = await fetchOne(target);
  for (let hops = 0; page.redirect !== undefined; hops++) {
    signal?.throwIfAborted();
    const next = route(page.redirect, { external: true });
    if (next === null) throw Object.assign(new Error(`${target.href} redirects to a refused destination`), { refused: true });
    if (!next.inPlace || hops === maxRedirects) {
      const why = next.inPlace ? `more than ${maxRedirects} redirects` : "a destination not shown in place";
      throw Object.assign(asDocument(new Error(`${target.href} redirects to ${next.url.href}: ${why}`)), { target: next.url });
    }
    target = next.url;
    page = await fetchOne(target);
  }
  return { page, target };
};
