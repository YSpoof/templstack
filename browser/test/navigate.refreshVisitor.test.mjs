// A refresh of the page in place and the visitor: what one visitor entered,
// opened or focused goes into the page of the same visitor alone, or, typed
// while the page named none, into the page of the one who signed in. The
// scroll stays for every visitor. The page is started by the runtime's boot,
// whose own sequence carries the values. What a refresh keeps otherwise is
// navigate.refresh.test.mjs's, control by control carry.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import * as $ from "../expr.js";
import * as navigate from "../navigate.js";
import { bindingOf } from "../model.js";
import { runtimeUrl } from "../ownScript.js";
import { boot } from "../runtime.js";
import { serverAnswered } from "../stale.js";
import { visitorAnswered, visitorSent } from "../visitor.js";
import { fakeFetch, h, testBuild, testToken, withToken } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // dialogs, the scroll, a control's form
import { everyPage, fakeWindow, page as pageOf, pageHeader } from "./navigateHistoryFake.mjs";
import { goneRefresh } from "./sessionGoneFake.mjs";
import { releaseEach } from "./testStart.mjs";
import "./ownScriptQuiet.mjs";

releaseEach();

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

const model = (payload, attributes, tag = "input", ...children) => h(tag, { ...attributes, "data-ts-model": payload }, ...children);
const controls = () => [
  model('[[0,"t",""]]', { id: "note" }, "textarea"),
  model('[[1,"b",false]]', { id: "done", type: "checkbox" }),
  model('[[2,"t","a"]]', { id: "pick" }, "select", h("option", { value: "a" }, "a"), h("option", { value: "b" }, "b")),
  h("dialog", { id: "dialog" }, model('[[3,"t",""]]', { id: "inside" })),
  model('[[4,"t",""]] lazy', { id: "lazy" }),
  h("input", { id: "unbound" }),
];
const bound = ["note", "done", "pick", "inside", "lazy"];

/** unreadable is the tag of a page whose own script elements disagree on it, as one with a copy of the script in its content. */
const unreadable = Symbol("unreadable");

/** rendered is the page the server renders at path for the visitor of tag, null for none. */
const rendered = (path, tag) => {
  const doc = pageOf(path);
  const script = doc.querySelector("script");
  script.setAttribute("data-templstack-token", testToken);
  if (typeof tag === "string") script.setAttribute("data-templstack-visitor", tag);
  if (tag === unreadable) doc.body.appendChild(h("script", { src: runtimeUrl, "data-templstack-build": testBuild, "data-templstack-token": testToken, "data-templstack-visitor": "alice" }));
  for (const el of controls()) doc.body.appendChild(el);
  return withToken(doc);
};

/**
 * page is /a on screen, rendered for the visitor of tag from, with something
 * entered in each control, its dialog open, the focus in it and the page
 * scrolled. refreshed(to, ask) has ask start a refresh, types into the Lazy
 * field while the page is fetched, answers with the page of the tag to and
 * returns what shows then.
 */
const page = async (t, from) => {
  const window = fakeWindow("/a");
  Object.setPrototypeOf(window, { addEventListener: window.addEventListener, removeEventListener: window.removeEventListener, dispatchEvent: (event) => window.fire(event.type, event) });
  const storage = new Map();
  window.sessionStorage = { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => void storage.set(key, value), removeItem: (key) => void storage.delete(key) };
  const doc = rendered("/a", from);
  doc.defaultView = window;
  window.document = doc;
  const { fetch, requests } = fakeFetch();
  const originals = { fetch: globalThis.fetch, DOMParser: globalThis.DOMParser };
  t.after(() => Object.assign(globalThis, originals));
  globalThis.fetch = fetch;
  let tag = from;
  globalThis.DOMParser = class {
    parseFromString(path) {
      return rendered(path, tag);
    }
  };
  const modules = { "exprs.js": { default: {} }, "pages.js": { default: everyPage }, "navigate.js": navigate };
  await boot(doc, async (name) => modules[name]);
  await settle();

  const byId = (id) => doc.getElementById(id);
  const root = doc.documentElement;
  byId("note").typeInto("typed", 5);
  byId("done").checked = true;
  byId("done").dispatch("change");
  byId("pick").value = "b";
  byId("pick").dispatch("change");
  byId("unbound").typeInto("unbound", 7);
  byId("dialog").showModal();
  byId("inside").typeInto("in the dialog", 13);
  byId("inside").focus();
  root.scrollTo(0, 150);
  const refreshed = async (to, ask = () => $.refreshPage()) => {
    const old = doc.body;
    ask();
    await settle();
    assert.equal(requests.length, 1);
    byId("lazy").typeInto("late", 4);
    tag = to;
    requests[0].respond(200, "text/html", "/a", "", pageHeader);
    await settle();
    assert.notEqual(doc.body, old, "the page was swapped");
    return {
      entered: [byId("note").value, byId("done").checked, byId("pick").value, byId("inside").value, byId("lazy").value],
      signals: bound.map((id) => bindingOf(byId(id)).root.get()),
      unbound: byId("unbound").value,
      open: byId("dialog").matches(":modal"),
      focused: doc.activeElement === byId("inside"),
      scroll: root.scrollTop,
    };
  };
  return { window, refreshed };
};

