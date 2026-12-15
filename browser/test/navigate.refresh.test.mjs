// A refresh of the page in place under both drivers (add-refresh-page):
// ui.RefreshPage() and the X-Templstack-Refresh-Page answer of a procedure
// fetch the page on screen again and swap it, keeping what the visitor
// entered into bound controls with an id and the focus by id, without a
// history entry, a scroll, the leave guard or the leave event. What is
// carried, control by control, is carry.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import * as $ from "../expr.js";
import { applyCarried, carriedValues } from "../carry.js";
import { bound, h, on } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { hover, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form

// The fake pages announce no token of their own: the runtime says so.
const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

const read = [(s) => s.get(), "s"];
const table = { a: [read, [(save) => async () => { await save.call(); }, "p"]] };
const model = (payload, attributes = {}, tag = "input") => h(tag, { ...attributes, "data-ts-model": payload });

/**
 * render adds to body what the server renders from state: a draft bound to
 * the signal 0, a label bound to 1, a field bound to 4 named q without an
 * id, a Lazy field bound to 6, a leave guard on 5, and a button that calls
 * the procedure save.
 */
const render = (body, state) => {
  const add = (el) => body.appendChild(el);
  add(model(JSON.stringify([[0, "t", ""]]), { id: "draft" }, "textarea"));
  add(h("p", { id: "label", title: state.label, ...bound("title", "a.0", [[1, "t", state.label]]) }));
  add(h("form", {}, model(JSON.stringify([[4, "t", ""]]), { name: "q" })));
  add(model(`${JSON.stringify([[6, "t", ""]])} lazy`, { id: "lazy" }));
  add(h("form", { "data-ts-a.0": `g leave ${JSON.stringify([[5, "b", false], "Leave?"])}` }));
  add(h("button", { id: "save", ...on("click", "a.1", ["save"]) }));
};

/**
 * answer answers a page request with the page of state.text, or of its
 * path, a redirect answer for state.redirect, and a call with its result
 * and the headers of state.call; nothing while state.hold.
 */
const answer = (state) => (r) => {
  const path = new URL(r.url).pathname;
  if (path.startsWith("/_templstack/call/")) return [200, "application/json", '["i","1"]', "", state.call];
  if (state.hold) return undefined;
  if (state.redirect !== undefined && path === "/a") return [204, "", "", "", { "X-Templstack-Redirect": state.redirect }];
  return [200, "text/html", state.text ?? path];
};

/**
 * page sets up a driver on /a whose pages render state, binds them as the
 * runtime's boot does (collect, dispose, start, apply), and returns the fake
 * with the navigate and leave events.
 */
const page = async (t, driver, overrides = {}) => {
  const state = { label: "Hello", call: {}, ...overrides };
  const current = { owner: null };
  const bindPage = (body, refresh = false) => {
    if (refresh && state.throwOnBind) throw new Error("binding failed");
    render(body, state);
    const carried = refresh ? carriedValues(current.owner) : null;
    current.owner?.dispose();
    current.owner = start(body, table);
    if (carried !== null) applyCarried(current.owner, carried);
  };
  const options = { answer: answer(state), start: (body, _, refresh) => bindPage(body, refresh), ...(state.patterns === undefined ? {} : { patterns: state.patterns }) };
  const s = driver === "history" ? await setupHistory(t, "/a", options) : await setupApi(t, options);
  bindPage(s.doc.body);
  await settle();
  const events = [];
  s.doc.addEventListener("templstack:navigate", (e) => events.push(e.detail));
  s.doc.addEventListener("templstack:leave", () => events.push("leave"));
  const value = (key) => current.owner.signals.get(key)?.get();
  const entries = () => (driver === "history" ? s.history.entries : s.window.entries).map((e) => e.url.replace(/^https:\/\/site\.test/, ""));
  const refresh = async () => {
    $.refreshPage();
    await settle();
  };
  const paths = () => s.requests.map((r) => new URL(r.url).pathname);
  return { ...s, state, current, value, events, entries, refresh, paths, byId: (id) => s.doc.getElementById(id) };
};

const toB = (s, driver) => (driver === "history" ? s.click("to/b") : s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }));

