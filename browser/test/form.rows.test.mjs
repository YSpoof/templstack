// Rows of a form (add-form-rows): a row's field takes its error, focus and
// the clearing on edit by its full name, Items.1.Quantity, as any field; a
// button that posts the document itself is left to the browser; an "again"
// answer without errors clears the errors and keeps the controls. The key
// grammar and the answers are browser/testdata/forms.json, read by
// form.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { EditEvent, FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form
import { resourceCache } from "../resource.js";

const json = { "Content-Type": "application/json" };

// page binds form "order" with two rows of a key, a description and a
// quantity, and an "Add a row" button, with the rendered errors.
const page = (t, errors = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  $.navigateWith({ go: () => Promise.resolve(true), back: () => {} });
  t.after(() => $.navigateWith(null));
  const inputs = {};
  for (const i of [0, 1]) {
    for (const [field, value] of [["Key", `${i + 1}`], ["Description", ""], ["Quantity", "1"]]) {
      inputs[`Items.${i}.${field}`] = h("input", { name: `Items.${i}.${field}`, value });
    }
  }
  const add = h("button", { name: "Add", value: "true", formnovalidate: "" });
  const el = h("form", { method: "post", "data-ts-form": '["order"]' }, ...Object.values(inputs), add);
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/orders");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ url, init, respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const order = form(["order", errors], ctx);
  bindForm(el, '["order"]', ctx);
  const submit = async (submitter = null) => {
    const event = new SubmitEvent(submitter);
    el.dispatchEvent(event);
    await settle();
    return event;
  };
  const answer = async (...args) => {
    requests.at(-1).respond(...args);
    await settle();
  };
  const edit = (type, input) => el.dispatchEvent(new EditEvent(type, input));
  return { add, doc, el, edit, inputs, order, requests, submit, answer };
};

// Scenarios "Error of a row with the runtime" (runtime side) and "Focus on
// the row's field".
test("a row's error is shown and focus moves to the control of its name", async (t) => {
  const p = page(t);
  p.inputs["Items.0.Description"].focus();
  await p.submit();
  await p.answer(422, json, '{"errors":{"Items.1.Quantity":"must be positive","Items.1.Description":"is required"}}');
  assert.equal(p.order.error("Items.1.Quantity"), "must be positive");
  assert.equal(p.order.error("Items.0.Quantity"), "");
  assert.equal(p.doc.activeElement, p.inputs["Items.1.Description"], "the first control in error, in document order");
  assert.equal(p.order.failed(), "");
});

// Requirement "An error goes away when its field is edited", for a row.
test("an edit of a row's field clears the error of that name only", async (t) => {
  const p = page(t, { "Items.1.Quantity": "must be positive", "Items.0.Quantity": "must be positive", "": "check the rows" });
  p.edit("input", p.inputs["Items.1.Quantity"]);
  assert.equal(p.order.error("Items.1.Quantity"), "");
  assert.equal(p.order.error("Items.0.Quantity"), "must be positive");
  assert.equal(p.order.error(""), "check the rows");
});

// Scenario "Button left to the browser".
test("a row button with formmethod=post is left to the browser", async (t) => {
  const p = page(t);
  p.add.setAttribute("formmethod", "post");
  const event = await p.submit(p.add);
  assert.equal(event.defaultPrevented, false);
  assert.equal(p.requests.length, 0);
});

// Scenario "Again with the runtime": a 422 without errors clears the
// errors, and the controls keep their values (no reset).
test("an answer shown again without errors clears the errors and keeps the controls", async (t) => {
  const p = page(t, { "Items.0.Quantity": "must be positive" });
  p.inputs["Items.0.Description"].value = "Pump";
  await p.submit(p.add);
  assert.equal(p.requests[0].init.body, "Items.0.Key=1&Items.0.Description=Pump&Items.0.Quantity=1&Items.1.Key=2&Items.1.Description=&Items.1.Quantity=1&Add=true");
  await p.answer(422, json, '{"errors":{}}');
  assert.equal(p.order.error("Items.0.Quantity"), "");
  assert.equal(p.order.failed(), "");
  assert.equal(p.order.pending(), false);
  assert.equal(p.inputs["Items.0.Description"].value, "Pump");
  assert.equal(p.el.resets ?? 0, 0);
});