const entered = ["typed", true, "b", "in the dialog", "late"];
const served = ["", false, "a", "", ""];
// A field without a binding is carried for no one.
const kept = { entered, signals: entered, unbound: "", open: true, focused: true, scroll: 150 };
const fresh = { entered: served, signals: served, unbound: "", open: false, focused: false, scroll: 150 };

for (const [name, from, to, want] of [
  ["the same visitor: kept", "alice", "alice", kept],
  ["an application without sessions, no tag on either page: kept", null, null, kept],
  ["typed while signed out, then signed in: kept", null, "alice", kept],
  ["another visitor's page shows the server's values", "alice", "bob", fresh],
  ["signed out meanwhile: the server's values", "alice", null, fresh],
  ["pages a shared cache may keep: kept", "?", "?", kept],
  ["from a page that names no one to one a shared cache may keep: kept", null, "?", kept],
  ["from a page a shared cache may keep to a visitor's: the server's values", "?", "alice", fresh],
  ["from a visitor's page to one a shared cache may keep: the server's values", "alice", "?", fresh],
  ["a tag that cannot be read, on both pages: the server's values", unreadable, unreadable, fresh],
  ["from a page that names no one to one whose tag cannot be read: the server's values", null, unreadable, fresh],
]) {
  test(`refresh: ${name}`, async (t) => {
    const s = await page(t, from);
    assert.deepEqual(await s.refreshed(to), want);
  });
}

// The visitor the page is of by now, not the one it was rendered for: a page
// of no one whose visitor signed in and that stayed took alice's tag from the
// answer, and one of alice's whose session was renewed the new one: a page on
// its way since before that is still hers.
const adopts = (tag) => ({ headers: { "X-Templstack-Visitor": tag }, moved: true });
for (const [name, from, answer, to, want] of [
  ["a page of no one that became alice's, to bob's", null, adopts("alice"), "bob", fresh],
  ["a page of no one that became alice's, to hers", null, adopts("alice"), "alice", kept],
  ["a page of no one that became alice's, to one of no one", null, adopts("alice"), null, fresh],
  ["a page of alice's whose session was renewed, to hers", "alice", adopts("alice2"), "alice2", kept],
  ["a page of alice's whose session was renewed, to one rendered before that", "alice", adopts("alice2"), "alice", kept],
  ["a page of no one that became alice's, then renewed, to one rendered before that", null, [adopts("alice"), adopts("alice2")], "alice", kept],
  ["a page of no one that became alice's, then renewed, to one of no one", null, [adopts("alice"), adopts("alice2")], null, fresh],
  ["a page of alice's whose session was renewed, to bob's", "alice", adopts("alice2"), "bob", fresh],
  ["a page of alice's where bob's session started in place, to bob's", "alice", { moved: true }, "bob", fresh],
  ["a locked page of alice's, to hers", "alice", { content: true }, "alice", fresh],
  ["a locked page of alice's, to bob's", "alice", { content: true }, "bob", fresh],
]) {
  test(`refresh: ${name}: ${want === kept ? "kept" : "the server's values"}`, async (t) => {
    const s = await page(t, from);
    for (const { headers, content = false, moved = false } of [answer].flat()) visitorAnswered(s.window, visitorSent(s.window), new Response(null, { headers }), { content, moved });
    assert.deepEqual(await s.refreshed(to), want);
  });
}

// The refresh a guard's ui.SessionGone(w, true) asks for.
for (const [to, want] of [["alice", kept], ["bob", fresh]]) {
  test(`a session gone: its refresh, answered with a page of ${to}, follows the same rule`, async (t) => {
    const s = await page(t, "alice");
    const told = { status: 401, url: "https://site.test/x", headers: new Headers(goneRefresh) };
    assert.deepEqual(await s.refreshed(to, () => serverAnswered(s.window, told, false, false, false, "part")), want);
  });
}
