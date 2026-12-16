// The navigation of a page before navigate.js installs its own, and for
// good when that module does not load: every destination loads as a
// document. ui.Go, ui.Replace, ui.Back and the redirect answers of forms,
// procedures and shards reach it through follow (expr.js), so a redirect
// answer is never dropped, whenever it arrives.

import { get } from "./dom.js";
import { documentLoadStarted } from "./documentLoad.js";
import { mayLeave, suspendGuard } from "./guard.js";
import { checkDestination, movesWithinPage, usesNavigationApi } from "./navigateRules.js";

/**
 * documentNavigation returns the navigation of document for navigateWith:
 * go loads the destination as a document, the rules of the drivers' go
 * otherwise kept (the destination's form, the leave guard's question but
 * for a redirect, a move within the page that unloads nothing); back is the
 * browser's; backIfAny goes back with the Navigation API where it says it
 * can; refresh reloads.
 */
export const documentNavigation = (document) => {
  const window = get(document, "defaultView");
  const go = async (to, { replace = false, external = false, redirect = false } = {}) => {
    const { location } = window;
    const checked = checkDestination(to, location.href, external);
    if (checked === null) return false;
    const { url } = checked;
    const withinPage = movesWithinPage(url, new URL(location.href));
    if (!redirect && !withinPage && !mayLeave(document)) return false;
    // The visitor confirmed already, or the server redirected: the browser
    // does not ask again.
    if (!withinPage) suspendGuard(document);
    if (replace) location.replace(url.href);
    else location.assign(url.href);
    if (!withinPage) documentLoadStarted(window);
  };
  // refresh reloads the page: without navigation in place what the visitor
  // entered is lost. The browser's own leave guard asks. Only the
  // Navigation API tells whether there is an entry to go back to, in this
  // frame's own history, which its back steps; a refused back is no error.
  const backIfAny = () => {
    if (!usesNavigationApi(window) || window.navigation.canGoBack !== true) return false;
    const { committed, finished } = window.navigation.back();
    committed.catch(() => {});
    finished.catch(() => {});
    return true;
  };
  return { go, back: () => window.history.back(), backIfAny, refresh: () => window.location.reload() };
};
