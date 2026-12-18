// The helpers of expr.js that the typed links' bodies reach: panic of a
// string, strings.ContainsAny and strings.TrimPrefix; internal/transpile's
// run programs compare them with Go.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";

test("panic throws a Panic with the string", () => {
  assert.throws(() => $.panic("Post: parameter id"), (e) => e instanceof $.Panic && e.message === "Post: parameter id");
});

test("containsAny looks for each code point", () => {
  assert.equal($.containsAny("a/b", "/\\\x00"), true);
  assert.equal($.containsAny("nul\x00", "/\\\x00"), true);
  assert.equal($.containsAny("abc", "/\\\x00"), false);
  assert.equal($.containsAny("x😀", "😀"), true);
  assert.equal($.containsAny("abc", ""), false);
  assert.equal($.containsAny("", "a"), false);
});

test("trimPrefix removes the prefix once", () => {
  assert.equal($.trimPrefix("/a/b", "/"), "a/b");
  assert.equal($.trimPrefix("//a", "/"), "/a");
  assert.equal($.trimPrefix("a", "/"), "a");
  assert.equal($.trimPrefix("é😀", "é"), "😀");
  assert.equal($.trimPrefix("ab", ""), "ab");
});
