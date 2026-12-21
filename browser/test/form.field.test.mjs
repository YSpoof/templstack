// Controls written by f.Field (form.js bindField): aria-invalid and
// aria-describedby follow the form's errors in place; the controls of
// sensitive fields (ui.Sensitive) are emptied after an answer that keeps
// the controls. The server's side is rx/ref/formfield_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start, captureErrors } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";


// page builds a sign-in form whose Email and Password inputs carry the
// field marker, the form's marker formMarker, and starts it with fetch,
// which answers each request with answer(), or with what the promise it
// returns resolves to; a path of hints gets them as its marker's 4th member.
const page = (t, { formMarker = '["signin"]', answer, attrs = {}, hints = {} } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const marker = (path) => [["signin", {}], path, `ts:signin:${path}`, ...(path in hints ? [hints[path]] : [])];
  const field = (path) => h("input", { name: path, value: "typed", "data-ts-field": JSON.stringify(marker(path)), ...attrs[path] });
  const email = field("Email");
  const password = field("Password");
  const remember = h("input", { name: "Remember", type: "checkbox", checked: "" });
  const form = h("form", { method: "post", action: "/?_form=signin", "data-ts-form": formMarker }, email, password, remember);
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  withWindow(doc, "http://localhost/");
  const fetch = () => Promise.resolve(answer()).then((parts) => response(...parts));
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

// Requirement "A field's hints stay described" (ui.DescribedBy).
test("a field's hints stay in aria-describedby, the error's id after them while it shows", async (t) => {
  let errors = { Email: "is taken" };
  let answer = () => [422, json, JSON.stringify({ errors })];
  const p = page(t, { answer: () => answer(), hints: { Email: "emailHint more" }, attrs: { Email: { "aria-describedby": "emailHint more" } } });
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
  await p.submit();
  assert.deepEqual(aria(p.email), ["true", "emailHint more ts:signin:Email"]);
  assert.deepEqual(aria(p.password), [null, null]);
  errors = { Password: "is wrong" };
  await p.submit();
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
  answer = () => [204, { "X-Templstack-Stay": "keep" }];
  await p.submit();
  assert.deepEqual(aria(p.email), [null, "emailHint more"]);
});

test("a malformed field marker is skipped", (t) => {
  const errors = captureErrors(t);
  const markers = ['[["signin",{}],"Email"]', '[["signin",{}],"","x"]', '[["signin",{}],"email","x"]', '[["signin",{}],"Email",""]', '[["signin"],"Email","x"]', "{"];
  // Hints: a text of ids, each without whitespace, between single spaces.
  markers.push('[["signin",{}],"Email","x",""]', '[["signin",{}],"Email","x","a  b"]', '[["signin",{}],"Email","x"," a"]', '[["signin",{}],"Email","x","a\\tb"]', '[["signin",{}],"Email","x",["a"]]', '[["signin",{}],"Email","x","a","b"]');
  for (const marker of markers) {
    const el = h("input", { name: "Email", "data-ts-field": marker });
    start(makeDocument(h("html", {}, h("body", {}, el))), {});
  }
  assert.equal(errors.length, 12);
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

// A password input is never given back, sensitive or not (aud3): one no
// ui.Sensitive names, a row's field among them, is emptied as a sensitive
// control is; a text input from the start keeps what was typed.
test("a password input is emptied after a 422 in place without ui.Sensitive", async (t) => {
  const p = page(t, { attrs: { Password: { type: "PassWord" } }, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(p.email.value, "typed");
  const shown = page(t, { attrs: { Password: { type: "text" } }, answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  await shown.submit();
  assert.equal(shown.password.value, "typed");
});

// A show-password toggle makes the password input a text input before the
// submission: it was a password input when it was bound, so it is emptied
// all the same, after a 422 in place and after a stay that keeps the
// values, with input and change, and its bound signal follows.
for (const [name, answer] of [
  ["a 422 in place", () => [422, json, JSON.stringify({ errors: { Email: "x" } })]],
  ["a stay that keeps the values", () => [204, { "X-Templstack-Stay": "keep" }]],
]) {
  test(`a password input shown as text is emptied after ${name}`, async (t) => {
    const p = page(t, { attrs: { Password: { type: "password", "data-ts-model": JSON.stringify([[0, "t", "typed"]]) } }, answer });
    p.password.typeInto("hunter2", 7);
    p.password.setAttribute("type", "text"); // the toggle
    const seen = [];
    for (const type of ["input", "change"]) p.password.addEventListener(type, () => seen.push(type));
    await p.submit();
    assert.equal(p.password.value, "");
    assert.deepEqual(seen, ["input", "change"]);
    assert.equal(p.signals.get("0").get(), "");
    assert.equal(p.email.value, "typed");
  });
}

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

// A sensitive control is emptied only if it still holds what was submitted:
// what the visitor or a script (a challenge widget renewing its token)
// wrote while the request was in flight was never sent, and stays. A
// control added meanwhile was not submitted either.
const inFlight = async (t, answer) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Email","Password","Remember"]]', answer: () => gate.promise.then(answer) });
  const seen = [];
  for (const el of [p.email, p.password, p.remember]) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(`${el.getAttribute("name")} ${type}`));
  await p.submit();
  p.email.value = "renewed";
  p.remember.checked = false;
  const added = h("input", { name: "Password", value: "added" });
  p.form.appendChild(added);
  gate.resolve();
  await settle();
  await settle();
  assert.equal(p.email.value, "renewed");
  assert.equal(p.remember.checked, false);
  assert.equal(added.value, "added");
  assert.equal(p.password.value, "");
  assert.deepEqual(seen, ["Password input", "Password change"]);
};

test("a sensitive control written again during a 422 submission keeps what was written", async (t) => {
  await inFlight(t, () => [422, json, JSON.stringify({ errors: { Email: "x" } })]);
});

test("a sensitive control written again during a submission that stays with its values keeps what was written", async (t) => {
  await inFlight(t, () => [204, { "X-Templstack-Stay": "keep" }]);
});

test("a sensitive checkbox checked again during the submission stays checked", async (t) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Remember"]]', answer: () => gate.promise.then(() => [422, json, JSON.stringify({ errors: { Email: "x" } })]) });
  p.remember.checked = false;
  await p.submit();
  p.remember.checked = true;
  gate.resolve();
  await settle();
  await settle();
  assert.equal(p.remember.checked, true);
});

// Only an input, a select or a textarea holds what is sent: a button, a
// fieldset or an output of a sensitive field's name is left alone.
test("a button, fieldset or output named by a sensitive field is left alone", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Password"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  const others = [h("button", { name: "Password", value: "go" }), h("fieldset", { name: "Password" }), h("output", { name: "Password" })];
  for (const el of others) p.form.appendChild(el);
  const seen = [];
  for (const el of others) for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(`${el.localName} ${type}`));
  await p.submit();
  assert.equal(p.password.value, "");
  assert.equal(others[0].value, "go");
  assert.deepEqual(seen, []);
});

// A select-multiple sends each selected option: all of them are deselected,
// also when the first one's value is "".
test("a sensitive select-multiple loses every selected option", async (t) => {
  const p = page(t, { formMarker: '["signin",0,"",[],["Codes"]]', answer: () => [422, json, JSON.stringify({ errors: { Email: "x" } })] });
  const options = [h("option", { value: "", selected: "" }, "none"), h("option", { value: "a", selected: "" }, "a"), h("option", { value: "b" }, "b")];
  const codes = h("select", { name: "Codes", multiple: "" }, ...options);
  p.form.appendChild(codes);
  const seen = [];
  for (const type of ["input", "change"]) codes.addEventListener(type, () => seen.push(type));
  await p.submit();
  assert.deepEqual(options.map((o) => o.selected), [false, false, false]);
  assert.deepEqual(seen, ["input", "change"]);
});

test("a sensitive select-multiple chosen again during the submission keeps its options", async (t) => {
  const gate = Promise.withResolvers();
  const p = page(t, { formMarker: '["signin",0,"",[],["Codes"]]', answer: () => gate.promise.then(() => [422, json, JSON.stringify({ errors: { Email: "x" } })]) });
  const options = [h("option", { value: "a", selected: "" }, "a"), h("option", { value: "b" }, "b")];
  p.form.appendChild(h("select", { name: "Codes", multiple: "" }, ...options));
  await p.submit();
  options[1].selected = true;
  gate.resolve();
  await settle();
  await settle();
  assert.deepEqual(options.map((o) => o.selected), [true, true]);
});
