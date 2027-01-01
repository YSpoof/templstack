// The fake of the region tests (navigate.region*.test.mjs): pages of one
// layout around a page region under the History driver, bound as the
// runtime's boot binds them. layout holds what the server renders next:
// the layout's guard, its shard menu (its content, deferred or not, and the
// width of its element with a Style binding, menuStyle), the visitor, the
// head digest, nodes of the test's own in the layout and the
// region (extra), calls held for the test to answer (holdCalls), and
// answers of the test's own by path. With liveMenu the menu is live, of
// generation liveGen, with the arguments menuArgs. The live connection and
// the updates of its names go to streamed fakes (live, names). With
// scroller, the region stands in a main element of that style (its
// overflow, fakeOverflow.mjs). With nestedLive, the menu's shard answers
// (not the pages) hold a live shard app.inner.
// count is the value the layout's counter (signal 0) starts from.
// With parts, a function of the path, the pages are of development mode
// and announce the frame's parts it gives, and the frame digest of their
// JSON; with dev alone, they are of development mode with the usual frame.
// navigation is the options of install (navigateViewFake.mjs).
import { settle as aTurn } from "./taskEnd.mjs";
import { install } from "../navigate.js";
import { runtimeUrl } from "../ownScript.js";
import { visitorShown } from "../visitor.js";
import { applyCarried, carriedValues } from "../carry.js";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { asPage, comment, fakeFetch, h, makeDocument, on, testBuild, withToken } from "./fakeDom.mjs";
import { blocked } from "./fakeStyle.mjs";
import { fakeWindow } from "./navigateHistoryFake.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { withOverflow } from "./fakeOverflow.mjs";
import { reactive } from "./testStart.mjs";
import "./fakeDomExtra.mjs";
import "./ownScriptQuiet.mjs";

/**
 * carried runs bind around what the visitor entered, for a refresh of the
 * page, as the runtime's boot does; owner() is the page's owner.
 */
export const carried = (refresh, owner, bind) => {
  const values = refresh ? carriedValues(owner()) : null;
  bind();
  if (values !== null) applyCarried(owner(), values);
};

export const settle = async () => {
  for (let i = 0; i < 10; i++) await aTurn();
};

export const log = [];
export const table = {
  e2: [
    [(s) => String(s.get()), "s"], // e2.0: a signal as text
    [(s) => () => s.set(s.get() + 1n), "s"], // e2.1: a counter's click
    [(where) => () => log.push(`leave ${where}`), "t"], // e2.2: a leave handler
    [(where) => () => log.push(`mount ${where}`), "t"], // e2.3: a mount handler
    [(dirty) => dirty.get(), "s"], // e2.4: a guard's condition
    [(save) => async () => { await save.call(); }, "p"], // e2.5: a call
    [(menu) => () => menu.refresh(), "h"], // e2.6: a shard's refresh
    [(s) => () => s.set("y"), "s"], // e2.7: a URL state's write
    [(s) => s.get(), "s"], // e2.8: a Style value
  ],
};

/**
 * tokens names each page's render: a page of its own token each time it
 * is fetched, as the server renders it.
 */
let renders = 0;
const tokenOf = () => `TESTTOKENTESTTOKENTESTTO${String.fromCharCode(65 + (renders++ % 26))}A`;

/**
 * frames gives each path its layout: /c/... another one, with another
 * frame digest. guard: the layout's guard is true.
 */
export const layout = { guard: false, menu: "in", deferMenu: false, liveMenu: false, liveGen: 0, menuArgs: [], scroller: null, visitor: null, head: "head1", tableRegion: false, holdShard: false, shardStatus: 200, menuInput: false, menuStyle: null, holdLeave: false, extra: null, holdCalls: false, nestedLive: false, count: "0", parts: null, dev: false };

/**
 * region returns the page region of path. With layout.tableRegion the
 * layout placed it in a table: the parser left the comments there and moved
 * the page's content before the table.
 */
