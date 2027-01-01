// The pages of the tests of a render key's write (urlState.renderWrite*):
// the page of keepStatePages.mjs, whose region reads page and q as render
// keys and holds States, with a box bound to q: in the layout, through a
// handle (box "layout"), or in the region, with an id (box "id") or without
// one (box "bare"; twice with box "twins"), or Lazy in the layout (box
// "lazy"), as a Lazy number box bound to page (box "number"); with box
// "frame" the layout's frame differs with q, as the server's does for a
// layout that reads q in Go, so each render replaces the body; and in the
// region a field bound to the snapshot note, under each
// driver, on the mocked clock. more(path) adds nodes and table entries of
// the test's own to the region, dev is development mode. The layout of the region fake holds tab, a key the browser
// follows.
import { mock } from "node:test";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { stateSignals } from "../urlState.js";
import { bound, byField, duringEvent } from "../writer.js";
import { h } from "./fakeDom.mjs";
import { region } from "./keepStatePages.mjs";
import { back as apiBack, link, setup as setupApi } from "./navigateApiFake.mjs";
import { carried, layout, log, page, settle, setup as setupHistory, table } from "./navigateRegionFake.mjs";
import { clock } from "./taskEnd.mjs";

// e2.12: the handler of a search box, on.Input(func(e) { q.Set(e.Value()) }),
// also on its other key, page.Set(1).
table.e2[12] = [(q, page) => (e) => (q.set(e.value()), page.set(1n)), "ss"];
// e2.13: a handler that notes the page's key, a Save or a leave handler.
table.e2[13] = [(page, name) => () => void log.push(`${name} ${page.get()}`), "st"];
// e2.14: a handler that sets both keys and goes on reading them.
table.e2[14] = [(q, page) => () => (page.set(page.get() + 1n), q.set("a"), void log.push(`next ${page.get()} ${q.get()}`)), "ss"];
// e2.15: a choice's handler, on.Change(func(e) { q.Set(e.Value()) }).
table.e2[15] = [(q) => (e) => q.set(e.value()), "s"];

const pathOf = (url) => new URL(url).pathname + new URL(url).search;

/** extraOf returns the extra nodes of the pages with the box named. */
const extraOf = (box, more = () => ({})) => (path) => {
  const q = new URL(path, "https://site.test").searchParams.get("q") ?? "";
  const { region: nodes, layout: [state] } = region(path);
  const { nodes: own = [], entries = [], states = [] } = more(new URL(path, "https://site.test").searchParams);
  const data = JSON.parse(state.data.slice("ts= ".length));
  state.data = `ts= ${JSON.stringify({ ...data, s: [...data.s, ["0:30", "t", "", ["s", "note"]], ...entries], k: [...data.k, ...states] })}`;
  nodes.push(...own);
  const input = (entry, attributes = {}, options = "") => h("input", { type: "text", ...attributes, value: q, "data-ts-model": JSON.stringify([entry]) + options });
  nodes.push(h("input", { name: "note", "data-ts-model": JSON.stringify([["0:30"]]) }));
  if (["layout", "lazy", "frame"].includes(box)) {
    state.data = state.data.replace('["q","q","","render"]', '["q","q","","shared","render"]');
    return { region: nodes, layout: [state, input([3, "t", q, ["q", "q", "", "shared"]], { name: "box" }, box === "lazy" ? " lazy" : "")] };
  }
  if (box === "number") {
    state.data = state.data.replace(/\["q","page","1","render"\]/, '["q","page","1","shared","render"]');
    const page = new URL(path, "https://site.test").searchParams.get("page") ?? "1";
    return { region: nodes, layout: [state, h("input", { type: "number", name: "box", value: page, "data-ts-model": `${JSON.stringify([[4, "i", page, ["q", "page", "1", "shared"]]])} lazy` })] };
  }
  const shift = new URL(path, "https://site.test").searchParams.get("page") === "5" ? 1 : 0;
  const boxes = { id: [{ id: "box" }], bare: [{}], twins: [{}, {}] }[box] ?? [];
  return { region: [...nodes, ...boxes.map((more) => input([`0:${5 + shift}`], { name: "box", ...more }))], layout: [state] };
};

