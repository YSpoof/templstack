// Resource keys (add-resources): the browser's key of a read equals the key
// of the arguments the server writes in a table entry for the same values,
// over browser/testdata/resourcekeys.json, whose args the Go test
// (internal/render/resourcekeys_test.go) pins to render.EncodeArgs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { keyOf } from "../signalTable.js";
import { decodeValue, encodeArgument, parseValueType } from "../wireValues.js";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/resourcekeys.json", import.meta.url), "utf8"));

// reversed builds v anew with the keys of every object in reverse order, as
// translated code may build a struct.
const reversed = (v) => {
  if (Array.isArray(v)) return v.map(reversed);
  if (v !== null && typeof v === "object") return Object.fromEntries(Object.keys(v).reverse().map((name) => [name, reversed(v[name])]));
  return v;
};

test("the browser's key of the values equals the key of the server's arguments", () => {
  assert.ok(cases.length >= 8);
  for (const c of cases) {
    const server = JSON.parse(c.args);
    const values = c.types.map((type, i) => reversed(decodeValue(parseValueType(type), server[i])));
    assert.equal(keyOf(values.map(encodeArgument)), keyOf(server), c.name);
  }
});

test("keyOf sorts the keys of every object and keeps the order of arrays", () => {
  assert.equal(keyOf([{ b: "1", a: [{ d: true, c: "x" }] }, ["2", "1"]]), '[{"a":[{"c":"x","d":true}],"b":"1"},["2","1"]]');
  assert.notEqual(keyOf(["1"]), keyOf([1]), "a string and a number stay apart");
});