const region = (path, pageFlash = false) => {
  const content = [
    h("h1", { class: path }, path),
    ...(pageFlash ? [h("p", { id: "pageFlash", role: "status" }, "Saved")] : []),
    h("p", { id: "regionText" }, ...reactive("e2.0", [["0:0", "t", path]], path)),
    h("form", { id: "region", "data-ts-e2.2": `t leave ${JSON.stringify(["region"])}` }),
    ...(layout.extra?.(path).region ?? []),
  ];
  if (layout.tableRegion) return [...content, h("table", {}, comment("ts& page"), comment("/ts&"))];
  if (layout.scroller !== null) return [h("main", { id: "main", style: layout.scroller }, comment("ts& page"), ...content, comment("/ts&"))];
  return [comment("ts& page"), ...content, comment("/ts&")];
};

/**
 * tab is the layout's URL state tab (rx.Query), which the server renders
 * empty: the frame is the same whatever the address holds.
 */
const tab = [2, "t", "", ["q", "tab", ""]];

/**
 * menu returns the nodes of the layout's shard app.menu, instance 1: its
 * placeholder when deferred, else the visitor's menu.
 */
const menu = () => {
  const words = [layout.deferMenu ? "defer" : "", layout.liveMenu ? `live=${layout.liveGen}` : ""].filter(Boolean).join(" ");
  const content = layout.deferMenu ? [h("span", { id: "menu" }, "loading")] : menuContent(layout.menu);
  return [comment(`ts# app.menu 1 ${words ? `${words} ` : ""}${JSON.stringify(layout.menuArgs)}`), ...content, comment("/ts#")];
};

/**
 * menuContent is the menu of who; with layout.menuInput, a search field
 * bound to the instance's signal "1:0", which the server renders with q:
 * empty in a page, the value a shard request sent in its answer; with
 * layout.menuStyle, an element whose width is the signal "1:1", rendered
 * as width, the same way.
 */
const menuContent = (who, q = "", width = layout.menuStyle, nested = false) => [
  h("span", { id: "menu" }, `signed ${who}`),
  ...(nested ? [comment("ts# app.inner 1.1 live=3 []"), h("i", { id: "inner" }, "inner"), comment("/ts#")] : []),
  ...(layout.menuInput ? [h("input", { id: "q", "data-ts-model": JSON.stringify([["1:0", "t", q]]) })] : []),
  ...(width === null ? [] : [menuStyled(width)]),
];

/**
 * menuStyled is the menu's element with Style("display:block", "width",
 * w.Get()), w the instance's signal "1:1" rendered as width, its style
 * attribute unapplied, as under a policy without style-src-attr
 * 'unsafe-inline'.
 */
const menuStyled = (width) => blocked(h("b", { id: "menuStyled", style: `display:block;width:${width};`, "data-ts-e2.8": `y width ${JSON.stringify([["1:1", "t", width]])}` }));

/**
 * page builds the document the server renders for path: the layout (nav,
 * a counter of signal 0, a leave handler, a mount, a guard) around the
 * page region (a heading, a reactive text of "0:0", a leave handler).
 * "flash PATH" is the page of PATH whose render got a flash: the layout
 * shows it (id flash), its frame differs, its script element says so;
 * "flashpage PATH" shows it in the region (id pageFlash), its frame the
 * same.
 */
