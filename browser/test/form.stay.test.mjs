// The stay answer of a form (add-form-stay-flash-reset): the runtime's
// reaction and its order, malformed stay answers, f.Reset() and an error
// cleared when its field is edited. The answers' table is
// browser/testdata/forms.json, read by form.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { createOwner } from "../reactive.js";
import { joinShard } from "../shardRefresh.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { EditEvent, FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form
import { resourceCache } from "../resource.js";

// page binds form "add" (Name, Email, a Terms checkbox) with the rendered
// errors, a fetch that waits for each request's answer, and records
// navigations and templstack:error events; marker is its marker's value,
// address the document's URL.
const page = (t, errors = {}, marker = '["add"]', address = "http://localhost/items") => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const gone = [];
  $.navigateWith({ go: (to) => (gone.push(to), Promise.resolve(true)), back: () => {} });
  t.after(() => $.navigateWith(null));
  const inputs = {
    Name: h("input", { name: "Name", value: "" }),
    Email: h("input", { name: "Email", value: "" }),
    Terms: h("input", { name: "Terms", type: "checkbox" }),
  };
  const el = h("form", { method: "post", "data-ts-form": marker }, ...Object.values(inputs));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, address);
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ url, init, respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose()); // the page released: a submission left waiting ends with it
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const add = form(["add", errors], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail.reason));
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await settle();
  };
  const answer = async (...args) => {
    requests.at(-1).respond(...args);
    await settle();
  };
  const edit = (type, input) => el.dispatchEvent(new EditEvent(type, input));
  const state = () => ({ Name: add.error("Name"), Email: add.error("Email"), "": add.error(""), failed: add.failed(), pending: add.pending() });
  return { add, ctx, doc, el, edit, failures, gone, inputs, owner, requests, state, submit, answer, view };
};

const stay = { "X-Templstack-Stay": "1", "Cache-Control": "no-store" };

// Scenarios "Dialog stays open", "List under the form" (runtime side) and
// "Toast after a stay": errors cleared, controls reset, shards asked for,
// pending ended, then the flash and the events, without navigating.
test("a stay clears, resets, refreshes, ends pending, then dispatches the flash and the events", async (t) => {
  const p = page(t, { Email: "is taken", "": "try again" });
  const order = [];
  joinShard(p.ctx, "items", () => order.push("refresh"));
  joinShard(p.ctx, "other", () => order.push("other"));
  p.doc.addEventListener("templstack:flash", (e) => order.push(["flash", e.detail, p.state().pending]));
  p.view.addEventListener("app:added", (e) => order.push(["app:added", e.detail, p.state(), p.inputs.Name.value, p.el.resets]));
  p.inputs.Name.typeInto("Ann", 3);
  await p.submit();
  assert.equal(p.requests[0].init.body, "Name=Ann&Email=");
  assert.equal(p.state().pending, true);
  const headers = { ...stay, "X-Templstack-Emit": '[["app:added","Ann"]]', "X-Templstack-Refresh": "items", "X-Templstack-Flash": "success%3AAdded" };
  await p.answer(204, headers);
  assert.deepEqual(order, [
    "refresh",
    ["flash", { kind: "success", text: "Added" }, false],
    ["app:added", "Ann", { Name: "", Email: "", "": "", failed: "", pending: false }, "", 1],
  ]);
  assert.deepEqual(p.gone, [], "nothing navigates");
  assert.deepEqual(p.failures, [], "a stay is no failure");
});

// Scenario "Several entries in a row".
test("after a stay the controls hold their defaults and the next submit sends a new request", async (t) => {
  const p = page(t);
  p.inputs.Name.typeInto("Ann", 3);
  p.inputs.Terms.checked = true;
  await p.submit();
  await p.answer(204, stay);
  assert.equal(p.inputs.Name.value, "");
  assert.equal(p.inputs.Terms.checked, false);
  p.inputs.Name.typeInto("Bob", 3);
  await p.submit();
  assert.equal(p.requests.length, 2);
  assert.equal(p.requests[1].init.body, "Name=Bob&Email=");
});

// A malformed stay answer is a failure as on main: Failed() is set and one
// templstack:error is dispatched after the bookkeeping, the form no longer
// pending.
test("a malformed stay answer dispatches one templstack:error after the bookkeeping", async (t) => {
  const p = page(t);
  const seen = [];
  p.doc.addEventListener("templstack:error", (e) => seen.push([e.detail.reason, p.state().pending, p.state().failed]));
  await p.submit();
  await p.answer(204, { "X-Templstack-Stay": "yes" });
  assert.deepEqual(seen, [["malformed response", false, "malformed response"]]);
});

// Scenario "Values kept": X-Templstack-Stay: keep clears the errors and
// leaves the controls as typed.
test("a stay that keeps the values does not reset the controls", async (t) => {
  const p = page(t, { Email: "is taken" });
  p.inputs.Name.typeInto("Ann", 3);
  await p.submit();
  await p.answer(204, { "X-Templstack-Stay": "keep" });
  assert.equal(p.inputs.Name.value, "Ann");
  assert.equal(p.el.resets, undefined);
  assert.deepEqual(p.state(), { Name: "", Email: "", "": "", failed: "", pending: false });
  assert.deepEqual(p.failures, []);
});

