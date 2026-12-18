// A page that reads a live resource and has a view with a form, shown for a
// failed submission while the browser renders views: its table, as the
// server writes it (browser/testdata/tablemembers.json, written by
// internal/render/tablemembers_test.go), carries members l, d and o, which
// the browser's reader takes whole: the generation, the form's descriptor,
// the outcome; releasing the table after the bind drops the descriptors and
// the outcome, not the generations, which later frames compare.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { formDescriptor, parseTable, releaseTable, takeTable } from "../signalTable.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";

const { table } = JSON.parse(readFileSync(new URL("../testdata/tablemembers.json", import.meta.url), "utf8"));
const token = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";

test("parseTable reads members l, d and o of the server's table", () => {
  const t = parseTable(table);
  assert.deepEqual([...t.live], [["posts.list", 7]]);
  assert.deepEqual([...t.descriptors], [["f", ["f", false, 0, null, ["Password"], null, null]]]);
  assert.deepEqual(t.outcome, { name: "f", key: "", texts: { Title: ["t"] }, input: { Title: "t", Password: "", Count: "3", Agree: false, Tags: [], Items: [] } });
  assert.deepEqual(t.resources.map(([name, args]) => [name, args]), [["posts.list", ["2"]], ["posts.list", ["3"]]]);
});

test("takeTable takes the three members from the page, and releaseTable keeps the generations", () => {
  const [state] = takeTable([makeDocument(h("body", {}, comment(`ts= ${token} ${table}`)))], token);
  assert.equal(state.problem, null);
  assert.deepEqual([...state.live], [["posts.list", 7]]);
  assert.deepEqual(formDescriptor("f"), ["f", false, 0, null, ["Password"], null, null]);
  assert.notEqual(state.outcome, null);
  releaseTable(state);
  assert.deepEqual([state.descriptors, state.outcome, state.problem], [null, null, "released"]);
  assert.deepEqual([...state.live], [["posts.list", 7]]);
  assert.deepEqual(formDescriptor("f"), ["f", false, 0, null, ["Password"], null, null], "descriptors stay for later renders");
});
