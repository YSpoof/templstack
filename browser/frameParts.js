// Development mode's account of a body swap between two pages of one
// visitor whose frames differ (live-state): each page's script element
// announces its frame's parts (data-templstack-frameparts,
// ui/frameparts.go), and the console names the first part that differs.
// navigatePage.js loads this module only on a page that announces
// development mode, as bind.js loads debug.js.

import { readFrameParts } from "./ownScript.js";

/**
 * createFrameParts returns the diagnostic of the pages shown in document,
 * the one on screen first: shown(next) notes the parts of next, the page
 * just shown; explain(next) says on the console where the frame of next, a
 * destination of the same visitor whose body replaces the page on screen,
 * first differs from the one on screen.
 */
export const createFrameParts = (document) => {
  let shownParts = readFrameParts(document);
  return {
    shown(next) {
      shownParts = readFrameParts(next);
    },
    explain(next) {
      const parts = readFrameParts(next);
      if (shownParts === null || parts === null) return;
      const at = parts.findIndex(([label, digest], i) => shownParts[i]?.[0] !== label || shownParts[i][1] !== digest);
      const where = at < 0 ? "its end" : parts[at][0];
      console.info(`templstack: the layouts were replaced: their frame differs first at ${where}; a value something on the page keeps current is declared with LiveState (docs/layouts.md)`);
    },
  };
};