// Scenario "Failure in place" (runtime side): the flash of a 422 after its
// errors are set and pending ended; none without the header.
test("a 422 dispatches its flash once the errors are shown", async (t) => {
  const p = page(t);
  const seen = [];
  p.doc.addEventListener("templstack:flash", (e) => seen.push([e.detail, p.state()]));
  await p.submit();
  await p.answer(422, { "Content-Type": "application/json", "X-Templstack-Flash": "error%3ANot+saved" }, '{"errors":{"Name":"is taken"}}');
  assert.deepEqual(seen, [[{ kind: "error", text: "Not saved" }, { Name: "is taken", Email: "", "": "", failed: "", pending: false }]]);
  await p.submit();
  await p.answer(422, { "Content-Type": "application/json" }, '{"errors":{}}');
  assert.equal(seen.length, 1);
});

// An answer that lands after its page was released (a navigation in place)
// changes nothing and dispatches nothing.
test("a stay or a 422 after the page was released does nothing", async (t) => {
  for (const [status, headers, body] of [
    [204, { ...stay, "X-Templstack-Flash": "success%3AAdded", "X-Templstack-Emit": '[["app:added","x"]]' }, ""],
    [422, { "Content-Type": "application/json", "X-Templstack-Flash": "error%3ANo" }, '{"errors":{"Name":"is taken"}}'],
    // A malformed one is a failure, which the failure helper drops for a
    // released page by the same flag (ctx.page.disposed).
    [204, { "X-Templstack-Stay": "yes" }, ""],
  ]) {
    const p = page(t, { Email: "kept" });
    const seen = [];
    p.doc.addEventListener("templstack:flash", (e) => seen.push(e.detail));
    p.view.addEventListener("app:added", (e) => seen.push(e.detail));
    p.inputs.Name.typeInto("Ann", 3);
    await p.submit();
    p.owner.dispose();
    await p.answer(status, headers, body);
    assert.deepEqual(seen, [], String(status));
    assert.equal(p.el.resets, undefined, String(status));
    assert.equal(p.inputs.Name.value, "Ann", String(status));
    assert.deepEqual(p.state(), { Name: "", Email: "kept", "": "", failed: "", pending: false }, String(status));
    assert.deepEqual(p.failures, [], String(status));
  }
});

// Requirement "Malformed stay answers": Failed() set, templstack:error
// dispatched, nothing else changed.
test("a malformed stay answer fails and changes nothing else", async (t) => {
  for (const headers of [
    { "X-Templstack-Stay": "1", "X-Templstack-Redirect": "/x" },
    { "X-Templstack-Stay": "1", "X-Templstack-Redirect": "" },
    { "X-Templstack-Stay": "yes" },
  ]) {
    const p = page(t, { Email: "kept" });
    p.inputs.Name.typeInto("Ann", 3);
    await p.submit();
    await p.answer(204, { ...headers, "X-Templstack-Emit": '[["app:added","x"]]' });
    const what = JSON.stringify(headers);
    assert.deepEqual(p.state(), { Name: "", Email: "kept", "": "", failed: "malformed response", pending: false }, what);
    assert.equal(p.inputs.Name.value, "Ann", what);
    assert.equal(p.el.resets, undefined, what);
    assert.deepEqual(p.gone, [], what);
    assert.deepEqual(p.failures, ["malformed response"], what);
  }
});

// Scenario "Dialog opened again" of "Resetting a form's errors".
test("reset clears the errors and Failed(), the values stay", async (t) => {
  const p = page(t, { Email: "is taken" });
  await p.submit();
  await p.answer(500, {}, "boom");
  p.inputs.Email.typeInto("a@b", 3);
  p.add.reset();
  assert.deepEqual(p.state(), { Name: "", Email: "", "": "", failed: "", pending: false });
  assert.equal(p.inputs.Email.value, "a@b");
  assert.equal(p.el.resets, undefined, "the controls are not reset");
});

test("reset during a submission does not stop it; its answer sets the state", async (t) => {
  const p = page(t, { Email: "old" });
  await p.submit();
  p.add.reset();
  assert.deepEqual(p.state(), { Name: "", Email: "", "": "", failed: "", pending: true });
  await p.answer(422, { "Content-Type": "application/json" }, '{"errors":{"Name":"is required"}}');
  assert.deepEqual(p.state(), { Name: "is required", Email: "", "": "", failed: "", pending: false });
});

