// The path parameters a view navigation reads in the browser
// (navigateView.js readParam, readParams), as the generated readers read
// them on the server (templstackString, templstackInt, templstackRest).
// browser/testdata/params.json holds the cases both sides must agree on,
// rows [KIND, ESCAPED, VALUE | null]: ESCAPED is a canonical escaped
// segment (for []string the segments a final {...} covers, joined by
// slashes), VALUE what the reader gives in a payload's form (an int as its
// text), null for a refusal. A Go test reads the same file.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { readParam, readParams } from "../navigateView.js";
import { parseCaptureType } from "../wireValues.js";

const rows = JSON.parse(readFileSync(new URL("../testdata/params.json", import.meta.url), "utf8"));

test("every case of params.json reads as the table says", () => {
  assert.ok(rows.length > 0);
  for (const [kind, escaped, value] of rows) assert.deepEqual(readParam(kind, escaped), value, `${kind} ${JSON.stringify(escaped)}`);
});

test("params.json covers each kind, read and refused", () => {
  for (const kind of ["string", "int", "[]string"]) {
    assert.ok(rows.some(([k, , v]) => k === kind && v !== null), kind);
    assert.ok(rows.some(([k, , v]) => k === kind && v === null), kind);
  }
});

test("the browser refuses what it is not sure of, and the server navigation runs: escapes of no UTF-8, an unknown kind", () => {
  for (const escaped of ["%FF", "%C3", "a%E9"]) {
    assert.equal(readParam("string", escaped), null, escaped);
    assert.equal(readParam("[]string", `x/${escaped}`), null, escaped);
  }
  assert.equal(readParam("bool", "true"), null);
  assert.equal(readParam(null, "a"), null);
});

test("readParams reads a path's wildcards in pattern order by the view's capture types", () => {
  const types = (...texts) => texts.map(parseCaptureType);
  assert.deepEqual(readParams("/rows/{}", "/rows/500", types("i")), ["500"]);
  assert.deepEqual(readParams("/{}/x/{}", "/caf%C3%A9/x/-3", types("t", "i")), ["café", "-3"]);
  assert.deepEqual(readParams("/files/{...}", "/files/a/b%20c", types("[t]")), [["a", "b c"]]);
  assert.deepEqual(readParams("/files/{...}", "/files", types("[t]")), [[]]);
  assert.deepEqual(readParams("/", "/", types()), []);
  assert.deepEqual(readParams("/small", "/small", types()), []);
  assert.equal(readParams("/rows/{}", "/rows/01", types("i")), null);
  assert.equal(readParams("/rows/{}", "/rows/x", types("i")), null);
  // Types that do not fit the pattern: the server decides.
  assert.equal(readParams("/rows/{}", "/rows/5", types()), null);
  assert.equal(readParams("/rows/{}", "/rows/5", types("i", "t")), null);
  assert.equal(readParams("/rows/{}", "/rows/5", types("[t]")), null);
  assert.equal(readParams("/files/{...}", "/files/a", types("t")), null);
  assert.equal(readParams("/rows/{}", "/rows/5", types("b")), null);
  assert.equal(readParams("/rows/{}", "/rows/5", types("f")), null);
});

test("an optional string, last, is read from the route's two patterns: absent null, present read as a string", () => {
  const types = (...texts) => texts.map(parseCaptureType);
  assert.deepEqual(readParams("/docs", "/docs", types("?t")), [null]);
  assert.deepEqual(readParams("/docs/{}", "/docs/en", types("?t")), ["en"]);
  assert.deepEqual(readParams("/docs/{}", "/docs/caf%C3%A9%20%3F%23", types("?t")), ["café ?#"]);
  assert.deepEqual(readParams("/docs/{}", "/docs/pt-BR/", types("?t")), ["pt-BR"]);
  assert.deepEqual(readParams("/{}/x/{}", "/a/x/b", types("t", "?t")), ["a", "b"]);
  assert.deepEqual(readParams("/{}/x", "/a/x", types("t", "?t")), ["a", null]);
  // Refused as the server's reader refuses a string: the server decides.
  for (const path of ["/docs/a%2Fb", "/docs/%2E", "/docs/%2E%2E", "/docs/a%5Cb", "/docs/a%00b", "/docs/%FF"]) {
    assert.equal(readParams("/docs/{}", path, types("?t")), null, path);
  }
  // Only an optional last parameter may be left out.
  assert.equal(readParams("/docs", "/docs", types("t")), null);
  assert.equal(readParams("/x/{}", "/x/a", types("?t", "t")), null);
  assert.equal(readParams("/docs", "/docs", types("?t", "?t")), null);
});
