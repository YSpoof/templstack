// Spreads of templ.Attributes literals (design-components-complete.md 2.3)
// need nothing new in the runtime: the generator writes the literal as the
// attribute text it gives, keys sorted in Go (byte order), with the
// builder's esc, url and float. The forms below are the ones it emits per
// entry; the cases of browser/testdata/spreads.json are rx/ref's
// TestSpreadTwins, which holds them to templ's RenderAttributes: the bytes
// must be the same.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/spreads.json", import.meta.url), "utf8"));

const b = renderContext({ table: {}, token: "T", signals: new Map() }, null);

// urlKey is templ's htmlattr.Classify of a key the generator accepts
// (constant, [A-Za-z_:][-A-Za-z0-9_:.]*, no on*, style, srcset, srcdoc, nor
// an animation's to/from/values/by): a URL, the generator's templContext.
const urlNames = new Set(["action", "archive", "background", "cite", "classid", "codebase", "data", "formaction", "href", "icon", "longdesc", "manifest", "poster", "profile", "src", "usemap", "xmlns"]);
const urlKey = (key) => {
  let name = key.toLowerCase();
  if (name.startsWith("data-")) name = name.slice("data-".length);
  else if (name.includes(":")) {
    const [prefix, local] = name.split(":", 2);
    if (prefix === "xmlns") return true;
    name = local;
  }
  return urlNames.has(name) || ["src", "uri", "url"].some((part) => name.includes(part));
};

// entry is the JavaScript the generator emits for one entry, run.
const entry = ({ key, kind, value }) => {
  switch (kind) {
    case "string":
      return ` ${key}="${b.esc(urlKey(key) ? b.url(value) : value)}"`;
    case "safeURL":
      return ` ${key}="${b.esc(value)}"`;
    case "int":
      return ` ${key}="${b.esc(String(BigInt(value)))}"`;
    case "float":
      return ` ${key}="${b.esc(b.float(value))}"`;
    case "bool":
      return value ? ` ${key}` : "";
    case "kv":
      return value[1] ? ` ${key}="${b.esc(value[0])}"` : "";
  }
  throw new Error(`unknown kind ${kind}`);
};

// byteOrder compares keys as Go's sort.Strings does: by UTF-8 bytes.
const byteOrder = (x, y) => Buffer.compare(Buffer.from(x.key), Buffer.from(y.key));

for (const c of cases) {
  test(`spread: ${c.name}`, () => {
    assert.equal(`<div${[...c.entries].sort(byteOrder).map(entry).join("")}></div>`, c.server);
  });
}
