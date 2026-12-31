// Pages in the fake tabs of one browser (fakeTabs.mjs) that declare the
// signals the tabs share: rx.Broadcast (binding kind b) and rx.Leader (kind
// e), as the server's entries carry them.
import { fakeBrowser } from "./fakeTabs.mjs";
import { h, makeDocument } from "./fakeDom.mjs";
import { reactive, start } from "./testStart.mjs";
import { settle as settleOnce } from "./taskEnd.mjs";
import { runtimeUrl } from "../ownScript.js";
import { storedOf } from "../storageState.js";

/** settle waits for a message and for the answer to it: a delivery is a task of its own (fakeTabs.mjs). */
export const settle = async () => {
  await settleOnce();
  await settleOnce();
};

export const channelName = "templstack:state";

const show = (value) => (typeof value === "object" ? value.join(",") : String(value));
export const table = {
  a: [
    [(s) => show(s.get()), "s"], // a.0: the value as text
    [(s) => () => s.set(true), "s"], // a.1: a handler that sets true
  ],
};

export const broadcast = (key = "theme", type = "t", initial = "light", id = 0) => [id, type, initial, ["b", key]];
export const leader = (name = "poll", id = 0) => [id, "b", false, ["e", name]];
export const memory = (key = "theme", type = "t", initial = "light", id = 0) => [id, type, initial, ["m", key]];

/** showing returns a paragraph that shows the signal of entry, as the server rendered it. */
export const showing = (entry) => h("p", {}, ...reactive("a.0", [entry], show(entry[2])));

/** pageOf is a document of nodes, in development mode with dev. */
const pageOf = (nodes, dev) => makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, ...(dev ? { "data-templstack-dev": "test" } : {}) })), h("body", {}, ...nodes)));

/**
 * bindPage binds a page of nodes in the window of tab, or in a new tab of
 * browser, and returns { tab, doc, owner, stored(id), values(), show }:
 * stored(id) is the page's signal of the declaration id, values() what the
 * paragraphs show, show(...nodes) the next page of the tab, in place.
 */
export const bindPage = (browser, nodes, { dev = false, tab = null, ...options } = {}) => {
  const doc = pageOf(nodes, dev);
  if (tab === null) tab = browser.open(doc);
  else Object.assign(doc, { defaultView: tab.window });
  const owner = start(doc, table, options);
  return {
    tab,
    doc,
    owner,
    stored: (id = 0) => storedOf.get(owner.signals.get(JSON.stringify(id))),
    values: () => doc.querySelectorAll("p").map((p) => p.childNodes.filter((n) => n.nodeType === 3).map((n) => n.data).join("")),
    show: (...next) => {
      owner.dispose();
      return bindPage(browser, next, { dev, tab, ...options });
    },
  };
};

/**
 * tabsOf returns a browser and pages, count tabs that each show entry, and
 * log, the messages sent on the channel of the shared state from now on,
 * [KIND, PAYLOAD], as a further tab hears them.
 */
export const tabsOf = async (count, entry = broadcast(), options = {}) => {
  const browser = fakeBrowser(options);
  const log = options.channel === undefined ? listen(browser) : [];
  const pages = Array.from({ length: count }, () => bindPage(browser, [showing(entry)], options));
  await settle();
  return { browser, log, pages };
};

const listen = (browser) => {
  const { window } = browser.open();
  const log = [];
  new window.BroadcastChannel(channelName).addEventListener("message", ({ data }) => {
    if (Array.isArray(data)) log.push(data.slice(1));
  });
  return log;
};

/** shown returns what the first paragraph of each page shows. */
export const shown = (pages) => pages.map((page) => page.values()[0]);

/** send hands payload to every tab as a message of kind from another script of the origin. */
export const send = async (browser, payload, kind = "set") => {
  browser.deliver(channelName, [1, kind, payload]);
  await settle();
};
