// Development reload. In development mode the framework's script element
// carries data-templstack-dev="IDENTITY", the identity of the build that rendered
// the page, and the server offers an event stream whose first message on
// every connection is the identity of the running build. When the
// application restarts the stream drops, the browser reconnects by itself,
// and the new process sends a new identity: then the page reloads. Without
// the attribute nothing here runs; runtime.js does not even load this module.
//
// Each development tab holds one event-stream connection, and browsers allow
// about six HTTP/1.1 connections per host: more than five or six tabs of one
// application in development mode stall. HTTP/2 lifts the limit.

import { get } from "./dom.js";
import { reloadPage } from "./expr.js";
import { serverUrl } from "./procedure.js";

export const eventsPath = "/_templstack/dev/events";

/**
 * decide returns the identity to remember and whether to reload: with no
 * identity known, the first one received is remembered; a different one
 * means reload, the same one means nothing.
 */
export const decide = (known, identity) => (known === null ? [identity, false] : [known, identity !== known]);

/**
 * install connects to the event stream when the page is in development mode,
 * and returns the connection, or null. identity is what the runtime's own
 * script element announces in data-templstack-dev (readDev), null outside
 * development mode. A rebuild always reloads: through the navigation, which
 * suspends the leave guard and does not ask (a stale request racing it then
 * meets one reload, not two questions), or the browser's reload without one.
 */
export const install = (document, identity, { EventSource = globalThis.EventSource, reload = () => reloadPage({ ask: false }) ?? get(document, "defaultView").location.reload() } = {}) => {
  if (identity === null) return null;
  // On the runtime's origin, not resolved against the document's base.
  const source = new EventSource(serverUrl(eventsPath));
  // The build that rendered the page. A page whose stream first reaches a
  // newer process must reload, so the first message cannot be trusted to
  // be the page's own build. A server that writes no identity gets the old
  // behavior: the first message counts.
  let known = identity || null;
  source.addEventListener("message", (event) => {
    const [next, outdated] = decide(known, event.data);
    known = next;
    if (!outdated) return;
    source.close(); // one reload, however many messages follow
    reload();
  });
  // A dropped connection is the normal sign of a restart: the browser
  // reconnects by itself after the server's retry delay. Nothing to report.
  source.addEventListener("error", () => {});
  return source;
};
