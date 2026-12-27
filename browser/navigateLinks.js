// The links of a page and the destinations a navigation in place shows, for
// createPages (navigatePage.js): the link an event happened in, with what its
// attributes and its ancestors' ask for, whether the rules of
// navigateRules.js have it followed in place, and the scroll to a fragment.

import { call, get, getAttribute, has, hasAttribute, parseUrl } from "./dom.js";
import { closestAcross, linkSelector, preloadOf, targetOf } from "./prefetch.js";
import { checkDestination, differsOnlyInFragment, followsInPlace, fragmentId, matchesPage, shouldHandle } from "./navigateRules.js";

export const reloadAttribute = "data-templstack-reload";
/**
 * On a link, a GET form or an ancestor, with any value: a navigation in
 * place replaces the current entry, or keeps the scroll position
 * (add-navigation-hooks).
 */
export const replaceAttribute = "data-templstack-replace";
export const noscrollAttribute = "data-templstack-noscroll";

/**
 * createLinks returns what tells the links and the destinations document's
 * drivers follow in place. pages() is the page list, undefined until it has
 * loaded: links load as documents.
 */
export const createLinks = (document, pages) => {
  const { location } = get(document, "defaultView");

  const baseTarget = () => {
    const base = call(document, "querySelector", "base[target]");
    return base === null ? "" : getAttribute(base, "target");
  };

  /**
   * linkOf returns the link an event happened in, as the plain object
   * followsInPlace takes, or null (prefetch.js linkSelector tells a link).
   * target is where the lookup starts: an
   * element, or for an event the link of its composed path (prefetch.js
   * targetOf). The link and the attributes on its ancestors are looked for
   * on the target's own ancestors, from a shadow root on through its host
   * (closestAcross), as for a link of the page; the shadow elements around
   * the slot of a slotted link are not among them.
   */
  const linkOf = (target) => {
    if (target === null || typeof target !== "object" || !has(target, "closest")) return null;
    const element = closestAcross(target, linkSelector);
    if (!element) return null;
    const href = parseUrl(getAttribute(element, "href"), get(document, "baseURI"))?.href ?? "";
    return {
      element,
      href,
      reload: closestAcross(element, `[${reloadAttribute}]`) !== null,
      preload: preloadOf(element),
      rel: getAttribute(element, "rel") ?? "",
      download: hasAttribute(element, "download"),
      /**
       * As the browser does: the link's own target, or else the first base
       * element's.
       */
      target: getAttribute(element, "target") ?? baseTarget(),
      replace: closestAcross(element, `[${replaceAttribute}]`) !== null,
      noscroll: closestAcross(element, `[${noscrollAttribute}]`) !== null,
    };
  };

  // linkAt returns the link event, a click, happened in (linkOf).
  const linkAt = (event) => linkOf(targetOf(event));
  // isActive reports whether the runtime has its build and the page list.
  const isActive = () => Array.isArray(pages());
  const follows = (link) => followsInPlace(link, location, pages());
  /**
   * traverses reports whether a back or forward to url is shown in place:
   * the runtime has its build and the page list (isActive), and url is a
   * page of this origin in it. Other entries (those the
   * application made with pushState, say) stay with the browser.
   */
  const traverses = (url) => isActive() && url.origin === location.origin && matchesPage(url.pathname, pages());
  const handles = (event, link) => shouldHandle(event, link, location, pages());

  /**
   * route says where a navigation to the destination to goes: null when
   * checkDestination refuses it; else its URL, and inPlace when it is a page
   * of this origin the runtime shows in place.
   */
  const route = (to, { external = false } = {}) => {
    const checked = checkDestination(to, location.href, external);
    if (checked === null) return null;
    const { url, form } = checked;
    const inPlace = form === "path" && traverses(url) && !differsOnlyInFragment(url, new URL(location.href));
    return { url, inPlace };
  };

  const scrollToFragment = (url) => {
    const element = call(document, "getElementById", fragmentId(url.hash));
    if (!element) return false;
    call(element, "scrollIntoView");
    return true;
  };

  return { linkOf, linkAt, follows, handles, traverses, route, isActive, scrollToFragment };
};
