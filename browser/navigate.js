// Client-side navigation: links to the application's pages (the list
// pages.js exports) are followed without a document load. The destination
// is fetched, or rendered by its view (navigateView.js), its page region or
// its body replaces the current one and its bindings are started. Every
// failure ends in a normal document load, so a link never breaks.
//
// Two drivers run it: the Navigation API where the browser has it
// (navigateApi.js), the History API otherwise (navigateHistory.js). Both
// share the fetching, checking and swapping in navigatePage.js.

import { get } from "./dom.js";
import { installApi } from "./navigateApi.js";
import { installHistory } from "./navigateHistory.js";
import { usesNavigationApi } from "./navigateRules.js";

export { copiesAttribute, swapPage } from "./navigatePage.js";
export { fragmentId, followsInPlace, isPageList, matchesPage, prefetches, shouldHandle } from "./navigateRules.js";
export { createCache, forgetPages } from "./prefetch.js";

/**
 * install follows links to pages in place in document with the driver the
 * browser supports, and returns its name, "api" or "history".
 * startPage(body, token, refresh) binds the new body element after a
 * navigation; it is the caller's job to release the previous page's
 * bindings there, and for a refresh of the page (refresh true) to keep the
 * values the visitor changed (carry.js). patterns is a promise of the
 * page list, the default export of pages.js. options are createPages'
 * (navigatePage.js): the view navigation's.
 */
export const install = (document, startPage, patterns, options) => {
  if (usesNavigationApi(get(document, "defaultView"))) {
    installApi(document, startPage, patterns, options);
    return "api";
  }
  installHistory(document, startPage, patterns, options);
  return "history";
};
