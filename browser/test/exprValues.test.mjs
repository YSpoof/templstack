// The helpers of expr.js for the integer types other than int, strings
// taken apart by runes and slices built by append and make, without Go;
// internal/transpile's run programs compare them with Go.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";

test("intN and uintN wrap as Go's sized integers", () => {
  assert.equal($.intN(8, 128n), -128n);
  assert.equal($.intN(8, -129n), 127n);
  assert.equal($.intN(32, 2n ** 31n), -(2n ** 31n));
  assert.equal($.uintN(8, -1n), 255n);
  assert.equal($.uintN(16, 65536n), 0n);
  assert.equal($.uintN(64, -1n), 2n ** 64n - 1n);
  assert.equal($.uintN(64, $.mul(2n ** 63n, 3n)), 2n ** 63n);
  assert.equal($.intN(64, 2n ** 63n), -(2n ** 63n));
});

test("make gives zero values and Go's panics", () => {
  assert.deepEqual($.make(3n, 0n), [0n, 0n, 0n]);
  assert.deepEqual($.make(0n, "", 5n), []);
  assert.throws(() => $.make(-1n, 0n), { name: "Panic", message: "runtime error: makeslice: len out of range" });
  assert.throws(() => $.make(2n, 0n, 1n), { name: "Panic", message: "runtime error: makeslice: cap out of range" });
  assert.throws(() => $.make(-1n, 0n, -2n), { message: "runtime error: makeslice: len out of range" });
});

test("min and max follow Go for integers, floats and strings", () => {
  assert.equal($.min(3n, -2n, 7n), -2n);
  assert.equal($.max(3n, -2n, 7n), 7n);
  assert.ok(Object.is($.min(-0, 0), -0));
  assert.ok(Object.is($.max(-0, 0), 0));
  assert.ok(Number.isNaN($.min(1, NaN)));
  assert.equal($.min("", "\u{1F600}"), "");
  assert.equal($.max("é", "e"), "é");
});

test("runes gives byte offsets and code points; fromRune Go's text", () => {
  assert.deepEqual($.runes("aé€😀"), [[0n, 97n], [1n, 233n], [3n, 8364n], [6n, 128512n]]);
  assert.deepEqual($.runes("\ud800x"), [[0n, 0xfffdn], [3n, 120n]]);
  assert.deepEqual($.runes(""), []);
  assert.equal($.fromRune(0x1f600n), "😀");
  assert.equal($.fromRune(0xdfffn), "�");
  assert.equal($.fromRune(0x110000n), "�");
  assert.equal($.fromRune(-1n), "�");
});
