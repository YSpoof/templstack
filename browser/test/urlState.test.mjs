// URL state (add-url-state): the query rule of testdata/query.json, shared
// with the server (internal/render/query_test.go), and which navigations
// change only URL state (testdata/urlstate.json).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { onlyUrlState, queryText, readFlag, readQuery, valueText, writeFlag, writeQuery } from "../urlQuery.js";
import { decodeValue, parseValueType } from "../wireValues.js";

const table = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));

// initialOf reads a value of the table, in its text form, as a value of
// typeText.
const initialOf = (typeText, text) => (typeText === "b" ? text === "true" : decodeValue(parseValueType(typeText), text));

test("query values are read and written by the shared table", () => {
  const { parse, write, flag, ...rest } = table("query.json");
  assert.deepEqual(Object.keys(rest), []);
  assert.ok(flag.length >= 10);
  for (const c of flag) {
    assert.deepEqual(Object.keys(c).sort(), ["key", "query", "value", "why"]);
    assert.equal(readFlag(c.query, c.key), c.value, `flag, ${c.why}: ${c.query.slice(0, 40)}`);
  }
  assert.ok(parse.length >= 40 && write.length >= 10);
  for (const c of parse) {
    assert.deepEqual(Object.keys(c).sort(), ["initial", "key", "query", "type", "value", "why"]);
    const got = readQuery(c.query, c.key, c.type, initialOf(c.type, c.initial));
    assert.equal(valueText(c.type, got), c.value, `${c.why}: ${c.query}`);
  }
  for (const c of write) {
    assert.deepEqual(Object.keys(c).sort(), ["text", "type", "value", "why"]);
    assert.equal(queryText(c.value), c.text, c.why);
  }
});

test("navigations that change only URL state follow the shared table", () => {
  const { cases, ...rest } = table("urlstate.json");
  assert.deepEqual(Object.keys(rest), []);
  for (const c of cases) {
    assert.deepEqual(Object.keys(c).sort(), ["current", "destination", "keys", "only", "why"]);
    assert.equal(onlyUrlState(new URL(c.destination), new URL(c.current), c.keys), c.only, c.why);
  }
  for (const verdict of [true, false]) assert.ok(cases.filter((c) => c.only === verdict).length >= 5);
});

test("a write sets a key in place, appends it, or removes it, and keeps the rest", () => {
  assert.equal(writeQuery("sort=new", "q", "go"), "sort=new&q=go");
  assert.equal(writeQuery("q=a&sort=new&q=b", "q", "go"), "q=go&sort=new");
  assert.equal(writeQuery("q=a&sort=new&q=b", "q", null), "sort=new");
  assert.equal(writeQuery("x=%ZZ&q=a", "q", "b"), "x=%ZZ&q=b", "a skipped pair keeps its text");
  assert.equal(writeQuery("", "q", null), "");
});

// Scenarios "Open", "Close" and "A value is kept".
test("a presence flag writes key= when true, leaves a pair that reads true, and removes the key when false", () => {
  for (const [query, on, want] of [
    ["", true, "add="],
    ["sort=new", true, "sort=new&add="],
    ["add=1&sort=new", true, "add=1&sort=new"],
    ["add", true, "add"],
    ["add&sort=new&add=1", true, "add=&sort=new"],
    ["sort=new&add=", false, "sort=new"],
    ["add=1&add=2&b", false, "b"],
    ["b", false, "b"],
  ]) {
    assert.equal(writeFlag(query, "add", on), want, `${query} set ${on}`);
  }
});

// A query is the visitor's, of any length the server lets through (a
// megabyte): reading a key walks it once, without a call per character.
test("a long query is read without encoding it character by character", (t) => {
  const encode = t.mock.method(TextEncoder.prototype, "encode");
  const query = `${"k=v+w&".repeat(20000)}page=7&name=a%C3%A9+b`;
  assert.equal(readQuery(query, "page", "i", 1n), 7n);
  assert.equal(readQuery(query, "name", "t", ""), "aé b");
  assert.ok(encode.mock.callCount() <= 4, `${encode.mock.callCount()} calls of TextEncoder.encode`);
  // Text that is no URL's (not ASCII) still reads as before.
  assert.equal(readQuery("name=é+%C3%A9", "name", "t", ""), "é é");
});
