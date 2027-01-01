// The pages of the tests of a page's visitor (visitor.test.mjs,
// visitor.mixed.test.mjs): a live page with a part for each kind of request,
// and one started by the runtime's boot, with its navigation.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate } from "node:timers/promises";
import * as $ from "../expr.js";
import * as navigate from "../navigate.js";
import { runtimeUrl } from "../ownScript.js";
import { boot } from "../runtime.js";
import { openSessionGone } from "../sessionGone.js";
import { staleFetch } from "../stale.js";
import { visitorShown } from "../visitor.js";
import { Element, comment, fakeFetch, h, on, testBuild, testToken, withToken, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // the scroll a refresh keeps, fakeVisibility
import { SubmitEvent } from "./formFake.mjs";
import { trigger } from "./frameworkEventsFake.mjs";
import { cards, connId, flush, line, livePage, shard, tick, withClock } from "./liveFake.mjs";
import { everyPage, fakeWindow, page as pageOf, pageHeader } from "./navigateHistoryFake.mjs";
import { button, text } from "./resourceFake.mjs";
import { captureErrors, start as bind } from "./testStart.mjs";
import "./ownScriptQuiet.mjs";

export const header = "X-Templstack-Visitor";
export const [ann, renewed, again, bob] = ["1".repeat(16), "2".repeat(16), "3".repeat(16), "4".repeat(16)];
export const changed = { "X-Templstack-Session": "changed" };
export const gone = { "X-Templstack-Session": "gone" };
export const goneRefresh = { "X-Templstack-Session": "gone refresh" };
export const reconnect = { "X-Templstack-Live": "reconnect" };
export const gives = (tag) => ({ [header]: tag });
export const renews = (from, tag) => ({ ...gives(tag), "X-Templstack-Visitor-From": from });
/** row is the server's refusal of an act, checked against it by ui's TestVisitorSharedAnswer. */
export const row = JSON.parse(readFileSync(new URL("../testdata/protocol.json", import.meta.url), "utf8")).visitor;
export const refused = [row.status, row.type, row.body, "", Object.fromEntries(Object.entries(row.headers).filter(([, value]) => value !== null))];
export const markup = (headers = {}) => [200, "text/html", "<p>new</p>", "", headers];
export const unreadable = [ann, bob]; // two script elements that disagree

const posts = "posts.list";
const marker = { plain: '["post"]', direct: '["post",0,"",["Cover"]]' };

const prepared = new WeakSet(); // tests

/** said is the server event a page with events listens to. */
const said = "room:said";

/** page is a live page of the visitor tag (null: it names none), as boot starts it, with a part for each kind of request, and with events a handler of a server event. */
export const page = async (t, { tag = ann, form = "plain", events = false } = {}) => {
  if (!prepared.has(t)) {
    prepared.add(t);
    withClock(t);
    captureErrors(t);
  }
  const handled = []; // what on.Failure got
  const heard = []; // the details of the server event
  const table = {
    c: [
      [(p) => async () => { await p.call(); }, ["p"]],
      [(s) => async () => { await s.each(() => {}); }, ["p"]],
      [(q) => () => { q.refresh(); }, ["q"]],
      [(q) => q.get(), ["q"]],
      [(p) => p.failed(), ["p"]],
      [(f) => f.failed(), ["F"]],
      [() => (f) => { handled.push(f); }, []],
      [() => (e) => { heard.push(e.detail()); }, []],
    ],
  };
  const original = globalThis.FormData;
  globalThis.FormData = class {
    *[Symbol.iterator]() {
      yield form === "direct" ? ["Cover", new File(["abcd"], "a.png", { type: "image/png" })] : ["Title", "x"];
    }
  };
  t.after(() => (globalThis.FormData = original));
  const moves = []; // every reload, refresh and navigation
  $.navigateWith({ go: async (to) => moves.push(["go", to]), back: () => {}, reload: async () => moves.push("reload"), refresh: async () => moves.push("refresh") });
  t.after(() => $.navigateWith(null));
  const scripts = (Array.isArray(tag) ? tag : [tag]).map((one) => h("script", { src: runtimeUrl, ...(one === null ? {} : { "data-templstack-visitor": one }) }));
  const el = h("form", { method: "post", "data-ts-form": marker[form] });
  const nodes = [
    h("head", {}, ...scripts),
    ...cards(7),
    button("c.0", ["app.save"]),
    button("c.1", ["app.feed"]),
    button("c.2", [posts]),
    button("c.1", [["app.rows", "latest", "restart"]]),
    ...(events ? [h("div", { "data-ts-c.7": `w ${said}/server []` })] : []),
    text("c.3", [posts], "one"),
    text("c.4", ["app.save"], ""),
    text("c.4", ["app.feed"], ""),
    text("c.5", [["post", {}]], ""),
    h("div", trigger("failure", "c.6")),
    el,
    comment(`ts= ${JSON.stringify({ r: [[posts, [], "t", "one"]] })}`),
  ];
  const kept = new Map();
  let view = null;
  const p = livePage(nodes, {
    table,
    answer: () => undefined,
    wrap: (fetch) => (url, init) => staleFetch(fetch, "b1", view, async () => (moves.push("stale reload"), false))(url, init),
    open: (doc) => {
      view = withWindow(doc, "http://localhost/post");
      view.sessionStorage = { getItem: (key) => kept.get(key) ?? null, setItem: (key, value) => kept.set(key, value) };
      visitorShown(doc);
      openSessionGone(doc, view);
      return view;
    },
  });
  const failures = [];
  p.doc.addEventListener("templstack:error", (event) => failures.push(event.detail));
  await flush();
  const root = p.doc.documentElement;
  const press = (i) => root.querySelectorAll("button")[i].dispatch("click");
  const open = async (headers = {}, keeps = ["tool.cards"]) => {
    p.live.at(-1).respond(200, "application/x-ndjson", headers);
    p.live.at(-1).send(line(["open", keeps, events ? [said] : [], 30_000, connId]));
    await flush();
  };
  let gen = 7;
  const asks = {
    call: () => press(0),
    stream: () => press(1),
    resource: () => press(2),
    form: () => el.dispatchEvent(new SubmitEvent()),
    shard: () => p.live.at(-1).send(line(["refresh", "tool.cards", ++gen])),
  };
  return Object.assign(p, {
    failures,
    handled,
    heard,
    moves,
    open,
    /** ask sends one request of kind and returns it. */
    ask: async (kind) => {
      const before = p.requests.length;
      asks[kind]();
      await flush();
      assert.equal(p.requests.length, before + 1, `one request of a ${kind}`);
      return p.requests.at(-1);
    },
    /** act has the visitor do kind, which may send nothing, and returns how many requests it made. */
    act: async (kind) => {
      const before = p.requests.length;
      asks[kind]();
      await flush();
      return p.requests.length - before;
    },
    /** follow attaches a restarting stream to the live connection, whose answer has not come. */
    follow: async () => {
      press(3);
      await flush();
    },
    /** event and value send a frame that brings content over the live connection. */
    event: async () => {
      p.live.at(-1).send(line(["event", said, "theirs"]));
      await flush();
    },
    value: async () => {
      p.live.at(-1).send(line(["attach", 1, "t"]) + line(["value", 1, "theirs"]));
      await flush();
    },
    /** answer answers request and lets the page take it. */
    answer: async (request, answer) => {
      request.respond(...answer);
      await flush();
    },
    /** rename has the page's live names change, and returns the names update. */
    rename: async () => {
      bind(root.appendChild(h("main", {}, ...shard("tool.more", "1", ["live=3"], []))), {}, { fetch: p.fetch, loadFetch: p.fetch });
      await flush();
      assert.equal(p.names.length, 1);
      return p.names[0];
    },
    lose: async () => {
      const before = p.live.length;
      p.live.at(-1).failRead(new TypeError("network"));
      await flush();
      for (let i = 0; i < 200 && p.live.length === before; i++) await tick(500);
      assert.equal(p.live.length, before + 1, "the next attempt");
    },
    mark: () => root.getAttribute("data-templstack-session"),
    texts: () => root.querySelectorAll("p").map((el) => el.textContent),
  });
};

export const sent = (request) => request.init.headers[header];

// The runtime's boot and the navigation's swap.
const nodeProto = Object.getPrototypeOf(Element.prototype);
const remove = nodeProto.removeChild;
let edited = null; // a focused field the visitor changed: browsers fire its change as it is removed
nodeProto.removeChild = function removeChild(node) {
  if (edited !== null && (node === edited || node.contains?.(edited))) {
    const field = edited;
    edited = null;
    field.dispatch("change");
  }
  return remove.call(this, node);
};

/** edit has el be the field the visitor changed (null: none yet); editing reports whether it still waits. */
export const edit = (el) => (edited = el);
export const editing = () => edited !== null;

/**
 * booted is /a started by the runtime's boot, rendered for tag, with a button
 * and a field whose change call app.save, in a page region with region,
 * beside a layout's button that does too; with keep, a kept element
 * too, or with the names it lists. The
 * pages fetched are rendered for state.tag; the text of one at state.held
 * comes never.
 */
export const booted = async (t, { region = false, keep = false, tag = ann } = {}) => {
  const state = { tag, held: null };
  const rendered = (path) => {
    const doc = pageOf(path);
    const script = doc.querySelector("script");
    script.setAttribute("data-templstack-token", testToken);
    script.setAttribute("data-templstack-visitor", state.tag);
    if (region) script.setAttribute("data-templstack-frame", "frame1");
    const parts = [h("button", { id: "save", ...on("click", "c.0", ["app.save"]) }), h("input", { id: "field", ...on("change", "c.0", ["app.save"]) }), ...(keep ? [h("aside", { id: "cart", "data-templstack-keep": keep === true ? "" : keep }, path)] : [])];
    const layout = h("button", { id: "layout", ...on("click", "c.0", ["app.save"]) });
    for (const node of region ? [layout, comment("ts& page"), ...parts, comment("/ts&")] : parts) doc.body.appendChild(node);
    return withToken(doc);
  };
  const window = fakeWindow("/a");
  Object.setPrototypeOf(window, { addEventListener: window.addEventListener, removeEventListener: window.removeEventListener }); // dom.js reads them there
  const doc = rendered("/a");
  doc.defaultView = window;
  window.document = doc;
  const { fetch, requests } = fakeFetch();
  const originals = { fetch: globalThis.fetch, DOMParser: globalThis.DOMParser };
  t.after(() => {
    Object.assign(globalThis, originals);
    $.navigateWith(null);
  });
  globalThis.fetch = async (url, init) => {
    const response = await fetch(url, init);
    return String(url).endsWith(state.held) ? { ...response, text: () => Promise.withResolvers().promise } : response;
  };
  globalThis.DOMParser = class {
    parseFromString(path) {
      return rendered(path);
    }
  };
  const settle = async () => {
    for (let i = 0; i < 8; i++) await setImmediate();
  };
  const modules = { "exprs.js": { default: { c: [[(p) => async () => { await p.call(); }, ["p"]]] } }, "pages.js": { default: everyPage }, "navigate.js": navigate };
  await boot(doc, async (name) => modules[name]);
  await settle();
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/")).map(sent);
  return {
    doc,
    window,
    requests,
    state,
    settle,
    calls,
    /** call has the button call app.save, answered with headers, and returns the tag it sent. */
    call: async (headers = {}) => {
      doc.getElementById("save").dispatch("click");
      await settle();
      const request = requests.at(-1);
      assert.equal(request.init.headers["X-Templstack-Page"], testBuild);
      request.respond(200, "application/json", '["i","1"]', "", headers);
      await settle();
      return sent(request);
    },
    /** click presses the button id and returns the request it sent, not answered, or null. */
    click: async (id = "save") => {
      const before = requests.length;
      doc.getElementById(id).dispatch("click");
      await settle();
      return requests.length === before ? null : requests.at(-1);
    },
    /** answer answers a request of click with headers. */
    answer: async (request, headers = {}) => {
      request.respond(200, "application/json", '["i","1"]', "", headers);
      await settle();
    },
    /** show has ask fetch the page at path, and answers it with headers. */
    show: async (path, ask, headers = {}) => {
      ask();
      await settle();
      assert.equal(new URL(requests.at(-1).url).pathname, path);
      requests.at(-1).respond(200, "text/html", path, "", { ...pageHeader, ...headers });
      await settle();
    },
  };
};
