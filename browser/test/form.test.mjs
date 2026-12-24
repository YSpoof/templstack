// Forms submitted in place (form.js): the state per page, the submission
// and the runtime's reaction to each answer of browser/testdata/forms.json,
// whose server side is ui/formshared_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { start } from "./testStart.mjs";
import { form, formLimits, isErrorKey } from "../form.js";
import { answerOf } from "../formExchange.js";
import { rowless } from "../formMarker.js";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const table = JSON.parse(readFileSync(new URL("../testdata/forms.json", import.meta.url), "utf8"));

// The keys and members this test knows: a table that grows one fails here.
test("forms.json holds only what this test knows", () => {
  assert.deepEqual(Object.keys(table).sort(), ["answers", "entries", "errorKeys", "limits", "multipart"]);
  for (const e of table.entries) assert.deepEqual(Object.keys(e).sort(), ["file", "sent", "typed"]);
  for (const a of table.answers) {
    for (const key of Object.keys(a)) assert.ok(["case", "request", "server", "status", "headers", "body", "reaction"].includes(key), key);
  }
});

test("the limits and error keys are the shared table's", () => {
  // uploadBytes, the server's default limit of an upload, reaches the
  // runtime in a form's marker: form.upload.test.mjs submits the table's
  // multipart cases with it.
  const { uploadBytes, ...limits } = table.limits;
  assert.deepEqual(formLimits, limits);
  assert.equal(uploadBytes, 8388608);
  for (const { value, valid } of table.errorKeys) assert.equal(isErrorKey(value), valid, JSON.stringify(value));
});

// rowless is the server's (browser/testdata/rowless.json, which
// internal/render/rowless_test.go reads too): the index of a row goes, and
// a path outside the grammar of a field path stays as it is.
test("rowless is the shared table's", () => {
  const rows = JSON.parse(readFileSync(new URL("../testdata/rowless.json", import.meta.url), "utf8"));
  assert.deepEqual(Object.keys(rows).sort(), ["about", "cases"]);
  for (const { path, rowless: want } of rows.cases) assert.equal(rowless(path), want, JSON.stringify(path));
});

test("the runtime reads every runtime answer of the shared table", async () => {
  for (const a of table.answers.filter((a) => a.request === "runtime")) {
    const headers = Object.fromEntries(Object.entries(a.headers).filter(([, v]) => v !== null));
    let got;
    try {
      got = await answerOf(response(a.status, headers, a.body));
    } catch (error) {
      got = { failed: error.short };
    }
    assert.deepEqual(got, a.reaction, a.case);
  }
});

// The translated reads of signup.Error("Email"), Error(""), Pending() and
// Failed().
const exprs = {
  // on.Submit(func() {}, on.Prevent): a handler that does nothing.
  a0: [[() => () => {}, []]],
  f: [
    [(signup) => signup.error("Email"), ["F"]],
    [(signup) => signup.error(""), ["F"]],
    [(signup) => signup.pending(), ["F"]],
    [(signup) => signup.failed(), ["F"]],
  ],
};

const text = (ref, errors, shown) => [comment(`ts$ ${ref} ${JSON.stringify([["signup", errors]])}`), shown, comment("/ts$")];

// page builds the sign-up form with a text for each read, and starts it
// with fetch, which answers each request with answer(request) or waits.
const page = (t, { errors = {}, fields = 2, answer, formAttrs = {}, before } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const inputs = [h("input", { name: "Name", value: "Ann" }), h("input", { name: "Email", value: "a@b" })].slice(0, fields);
  const extra = h("input", { name: "Tags", value: "x" });
  const plan = h("button", { name: "Plan", value: "pro" });
  const form = h(
    "form",
    { method: "post", action: "/signup?_form=signup", "data-ts-form": '["signup"]', ...formAttrs },
    ...inputs,
    extra,
    plan,
    h("p", {}, text("f.0", errors, errors.Email ?? "")),
    h("p", {}, text("f.1", errors, errors[""] ?? "")),
    h("p", {}, text("f.2", errors, "false")),
    h("p", {}, text("f.3", errors, "")),
  );
  const search = h("input", { name: "q" });
  const doc = makeDocument(h("html", {}, h("body", {}, search, form)));
  withWindow(doc, "http://localhost/signup?x=1#top");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    const request = { url, init, respond: (...args) => resolve(response(...args)), fail: reject };
    requests.push(request);
    const answered = answer?.(request);
    if (answered) request.respond(...answered);
    return promise;
  };
  before?.(form);
  const owner = start(doc, exprs, { fetch });
  const texts = () => form.querySelectorAll("p").map((p) => p.textContent);
  const submit = (submitter = plan) => {
    const event = new SubmitEvent(submitter);
    form.dispatchEvent(event);
    return event;
  };
  return { doc, owner, form, inputs, extra, plan, search, requests, texts, submit };
};

