// What f.Values and f.Field give in the browser after a submission in place
// was answered 422: the input the answer carries (member o), as the
// server's 422 page shows it (browser/testdata/formvalues.json, read by
// ui TestFormValuesTable too), until an answer shows another state.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { computed, createOwner, effect } from "../reactive.js";
import { encodeArgument } from "../wireValues.js";
import { morph } from "../morph.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { EditEvent, FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form
import { resourceCache } from "../resource.js";
import { timeLimit } from "../policy.js";
import { timers } from "./limitFake.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/formvalues.json", import.meta.url), "utf8"));
const type = "{Name:t}";

// page binds form "add" over controls, and answers each request as answer
// says; outcome is the failed submission its document shows, if any.
const page = (t, controls, { marker = '["add"]', outcome = null } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  $.navigateWith({ go: () => Promise.resolve(true), back: () => {} });
  t.after(() => $.navigateWith(null));
  const el = h("form", { method: "post", "data-ts-form": marker }, ...controls);
  const view = withWindow(makeDocument(h("html", {}, h("body", {}, el))), "http://localhost/items");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    requests.push({ init, resolve, reject });
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  const signalTable = { problem: null, forms: new Map(), outcome };
  const ctx = { token: "t", signalTable, forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const f = form(["add", {}], ctx);
  bindForm(el, marker, ctx);
  const submit = async () => {
    el.dispatchEvent(new SubmitEvent());
    await settle();
  };
  const answer = async (...args) => {
    requests.at(-1).resolve(response(...args));
    await settle();
  };
  const refuse = (name, errors = { Name: "is taken" }) => answer(422, json, JSON.stringify({ errors, o: [["add", "", { Name: [name] }, { Name: name }]] }));
  const values = () => $.formValues(f, { Name: "initial" }, type).Name;
  return { ctx, el, f, requests, submit, answer, refuse, values };
};

const asked = "X-Templstack-Values";
const name = () => h("input", { name: "Name", value: "ann" });

// An application whose code renders no form in the browser never loads
// formRender.js: its submissions ask for nothing. This test comes first.
test("without formRender.js a submission asks for no values", async (t) => {
  const p = page(t, [name(), h("input", { name: "Pass", type: "password" })]);
  await p.submit();
  assert.equal(p.requests[0].init.headers[asked], undefined);
  await p.answer(422, json, '{"errors":{"Name":"x"}}');
  assert.equal(p.f.error("Name"), "x");
});

test("a submission asks for the values and names the password controls the form's list does not", async (t) => {
  await import("../formRender.js");
  const plain = page(t, [name()]);
  await plain.submit();
  assert.equal(plain.requests[0].init.headers[asked], "1");

  const toggled = h("input", { name: "Items.0.Code", type: "password" });
  const p = page(
    t,
    [
      name(),
      h("input", { name: "Secret", type: "password" }),
      h("input", { name: "Items.0.Pin", type: "password" }),
      h("input", { name: "Pass", type: "PassWord" }),
      toggled,
      h("input", { name: "Items.1.Code", type: "password" }),
      h("input", { name: "not a path\n", type: "password" }),
      h("input", { name: "", type: "password" }),
    ],
    { marker: '["add",0,"",[],["Items.Pin","Secret"]]' },
  );
  toggled.setAttribute("type", "text"); // a show-password toggle
  await p.submit();
  assert.equal(p.requests[0].init.headers[asked], "1 Pass Items.0.Code");
});

test("after a 422 in place f.Values and f.Field give what the server's page gives (formvalues.json)", async (t) => {
  const { formMethods } = await import("../formRender.js");
  for (const c of table.cases) {
    const p = page(t, [name()]);
    await p.submit();
    await p.answer(422, json, JSON.stringify({ errors: { Name: "x" }, o: [["add", "", c.texts, c.input]] }));
    assert.deepEqual(encodeArgument($.formValues(p.f, null, table.type)), c.input, c.name);
    const write = formMethods(p.ctx, (s) => s).formField;
    for (const [path] of c.body) {
      const [first = ""] = c.texts[path] ?? [];
      assert.ok(write(p.f, path, "value", "").startsWith(` name="${path}"${first === "" ? "" : ` value="${first}"`} `), `${c.name}: ${path}`);
    }
    assert.ok(!JSON.stringify([c.texts, c.input]).includes(table.secret), c.name);
  }
});

// The errors and the values change together, and what reads the values
// follows them: never a state no page of the server shows.
test("what reads the values follows each answer, with its errors", async (t) => {
  const p = page(t, [name()]);
  const seen = [];
  const text = computed(() => `${p.f.error("Name")}:${p.values()}`);
  effect(() => void seen.push(text.get()));
  await p.submit();
  await p.refuse("ann");
  await p.submit();
  await p.refuse("bob", { Name: "is short" });
  await p.submit();
  await p.answer(204, { "X-Templstack-Stay": "1" });
  assert.deepEqual(seen, [":initial", "is taken:ann", "is short:bob", ":initial"]);
});

// The table of states after a failure: until an answer shows another one,
// the page shows the failed submission, as its document does.
for (const [what, act, want] of [
  ["an edit", async (p) => p.el.dispatchEvent(new EditEvent("input", p.el.childNodes[0])), "ann"],
  ["f.Reset()", async (p) => p.f.reset(), "ann"],
  ["a submission under way", (p) => p.submit(), "ann"],
  ["a submission that got no answer", async (p) => (await p.submit(), p.requests.at(-1).reject(new Error("offline")), settle()), "ann"],
  ["a submission answered 500", async (p) => (await p.submit(), p.answer(500)), "ann"],
  ["a 422 without values", async (p) => (await p.submit(), p.answer(422, json, '{"errors":{"Name":"x"}}')), "initial"],
  ["a stay", async (p) => (await p.submit(), p.answer(204, { "X-Templstack-Stay": "1" })), "initial"],
  ["a stay that keeps the values", async (p) => (await p.submit(), p.answer(204, { "X-Templstack-Stay": "keep" })), "initial"],
  ["a redirect", async (p) => (await p.submit(), p.answer(204, { "X-Templstack-Redirect": "/done" })), "initial"],
]) {
  for (const document of [false, true]) {
    test(`${what} after a 422 ${document ? "page" : "in place"}: f.Values gives ${want}`, async (t) => {
      const p = page(t, [name()], { outcome: document ? { name: "add", key: "", texts: { Name: ["ann"] }, input: { Name: "ann" } } : null });
      if (!document) {
        await p.submit();
        await p.refuse("ann");
      }
      assert.equal(p.values(), "ann");
      await act(p);
      assert.equal(p.values(), want);
    });
  }
}

test("a submission past the time limit keeps the values of the 422 before it", async (t) => {
  timers(t);
  for (const outcome of [null, { name: "add", key: "", texts: { Name: ["ann"] }, input: { Name: "ann" } }]) {
    const p = page(t, [name()], { outcome });
    if (outcome === null) {
      await p.submit();
      await p.refuse("ann");
    }
    await p.submit();
    mock.timers.tick(timeLimit);
    await settle();
    assert.deepEqual([p.f.failed(), p.values()], ["timeout", "ann"], outcome === null ? "in place" : "the page");
  }
});

test("a direct upload hook's 422 gives f.Values the initial values again", async (t) => {
  const marker = '["add",0,"",["Cover"]]';
  for (const outcome of [null, { name: "add", key: "", texts: { Name: ["ann"] }, input: { Name: "ann" } }]) {
    let entries = [["Name", "ann"]];
    const p = page(t, [name()], { marker, outcome });
    globalThis.FormData = class {
      [Symbol.iterator]() {
        return entries[Symbol.iterator]();
      }
    };
    if (outcome === null) {
      await p.submit();
      await p.refuse("ann");
    }
    assert.equal(p.values(), "ann");
    entries = [...entries, ["Cover", new File(["x"], "a.png", { type: "image/png" })]];
    const sent = p.requests.length;
    await p.submit();
    await p.answer(422, json, '{"errors":{"Cover":"is too large"}}');
    assert.equal(p.requests.length, sent + 1, "the hook's request alone: the form is not submitted");
    assert.deepEqual([p.f.error("Cover"), p.values()], ["is too large", "initial"], outcome === null ? "in place" : "the page");
  }
});

test("an answer whose values are malformed, or another form's, is a malformed response", async (t) => {
  for (const o of [[["other", "", {}, null]], [["add", "k", {}, null]], [["add", "", { Name: "ann" }, null]], [["add", ""]], [], {}, null, "x"]) {
    const p = page(t, [name()]);
    await p.submit();
    await p.answer(422, json, JSON.stringify({ errors: { Name: "x" }, o }));
    assert.deepEqual([p.f.failed(), p.f.error("Name"), p.values()], ["malformed response", "", "initial"], JSON.stringify(o));
  }
});

// The limit docs/forms.md names: a stay that keeps the values shows no
// failed submission, as a load of the page would. A block that renders the
// form again writes the initial values, which a control of the 422 page the
// visitor never changed shows then; one they changed since keeps its text,
// and one no block renders again keeps the submitted value.
test("after a 422 page and a stay that keeps the values, a control rendered again shows the initial value unless the visitor changed it", async (t) => {
  const { formMethods } = await import("../formRender.js");
  const input = (name) => h("input", { name, value: "ann" });
  const [changed, left, outside] = [input("Name"), input("Other"), input("Third")];
  const p = page(t, [outside, changed, left], { outcome: { name: "add", key: "", texts: { Name: ["ann"], Other: ["ann"] }, input: null } });
  changed.typeInto("bob", 3);
  await p.submit();
  await p.answer(204, { "X-Templstack-Stay": "keep" });
  assert.deepEqual([outside.value, changed.value, left.value], ["ann", "bob", "ann"], "nothing rendered again");
  const write = formMethods(p.ctx, (s) => s).formField;
  assert.ok(!write(p.f, "Name", "value", "").includes(" value="), "f.Field writes no value");
  morph(p.el, outside, null, [h("input", { name: "Name" }), h("input", { name: "Other" })]);
  assert.deepEqual([outside.value, changed.value, left.value], ["ann", "bob", ""]);
});
