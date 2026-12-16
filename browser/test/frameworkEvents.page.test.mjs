// Flash and failure handlers (add-framework-event-handlers) on a whole page:
// a form's stay, 422 and failure, Reset in a handler, a procedure's
// redirect, and navigation in place with a layout's and kept elements.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import "./fakeDomExtra.mjs"; // a control's form, scroll offsets
import { announceFlash } from "../appEvents.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { bindTrigger } from "../triggers.js";
import { captureErrors, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import { page as historyPage, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";
import { flush, trigger } from "./frameworkEventsFake.mjs";
import { resourceCache } from "../resource.js";

// formPage binds form "add" with a flash and a failure handler, which
// record what they got and the form's state then; the flash handler resets
// the form (Scenario "Reset in a flash handler").
const formPage = (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => (globalThis.FormData = original));
  $.navigateWith({ go: () => Promise.resolve(true), back: () => {} });
  t.after(() => $.navigateWith(null));
  captureErrors(t);
  const el = h("form", { method: "post", "data-ts-form": '["add"]' }, h("input", { name: "Name", value: "" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/items");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const add = form(["add", { Name: "is taken" }], ctx);
  bindForm(el, '["add"]', ctx);
  const seen = [];
  const state = () => ({ Name: add.error("Name"), failed: add.failed(), pending: add.pending() });
  bindTrigger(el, "flash", "x.0", (f) => { seen.push(["flash", f, state()]); add.reset(); }, owner);
  bindTrigger(el, "failure", "x.1", (f) => seen.push(["failure", f, state()]), owner);
  const submit = async (...answer) => {
    el.dispatchEvent(new SubmitEvent());
    await settle();
    requests.at(-1).respond(...answer);
    await flush();
  };
  return { seen, state, submit };
};

// Scenario "Flash on a stay" (runtime side; end to end in examples/toasts).
test("a form's stay runs the flash handler, which may reset the form", async (t) => {
  const p = formPage(t);
  await p.submit(204, { "X-Templstack-Stay": "1", "X-Templstack-Flash": "success%3AAdded" });
  assert.deepEqual(p.seen, [["flash", { Kind: "success", Text: "Added" }, { Name: "", failed: "", pending: false }]]);
});

// Scenarios "Form with field errors" and "Reset in a flash handler": a 422
// runs no failure handler; its flash runs the flash handler, whose Reset
// clears the errors.
test("a 422 runs no failure handler; the flash handler's Reset clears its errors", async (t) => {
  const p = formPage(t);
  await p.submit(422, { "Content-Type": "application/json", "X-Templstack-Flash": "error%3ANot+saved" }, '{"errors":{"Name":"is taken"}}');
  assert.deepEqual(p.seen, [["flash", { Kind: "error", Text: "Not saved" }, { Name: "is taken", failed: "", pending: false }]]);
  assert.deepEqual(p.state(), { Name: "", failed: "", pending: false });
});

test("a failed submission runs the failure handler with Kind form", async (t) => {
  const p = formPage(t);
  await p.submit(500, {}, "boom");
  assert.deepEqual(p.seen, [["failure", { Kind: "form", Name: "add", Status: 500n, Reason: "status 500" }, { Name: "is taken", failed: "status 500", pending: false }]]);
});

// Scenario "Flash after a redirect": a procedure's redirect carries no
// flash to the handlers; the destination renders it.
test("a procedure's redirect runs no flash handler", async (t) => {
  captureErrors(t);
  const gone = [];
  $.navigateWith({ go: (to) => (gone.push(to), Promise.resolve(true)), back: () => {} });
  t.after(() => $.navigateWith(null));
  const seen = [];
  const table = { c: [[(p) => async () => { await p.call(); }, "p"], [() => (f) => { seen.push(f); }, ""]] };
  const { fetch, requests } = fakeFetch(null);
  const button = h("button", on("click", "c.0", ["posts.save"]));
  const doc = makeDocument(button, h("ol", trigger("flash", "c.1")));
  withWindow(doc);
  start(doc, table, { fetch });
  button.dispatch("click");
  await flush();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/done", "X-Templstack-Flash": "success%3ASaved" });
  await flush();
  assert.deepEqual(gone, ["/done"]);
  assert.deepEqual(seen, []);
});

// Navigation in place: every page holds a layout's flash handler (#layout),
// an element kept by its class with one (#bar), and a whole kept element
// with one inside (#panel). Each records the page it was bound on.
let runs = [];
const navTable = { a: [[(page) => (f) => { runs.push(page); }, "t"]] };
const handlers = (doc, path) => {
  const on = (id, extra) => h("div", { id, ...extra, "data-ts-a.0": `t flash ${JSON.stringify([`${path}#${id}`])}` });
  doc.body.appendChild(on("layout"));
  doc.body.appendChild(on("bar", { "data-templstack-keep": "class" }));
  doc.body.appendChild(h("aside", { id: "panel", "data-templstack-keep": "" }, on("inside")));
  return doc;
};

// Scenarios "Handler in a layout", "Element kept by its attributes" and
// "Whole kept element", under both drivers.
const drivers = {
  history: { setup: (t, bind) => setupHistory(t, "/a", { start: bind }), page: historyPage },
  api: { setup: (t, bind) => setupApi(t, { start: bind }), page: apiPage },
};
for (const [name, driver] of Object.entries(drivers)) {
  test(`${name}: after a navigation in place each handler runs once, the shown page's; none inside a whole kept element`, async (t) => {
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args.join(" "));
    t.after(() => (console.error = original));
    // As the runtime's boot does: the old page is released, then the new
    // one bound.
    let page = null;
    const bind = (body) => {
      page.dispose();
      page = start(body, navTable, { dev: true });
    };
    const s = await driver.setup(t, bind);
    handlers(s.doc, "/a");
    page = start(s.doc.body, navTable, { dev: true });
    globalThis.DOMParser = class {
      parseFromString(text) {
        const doc = withToken(handlers(driver.page(text), text));
        doc.querySelector("script").setAttribute("data-templstack-token", testToken);
        return doc;
      }
    };
    runs = [];
    announceFlash(s.doc, { kind: "info", text: "first" });
    assert.deepEqual(runs, ["/a#layout", "/a#bar"]);
    await $.follow("/b", { replace: false });
    await flush();
    assert.equal(s.path(), "/b");
    runs = [];
    announceFlash(s.doc, { kind: "info", text: "second" });
    assert.deepEqual(runs.sort(), ["/b#bar", "/b#layout"]);
    assert.equal(errors.filter((e) => /data-templstack-keep are not bound/.test(e)).length, 1);
  });
}
