// The helpers of the mapped calls (expr.js) on the boundaries of their
// scenarios, without Go; internal/coherence compares them with Go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as $ from "../expr.js";
import { linear } from "./linear.mjs";

test("prefix, suffix and substring tests", () => {
  assert.equal($.hasPrefix("😀a", "😀"), true);
  assert.equal($.hasPrefix("a", ""), true);
  assert.equal($.hasSuffix("a😀", "😀"), true);
  assert.equal($.hasSuffix("a", "b"), false);
  assert.equal($.contains("abc", ""), true);
  assert.equal($.contains("😀", "x"), false);
});

test("index counts UTF-8 bytes", () => {
  assert.equal($.index8("é😀,5", ","), 6n);
  assert.equal($.index8("abc", ""), 0n);
  assert.equal($.index8("😀", "x"), -1n);
  assert.equal($.index8("", ""), 0n);
});

test("replaceAll inserts the new text as it is", () => {
  assert.equal($.replaceAll("a", "a", "$&$&"), "$&$&");
  assert.equal($.replaceAll("aaa", "aa", "b"), "ba");
  assert.equal($.replaceAll("a😀", "", "-"), "-a-😀-");
  assert.equal($.replaceAll("", "", "-"), "-");
  assert.equal($.replaceAll("1.234,56", ".", ""), "1234,56");
});

test("split and join", () => {
  assert.deepEqual($.split("é😀", ""), ["é", "😀"]);
  assert.deepEqual($.split("", ","), [""]);
  assert.deepEqual($.split("", ""), []);
  assert.deepEqual($.split("a,b,", ","), ["a", "b", ""]);
  assert.equal($.join(["1", "", "😀"], "."), "1..😀");
  assert.equal($.join([], "."), "");
});

test("trimSpace removes Go's white space and keeps U+FEFF", () => {
  assert.equal($.trimSpace("\u0085a\u3000"), "a");
  assert.equal($.trimSpace("\ufeffa "), "\ufeffa");
  assert.equal($.trimSpace(" \t\n\v\f\r\u00a0\u1680\u2000\u200a\u2028\u2029\u202f\u205f"), "");
  assert.equal($.trimSpace("\u200ba\u200b"), "\u200ba\u200b"); // zero width space is no space
});

// A regular expression anchored at the end took 1.65 s for 40000 inner
// spaces and grows with their square, about 40 s for 200000; the scan takes
// under a millisecond.
test("trimSpace is linear in the spaces inside the text", (t) => {
  t.diagnostic(linear(4000, (n) => {
    const inner = "a" + " ".repeat(n) + "b";
    const text = " 　" + inner + "\u0085\t";
    assert.equal($.trimSpace(text), inner);
    return () => $.trimSpace(text);
  }));
});

test("itoa", () => {
  assert.equal($.itoa(-9223372036854775808n), "-9223372036854775808");
  assert.equal($.itoa(0n), "0");
});

test("formatBool", () => {
  assert.equal($.formatBool(true), "true");
  assert.equal($.formatBool(false), "false");
});

test("parseInteger", () => {
  assert.deepEqual($.parseInteger("-007"), { Value: -7n, OK: true });
  assert.deepEqual($.parseInteger("+5"), { Value: 5n, OK: true });
  assert.deepEqual($.parseInteger("9223372036854775807"), { Value: 9223372036854775807n, OK: true });
  assert.deepEqual($.parseInteger("-9223372036854775808"), { Value: -9223372036854775808n, OK: true });
  for (const s of ["", "+", "-", " 1", "1 ", "1_000", "0x10", "١", "9223372036854775808", "-9223372036854775809", "1.5"]) {
    assert.deepEqual($.parseInteger(s), { Value: 0n, OK: false }, JSON.stringify(s));
  }
});

test("parseDecimal reads every row of the shared table", () => {
  const { cases } = JSON.parse(readFileSync(new URL("../testdata/decimals.json", import.meta.url), "utf8"));
  assert.ok(cases.length >= 100);
  for (const { text, places, value, ok } of cases) {
    assert.deepEqual($.parseDecimal(text, BigInt(places)), { Value: BigInt(value), OK: ok }, JSON.stringify([text, places]));
  }
});
