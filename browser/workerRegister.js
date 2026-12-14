// Registering the service worker (design of add-service-worker, decision 6).
// A page rendered under ui.ServiceWorker announces it with
// data-templstack-worker on the framework's script element; boot then loads
// this module, which registers the worker after the page has loaded, with
// the whole site as its scope. The browser checks for a new worker at every
// document load; the runtime never calls update(): a page shown in place is
// of the same build, a page of another build loads as a document.

import { get } from "./dom.js";
import { serverUrl } from "./procedure.js";

export const workerPath = "/_templstack/serviceWorker.js";

/**
 * register registers the worker once the document of view has loaded.
 * Without service workers (an insecure origin, storage blocked) it does
 * nothing; a refused registration is reported, never left unhandled.
 */
export const register = (document, view) => {
  let container;
  try {
    container = view.navigator.serviceWorker;
  } catch {
    return; // reading it throws where storage is blocked
  }
  if (!container) return;
  // On the runtime's origin, not resolved against the document's base.
  const go = () =>
    Promise.resolve()
      .then(() => container.register(serverUrl(workerPath), { type: "module", scope: serverUrl("/"), updateViaCache: "none" }))
      .catch((error) => console.error("templstack: the service worker did not register", error));
  if (get(document, "readyState") === "complete") go();
  else view.addEventListener("load", go, { once: true });
};
