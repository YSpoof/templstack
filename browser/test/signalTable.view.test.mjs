// Member v of the signal table (design-page-views.md section 4): the page's
// view, which the server writes in development only, [FILE, PAYLOAD,
// READS], read strictly as the other members against the shared cases of
// testdata/signaltable.json, which the Go reader tests too
// (internal/render/table_test.go); its refused cases are in the shared
// "refused" list (signalTable.test.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { isViewName, parseTable, releaseTable, takeTable } from "../signalTable.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";

const data = JSON.parse(readFileSync(new URL("../testdata/signaltable.json", import.meta.url), "utf8"));
const { token } = data;

test("accepted tables give their page view, or none", () => {
  for (const c of data.accepted) {
    const v = c.table.v;
    assert.deepEqual(parseTable(c.data).view, v === undefined ? null : { file: v[0], payload: v[1], reads: v[2] }, c.name);
  }
  assert.ok(data.accepted.some((c) => c.table.v !== undefined));
  assert.ok(data.refused.filter((c) => c.name.startsWith("page view")).length >= 8);
});

test("a view's module name is view-, 24 lowercase hexadecimal digits, .js", () => {
  assert.ok(isViewName("view-0123456789abcdef01234567.js"));
  for (const name of ["view-0123456789ABCDEF01234567.js", "view-0123456789abcdef0123456.js", "./view-0123456789abcdef01234567.js", "code-0123456789abcdef01234567.js", "view-0123456789abcdef01234567.mjs", null]) {
    assert.ok(!isViewName(name), String(name));
  }
});

test("the page's table state holds the view until it is released", () => {
  const view = ["view-0123456789abcdef01234567.js", ["3"], []];
  const doc = makeDocument(h("body", {}, comment(`ts= ${token} ${JSON.stringify({ v: view })}`)));
  const [state] = takeTable([doc], token);
  assert.deepEqual(state.view, { file: view[0], payload: view[1], reads: view[2] });
  releaseTable(state);
  assert.equal(state.view, null);
  const [none] = takeTable([makeDocument(h("body", {}, comment(`ts= ${token} {}`)))], token);
  assert.equal(none.view, null);
});