// navigation records go calls of the runtime, which end when resolved.
const navigation = (t) => {
  const gone = [];
  $.navigateWith({
    go: (to, options) => {
      const done = Promise.withResolvers();
      gone.push({ to, options, done });
      return done.promise;
    },
    back: () => {},
  });
  t.after(() => $.navigateWith(null));
  return gone;
};

// Scenario "Submitter value"; the request of an enhanced submission.
test("a submit posts the fields and the submitter to the document's URL with _form", async (t) => {
  const { requests, submit } = page(t);
  const event = submit();
  assert.equal(event.defaultPrevented, true);
  await settle();
  assert.equal(requests.length, 1);
  const [{ url, init }] = requests;
  assert.equal(url, "http://localhost/signup?x=1&_form=signup");
  assert.equal(init.method, "POST");
  assert.deepEqual(init.headers, { "Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1" });
  assert.equal(init.body, "Name=Ann&Email=a%40b&Tags=x&Plan=pro");
  assert.equal(init.mode, "same-origin");
  assert.equal(init.credentials, "same-origin");
  assert.equal(init.redirect, "error");
});

// Requirement "Submissions left to the browser".
test("a submit that is the browser's is left alone", async (t) => {
  // The element's own handler, bound before the runtime's listener, as the
  // runtime binds the form's marker last.
  const prevented = page(t, { before: (form) => form.addEventListener("submit", (e) => e.preventDefault()) });
  prevented.submit();
  await settle();
  assert.equal(prevented.requests.length, 0, "prevented by other code");
  for (const [name, edit] of [
    ["own action", (p) => p.plan.setAttribute("formaction", "/export")],
    ["own method get", (p) => p.plan.setAttribute("formmethod", "get")],
    ["own encoding", (p) => p.plan.setAttribute("formenctype", "multipart/form-data")],
    ["own target", (p) => p.plan.setAttribute("formtarget", "_blank")],
    ["form's target", (p) => p.form.setAttribute("target", "_blank")],
    ["form's method get", (p) => p.form.setAttribute("method", "get")],
  ]) {
    const p = page(t);
    edit(p);
    const event = p.submit();
    await settle();
    assert.equal(p.requests.length, 0, name);
    assert.equal(event.defaultPrevented, false, name);
  }
});

test("a target of _self is the form's own", async (t) => {
  const p = page(t, { formAttrs: { target: "_self" } });
  p.submit();
  await settle();
  assert.equal(p.requests.length, 1);
});

// Requirement "One submission at a time"; "Redirect after an enhanced
// submission".
test("a second submit while one is pending is ignored; a redirect goes there, pending until shown", async (t) => {
  const gone = navigation(t);
  const p = page(t);
  const second = (p.submit(), p.submit());
  assert.equal(second.defaultPrevented, true);
  await settle();
  assert.equal(p.requests.length, 1);
  assert.deepEqual(p.texts(), ["", "", "true", ""]);
  p.requests[0].respond(204, { "X-Templstack-Redirect": "/welcome", "Cache-Control": "no-store" });
  await settle();
  assert.equal(gone.length, 1);
  assert.equal(gone[0].to, "/welcome");
  assert.deepEqual(gone[0].options, { replace: false, external: true, redirect: true });
  assert.deepEqual(p.texts(), ["", "", "true", ""], "pending until the destination shows");
  gone[0].done.resolve(true);
  await settle();
  assert.deepEqual(p.texts(), ["", "", "false", ""]);
});

