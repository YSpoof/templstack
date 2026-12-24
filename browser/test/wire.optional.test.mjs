// The optional string, a page's *string parameter: descriptor "?t", null
// or a string (wireValues.js). Optionals of other scalars and at any depth:
// wire.optionals.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { decodeValue, parseCaptureType, parseValueType } from "../wireValues.js";

test("?t is the optional string, a capture and a value", () => {
  assert.deepEqual(parseCaptureType("?t"), { kind: "optional", value: { kind: "t" } });
  assert.deepEqual(parseValueType("?t"), { kind: "optional", value: { kind: "t" } });
});

test("an optional of anything but a scalar is refused", () => {
  for (const text of ["?", "??t", "?t?", "?[t]", "?{}", "?s", "?p", "[?]"]) assert.throws(() => parseCaptureType(text), Error, text);
});

test("an optional string decodes from null or a string, nothing else", () => {
  const type = parseCaptureType("?t");
  assert.equal(decodeValue(type, null), null);
  assert.equal(decodeValue(type, ""), "");
  assert.equal(decodeValue(type, "café"), "café");
  for (const bad of [undefined, 0, false, [], {}, ["x"]]) assert.throws(() => decodeValue(type, bad), /string expected/, JSON.stringify(bad));
});
