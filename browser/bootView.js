// The boot of an ssr=false page (design-pages-islands.md 5.4): a document
// load of such a page brings the layouts and an empty page region, which
// the browser renders before the page is ready. It does so by the view
// navigation of the page's own URL in place (navigateView.js), the one
// implementation of a page the browser renders: the module, its reads with
// the URL's parameters and query, one page data request, the render, the
// swap and the bind. Whatever fails there ends in the server navigation of
// the same URL, which the server answers with the full page, since it never
// answers a runtime navigation with an empty region. runtime.js loads this
// module only for a document whose page list names csr pages and whose
// region is empty.

import { follow, scrollToFragment } from "./expr.js";
import { get, nextSibling } from "./dom.js";
import { readBuild } from "./ownScript.js";
import { regionOf } from "./region.js";
import { namesViews } from "./navigateRules.js";
import { viewsOf } from "./navigateView.js";

/**
 * markKey holds, in the tab's session storage, the URL whose boot ended in
 * a document load: the server navigation failed too.
 */
const markKey = "templstack.bootView";

/**
 * takeMark reports whether the last boot of href in this tab ended in a
 * document load, and forgets it: the boot after the next tries again.
 */
const takeMark = (window, href) => {
  try {
    const marked = window.sessionStorage.getItem(markKey) === href;
    window.sessionStorage.removeItem(markKey);
    return marked;
  } catch {
    return false;
  }
};

const mark = (window, href) => {
  try {
    window.sessionStorage.setItem(markKey, href);
  } catch {
    // Without storage nothing bounds a loop but the browser's own.
  }
};

/**
 * bootView renders the page of document when its region is empty and the
 * pattern of its URL is one of pages.js csr; list is the promise of the
 * pages.js module. It settles once the page is shown, or its document load
 * released the page. When the last boot of the URL in this tab ended in a
 * document load, it renders nothing and reports it: so no loop.
 */
export const bootView = async (document, list) => {
  const window = get(document, "defaultView");
  const url = new URL(window.location.href);
  const { hash } = url;
  url.hash = ""; // the same URL with a fragment would move within the page
  const { default: pages, views: named = null, csr = [] } = await list;
  const region = regionOf(document);
  if (region === null || nextSibling(region.start) !== region.end) return;
  // Without a build or views the navigation renders nothing in the browser
  // (navigatePage.js), nor shows a page in place.
  if (readBuild(document) === null || !namesViews(pages, named)) {
    console.error(`templstack: page ${url.pathname} is not rendered: the page list names no views or the page no build`);
    return;
  }
  const views = await viewsOf(document);
  if (!csr.includes(views.route(url))) return;
  if (takeMark(window, url.href)) {
    console.error(`templstack: page ${url.pathname} is not rendered: its last render in this tab ended in a document load`);
    return;
  }
  // The navigation shows the URL without its fragment in place: the address
  // loses it for the time, and gets it back with the page shown.
  if (hash !== "") window.history.replaceState(window.history.state, "", url.href);
  // A module that fails to load marks the route: the navigation then goes
  // through the server.
  await views.loadModule(url);
  // The page's own address, as it is: no destination to refuse.
  const shown = await follow(url, { replace: true });
  if (shown === "document") return mark(window, url.href);
  // The page on screen, or the server's, is at the address the boot left,
  // unless the visitor went elsewhere meanwhile.
  if (hash === "" || window.location.href !== url.href) return;
  window.history.replaceState(window.history.state, "", url.href + hash);
  scrollToFragment(new URL(window.location.href));
};