/**
 * open shows /a under driver ("history" or "api") with the box named box.
 * state decides the answer to a page request (a call's is the test's own): hold leaves it to the test,
 * fail answers 500 without a page, redirect answers with a redirect to it, or
 * to what it gives as a function of the path; page gives a path's text (page of the region fake);
 * at is the address it opens at, /a by default; first is the page there ("flash /a": with a flash), patterns the page
 * list; visitor the tag of its visitor, which layout.visitor changes for the
 * pages after it. It returns the page with what the tests read: signals(), the registry,
 * signal(key), box(), typed(key, value), a write of a field, act(fn), what
 * a click of the visitor's runs,
 * wait(ms), address(), paths(), entries(), events and state.
 */
export const open = async (t, driver, { box = "none", first = "/a", at = "/a", patterns, more, dev = false, visitor = null } = {}) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const state = { hold: false, fail: false, redirect: null, page: (path) => path };
  const extra = extraOf(box, more);
  const parts = box === "frame" ? (path) => [new URL(path, "https://site.test").searchParams.get("q")] : null;
  const answer = (r) => {
    const path = pathOf(r.url);
    if (state.hold || path.startsWith("/_templstack/call/")) return undefined;
    if (state.fail) return [500, "text/plain", "failed", "", { "X-Templstack-Page": null }];
    const to = typeof state.redirect === "function" ? state.redirect(path) : path.startsWith("/a") ? state.redirect : null;
    if (to !== null) return [204, "", "", "", { "X-Templstack-Redirect": to }];
    return [200, "text/html", state.page(path)];
  };
  let s;
  let owner = null;
  if (driver === "history") s = await setupHistory(t, { dev, visitor, holdCalls: true, extra, parts, at, first, answer: (path, r) => answer(r) ?? null, patterns });
  else {
    log.length = 0;
    Object.assign(layout, { dev, visitor, extra, parts });
    t.after(() => Object.assign(layout, { dev: false, visitor: null, extra: null, parts: null }));
    s = await setupApi(t, {
      ...(patterns === undefined ? {} : { patterns }),
      pageOf: (path) => page(path === at && s === undefined ? first : path),
      path: at,
      answer,
      boot: (doc) => (owner = startRuntime(doc, table, { token: doc.querySelector("script").getAttribute("data-templstack-token"), fetch: globalThis.fetch })),
      start: (body, token, refresh, placed) =>
        carried(refresh, () => owner, () => {
          if (placed !== null) return startPageRegion(s.doc, placed, token);
          owner.dispose();
          owner = startRuntime(body, table, { token, fetch: globalThis.fetch });
        }),
    });
    t.after(() => owner.dispose());
  }
  const events = [];
  s.doc.addEventListener("templstack:navigate", (event) => events.push(event.detail));
  const wait = async (ms) => {
    await settle();
    mock.timers.tick(ms);
    await settle();
  };
  const go = (id) => (driver === "history" ? s.click(id) : s.window.go({ url: link(s.doc, id).getAttribute("href"), sourceElement: link(s.doc, id) }));
  const type = (text, at = text.length) => {
    s.doc.querySelector("input[name=box]").focus();
    s.doc.querySelector("input[name=box]").typeInto(text, at);
  };
  return {
    ...s,
    state,
    events,
    wait,
    go,
    back: () => (driver === "history" ? s.window.history.back() : apiBack(s.window)),
    type,
    box: () => s.doc.querySelector("input[name=box]"),
    signals: () => (s.current?.owner ?? owner).signals,
    signal: (key) => stateSignals(s.doc, "q").get(key).signal,
    typed: (key, value) => byField(bound, () => stateSignals(s.doc, "q").get(key).signal.set(value)),
    act: (fn) => duringEvent({ type: "click", isTrusted: true }, fn),
    entries: () => (s.window.history.entries ?? s.window.entries).length,
    address: () => pathOf(s.window.location.href),
    paths: () => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).map((r) => pathOf(r.url)),
  };
};
