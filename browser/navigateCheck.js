// The development check after a view navigation (design-views-navigate.md
// section 9, commit 9): the page region a view rendered in the browser is
// compared with the server's render of the same URL, as the first-load
// check compares a page's view with the server's region (blockPage.js).
// navigateView.js loads it on demand, in development mode only, for the
// first view navigation to each route of a document. It changes nothing on
// the page, throws nothing into it, and reports in the console only where
// the two renders differ.

import { compareMarkup, markup, pageComments } from "./block.js";
import { between } from "./rerender.js";
import { regionOf } from "./region.js";
import { headRegion, pageRegion } from "./navigateSwap.js";
import { navigateHeaders } from "./navigateFetch.js";
import { parsePage } from "./parsePage.js";
import { get } from "./dom.js";
import { islandsAside } from "./blockIsland.js";

/**
 * idleTimeout is how long the check waits for the browser to be idle at
 * most before it runs, in ms.
 */
const idleTimeout = 2000;

/**
 * idle returns a promise that settles once the browser of window is idle
 * (requestIdleCallback), or after a task where it has none.
 */
const idle = (window) => {
  const { promise, resolve } = Promise.withResolvers();
  if (typeof window.requestIdleCallback === "function") window.requestIdleCallback(() => resolve(), { timeout: idleTimeout });
  else setTimeout(resolve, 0);
  return promise;
};

/**
 * regionMarkup returns the markup of the nodes between start and end
 * (block.js markup, the comments a page view's check leaves out), or null
 * when they are no longer a region.
 */
const regionMarkup = (start, end) => {
  const nodes = between(start, end);
  return nodes === null ? null : markup(nodes, pageComments);
};

/**
 * checkNavigation checks the page region on screen in document, which a
 * view rendered for url, the address shown; copy is its markup right after
 * the render, before it was bound. Once the browser is idle, it fetches
 * url as a server navigation does, with the headers of a prefetch, so it
 * is no page view, and the server declines it while a flash waits; but not
 * as a navigation: no history entry, no event, no prefetch cache, no busy
 * mark. readAnswer is navigateFetch.js's; head is the head digest on
 * screen. The answer's page region is compared with copy (block.js
 * compareMarkup): one report where they first differ; and its head region
 * with the one on screen, the view's merge (viewHead.js), the same way. It
 * is skipped when
 * the region on screen is no longer the one rendered (a navigation, a
 * refresh) or its markup changed since (a handler ran; an island's body
 * that loaded aside), checked before the
 * request and after its answer, and when the answer is no page of this
 * build with one region. The islands' tokens, generations and Component
 * content are aside (blockIsland.js islandsAside). Any failure is silent.
 */
export const checkNavigation = async (document, { url, copy, head, readAnswer }) => {
  const { start, end } = regionOf(document) ?? {};
  // The islands the region loaded since it was rendered changed only
  // their bodies (blockIsland.js islandsAside).
  const unchanged = () => regionOf(document)?.start === start && islandsAside(regionMarkup(start, end) ?? "", false) === islandsAside(copy, false);
  try {
    await idle(get(document, "defaultView"));
    if (!unchanged()) return;
    const response = await fetch(url, { headers: navigateHeaders("low"), credentials: "same-origin", redirect: "manual", priority: "low" });
    const page = await readAnswer(response, url, "low", undefined);
    if (page.text === undefined || !unchanged()) return;
    const { next, token } = parsePage(document, page, head);
    const server = pageRegion(next, token);
    const rendered = server === null ? null : regionMarkup(server.start, server.end);
    if (rendered !== null) compareMarkup(islandsAside(rendered), islandsAside(copy), `page ${url.pathname}, rendered by its view on a navigation`);
    // The head region the view's merge wrote, against the server's.
    const shownHead = headRegion(document, start.data.split(" ")[1]);
    const serverHead = headRegion(next, token);
    if (shownHead !== null && serverHead !== null) {
      compareMarkup(regionMarkup(serverHead.start, serverHead.end), regionMarkup(shownHead.start, shownHead.end), `the head of page ${url.pathname}, merged with its view's on a navigation`);
    }
  } catch {
    // The check is a development aid: a failed request is no finding.
  }
};
