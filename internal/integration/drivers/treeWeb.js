// Driver of the site's page, run by TestTreeLinkToAnotherTreeInTheBrowser:
// /p/demo, a page of the LAN tree, is not in this handler's page list, so
// the runtime does not fetch a link to it ahead, as it does a link to a
// page of its own, and leaves the click to the browser: a document load,
// which this handler answers 404.

import { click, one, seen, text, untilFetched, wait } from "./lib.js";

const fetches = (path) => performance.getEntriesByType("resource").filter((entry) => entry.name === `${location.origin}${path}`).length;

const hover = async (link) => {
  link.dispatchEvent(new PointerEvent("pointerover", { bubbles: true }));
  await wait(300);
};

export default async () => {
  const { default: pages } = await import("/_templstack/pages.js");
  seen.pages = pages;
  performance.clearResourceTimings();
  const other = one('a[href="/p/demo"]');
  other.setAttribute("data-templstack-preload", "hover");
  await hover(other);
  seen.otherPrefetched = fetches("/p/demo");
  const own = document.createElement("a");
  own.href = "/?again=1";
  own.textContent = "again";
  own.setAttribute("data-templstack-preload", "hover");
  document.body.append(own);
  await hover(own);
  await untilFetched(() => fetches("/?again=1") > 0);
  seen.ownPrefetched = fetches("/?again=1");
  seen.otherTreeStatus = (await fetch("/p/demo")).status;
  await click("button.hello");
  seen.hello = (await untilFetched(() => text(".answer") !== "")) && text(".answer");
};
