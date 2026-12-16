// Controls written by f.Field (form.js bindField): aria-invalid and
// aria-describedby follow the form's errors in place; the controls of
// sensitive fields (ui.Sensitive) are emptied after an answer that keeps
// the controls. The server's side is rx/ref/formfield_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start, captureErrors } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";

const json = { "Content-Type": "application/json" };

// page builds a sign-in form whose Email and Password inputs carry the
// field marker, the form's marker formMarker, and starts it with fetch,
// which answers each request with answer().
const page = (t, { formMarker = '["signin"]', answer, attrs = {} } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const field = (path) => h("input", { name: path, value: "typed", "data-ts-field": JSON.stringify([["signin", {}], path, `ts:signin:${path}`]), ...attrs[path] });
  const email = field("Email");
  const password = field("Password");
  const remember = h("input", { name: "Remember", type: "checkbox", checked: "" });
  const form = h("form", { method: "post", action: "/?_form=signin", "data-ts-form": formMarker }, email, password, remember);
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  withWindow(doc, "http://localhost/");
  const fetch = () => Promise.resolve(response(...answer()));
  const { signals } = start(doc, {}, { fetch });
  const submit = async () => {
    form.dispatchEvent(new SubmitEvent(null));
    await settle();
    await settle();
  };
  return { form, email, password, remember, submit, signals };
};

const aria = (el) => [el.getAttribute("aria-invalid"), el.getAttribute("aria-describedby")];

// Requirement "Field attributes follow errors in place".
test("aria-invalid and aria-describedby follow the errors in place", async (t) => {
  let errors = { Email: "is taken" };
  let answer = () => [422, json, JSON.stringify({ errors })];
  const p = page(t, { answer: () => answer() });
  assert.deepEqual(aria(p.email), [null, null]);
  await p.submit();
  assert.deepEqual(aria(p.email), ["true", "ts:signin:Email"]);
  assert.deepEqual(aria(p.password), [null, null]);
  errors = { Password: "is wrong" };
  await p.submit();
  assert.deepEqual(aria(p.email), [null, null]);
  assert.deepEqual(aria(p.password), ["true", "ts:signin:Password"]);
  // A stay clears the errors, and the two attributes.
  answer = () => [204, { "X-Templstack-Stay": "keep" }];
  await p.submit();
  assert.deepEqual(aria(p.password), [null, null]);
});

test("the attributes the server rendered stay until the errors change", async (t) => {
  const p = page(t, {
    attrs: { Email: { "aria-invalid": "true", "aria-describedby": "ts:signin:Email" } },
    answer: () => [422, json, JSON.stringify({ errors: { Password: "x" } })],
  });
  assert.deepEqual(aria(p.email), ["true", "ts:signin:Email"]);
  await p.submit();
  assert.deepEqual(aria(p.email), [null, null]);
});

test("a malformed field marker is skipped", (t) => {
  const errors = captureErrors(t);
  for (const marker of ['[["signin",{}],"Email"]', '[["signin",{}],"","x"]', '[["signin",{}],"email","x"]', '[["signin",{}],"Email",""]', '[["signin"],"Email","x"]', "{"]) {
    const el = h("input", { name: "Email", "data-ts-field": marker });
    start(makeDocument(h("html", {}, h("body", {}, el))), {});
  }
  assert.equal(errors.length, 6);
  assert.ok(errors.every(([text]) => text === "templstack: binding data-ts-field skipped"));
});

// Requirement "Sensitive fields are never given back".
test("a sensitive control is emptied after a 422 in place; the others keep what was typed", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password","Remember"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.remember.checked, false);
  assert.equal(p.email.value, "typed");
});

test("a sensitive control is emptied after a stay that keeps the values", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password"]]', answer: () => [204, { "X-Templstack-Stay": "keep" }] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.email.value, "typed");
});

test("a form marker with sensitive fields is checked", (t) => {
  const errors = captureErrors(t);
  for (const marker of ['["signin",0,"",[],[]]', '["signin",0,"",[],["Password","Password"]]', '["signin",0,"",[],[""]]', '["signin",5,"",["Doc"],["Password"]]', '["signin",0,"",null,["Password"]]']) {
    const form = h("form", { method: "post", "data-ts-form": marker });
    start(makeDocument(h("html", {}, h("body", {}, form))), {});
  }
  assert.equal(errors.length, 5);
  assert.ok(errors.every(([text]) => text === "templstack: binding data-ts-form skipped"));
});

// A sensitive control bound to a signal: emptying it sends input and
// change, as an edit would, so the signal follows with every binding
// option, and the answer's errors, shown after, stay.
test("a bound sensitive control's signal is emptied too", async (t) => {
  for (const options of ["", " lazy", " debounce:300"]) {
    const p = page(t, {
      formMarker: '["signin",0,"",[],["Password"]]',
      attrs: { Password: { "data-ts-model": `${JSON.stringify([[0, "t", "typed"]])}${options}` } },
      answer: () => [422, json, JSON.stringify({ errors: { Password: "is wrong" } })],
    });
    p.password.typeInto("hunter2", 7);
    p.password.dispatch("change");
    assert.equal(p.signals.get("0").get(), "hunter2", options);
    await p.submit();
    assert.equal(p.password.value, "", options);
    assert.equal(p.signals.get("0").get(), "", options);
    assert.deepEqual(aria(p.password), ["true", "ts:signin:Password"], options);
  }
});

// A sensitive control that is empty already gets no input or change: an
// application's handler does not run for nothing.
test("an empty sensitive control is left alone", async (t) => {
  const p = page(t, {
    formMarker: '["signin",0,"",[],["Password","Remember"]]',
    attrs: { Password: { value: "" } },
    answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })],
  });
  p.remember.checked = false;
  const seen = [];
  for (const el of [p.password, p.remember]) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(type));
  await p.submit();
  assert.deepEqual(seen, []);
});