export const page = (text) => {
  const [, how = null, path = text] = /^(flash|flashpage) (.*)$/.exec(text) ?? [];
  const flashed = how === "flash";
  const token = tokenOf();
  const other = path.startsWith("/c");
  const parts = layout.parts?.(path) ?? null;
  const frame = (parts === null ? `frame${other ? 2 : 1}` : JSON.stringify(parts)) + (flashed ? "flash" : "");
  const dev = parts === null && !layout.dev ? {} : { "data-templstack-dev": "test" };
  if (parts !== null) dev["data-templstack-frameparts"] = JSON.stringify(parts);
  if (how !== null) dev["data-templstack-flashed"] = "";
  const doc = makeDocument(
    h(
      "html",
      {},
      h("head", {}, h("script", { src: runtimeUrl, "data-templstack-build": testBuild, "data-templstack-head": layout.head, "data-templstack-token": token, "data-templstack-frame": frame, ...dev, ...(layout.visitor === null ? {} : { "data-templstack-visitor": layout.visitor }) })),
      h(
        "body",
        { class: other ? "other" : "app" },
        h("nav", {}, h("a", { href: "/a", id: "to/a" }), h("a", { href: "/b", id: "to/b" }), h("a", { href: "/c", id: "to/c" }), h("a", { href: "/b?tab=z", id: "to/bz" })),
        ...(flashed ? [h("p", { id: "flash", role: "status" }, "Saved")] : []),
        h("p", { id: "tab" }, ...reactive("e2.0", [tab], "")),
        h("button", { id: "setTab", ...on("click", "e2.7", [tab]) }),
        h("p", { id: "count" }, ...reactive("e2.0", [[0, "i", layout.count]], layout.count)),
        h("button", { id: "inc", ...on("click", "e2.1", [[0, "i", layout.count]]) }),
        h("button", { id: "save", ...on("click", "e2.5", ["app.save"]) }),
        h("form", { id: "layout", "data-ts-e2.2": `t leave ${JSON.stringify(["layout"])}`, "data-ts-e2.3": `t mount ${JSON.stringify(["layout"])}` }),
        h("form", { id: "guard", "data-ts-e2.4": `g leave ${JSON.stringify([[1, "b", layout.guard], "Leave the layout?"])}` }),
        h("button", { id: "refreshMenu", ...on("click", "e2.6", ["app.menu"]) }),
        ...(layout.holdLeave ? [h("form", { id: "slowLeave", "data-ts-e2.5": `t leave ${JSON.stringify(["app.hold"])}` })] : []),
        ...menu(),
        ...(layout.extra?.(path).layout ?? []),
        ...region(path, how === "flashpage"),
      ),
    ),
  );
  withToken(doc, token);
  return doc;
};

/**
 * setup shows /a, bound as the runtime's boot binds it, with navigation
 * installed: the swap binds the region alone or the whole body. options
 * set layout first; first is the page shown at /a ("flash /a": with a
 * flash), /a by default; at is its address, /a by default; answer(path, request) answers a page request of the
 * test's own (a fakeFetch answer), undefined for the page, null for none. A shard request for the
 * menu answers with the menu of layout.menu, nothing while
 * layout.holdShard, or a failure of layout.shardStatus; patterns, the
 * page list (the default /, /{} and /{}/{}); before(window), when given,
 * sets up the fake window before anything runs on it. live and names
 * are the streamed requests of the live connection and of its names'
 * updates, which the test answers.
 */