// Requirement "An error goes away when its field is edited".
test("an edit removes the error of its field only", async (t) => {
  const p = page(t, { Email: "is taken", Name: "is required", Terms: "must be accepted", "": "try again" });
  p.edit("input", p.inputs.Email);
  assert.deepEqual(p.state(), { Name: "is required", Email: "", "": "try again", failed: "", pending: false });
  p.inputs.Terms.checked = true;
  p.edit("change", p.inputs.Terms);
  assert.equal(p.add.error("Terms"), "");
  assert.equal(p.add.error("Name"), "is required");
});

test("an edit of a field without an error changes nothing", async (t) => {
  const p = page(t, { Name: "is required" });
  const before = p.ctx.forms.get("add").shown.get();
  p.edit("input", p.inputs.Email);
  p.edit("input", h("input", { name: "" }));
  assert.equal(p.ctx.forms.get("add").shown.get(), before);
});

// Only a control of this form clears its error: not one inside it that
// names another form, not a text node; a nested name and a radio group
// do. A control outside the form element that names it (form="add") sends
// events that bubble through its own ancestors, never through the form, so
// it keeps the error until the next answer (docs/forms.md).
test("an edit clears only an error of a control of this form", async (t) => {
  const p = page(t, { Name: "is required", "Address.City": "is required", Plan: "pick one" });
  const body = p.el.parentNode;
  body.appendChild(h("form", { id: "other" }));
  const foreign = h("input", { name: "Name", form: "other" });
  const city = h("input", { name: "Address.City" });
  const plans = [h("input", { name: "Plan", type: "radio", value: "a" }), h("input", { name: "Plan", type: "radio", value: "b" })];
  const text = p.el.appendChild(h("span", {}, "x")).firstChild;
  for (const control of [foreign, city, ...plans]) p.el.appendChild(control);
  const outside = body.appendChild(h("input", { name: "Name", form: "add", id: "outside" }));
  p.edit("input", foreign);
  p.edit("input", text);
  outside.dispatch("input");
  assert.equal(p.add.error("Name"), "is required");
  p.edit("input", city);
  assert.equal(p.add.error("Address.City"), "");
  plans[1].checked = true;
  p.edit("change", plans[1]);
  assert.equal(p.add.error("Plan"), "");
  assert.equal(p.add.error("Name"), "is required");
});

test("a released page no longer listens to edits", async (t) => {
  const p = page(t, { Email: "is taken" });
  p.owner.dispose();
  p.edit("input", p.inputs.Email);
  assert.equal(p.add.error("Email"), "is taken");
});

// Scenario "Form that stays" of "Procedures refresh the page" (runtime
// side): the stay answer's page refresh replaces its shard refresh, after
// the reset and before the flash.
test("a stay that refreshes the page refreshes it instead of the shards", async (t) => {
  const p = page(t);
  const order = [];
  $.navigateWith({ go: (to) => (p.gone.push(to), Promise.resolve(true)), back: () => {}, refresh: () => order.push(["page", p.inputs.Name.value]) });
  joinShard(p.ctx, "items", () => order.push("shard"));
  p.doc.addEventListener("templstack:flash", () => order.push("flash"));
  p.inputs.Name.typeInto("Ann", 3);
  await p.submit();
  await p.answer(204, { ...stay, "X-Templstack-Refresh": "items", "X-Templstack-Refresh-Page": "1", "X-Templstack-Flash": "success%3AAdded" });
  assert.deepEqual(order, [["page", ""], "flash"]);
  assert.deepEqual(p.gone, []);
});


// A form declared with ui.Action (a dialog of the root layout): from any
// page, the not-found page included, it posts to its action, not to the
// document's URL; a 422's errors show in the form on screen, and a stay
// keeps the visitor where they are.
test("a form with an action posts there from any page, shows its errors and stays", async (t) => {
  for (const address of ["http://localhost/items?x=1#top", "http://localhost/missing/path"]) {
    const p = page(t, {}, '["add",0,"",[],[],[],[],null,"/?save"]', address);
    p.inputs.Name.typeInto("Ann", 3);
    await p.submit();
    assert.equal(p.requests[0].url, "http://localhost/?save&_form=add", address);
    await p.answer(422, { "Content-Type": "application/json" }, '{"errors":{"Email":"is taken"}}');
    assert.deepEqual(p.state(), { Name: "", Email: "is taken", "": "", failed: "", pending: false });
    await p.submit();
    assert.equal(p.requests[1].url, "http://localhost/?save&_form=add");
    await p.answer(204, stay);
    assert.deepEqual(p.gone, [], "a stay navigates nowhere");
    assert.deepEqual(p.failures, []);
    p.owner.dispose();
  }
});

// An instance of such a form adds its key; a marker whose action names
// another origin is not bound, so nothing is posted there.
test("an instance's action carries its key; a forged action binds nothing", async (t) => {
  const p = page(t, {}, '["add",0,"k 1",[],[],[],[],null,"/"]');
  await p.submit();
  assert.equal(p.requests[0].url, "http://localhost/?_form=add&_key=k+1");
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
  const q = page(t, {}, '["add",0,"",[],[],[],[],null,"//evil.test/"]');
  await q.submit();
  assert.equal(q.requests.length, 0);
});
