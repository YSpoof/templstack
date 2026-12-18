// The builder's reactive attributes (b.attr, b.attrValue) take the names
// the server's rx.Attr takes (checkAttrName in rx/ref/forms.go, mayBind in
// bind.js; browser/testdata/names.json boundAttributes pins both): where
// the server's render panics, the browser's throws, and writes nothing. The
// generator refuses most of these names in a template, but not one that is
// no attribute name at all (a space, =, >, a quote), which would otherwise
// be written as the author spelled it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";

const { boundAttributes } = JSON.parse(readFileSync(new URL("../testdata/names.json", import.meta.url), "utf8"));

const table = { ab: [[(v) => v, ["t"]]] };
const b = renderContext({ table, token: "T", signals: new Map() }, null);

test("a name rx.Attr takes is written, one it refuses throws", () => {
  assert.ok(boundAttributes.some((c) => c.valid) && boundAttributes.some((c) => !c.valid));
  for (const { value: name, valid } of boundAttributes) {
    if (valid) {
      assert.ok(b.attrValue(name, false, "v").startsWith(` ${name}=`), name);
      assert.ok(b.attr(name, false, "ab.0", ["v"]).startsWith(` ${name}=`), name);
      continue;
    }
    assert.throws(() => b.attrValue(name, false, "v"), /rx\.Attr/, JSON.stringify(name));
    assert.throws(() => b.attrValue(name, false, true), /rx\.Attr/, JSON.stringify(name));
    assert.throws(() => b.attr(name, false, "ab.0", ["v"]), /rx\.Attr/, JSON.stringify(name));
  }
});

test("a name that would change the element's structure is never written", () => {
  for (const name of ["a b", "x=y", "a>", 'a"b', "a'b", "a/b", "", "a\tb", "a<b", "a`b", "a&b", "onclick", "srcdoc", "data-ts-ab.0"]) {
    assert.throws(() => b.attrValue(name, false, "v"), /rx\.Attr/, JSON.stringify(name));
  }
});
