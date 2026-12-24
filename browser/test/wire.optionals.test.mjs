// Optional values, *bool, *int, *float64 and *string: descriptor "?" and
// the scalar's letter at any depth, null or the scalar (wireValues.js), checked
// against the table the server reads too (browser/testdata/optionals.json;
// the Go side: internal/render/optionalvalues_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { decodeValue, encodeArgument, encodeValue, parseCaptureType, parseValueType } from "../wireValues.js";
import { sameValue } from "../reactive.js";

const table = JSON.parse(readFileSync(new URL("../testdata/optionals.json", import.meta.url), "utf8"));

test("the descriptors of the shared table parse exactly when valid", () => {
  for (const { value, valid } of table.descriptors) {
    let ok = true;
    try {
      parseValueType(value);
    } catch {
      ok = false;
    }
    assert.equal(ok, valid, value);
  }
});

test("the values of the shared table decode exactly when valid, and encode back", () => {
  for (const { type, value, valid } of table.values) {
    const t = parseValueType(type);
    let decoded;
    let ok = true;
    try {
      decoded = decodeValue(t, value);
    } catch {
      ok = false;
    }
    assert.equal(ok, valid, `${JSON.stringify(value)} as ${type}`);
    if (ok) assert.deepEqual(encodeValue(t, decoded), value, `${JSON.stringify(value)} as ${type}`);
  }
});

test("an optional is its scalar's type behind ?, a capture or a value", () => {
  assert.deepEqual(parseCaptureType("?b"), { kind: "optional", value: { kind: "b" } });
  assert.deepEqual(parseValueType("[?i]"), { kind: "slice", element: { kind: "optional", value: { kind: "i" } } });
  assert.deepEqual(parseCaptureType("s?f"), { kind: "signal", value: { kind: "optional", value: { kind: "f" } } });
});

test("an optional int decodes to a BigInt, a struct of optionals comes out frozen", () => {
  assert.equal(decodeValue(parseValueType("?i"), "-1"), -1n);
  const s = decodeValue(parseValueType("{A:?b,B:?i}"), { A: null, B: "9223372036854775807" });
  assert.deepEqual(s, { A: null, B: 9223372036854775807n });
  assert.ok(Object.isFrozen(s));
  assert.throws(() => encodeValue(parseValueType("?i"), 1), /int expected/);
  assert.throws(() => encodeValue(parseValueType("?b"), undefined), /bool expected/);
});

test("a procedure argument holds null for nil", () => {
  assert.equal(encodeArgument(null), null);
  assert.deepEqual(encodeArgument({ A: null, B: [null, 2n] }), { A: null, B: [null, "2"] });
});

test("a struct with nil fields equals one decoded anew, and nil is no false", () => {
  assert.ok(sameValue({ A: null }, { A: null }));
  assert.ok(sameValue([null, true], [null, true]));
  assert.ok(!sameValue({ A: null }, { A: false }));
  assert.ok(!sameValue(null, false));
  assert.ok(!sameValue(false, null));
  assert.ok(!sameValue([null], [0n]));
});
