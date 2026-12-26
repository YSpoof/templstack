// Driver of the site's page on localhost:A, run by
// TestTreeSessionAcrossPortsInTheBrowser: it starts a session, then loads
// the LAN page of localhost:B in a frame (same site: the cookie goes with
// it), whose driver (treeSessionRead) posts what the page read.

import { click, seen, text, untilFetched } from "./lib.js";

export default async () => {
  await click("button.signin");
  seen.started = await untilFetched(() => text(".answer") === "Session started.");
  const { promise, resolve } = Promise.withResolvers();
  window.addEventListener("message", (event) => resolve(event.data), { once: true });
  const frame = document.createElement("iframe");
  frame.src = `${new URL(location.href).searchParams.get("lan")}/p/demo`;
  document.body.append(frame);
  seen.session = await promise;
};
