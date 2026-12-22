// The wire of a time limit declared on a shard, a resource, a procedure and
// a form (ui.TimeLimit): a shard's marker word and a resource's entry word
// limit=MS, a procedure entry's last member and a form's marker and
// descriptor member TIMELIMIT MS, 0 for none everywhere; nothing for the
// default, or null before a form's ACTION (ui.Action). No payload carries a negative number: a table written in an
// HTML comment escapes every "-" (CommentEscaper), which is JSON only
// inside a string.

import { test } from "node:test";
import assert from "node:assert/strict";
import { readShardMarker } from "../shardMarker.js";
import { resourceName } from "../resource.js";
import { markerEntry } from "../formRender.js";
import { parseTable } from "../signalTable.js";
import { noTimeLimit, procedureEntry, timeLimit, wordLimit } from "../policy.js";
import { bindForm } from "../form.js";
import { createOwner } from "../reactive.js";
import { h } from "./fakeDom.mjs";

test("a shard's limit word reads in its place and range", () => {
  assert.equal(readShardMarker("s.x 1 every=5000 limit=300 live=2 []").words.get("limit"), 300);
  assert.equal(readShardMarker("s.x 1 defer limit=0 []").words.get("limit"), 0);
  for (const spec of ["s.x 1 limit []", "s.x 1 limit=-1 []", "s.x 1 limit=2147483648 []", "s.x 1 live=1 limit=3 []", "s.x 1 limit=3 debounce=5 []"]) {
    assert.throws(() => readShardMarker(spec), Error, spec);
  }
});

test("a limit word's milliseconds: the default without it, none for 0", () => {
  assert.equal(wordLimit(undefined), timeLimit);
  assert.equal(wordLimit(null), timeLimit, "null before a form's action");
  assert.equal(wordLimit(0), noTimeLimit);
  assert.equal(wordLimit(300), 300);
});

test("a resource's entry takes the limit word between debounce and live", () => {
  for (const entry of [["r.x", "limit=300"], ["r.x", "debounce=5", "limit=0", "live"], ["r.x", "limit=2147483647", "live"]]) {
    assert.equal(resourceName(entry), "r.x", JSON.stringify(entry));
  }
  for (const entry of [["r.x", "limit=-1"], ["r.x", "limit=2147483648"], ["r.x", "live", "limit=3"], ["r.x", "limit=3", "debounce=5"], ["r.x", "limit=3", "limit=3"], ["r.x", "limit=01"]]) {
    assert.throws(() => resourceName(entry), Error, JSON.stringify(entry));
  }
});

test("a form's marker carries its limit last, with every list before it", () => {
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null, 120000], ""), ["f", 0, "", [], [], [], [], 120000]);
  assert.deepEqual(markerEntry(["f", true, 5, null, null, ["s"], null, 0], "k"), ["f", 5, "k", [], [], ["s"], [], 0]);
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null], ""), ["f"]);
  // Before an action: null for the default, 0 for none.
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null, null, "/"], ""), ["f", 0, "", [], [], [], [], null, "/"]);
  assert.deepEqual(markerEntry(["f", false, 0, null, null, null, null, 0, "/"], "k"), ["f", 0, "k", [], [], [], [], 0, "/"]);
});

test("a form descriptor of nine members holds null, the default, or a time limit before its action", () => {
  const table = (d) => JSON.stringify({ d: [d] });
  for (const limit of [null, 0, 300, 2 ** 31 - 1]) {
    assert.equal(parseTable(table(["f", false, 0, null, null, null, null, limit, "/"])).descriptors.get("f")[7], limit, String(limit));
  }
  for (const bad of [-1, -2, 2 ** 31, 1.5, "300", "null"]) {
    assert.throws(() => parseTable(table(["f", false, 0, null, null, null, null, bad, "/"])), Error, JSON.stringify(bad));
  }
});

test("a form descriptor of eight members holds a time limit", () => {
  const table = (d) => JSON.stringify({ d: [d] });
  assert.equal(parseTable(table(["f", false, 0, null, null, null, null, 300])).descriptors.get("f")[7], 300);
  assert.equal(parseTable(table(["f", false, 0, null, null, null, null, 0])).descriptors.get("f")[7], 0);
  for (const bad of [-1, -2, 2 ** 31, 1.5, "300", null]) {
    assert.throws(() => parseTable(table(["f", false, 0, null, null, null, null, bad])), Error, JSON.stringify(bad));
  }
});

