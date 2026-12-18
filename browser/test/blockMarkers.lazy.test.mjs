// The field bindings and the leave guard of renders in the browser load only
// with a module of generated code that writes them (ui/assets.go
// builderImports): the builder has no such methods before blockMarkers.js
// loads, and has them once it did.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";

const ctx = { table: {}, token: "T", signals: new Map() };
const methods = ["bindField", "bindAt", "guard"];

test("before blockMarkers.js loads, the builder has none of its methods", () => {
  const b = renderContext(ctx, null);
  for (const name of methods) assert.equal(b[name], undefined, name);
});

test("once blockMarkers.js loaded, the builder writes field bindings and leave guards", async () => {
  await import("../blockMarkers.js");
  const b = renderContext(ctx, null);
  for (const name of methods) assert.equal(typeof b[name], "function", name);
});
