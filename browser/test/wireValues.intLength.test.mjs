// An int's text is the visitor's where it comes from an address (a path
// parameter, navigateView.js readParam; URL state, urlQuery.js), a storage
// key or an event's detail. No int of 64 bits has more than 20 characters
// ("-9223372036854775808"): a longer text is refused by its length, never
// parsed as a BigInt first, whose cost grows with the text (about 0.3 s per
// million digits, twice in isIntText).
import { test } from "node:test";
import assert from "node:assert/strict";
import { decodeValue, isIntText } from "../wireValues.js";

/**
 * parses runs fn and returns the lengths of the texts BigInt was called
 * with meanwhile.
 */
const parses = (fn) => {
  const real = globalThis.BigInt;
  const lengths = [];
  const spy = (value) => {
    if (typeof value === "string") lengths.push(value.length);
    return real(value);
  };
  spy.asIntN = real.asIntN;
  globalThis.BigInt = spy;
  try {
    fn();
  } finally {
    globalThis.BigInt = real;
  }
  return lengths;
};

const long = "9".repeat(100_000);

test("isIntText refuses a text longer than any int64 without parsing it", () => {
  let result;
  const lengths = parses(() => (result = [isIntText(long), isIntText(`-${long}`), isIntText("1".repeat(21))]));
  assert.deepEqual(result, [false, false, false]);
  assert.deepEqual(lengths, []);
});

test("decodeValue refuses an int longer than any int64 without parsing it", () => {
  const lengths = parses(() => {
    for (const text of [long, `-${long}`, "1".repeat(21)]) {
      assert.throws(() => decodeValue({ kind: "i" }, text), /int out of 64-bit range/);
    }
  });
  assert.deepEqual(lengths, []);
});

test("the ints at the ends of 64 bits still read, the ones beyond do not", () => {
  for (const text of ["9223372036854775807", "-9223372036854775808", "0", "-1"]) {
    assert.equal(isIntText(text), true, text);
    assert.equal(decodeValue({ kind: "i" }, text), BigInt(text), text);
  }
  for (const text of ["9223372036854775808", "-9223372036854775809", "99999999999999999999"]) {
    assert.equal(isIntText(text), false, text);
    assert.throws(() => decodeValue({ kind: "i" }, text), /int out of 64-bit range/, text);
  }
});