test("a form marker whose limit is negative is malformed and skipped: 0 is none", (t) => {
  const skipped = [];
  const original = console.error;
  console.error = (...args) => skipped.push(args[0]);
  t.after(() => (console.error = original));
  for (const [value, ok] of [
    ['["f",0,"",[],[],[],[],300]', true],
    ['["f",0,"",[],[],[],[],0]', true],
    ['["f",0,"",[],[],[],[],-1]', false],
    ['["f",0,"",[],[],[],[],-2]', false],
  ]) {
    const before = skipped.length;
    const owner = createOwner(new Map());
    t.after(() => owner.dispose());
    bindForm(h("form", { method: "post" }), value, { forms: new Map(), owner, page: owner });
    assert.equal(skipped.length === before, ok, value);
  }
});

// The tables of internal/render/limitcomment_test.go as a page writes them
// in its table comment: their text is JSON, whose escapes JSON.parse
// decodes; no limit reads as none, a negative number is refused.
const procedureComment =
  '{"s":[[3,"=","ab.1",[["a","drop",0],["b","overlap",180000],["c","queue",[],["s"],0],["d","overlap",["sh"],0],["e","latest",2147483647],["f","drop"]]]]}';
const formComment = '{"d":[["f",false,0,null,null,null,null,0],["g",false,0,null,null,null,null,300],["h",false,0,null,null,null,null]]}';
const actionComment =
  '{"d":[["fa",false,0,null,null,null,null,0,"/a\\u002db"],["ga",false,0,null,null,null,null,null,"/"],["ha",false,0,null,null,null,null,300,"/x?y=\\u002d1"]]}';

test("a table comment's forms with an action read their limit: none, the default, declared", () => {
  const descriptors = parseTable(actionComment).descriptors;
  assert.deepEqual(
    ["fa", "ga", "ha"].map((name) => wordLimit(markerEntry(descriptors.get(name), "").at(7))),
    [noTimeLimit, timeLimit, 300],
  );
  assert.deepEqual(
    ["fa", "ga", "ha"].map((name) => descriptors.get(name)[8]),
    ["/a-b", "/", "/x?y=-1"],
  );
});

test("a table comment's procedures and forms without a limit read as none", () => {
  assert.doesNotThrow(() => parseTable(procedureComment));
  const [, , , entries] = JSON.parse(procedureComment).s[0];
  assert.deepEqual(
    entries.map((e) => procedureEntry(e).limit),
    [noTimeLimit, 180000, noTimeLimit, noTimeLimit, 2 ** 31 - 1, timeLimit],
  );
  const descriptors = parseTable(formComment).descriptors;
  assert.deepEqual([...descriptors.keys()], ["f", "g", "h"]);
  assert.equal(wordLimit(markerEntry(descriptors.get("f"), "").at(7)), noTimeLimit);
  assert.equal(wordLimit(markerEntry(descriptors.get("g"), "").at(7)), 300);
  // The defect: a negative limit escaped in a comment is not JSON.
  assert.throws(() => JSON.parse('[["a","drop",\\u002d1]]'), SyntaxError);
  for (const bad of [-1, -2, 1.5, 2 ** 31]) {
    assert.throws(() => procedureEntry(["a", "drop", bad]), /procedure expected/, String(bad));
  }
});

// The tables of internal/render/formdeschooklimit_test.go: a direct form's
// hook limit (ui.DirectUpload's HookLimit) is the tenth member, read as a
// form's own limit is; a malformed one fails the table.
const hookComment = '{"d":[["fh",false,0,["Cover"],null,null,null,null,null,0],["gh",false,0,["Cover"],null,null,null,300,"/a",120000]]}';

test("a table comment's direct forms read their hook limit: none, declared", () => {
  const descriptors = parseTable(hookComment).descriptors;
  assert.deepEqual(
    ["fh", "gh"].map((name) => wordLimit(markerEntry(descriptors.get(name), "").at(9))),
    [noTimeLimit, 120000],
  );
  assert.deepEqual(
    ["fh", "gh"].map((name) => markerEntry(descriptors.get(name), "").slice(7, 9)),
    [
      [null, null],
      [300, "/a"],
    ],
  );
  for (const bad of ["-1", "1.5", "2147483648", '"5"', "null", "5,1"]) {
    assert.throws(() => parseTable(`{"d":[["f",false,0,["Cover"],null,null,null,null,null,${bad}]]}`), /malformed form descriptor/, bad);
  }
  for (const bad of ['-1,null,5', 'null,"a",5', "null,1,5"]) {
    assert.throws(() => parseTable(`{"d":[["f",false,0,["Cover"],null,null,null,${bad}]]}`), /malformed form descriptor/, bad);
  }
});