for (const driver of ["history", "api"]) {
  // Scenarios "Typed text kept" and "Language switched in place".
  test(`${driver}: a refresh keeps the typed text and takes the server's new texts`, async (t) => {
    const s = await page(t, driver);
    const old = s.current.owner;
    s.byId("draft").typeInto("hello", 5);
    Object.assign(s.state, { label: "Olá", text: "/a/pt" });
    await s.refresh();
    assert.notEqual(s.current.owner, old);
    assert.deepEqual([s.value("0"), s.byId("draft").value, s.value("1"), s.byId("label").getAttribute("title")], ["hello", "hello", "Olá", "Olá"]);
    assert.deepEqual([s.doc.documentElement.getAttribute("lang"), s.doc.body.getAttribute("class")], ["/a/pt", "/a/pt"]);
    if (driver === "history") assert.equal(s.doc.title, "Title /a/pt"); // the other fake's pages have no title
  });

  // Scenarios "No guard, no scroll" and "Event after a refresh"; "Page
  // refreshed" of "Navigations without a leave event".
  test(`${driver}: a refresh adds no entry, asks no guard, fires no leave and says refresh`, async (t) => {
    const s = await page(t, driver);
    s.current.owner.signals.get("5").set(true);
    const asked = [];
    s.window.confirm = (message) => asked.push(message);
    const scrolls = s.window.scrolls?.length;
    await s.refresh();
    assert.deepEqual(s.entries(), ["/a"]);
    assert.deepEqual(asked, []);
    assert.equal(s.window.scrolls?.length, scrolls);
    assert.deepEqual(s.events, [{ url: "https://site.test/a", driver, refresh: true }]);
    assert.equal(s.requests.at(-1).init.headers["X-Templstack-Navigate"], "1");
  });

  // Scenario "Focused field": by id only.
  test(`${driver}: focus and selection come back by id, and only by id`, async (t) => {
    const s = await page(t, driver);
    s.byId("draft").typeInto("hello", 5);
    s.byId("draft").focus();
    s.byId("draft").setSelectionRange(1, 3, "forward");
    await s.refresh();
    const draft = s.byId("draft");
    assert.equal(s.doc.activeElement, draft);
    assert.deepEqual([draft.selectionStart, draft.selectionEnd, draft.selectionDirection], [1, 3, "forward"]);
    s.doc.querySelector("input[name=q]").focus();
    await s.refresh();
    assert.notEqual(s.doc.activeElement, s.doc.querySelector("input[name=q]"), "a control without an id is not found again");
  });

  // Scenario "Lazy field": the focused field's waiting write is made before
  // the fetch, and text typed while the fetch runs is carried too.
  test(`${driver}: Lazy writes made before the fetch and while it runs are kept`, async (t) => {
    const s = await page(t, driver, { hold: true });
    s.byId("lazy").focus();
    s.byId("lazy").typeInto("before", 6);
    $.refreshPage();
    await settle();
    assert.equal(s.value("6"), "before", "written before the fetch");
    s.byId("lazy").typeInto("during", 6);
    s.requests.at(-1).respond(200, "text/html", "/a", "", { "X-Templstack-Page": "build1" });
    await settle();
    assert.deepEqual([s.value("6"), s.byId("lazy").value], ["during", "during"]);
  });

  // Scenario "Head changed": the reload asks the leave guard; kept, the
  // refresh ends and the page stays.
  test(`${driver}: a page with another head reloads the document after the leave guard`, async (t) => {
    const s = await page(t, driver, { text: driver === "history" ? "/bare/a" : "/other/a" });
    console.warn = () => {};
    s.current.owner.signals.get("5").set(true);
    const answers = [false, true];
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), answers.shift());
    const started = s.started.length;
    await s.refresh();
    assert.deepEqual([asked, s.window.loads, s.started.length], [["Leave?"], [], started]);
    assert.equal(s.doc.documentElement.getAttribute("data-templstack-pending"), null, "the refresh ended");
    await s.refresh();
    assert.deepEqual([asked, s.window.loads], [["Leave?", "Leave?"], [["reload", "https://site.test/a"]]]);
  });

  // A throw once the new body is in: the old page is gone, so the document
  // reloads without the leave guard's question.
  test(`${driver}: a failure after the swap reloads without asking`, async (t) => {
    const s = await page(t, driver, { throwOnBind: true });
    console.warn = () => {};
    s.current.owner.signals.get("5").set(true);
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), false);
    await s.refresh();
    assert.deepEqual([asked, s.window.loads], [[], [["reload", "https://site.test/a"]]]);
  });

  // Scenario "Redirect answer".
  test(`${driver}: a redirect answer replaces the entry with its destination`, async (t) => {
    const s = await page(t, driver);
    s.state.redirect = "/login";
    s.byId("draft").typeInto("typed", 5);
    await s.refresh();
    assert.deepEqual(s.entries(), ["/login"]);
    assert.equal(s.doc.body.getAttribute("class"), "/login");
    assert.equal(s.value("0"), "", "nothing is carried");
  });

  // Scenario "Prefetched page bypassed": the refresh fetches, and the pages
  // fetched ahead are forgotten.
  test(`${driver}: a refresh fetches the page and forgets the pages fetched ahead`, async (t) => {
    const s = await page(t, driver);
    s.doc.documentElement.setAttribute("data-templstack-preload", "hover");
    await hover(s.doc, driver === "history" ? "to/b" : "toB");
    const count = (path) => s.paths().filter((p) => p === path).length;
    assert.equal(count("/b"), 1);
    await s.refresh();
    assert.equal(count("/a"), 1);
    assert.equal(s.requests.at(-1).init.headers["X-Templstack-Prefetch"], undefined);
    await toB(s, driver);
    await settle();
    assert.deepEqual([count("/b"), s.doc.body.getAttribute("class")], [2, "/b"]);
  });

  // Scenario "Two refreshes": the later one wins; a navigation under way is
  // not refreshed.
  test(`${driver}: of two refreshes the later wins; during a navigation none starts`, async (t) => {
    const s = await page(t, driver, { hold: true });
    const started = s.started.length;
    $.refreshPage();
    await settle();
    $.refreshPage();
    await settle();
    assert.deepEqual(s.requests.map((r) => r.aborted), [true, false]);
    s.requests[1].respond(200, "text/html", "/a", "", { "X-Templstack-Page": "build1" });
    await settle();
    assert.equal(s.started.length, started + 1);
    toB(s, driver);
    await settle();
    $.refreshPage();
    await settle();
    assert.deepEqual(s.paths(), ["/a", "/a", "/b"]);
  });

  // Scenario "Procedure answer" of "Procedures refresh the page": the page
  // is fetched in place of the shards the answer names.
  test(`${driver}: a procedure's answer refreshes the page instead of its shards`, async (t) => {
    const s = await page(t, driver, { call: { "X-Templstack-Refresh-Page": "1", "X-Templstack-Refresh": "list" } });
    s.byId("save").dispatch("click");
    await settle();
    assert.deepEqual(s.paths(), ["/_templstack/call/save", "/a"]);
    assert.ok(!s.paths().includes("/_templstack/shard/list"));
  });

  // Before navigation in place runs (no page list), a refresh reloads.
  test(`${driver}: without a page list a refresh reloads the document`, async (t) => {
    const s = await page(t, driver, { patterns: null });
    await s.refresh();
    assert.deepEqual(s.window.loads, [["reload", "https://site.test/a"]]);
  });

  // The brake: a page that refreshes itself again and again is slowed to
  // one refresh a second after five in a row, said once.
  test(`${driver}: refreshes in a row are slowed to one a second`, async (t) => {
    const s = await page(t, driver);
    const reported = [];
    const error = console.error;
    console.error = (...args) => (String(args[0]).includes("refresh") ? reported.push(args[0]) : error(...args));
    t.after(() => (console.error = error));
    t.mock.timers.enable({ apis: ["setTimeout", "Date"], now: 10_000 });
    for (let i = 0; i < 7; i++) await s.refresh();
    const count = () => s.paths().filter((p) => p === "/a").length;
    assert.deepEqual([count(), reported], [5, ["templstack: more than five page refreshes in a row; slowed to one per second"]]);
    t.mock.timers.tick(999);
    await settle();
    assert.equal(count(), 5);
    t.mock.timers.tick(1);
    await settle();
    assert.equal(count(), 6, "the waiting refreshes make one");
    await s.refresh();
    assert.equal(count(), 6);
    t.mock.timers.tick(1000);
    await settle();
    assert.equal(count(), 7);
    t.mock.timers.tick(5000);
    await s.refresh();
    assert.deepEqual([count(), reported.length], [8, 1], "after a pause the count starts again");
  });
}

// The refresh is async; its failure is reported, never left unhandled.
test("a failing refresh is reported, not an unhandled rejection", async (t) => {
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  const errors = [];
  const error = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => {
    process.off("unhandledRejection", onUnhandled);
    console.error = error;
    $.navigateWith(null);
  });
  $.navigateWith({ go: async () => {}, back: () => {}, refresh: () => Promise.reject(new Error("broken")) });
  $.refreshPage();
  await settle();
  assert.deepEqual([unhandled, errors.length], [[], 1]);
  assert.match(String(errors[0][0]), /templstack/);
});