export const setup = async (t, options = {}) => {
  log.length = 0;
  Object.assign(layout, { guard: false, menu: "in", deferMenu: false, liveMenu: false, liveGen: 0, menuArgs: [], scroller: null, visitor: null, head: "head1", tableRegion: false, holdShard: false, shardStatus: 200, menuInput: false, menuStyle: null, holdLeave: false, extra: null, holdCalls: false, nestedLive: false, count: "0", parts: null, dev: false }, options);
  const own = options.answer ?? (() => undefined);
  const window = withOverflow(fakeWindow(options.at ?? "/a"));
  options.before?.(window);
  // The runtime finds a window's members on its prototype, as in browsers:
  // the live connection and window handlers listen there.
  Object.setPrototypeOf(window, { addEventListener: window.addEventListener, removeEventListener: window.removeEventListener, dispatchEvent: (event) => window.fire(event.type, event) });
  window.confirmed = [];
  window.confirm = (message) => (window.confirmed.push(message), window.answer ?? true);
  const doc = page(options.first ?? options.at ?? "/a");
  for (const who of ["in", "out"]) doc.fragments.set(`menu ${who}`, () => menuContent(who).map((node) => withToken(node, "SHARDTOKENSHARDTOKENSHARD2")));
  doc.defaultView = window;
  window.document = doc;
  visitorShown(doc); // as the runtime's boot
  // A call answers with a redirect to /b and an event, or not at all with
  // holdCalls.
  const answer = (r) => {
    const path = new URL(r.url).pathname;
    if (path === "/_templstack/call/app.hold") return undefined; // a leave handler's call that holds the swap
    if (path.startsWith("/_templstack/call/") && layout.holdCalls) return undefined;
    if (path.startsWith("/_templstack/resource/")) return undefined; // answered by the test
    if (path.startsWith("/_templstack/call/")) return [204, "", "", "", { "X-Templstack-Redirect": "/b", "X-Templstack-Emit": JSON.stringify([["app:saved", "1"]]) }];
    if (path.startsWith("/_templstack/shard/")) {
      if (layout.holdShard) return undefined; // answered by the test
      if (layout.shardStatus !== 200) return [layout.shardStatus, "text/plain", "failed"];
      const q = r.body?.signals?.["1:0"]?.[1] ?? "";
      const width = r.body?.signals?.["1:1"]?.[1] ?? layout.menuStyle;
      const html = `menu ${layout.menu} q=${q} width=${width}`;
      doc.fragments.set(html, () => menuContent(layout.menu, q, width, layout.nestedLive).map((node) => withToken(node, "SHARDTOKENSHARDTOKENSHARD2")));
      return [200, "text/html", html, "", { "X-Templstack-Token": "SHARDTOKENSHARDTOKENSHARD2" }];
    }
    const given = own(path, r);
    return given === undefined ? [200, "text/html", path] : given;
  };
  const net = fakeFetch(asPage(answer));
  const live = streamFetch();
  const names = streamFetch();
  const fetch = (url, init) => {
    const path = new URL(String(url), "https://site.test").pathname;
    if (path === "/_templstack/live") return live.fetch(url, init);
    return (path === "/_templstack/live/names" ? names : net).fetch(url, init);
  };
  const requests = net.requests;
  const originals = { fetch: globalThis.fetch, DOMParser: globalThis.DOMParser };
  globalThis.fetch = fetch;
  globalThis.DOMParser = class {
    parseFromString(text) {
      return page(text);
    }
  };
  t.after(() => Object.assign(globalThis, originals));
  const token = doc.querySelector("script").getAttribute("data-templstack-token");
  const current = { owner: startRuntime(doc, table, { token, fetch }) };
  t.after(() => current.owner.dispose()); // a live connection's timers end with it
  const swaps = [];
  doc.addEventListener("templstack:navigate", (event) => swaps.push([new URL(event.detail.url).pathname, event.detail.swap]));
  install(
    doc,
    (body, token, refresh, region = null) =>
      carried(refresh, () => current.owner, () => {
        if (region !== null) return startPageRegion(doc, region, token);
        current.owner.dispose();
        current.owner = startRuntime(body, table, { token, fetch });
      }),
    Promise.resolve(options.patterns === undefined ? ["/", "/{}", "/{}/{}"] : options.patterns),
    options.navigation,
  );
  await settle();
  const click = (id) => {
    const event = { type: "click", target: doc.getElementById(id), button: 0, defaultPrevented: false };
    event.preventDefault = () => (event.defaultPrevented = true);
    event.stopPropagation = () => (event.cancelBubble = true);
    doc.dispatchEvent(event);
    if (!event.cancelBubble) window.fire("click", event);
  };
  return { window, doc, requests, current, swaps, click, live: live.requests, names: names.requests };
};

export const text = (doc, id) => doc.getElementById(id).textContent;

/** shardArgs returns the arguments of each shard request of s since from. */
export const shardArgs = (s, from) =>
  s.requests
    .slice(from)
    .filter((r) => String(r.url).includes("/_templstack/shard/"))
    .map((r) => JSON.stringify(typeof r.init.body === "string" ? JSON.parse(r.init.body).args : r.init.body));

/** withClipboard makes navigator.clipboard.writeText wait for the test t. */
export const withClipboard = (t) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  const clipboard = Promise.withResolvers();
  Object.defineProperty(globalThis, "navigator", { value: { clipboard: { writeText: () => clipboard.promise } }, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
  return clipboard;
};