test("a redirect to the page itself replaces its entry; a refused one fails", async (t) => {
  const gone = navigation(t);
  const p = page(t, { answer: () => [204, { "X-Templstack-Redirect": "/signup?x=1" }] });
  p.submit();
  await settle();
  assert.equal(gone[0].options.replace, true);
  gone[0].done.resolve(false);
  await settle();
  assert.deepEqual(p.texts(), ["", "", "false", "redirect refused"]);
});

// Requirement "Errors after an enhanced submission".
test("errors replace the form's errors and focus moves to the first control in error", async (t) => {
  const p = page(t, {
    errors: { "": "old" },
    answer: () => [422, { "Content-Type": "application/json" }, JSON.stringify({ errors: { Email: "is taken", Tags: "too many" } })],
  });
  assert.deepEqual(p.texts(), ["", "old", "false", ""], "the page starts from the rendered errors");
  p.inputs[0].focus();
  p.submit();
  await settle();
  assert.deepEqual(p.texts(), ["is taken", "", "false", ""]);
  assert.equal(p.doc.activeElement, p.inputs[1], "the Email input, first in document order");
  assert.equal(p.inputs[1].value, "a@b", "typed values stay");
});

test("focus outside the form stays", async (t) => {
  const p = page(t, { answer: () => [422, { "Content-Type": "application/json" }, JSON.stringify({ errors: { Email: "x" } })] });
  p.search.focus();
  p.submit();
  await settle();
  assert.equal(p.doc.activeElement, p.search);
});

// Requirement "Failed enhanced submission".
test("a failure sets Failed and keeps the errors", async (t) => {
  for (const [answer, failed] of [
    [(r) => r.respond(500, {}, "500 internal server error\n"), "status 500"],
    [(r) => r.fail(new TypeError("network")), "network"],
    [(r) => r.respond(422, { "Content-Type": "application/json" }, "<html>"), "malformed response"],
  ]) {
    const p = page(t, { errors: { Email: "kept" } });
    p.submit();
    await settle();
    answer(p.requests[0]);
    await settle();
    assert.deepEqual(p.texts(), ["kept", "", "false", failed]);
  }
});

// Requirement "Limits of a submission", scenario "Checked in the browser".
test("a submission over the limits sends nothing and fails", async (t) => {
  const p = page(t);
  for (let i = 0; i < formLimits.pairs; i++) p.form.appendChild(h("input", { name: "Tags", value: "x" }));
  p.submit();
  await settle();
  assert.equal(p.requests.length, 0);
  assert.deepEqual(p.texts(), ["", "", "false", "too large"]);
  const long = page(t);
  long.form.appendChild(h("input", { name: "N".repeat(formLimits.nameBytes + 1), value: "x" }));
  long.submit();
  await settle();
  assert.equal(long.requests.length, 0);
});

// Requirement "Form state per page": the state starts from the first
// capture of the page; a later one, as in a shard's new content, shows it
// and never changes it.
test("a form's state starts from the first capture and later ones show it", () => {
  const ctx = { forms: new Map() };
  const first = form(["signup", { Email: "rendered" }], ctx);
  const later = form(["signup", { Email: "from a shard" }], ctx);
  assert.equal(first.error("Email"), "rendered");
  assert.equal(later.error("Email"), "rendered");
  assert.equal(later.error("Name"), "");
  // A field name the form does not have, as a shared component may pass,
  // reads "" as on the server (rx/ref TestFormErrorUnknownField).
  for (const unknown of ["Emial", "toString", "__proto__", "Email.City"]) assert.equal(later.error(unknown), "", unknown);
  assert.equal(later.pending(), false);
  for (const bad of [["signup"], ["", {}], ["signup", { email: "x" }], ["signup", { Email: 1 }], ["signup", []]]) {
    assert.throws(() => form(bad, ctx), JSON.stringify(bad));
  }
});

// cx.Emit: the events of a success are dispatched on the window once the
// destination is shown, not before. Shown in place, the destination
// released the page, as the navigation does; form.redirect.test.mjs has the
// destinations that are not shown in place, under the real driver.
test("the events of a success are dispatched once the destination is shown", async (t) => {
  const gone = navigation(t);
  const p = page(t, { answer: () => [204, { "X-Templstack-Redirect": "/welcome", "X-Templstack-Emit": '[["app:saved","x"]]' }] });
  const seen = [];
  p.doc.defaultView.addEventListener("app:saved", (event) => seen.push(event.detail));
  p.submit();
  await settle();
  assert.deepEqual(seen, []);
  p.owner.dispose();
  gone[0].done.resolve(true);
  await settle();
  assert.deepEqual(seen, ["x"]);
});

