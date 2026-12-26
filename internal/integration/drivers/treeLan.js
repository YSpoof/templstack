// Driver of the LAN tree's page, run by TestTreeSecondHandlerInTheBrowser:
// its button calls share.open, a procedure of a package outside both trees
// that the tree attaches. The call carries the page's build, which this
// tree's handler accepts: 200, not the 412 that would reload the page.

import { click, seen, text, untilFetched } from "./lib.js";

export default async () => {
  await click("button.open");
  seen.answer = (await untilFetched(() => text(".answer") !== "")) && text(".answer");
  const call = performance.getEntriesByType("resource").find((entry) => entry.name.endsWith("/_templstack/call/share.open"));
  seen.callStatus = call?.responseStatus;
};
