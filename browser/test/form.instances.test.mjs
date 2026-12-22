// Form instances (add-form-instances): one form placed several times on a
// page, each with its own key (ui.Form.At), keeps its state per instance:
// the request carries _key, a pending submission blocks only its own
// instance, errors land on the submitting instance, and the form itself
// (no key) is as before.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { parseTable } from "../signalTable.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { EditEvent, FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form
import { resourceCache } from "../resource.js";

// The markers of the form itself and of its instances 1 and 2.
const markers = { "": '["rename"]', 1: '["rename",0,"1"]', 2: '["rename",0,"2"]' };

// page binds the three forms of "rename" on a page whose URL is url, with
// the rendered errors of each, and a fetch that waits for each answer.
const page = (t, { url = "http://localhost/list?x=1", errors = {} } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  $.navigateWith({ go: () => Promise.resolve(true), back: () => {} });
  t.after(() => $.navigateWith(null));
  const els = {};
  const inputs = {};
  for (const key of Object.keys(markers)) {
    inputs[key] = h("input", { name: "Title", value: `t${key}` });
    els[key] = h("form", { method: "post", "data-ts-form": markers[key] }, inputs[key]);
  }
  const doc = makeDocument(h("html", {}, h("body", {}, ...Object.values(els))));
  const view = withWindow(doc, url);
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ url, init, respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose()); // the page released: a submission left waiting ends with it
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const forms = {};
  for (const key of Object.keys(markers)) {
    const shown = errors[key] ?? {};
    forms[key] = form(key === "" ? ["rename", shown] : ["rename", key, shown], ctx);
    bindForm(els[key], markers[key], ctx);
  }
  const submit = async (key) => {
    const event = new SubmitEvent();
    els[key].dispatchEvent(event);
    await settle();
    return event;
  };
  const state = (key) => ({ error: forms[key].error("Title"), pending: forms[key].pending() });
  const states = () => Object.fromEntries(Object.keys(markers).map((key) => [key, state(key)]));
  return { ctx, els, forms, inputs, requests, submit, state, states };
};

const idle = { error: "", pending: false };

test("an instance posts with its key, the form itself without one", async (t) => {
  const p = page(t, { url: "http://localhost/list?x=1&_form=rename&_key=old#top" });
  await p.submit("2");
  await p.submit("");
  assert.deepEqual(
    p.requests.map((r) => r.url),
    ["http://localhost/list?x=1&_form=rename&_key=2", "http://localhost/list?x=1&_form=rename"],
  );
  assert.equal(p.requests[0].init.body, "Title=t2");
});

// Scenario "Two rows at once".
test("a pending instance blocks only itself", async (t) => {
  const p = page(t);
  await p.submit("1");
  assert.deepEqual(p.states(), { "": idle, 1: { error: "", pending: true }, 2: idle });
  const again = await p.submit("1");
  assert.equal(again.defaultPrevented, true);
  assert.equal(p.requests.length, 1, "a second submit of the pending instance is ignored");
  await p.submit("2");
  await p.submit("");
  assert.equal(p.requests.length, 3, "the other instances submit meanwhile");
  assert.deepEqual(p.states(), { "": { error: "", pending: true }, 1: { error: "", pending: true }, 2: { error: "", pending: true } });
  p.requests[0].respond(204, { "X-Templstack-Stay": "1" });
  await settle();
  assert.deepEqual(p.states(), { "": { error: "", pending: true }, 1: idle, 2: { error: "", pending: true } });
});

// Scenario "Errors on the submitting instance"; an edit clears the error
// of its own instance only, and reset() too.
test("errors land on the submitting instance", async (t) => {
  const p = page(t, { errors: { 1: { Title: "was rendered" } } });
  assert.equal(p.state("1").error, "was rendered");
  await p.submit("2");
  p.requests[0].respond(422, { "Content-Type": "application/json" }, '{"errors":{"Title":"is required"}}');
  await settle();
  await settle();
  assert.deepEqual(p.states(), { "": idle, 1: { error: "was rendered", pending: false }, 2: { error: "is required", pending: false } });
  p.els["2"].dispatchEvent(new EditEvent("input", p.inputs["2"]));
  assert.deepEqual(p.states(), { "": idle, 1: { error: "was rendered", pending: false }, 2: idle });
  p.forms["1"].reset();
  assert.deepEqual(p.states(), { "": idle, 1: idle, 2: idle });
});

// Requirement "Form state per page": captures of one instance share its
// state; the signal table's reference [NAME, KEY] finds the instance's
// entry, and the name the form's own.
test("an instance's captures share its state, through the table too", (t) => {
  const p = page(t);
  const signalTable = { ...parseTable('{"f":[["rename",{"Title":"own"}],["rename","2",{"Title":"x"}]]}'), problem: null };
  const ctx = { ...p.ctx, signalTable };
  assert.equal(p.ctx.forms.size, 3);
  // The state exists already: a later capture's errors do not change it.
  assert.equal(form(["rename", "2"], ctx).error("Title"), "");
  const fresh = { ...ctx, forms: new Map() };
  assert.equal(form(["rename", "2"], fresh).error("Title"), "x");
  assert.equal(form("rename", fresh).error("Title"), "own");
  assert.equal(fresh.forms.size, 2);
});

test("a capture that is no form, or a reference the table lacks, throws", (t) => {
  const p = page(t);
  const ctx = { ...p.ctx, forms: new Map(), signalTable: { ...parseTable('{"f":[["rename","2",{}]]}'), problem: null } };
  for (const capture of [["rename", 2, {}], ["rename", "", {}], ["rename", "2", "x"], ["", {}], ["rename", "1", {}, 1], ["rename", "1"]]) {
    assert.throws(() => form(capture, ctx), Error, JSON.stringify(capture));
  }
});

test("a marker that is no form instance binds nothing", (t) => {
  const p = page(t);
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args[0]);
  t.after(() => (console.error = original));
  for (const marker of ['["rename",0]', '["rename",0,""]', '["rename",0,7]', '["rename",-1,"1"]', '["rename",1.5,"1"]', '["rename",0,"1",2]']) {
    bindForm(h("form", { method: "post" }), marker, p.ctx);
  }
  assert.equal(errors.length, 6);
});
