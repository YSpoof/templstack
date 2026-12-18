// The optional string, a page's *string parameter: descriptor "?t", a
// capture only, null or a string (wire.js).
import { test } from "node:test";
import assert from "node:assert/strict";
import { decodeValue, parseCaptureType, parseValueType } from "../wire.js";

test("?t is a capture type, the optional string", () => {
  assert.deepEqual(parseCaptureType("?t"), { kind: "optional" });
});

test("an optional of anything but a string, or inside a value or a signal, is refused", () => {
  for (const text of ["?", "?i", "??t", "?t?", "[?t]", "{A:?t}", "s?t"]) assert.throws(() => parseCaptureType(text), Error, text);
  assert.throws(() => parseValueType("?t"), Error);
});

test("an optional string decodes from null or a string, nothing else", () => {
  const type = parseCaptureType("?t");
  assert.equal(decodeValue(type, null), null);
  assert.equal(decodeValue(type, ""), "");
  assert.equal(decodeValue(type, "café"), "café");
  for (const bad of [undefined, 0, false, [], {}, ["x"]]) assert.throws(() => decodeValue(type, bad), /string expected/, JSON.stringify(bad));
});
