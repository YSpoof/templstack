// Driver of /styled, run on that page by TestStyledInTheBrowser under the
// application's policy. It reads computed styles, which only the built
// stylesheet can give, and keeps them across a navigation in place and
// back.

import { one, seen, untilFetched, wait } from "./lib.js";

const style = (selector) => getComputedStyle(one(selector));

export default async () => {
  seen.sectionPadding = style("#styled").paddingTop;
  seen.sectionRadius = style("#styled").borderTopLeftRadius;
  seen.boxBorder = style("#box").borderTopWidth;
  seen.framedBefore = style("#box").borderTopColor === "rgb(232, 89, 12)";
  one("#frame").click();
  await wait(0);
  seen.borderAfter = style("#box").borderTopColor;
  seen.classAfter = one("#box").className;
  // A navigation in place and back keeps the stylesheet: one link, the
  // same document, the same computed style.
  one('nav a[href="/"]').click();
  seen.home = await untilFetched(() => location.pathname === "/" && !document.querySelector("#styled"));
  history.back();
  seen.back = await untilFetched(() => location.pathname === "/styled" && document.querySelector("#box") !== null);
  await wait(20);
  seen.keptDocument = window.e2eMarker === "kept";
  seen.links = document.querySelectorAll('link[rel="stylesheet"]').length;
  seen.paddingAfterBack = style("#styled").paddingTop;
};
