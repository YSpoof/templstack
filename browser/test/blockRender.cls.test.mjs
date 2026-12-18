// class={ ... } in the browser (design-components-complete.md 2.1): the
// builder writes o += b.cls([[name, on], ...]), the whole attribute, for
// the items of the braces flattened at generation: a string item is
// [x, true], a []string item ...s.map((n) => [n, true]), templ.KV(k, v) is
// [k, v], templ.Classes(...) its items in place. The cases of
// browser/testdata/classes.json are rx/ref's TestClassAttributeTwins, which
// holds them to templ's generated code: the bytes must be the same.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/classes.json", import.meta.url), "utf8"));

// pairs flattens items as the generator does.
const pairs = (items) =>
  items.flatMap((item) => {
    if (item.s !== undefined) return [[item.s, true]];
    if (item.ss !== undefined) return item.ss.map((n) => [n, true]);
    if (item.kv !== undefined) return [item.kv];
    return pairs(item.classes);
  });

const b = renderContext({ table: {}, token: "T", signals: new Map() }, null);

for (const c of cases) {
  test(`cls: ${c.name}`, () => {
    assert.equal(`<p${b.cls(pairs(c.items))}></p>`, c.server);
  });
}
