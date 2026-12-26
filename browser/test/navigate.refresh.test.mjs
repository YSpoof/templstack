// A refresh of the page in place under both drivers (add-refresh-page):
// ui.RefreshPage() and the X-Templstack-Refresh-Page answer of a procedure
// fetch the page on screen again and swap it, keeping what the visitor
// entered into bound controls with an id and the focus by id, without a
// history entry, a scroll, the leave guard or the leave event. What is
// carried, control by control, is carry.test.mjs's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { leaveByPress } from "./fakePress.mjs";
import { setImmediate } from "node:timers/promises";
import * as $ from "../expr.js";
import { applyCarried, carriedValues } from "../carry.js";
import { bound, h, on } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { hover, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";
import { scrolling } from "./fakeDomExtra.mjs"; // also a control's form
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";

// The fake pages announce no token of their own: the runtime says so.
const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

const read = [(s) => s.get(), "s"];
// afterSave runs where a handler's code after the call would: the third
// handler is save.Call(); dialog.Close().
const hooks = { afterSave: () => {} };
const table = { a: [read, [(save) => async () => { await save.call(); }, "p"], [(save) => async () => { await save.call(); hooks.afterSave(); }, "p"]] };
const model = (payload, attributes = {}, tag = "input") => h(tag, { ...attributes, "data-ts-model": payload });

/**
 * render adds to body what the server renders from state: a draft bound to
 * the signal 0, a label bound to 1, a field bound to 4 named q without an
 * id, a Lazy field bound to 6, a leave guard on 5, a button that calls
 * the procedure save, and a dialog with a field bound to 7, a button
 * that saves and closes, and a form submitted in place.
 */
const render = (body, state) => {
  const add = (el) => body.appendChild(el);
  add(model(JSON.stringify([[0, "t", ""]]), { id: "draft" }, "textarea"));
  add(h("p", { id: "label", title: state.label, ...bound("title", "a.0", [[1, "t", state.label]]) }));
  add(h("form", {}, model(JSON.stringify([[4, "t", ""]]), { name: "q" })));
  add(model(`${JSON.stringify([[6, "t", ""]])} lazy`, { id: "lazy" }));
  add(h("form", { "data-ts-a.0": `g leave ${JSON.stringify([[5, "b", false], "Leave?"])}` }));
  add(h("button", { id: "save", ...on("click", "a.1", ["save"]) }));
  add(h("dialog", { id: "dialog" }, model(JSON.stringify([[7, "t", ""]]), { id: "inside" }), h("button", { id: "saveClose", ...on("click", "a.2", ["save"]) }), h("form", { id: "note", method: "post", "data-ts-form": '["note"]' })));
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
    if (refresh && state.scrollTo !== undefined) body.ownerDocument.documentElement.scrollTop = state.scrollTo;
    if (refresh) state.swapped?.();
    render(body, state);
    // A write before the binding, as carriedValues makes a Lazy field's:
    // an update is queued before the new page's mount handlers.
    if (refresh && state.mount) current.owner.signals.get("0").set("early");
    const carried = refresh ? carriedValues(current.owner) : null;
    current.owner?.dispose();
    current.owner = start(body, table, state.fetch === undefined ? {} : { fetch: state.fetch });
    if (carried !== null) applyCarried(current.owner, carried);
    // As an on.Mount handler would, in a microtask after the binding.
    if (refresh && state.mount) queueMicrotask(() => state.mount(body));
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
    assert.deepEqual(s.events, [{ url: "https://site.test/a", driver, swap: "body", render: "server", status: 200, refresh: true }]);
    assert.equal(s.requests.at(-1).init.headers["X-Templstack-Navigate"], "1");
    assert.equal(s.requests.at(-1).init.headers.Accept, "text/html");
  });

  // Scenario "Scroll moved by the swap": a scroll the swap or the binding
  // moved (Chrome's scroll anchoring) is put back before the event.
  test(`${driver}: a scroll the swap moved is put back before templstack:navigate`, async (t) => {
    const s = await page(t, driver, { scrollTo: 2759 });
    const root = s.doc.documentElement;
    root.scrollTo(4, 150);
    const seen = [];
    s.doc.addEventListener("templstack:navigate", () => seen.push([root.scrollLeft, root.scrollTop]));
    await s.refresh();
    assert.deepEqual(seen, [[4, 150]]);
  });

  // An engine that refuses scrollTo's options object: the scroll still
  // comes back, with two numbers, and the refresh announces.
  test(`${driver}: a refused scroll option falls back and the refresh still announces`, async (t) => {
    const s = await page(t, driver, { scrollTo: 2759 });
    const root = s.doc.documentElement;
    root.scrollTo(4, 150);
    t.after(() => Object.assign(scrolling, { calls: [], refuseOptions: false }));
    Object.assign(scrolling, { calls: [], refuseOptions: true });
    const seen = [];
    s.doc.addEventListener("templstack:navigate", () => seen.push([root.scrollLeft, root.scrollTop]));
    await s.refresh();
    assert.deepEqual(seen, [[4, 150]]);
    assert.deepEqual(scrolling.calls, [[{ left: 4, top: 150, behavior: "instant" }], [4, 150]]);
  });

  // refresh-keeps-open-dialogs: the modal dialog opens again, modal, with
  // the typed text and the focus in its field.
  test(`${driver}: an open modal dialog stays open with its field's text and focus`, async (t) => {
    const s = await page(t, driver);
    s.byId("dialog").showModal();
    s.byId("inside").typeInto("note", 4);
    s.byId("inside").focus();
    const seen = [];
    s.doc.addEventListener("templstack:navigate", () => seen.push([s.byId("dialog").matches(":modal"), s.doc.activeElement === s.byId("inside")]));
    await s.refresh();
    assert.deepEqual(seen, [[true, true]]);
    assert.equal(s.byId("inside").value, "note");
  });

  // Only a refresh: a navigation in place opens no dialog of the page left.
  test(`${driver}: a navigation does not open the dialog the page left had open`, async (t) => {
    const s = await page(t, driver);
    s.byId("dialog").showModal();
    await toB(s, driver);
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.byId("dialog").hasAttribute("open")], ["/b", false]);
  });

  // A dialog the new page's mount handler opens is not opened again: the
  // second showModal would throw.
  test(`${driver}: a dialog the new page's mount handler opened is left alone`, async (t) => {
    const thrown = [];
    const mount = (body) => {
      try {
        body.querySelector("dialog").show();
      } catch (error) {
        thrown.push(error);
      }
    };
    const s = await page(t, driver, { mount });
    s.byId("dialog").showModal();
    await s.refresh();
    assert.deepEqual([thrown, s.byId("dialog").hasAttribute("open"), s.byId("dialog").matches(":modal")], [[], true, false]);
  });

  // "Save and close": the code after the call runs when its answer is
  // handled, before the refresh's fetch is answered; the dialog is closed
  // at the swap and stays closed.
  test(`${driver}: a handler that saves and closes leaves the dialog closed`, async (t) => {
    const s = await page(t, driver, { call: { "X-Templstack-Refresh-Page": "1" }, hold: true });
    const order = [];
    hooks.afterSave = () => {
      s.byId("dialog").close();
      order.push("closed");
    };
    t.after(() => (hooks.afterSave = () => {}));
    s.state.swapped = () => order.push("swapped");
    s.byId("dialog").showModal();
    s.byId("saveClose").dispatch("click");
    await settle();
    assert.deepEqual([s.paths(), order], [["/_templstack/call/save", "/a"], ["closed"]]);
    s.requests.at(-1).respond(200, "text/html", "/a", "", { "X-Templstack-Page": "build1" });
    await settle();
    assert.deepEqual([order, s.byId("dialog").hasAttribute("open")], [["closed", "swapped"], false]);
  });

  // A form in a modal dialog whose function stays and refreshes the page:
  // the dialog opens again, unless a handler of the answer's event closes
  // it. The answer is handled, its events dispatched, before the page's
  // fetch is answered.
  for (const closing of [false, true]) {
    test(`${driver}: a form in a dialog that stays and refreshes ${closing ? "is closed by its event's handler" : "opens again"}`, async (t) => {
      const formData = globalThis.FormData;
      globalThis.FormData = FakeFormData;
      t.after(() => (globalThis.FormData = formData));
      const stay = { "X-Templstack-Stay": "1", "X-Templstack-Refresh-Page": "1", "X-Templstack-Emit": '[["note:saved",""]]' };
      const fetch = (url, init) => (new URL(url).searchParams.has("_form") ? Promise.resolve(response(204, stay)) : globalThis.fetch(url, init));
      const s = await page(t, driver, { fetch, hold: true });
      // The window's events, reached through a prototype as the runtime
      // reaches the DOM; an on.Event handler is such a listener.
      Object.setPrototypeOf(s.window, { dispatchEvent: (event) => s.window.fire(event.type, event) });
      const order = [];
      s.state.swapped = () => order.push("swapped");
      s.window.addEventListener("note:saved", () => {
        order.push("saved");
        if (closing) s.byId("dialog").close();
      });
      s.byId("dialog").showModal();
      s.byId("note").dispatchEvent(new SubmitEvent());
      await settle();
      assert.deepEqual([s.paths().at(-1), order], ["/a", ["saved"]]);
      s.requests.at(-1).respond(200, "text/html", "/a", "", { "X-Templstack-Page": "build1" });
      await settle();
      assert.deepEqual([order, s.byId("dialog").hasAttribute("open")], [["saved", "swapped"], !closing]);
    });
  }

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

  test(`${driver}: a Lazy write that waits for a press is made before the fetch`, async (t) => {
    const s = await page(t, driver, { hold: true });
    leaveByPress(s.doc, s.byId("lazy"), "before", s.doc.querySelector("h1") ?? s.doc.body);
    assert.equal(s.value("6"), "", "the write waits");
    $.refreshPage();
    await settle();
    assert.equal(s.value("6"), "before");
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