// A navigation that ends with the page still on screen (a document load
// that started, a failed fetch, another navigation that took over) gives
// its handlers none of the events.
test("the events of a success whose destination was not shown in place are dropped", async (t) => {
  const gone = navigation(t);
  const p = page(t, { answer: () => [204, { "X-Templstack-Redirect": "/welcome", "X-Templstack-Emit": '[["app:saved","x"]]' }] });
  const seen = [];
  p.doc.defaultView.addEventListener("app:saved", (event) => seen.push(event.detail));
  p.submit();
  await settle();
  gone[0].done.resolve(undefined);
  await settle();
  assert.deepEqual(seen, []);
  assert.deepEqual(p.texts().slice(2), ["false", ""], "no longer pending, and no failure");
});

// The body is the browser's own: line breaks as CRLF, a file as its name.
test("the fields are sent as the browser sends a form", async (t) => {
  for (const { typed, file, sent } of table.entries) {
    const p = page(t, { fields: 0 });
    for (const el of p.form.querySelectorAll("input")) el.parentNode.removeChild(el);
    const original = globalThis.FormData;
    globalThis.FormData = class {
      *[Symbol.iterator]() {
        yield ["Note", file ? new File(["x"], typed) : typed];
      }
    };
    t.after(() => {
      globalThis.FormData = original;
    });
    p.submit(null);
    await settle();
    assert.equal(p.requests[0].init.body, new URLSearchParams([["Note", sent]]).toString(), JSON.stringify(typed));
  }
});

// on.Submit(f, on.Prevent) on the form: the submit is the handler's; the
// runtime's listener, bound after the element's own, leaves it alone.
test("a submit an on.Submit handler prevents is not sent", async (t) => {
  const p = page(t, { formAttrs: { "data-ts-a0.0": "e submit/prevent []" } });
  const event = p.submit();
  await settle();
  assert.equal(event.defaultPrevented, true);
  assert.equal(p.requests.length, 0);
});

// A field bound with Debounce or Lazy: the body comes from the fields, not
// from the signal, so what was typed is sent even before the signal's
// write.
test("a field whose signal write waits is sent as typed", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const p = page(t, { fields: 0 });
  for (const options of ["debounce:300", "lazy"]) {
    const el = h("input", { name: "Name", "data-ts-model": `${JSON.stringify([[7, "t", ""]])} ${options}` });
    p.form.appendChild(el);
    start(el, exprs, {});
    el.typeInto("Ann", 3);
    p.submit();
    await settle();
    assert.ok(p.requests.at(-1).init.body.includes("Name=Ann"), options);
    p.requests.at(-1).respond(422, { "Content-Type": "application/json" }, '{"errors":{}}');
    await settle();
    p.form.removeChild(el);
  }
});

// templstack:error (add-runtime-events): one event on the document when
// Failed() is set, none for errors of a 422 answer.
test("a failed submission dispatches templstack:error; a 422 does not", async (t) => {
  const errorsAnswer = (r) => r.respond(422, { "Content-Type": "application/json" }, '{"errors":{"Email":"x"}}');
  for (const [answer, want] of [
    [(r) => r.respond(500, {}, "boom"), { status: 500, reason: "status 500" }],
    [(r) => r.respond(412, { "X-Templstack-Page": "b2" }, "old"), { status: 412, reason: "stale page" }],
    [(r) => r.respond(422, { "Content-Type": "application/json" }, "<html>"), { status: 422, reason: "malformed response" }],
    [(r) => r.fail(new TypeError("offline")), { status: 0, reason: "network" }],
    [errorsAnswer, null],
    // A well-formed 422 is never a failure: an error of the whole form
    // alone (the key ""), or none.
    [(r) => r.respond(422, { "Content-Type": "application/json" }, '{"errors":{"":"x"}}'), null],
    [(r) => r.respond(422, { "Content-Type": "application/json" }, '{"errors":{}}'), null],
  ]) {
    const p = page(t);
    const log = [];
    p.doc.addEventListener("templstack:error", (e) => log.push([e.detail, e.bubbles, e.cancelable]));
    p.submit();
    await settle();
    answer(p.requests[0]);
    await settle();
    const expected = want === null ? [] : [[{ kind: "form", name: "signup", ...want }, false, false]];
    assert.deepEqual(log, expected, want?.reason ?? "422 with errors");
  }
});

