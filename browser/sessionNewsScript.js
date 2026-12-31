// The script of a page without the runtime (ui.SessionNewsScript): when a
// plain net/http handler left the mark of a session change, it tells the
// other tabs, as a page with the runtime does at its start (sessionNews.js).

import { kind, newId, takeSessionMark } from "./sessionMark.js";

// The page may load the runtime after all, which then takes the mark. Read
// through the prototype: an element named so shadows the document's member.
const runtime = new URL("./runtime.js", import.meta.url).pathname;
const tell = () => {
  const scripts = Array.from(Document.prototype.querySelectorAll.call(document, "script[src]"));
  if (scripts.some((script) => script.getAttribute("src") === runtime) || !takeSessionMark(document)) return;
  try {
    // The channel and the form of tabChannel.js, which imports the runtime.
    const channel = new BroadcastChannel("templstack:session");
    channel.postMessage([1, kind, { id: newId(), tag: null }]);
    channel.close(); // An open one may keep the page from the back-forward cache.
  } catch {
    // The browser has no BroadcastChannel or refuses it: no tab to tell.
  }
};
tell();
// A page shown from the back-forward cache does not run this again, and the
// handler may have left the mark while it was away.
addEventListener("pageshow", (event) => event.persisted && tell());
