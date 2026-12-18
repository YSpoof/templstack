// browser/format.js against browser/testdata/format.json, the table
// format/format_test.go checks the Go side of.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as format from "../format.js";
import * as $ from "../expr.js";
import { argument, kinds } from "./formatCheck.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/format.json", import.meta.url), "utf8"));

test("every twin gives the table's text", () => {
  for (const { call, args, want } of table.cases) {
    const values = args.map((a, i) => argument(kinds[call][i], a));
    assert.equal(format[call](...values), want, `${call}${JSON.stringify(args)}`);
  }
});

test("every call of the table is a twin, and expr.js exposes each", () => {
  const calls = new Set(table.cases.map((c) => c.call));
  assert.deepEqual([...calls].sort(), Object.keys(kinds).sort());
  assert.deepEqual(Object.keys(format).sort(), Object.keys(kinds).sort());
  for (const name of calls) assert.equal($[name], format[name], name);
});

test("case mapping never calls toUpperCase or toLowerCase", () => {
  const source = readFileSync(new URL("../format.js", import.meta.url), "utf8");
  const calls = source.split("\n").filter((line) => /\.to(Upper|Lower)Case\(/.test(line) && !line.trim().startsWith("*"));
  // templ.URL's scheme check folds with toLowerCase, on purpose (see url).
  assert.deepEqual(calls.map((l) => l.trim()), [
    'return schemes.has(s.slice(0, colon).replace(/ſ/g, "s").toLowerCase()) ? s : "about:invalid#TemplFailedSanitizationURL";',
  ]);
});