// An unknown form name, a guard's refusal and a page that ends in NoPage
// answer a post with the plain 404 (docs/errorpage.md): a failed submission
// with status 404, Failed() and one event, whatever the body, which is
// never read as errors.
test("a submission answered 404 fails with status 404 and its body is not read as errors", async (t) => {
  for (const [headers, body] of [
    [{ "Content-Type": "text/plain; charset=utf-8", "Cache-Control": "no-store" }, "404 page not found\n"],
    [{ "Content-Type": "application/json" }, '{"errors":{"Email":"x"}}'],
  ]) {
    const p = page(t, { errors: { Email: "kept" } });
    const log = [];
    p.doc.addEventListener("templstack:error", (e) => log.push(e.detail));
    p.submit();
    await settle();
    p.requests[0].respond(404, headers, body);
    await settle();
    assert.deepEqual(p.texts(), ["kept", "", "false", "status 404"], body);
    assert.deepEqual(log, [{ kind: "form", name: "signup", status: 404, reason: "status 404" }], body);
  }
});

// A server's 413 (a body over its limit): the application's own text, or a
// JSON body shaped like errors, is never read, nor shown: Failed() with
// status 413 and one event, the form's errors as they were.
test("a submission answered 413 fails with status 413 and its body is neither read as errors nor shown", async (t) => {
  for (const [headers, body] of [
    [{ "Content-Type": "text/plain; charset=utf-8" }, "texto da aplicação\n"],
    [{ "Content-Type": "application/json" }, '{"errors":{"Email":"x"}}'],
  ]) {
    const p = page(t, { errors: { Email: "kept" } });
    const log = [];
    p.doc.addEventListener("templstack:error", (e) => log.push(e.detail));
    p.submit();
    await settle();
    p.requests[0].respond(413, headers, body);
    await settle();
    assert.deepEqual(p.texts(), ["kept", "", "false", "status 413"], body);
    assert.deepEqual(log, [{ kind: "form", name: "signup", status: 413, reason: "status 413" }], body);
  }
});

test("a submission refused before it is sent or whose redirect is refused dispatches templstack:error", async (t) => {
  const large = page(t);
  const log = [];
  large.doc.addEventListener("templstack:error", (e) => log.push(e.detail));
  for (let i = 0; i < formLimits.pairs; i++) large.form.appendChild(h("input", { name: "Tags", value: "x" }));
  large.submit();
  await settle();
  const gone = navigation(t);
  const refused = page(t, { answer: () => [204, { "X-Templstack-Redirect": "/elsewhere" }] });
  refused.doc.addEventListener("templstack:error", (e) => log.push(e.detail));
  refused.submit();
  await settle();
  gone[0].done.resolve(false);
  await settle();
  assert.deepEqual(log, [
    { kind: "form", name: "signup", status: 0, reason: "too large" },
    { kind: "form", name: "signup", status: 204, reason: "redirect refused" },
  ]);
});

// The event comes after the bookkeeping: the submission has ended, so one
// sent again from the listener goes out.
test("a submission sent again from a templstack:error listener is sent", async (t) => {
  const p = page(t);
  p.doc.addEventListener("templstack:error", () => {
    if (p.requests.length === 1) p.submit();
  });
  p.submit();
  await settle();
  p.requests[0].respond(500, {}, "boom");
  await settle();
  assert.equal(p.requests.length, 2);
});

// A page replaced in place: its form's failure is not the next page's.
test("a submission that fails after its page was released dispatches nothing", async (t) => {
  const p = page(t);
  const log = [];
  p.doc.addEventListener("templstack:error", (e) => log.push(e.detail));
  p.submit();
  await settle();
  p.owner.dispose();
  p.requests[0].respond(500, {}, "boom");
  await settle();
  assert.deepEqual(log, []);
});
