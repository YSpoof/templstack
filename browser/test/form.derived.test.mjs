// A derived value over a form ({{ d := rx.Derived(ctx, f.Error("Name")) }}):
// its captures hold the form as a marker's do, [NAME, ERRORS] or
// [NAME, KEY, ERRORS] inline and a reference in the page's signal table, and
// it follows the form's state as a marker that reads the form does.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";
import { EditEvent, FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";
import "./fakeDomExtra.mjs"; // a control's form
import "../formRender.js"; // f.Values, as a module that calls it imports it
import * as $ from "../expr.js";

// The translated Derived expressions, and the marker's d.Get().
const exprs = {
  d: [
    [(f) => f.error("Name"), ["F"]],
    [(f) => `${f.pending()}/${f.failed()}`, ["F"]],
    [(n, f) => $.itoa($.formValues(f, { Count: 5n }, "{Count:i}").Count + n.get()), ["si", "F"]],
    [(d) => d.get(), ["st"]],
  ],
};

/** entries are the derived entries over the form capture f. */
const entries = (f, count) => [
  [1, "=", "d.0", [f]],
  [2, "=", "d.1", [f]],
  [3, "=", "d.2", [count, f]],
];

/**
 * page starts a page with the instance key of a form ("" for the form
 * itself), which shows errors, and a text for each derived value over it;
 * table puts the entries in the signal table, with input the input its
 * failed submission gives back.
 */
const page = (t, { key = "", errors = {}, table = false, input = null } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => (globalThis.FormData = original));
  const name = key === "" ? ["edit"] : ["edit", key];
  const shown = [errors.Name ?? "", "false/", input === null ? "6" : String(Number(input.Count) + 1)];
  const inline = entries([...name, errors], [0, "i", "1"]);
  const texts = shown.map((text, i) => h("p", {}, comment(`ts$ d.3 ${JSON.stringify([table ? [i + 1] : inline[i]])}`), text, comment("/ts$")));
  const field = h("input", { name: "Name", value: "x" });
  const el = h("form", { method: "post", "data-ts-form": JSON.stringify(key === "" ? name : ["edit", 0, key]) }, field, ...texts);
  const members = { s: [[0, "i", "1"], ...entries(key === "" ? "edit" : name, [0])], f: [[...name, errors]] };
  if (input !== null) members.o = [["edit", key, {}, input]];
  const carried = table ? [comment(`ts= ${testToken} ${JSON.stringify(members)}`)] : [];
  const doc = makeDocument(h("html", {}, h("body", {}, el, ...carried)));
  withWindow(doc, "http://localhost/edit");
  const requests = [];
  const fetch = () => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push((...args) => resolve(response(...args)));
    return promise;
  };
  const owner = start(doc, exprs, { fetch });
  t.after(() => owner.dispose());
  return { el, field, requests, texts: () => texts.map((p) => p.textContent) };
};

for (const key of ["", "k"]) {
  for (const table of [false, true]) {
    test(`a derived value follows the form's state (key "${key}", ${table ? "table" : "inline"})`, async (t) => {
      const reported = captureErrors(t);
      const p = page(t, { key, table, errors: { Name: "is required" } });
      assert.deepEqual(p.texts(), ["is required", "false/", "6"]);
      p.el.dispatchEvent(new SubmitEvent());
      await settle();
      assert.equal(p.texts()[1], "true/", "pending");
      p.requests[0](422, json, '{"errors":{"Name":"is taken"}}');
      await settle();
      await settle();
      assert.deepEqual(p.texts(), ["is taken", "false/", "6"], "the answer's errors, in place");
      p.el.dispatchEvent(new EditEvent("input", p.field));
      await settle();
      assert.deepEqual(p.texts(), ["", "false/", "6"], "an edit clears the error");
      p.el.dispatchEvent(new SubmitEvent());
      await settle();
      p.requests[1](500);
      await settle();
      await settle();
      assert.deepEqual(p.texts(), ["", "false/status 500", "6"], "a failed request");
      assert.deepEqual(reported.filter(([m]) => /binding|computed/.test(String(m))), []);
    });
  }
}

test("a derived value over Values reads the submission the page shows", (t) => {
  const reported = captureErrors(t);
  const p = page(t, { key: "k", table: true, errors: { Name: "is taken" }, input: { Count: "41" } });
  assert.deepEqual(p.texts(), ["is taken", "false/", "42"]);
  assert.deepEqual(reported, []);
});

// Each failed submission shown in place gives its own input: a derived value
// over Values follows the second 422 with no other state of its own
// changing, and keeps the first while the second is under way
// (docs/forms.md: the failed submission shows until an answer shows another
// state).
test("a derived value over Values follows each failed submission in place", async (t) => {
  const reported = captureErrors(t);
  const p = page(t, { key: "k", table: true, errors: { Name: "is taken" }, input: { Count: "41" } });
  const refused = (count) => JSON.stringify({ errors: { Name: "is taken" }, o: [["edit", "k", {}, { Count: count }]] });
  assert.equal(p.texts()[2], "42");
  p.el.dispatchEvent(new SubmitEvent());
  await settle();
  assert.equal(p.texts()[2], "42", "while the second submission is under way");
  p.requests[0](422, json, refused("70"));
  await settle();
  await settle();
  assert.equal(p.texts()[2], "71", "the second failure's input");
  p.el.dispatchEvent(new SubmitEvent());
  await settle();
  p.requests[1](422, json, refused("8"));
  await settle();
  await settle();
  assert.equal(p.texts()[2], "9", "the third failure's input");
  assert.deepEqual(reported.filter(([m]) => /binding|computed/.test(String(m))), []);
});
