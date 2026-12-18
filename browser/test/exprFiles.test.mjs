// $.file and $.files (expr.js): the addresses of files of sets that the
// modules of generated code register as they load.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";

test("a registered identity gives the server's address", () => {
  $.files({ "0123456789abcdef": "/static/0123456789abcdef01234567/logo.png" });
  assert.equal($.file("0123456789abcdef"), "/static/0123456789abcdef01234567/logo.png");
});

test("modules add to one table; a later address replaces an earlier one", () => {
  $.files({ aaaaaaaaaaaaaaaa: "/a/1/x.css" });
  $.files({ bbbbbbbbbbbbbbbb: "/b/y%20z.png", aaaaaaaaaaaaaaaa: "/a/2/x.css" });
  assert.equal($.file("aaaaaaaaaaaaaaaa"), "/a/2/x.css");
  assert.equal($.file("bbbbbbbbbbbbbbbb"), "/b/y%20z.png");
});

test("an identity no module registered throws", () => {
  assert.throws(() => $.file("ffffffffffffffff"), /the file ffffffffffffffff is not registered/);
  assert.throws(() => $.file("toString"), /not registered/);
});
