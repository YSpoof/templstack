// The address a view navigation sends its request to, and the path
// parameters it reads there, in a tree whose addresses end in a slash
// (navigateView.js addressOf, readParams), as the route handler's form step
// answers and its mux reads them. browser/testdata/slashpaths.json holds
// the cases both sides must agree on, rows [PATTERN, PATH, ADDRESS | null,
// PARAMS | null]: PATTERN as the page list writes it, PATH a canonical
// escaped path of its page, ADDRESS the one the server answers without a
// redirect (null where the browser leaves the navigation to the server),
// PARAMS the values read there, a string per {} and a list per {...}.
// examples/slash reads the same file.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { addressOf, readParams } from "../navigateView.js";
import { parseCaptureType } from "../wireValues.js";

const rows = JSON.parse(readFileSync(new URL("../testdata/slashpaths.json", import.meta.url), "utf8"));

/** kinds gives the capture types the browser reads for each wildcard. */
const kinds = { "{}": [parseCaptureType("t")], "{...}": [parseCaptureType("[t]")] };
const typesOf = (pattern) => pattern.split("/").flatMap((part) => kinds[part] ?? []);

test("every case of slashpaths.json goes to the address and reads the parameters the table says", () => {
  for (const [pattern, path, address, params] of rows) {
    assert.equal(addressOf(path, pattern, true), address, `${pattern} ${path}`);
    if (address !== null) assert.deepEqual(readParams(pattern, address, typesOf(pattern)), params, `${pattern} ${address}`);
  }
});

test("slashpaths.json holds both forms of a page's address, a tail and a file's", () => {
  assert.ok(rows.some(([, path, address]) => path !== address && address !== null));
  assert.ok(rows.some(([pattern]) => pattern.endsWith("{...}")));
  assert.ok(rows.some(([, , address]) => address === null));
});

test("outside a slash tree the address has no final slash, the root's aside, and reads the same parameters", () => {
  for (const [pattern, path, address, params] of rows) {
    const without = path === "/" ? "/" : path.replace(/\/$/, "");
    assert.equal(addressOf(path, pattern, false), without, `${pattern} ${path}`);
    if (address !== null) assert.deepEqual(readParams(pattern, without, typesOf(pattern)), params, `${pattern} ${without}`);
  }
});
