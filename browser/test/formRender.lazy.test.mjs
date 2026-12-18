// The forms and raw HTML of renders in the browser load only with a module
// of generated code that writes them (ui/assets.go builderImports): the
// builder has no form methods before formRender.js loads, and every one of
// them, and f.Values and f.At translated, once it did.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";
import * as $ from "../expr.js";

const ctx = { table: {}, token: "T", signals: new Map(), view: { location: { pathname: "/", search: "" } } };
const methods = ["formAttrs", "formField", "errorFor", "raw"];

test("before formRender.js loads, the builder has no form methods", () => {
  const b = renderContext(ctx, null);
  for (const name of methods) assert.equal(b[name], undefined, name);
});

test("once formRender.js loaded, the builder writes forms and raw HTML, and f.Values and f.At run", async () => {
  await import("../formRender.js");
  const b = renderContext(ctx, null);
  for (const name of methods) assert.equal(typeof b[name], "function", name);
  assert.equal(b.raw("<b>x</b>"), "<b>x</b>");
  const form = { name: "signup", key: "", outcome: () => null, at: (key) => ({ name: "signup", key }) };
  assert.deepEqual($.formValues(form, { a: 1 }, "x"), { a: 1 });
  assert.deepEqual($.formAt(form, "k"), { name: "signup", key: "k" });
});
