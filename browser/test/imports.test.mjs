// A second reading of the embedded modules' imports (add-runtime-bundle):
// the preload links of ui.Scripts come from regular expressions in
// ui/preload.go, which must agree with a tokenizer that knows strings,
// template literals, comments and regular expression literals. Both match
// browser/testdata/imports.json (ui/preload_test.go checks the Go side), so
// a module that one of them misreads fails a test.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { tokenize } from "./jsTokens.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/imports.json", import.meta.url), "utf8"));

// importsOf returns the relative names source imports: static ones (import
// and export ... from, import "x") and dynamic ones (import("x")), in order.
const importsOf = (source) => {
  const tokens = tokenize(source);
  const found = { static: [], dynamic: [] };
  const relative = (token) => token?.kind === "string" && token.text.startsWith("./");
  for (let i = 0; i < tokens.length; i++) {
    const { kind, text } = tokens[i];
    const before = tokens[i - 1];
    if (kind !== "name" || (before?.kind === "punct" && before.text === ".") || tokens[i + 1]?.text === ".") continue;
    if (text === "import" && tokens[i + 1]?.text === "(") {
      if (relative(tokens[i + 2]) && tokens[i + 3]?.text === ")") found.dynamic.push(tokens[i + 2].text.slice(2));
    } else if (text === "import" || text === "export") {
      // Up to the end of the statement: from "x", or import "x".
      if (text === "import" && relative(tokens[i + 1])) {
        found.static.push(tokens[i + 1].text.slice(2));
        continue;
      }
      for (let j = i + 1; j < tokens.length && tokens[j].text !== ";"; j++) {
        if (tokens[j].kind === "name" && tokens[j].text === "from" && relative(tokens[j + 1])) {
          found.static.push(tokens[j + 1].text.slice(2));
          break;
        }
        // export const, export function: no from in this statement.
        if (text === "export" && j === i + 1 && tokens[j].text !== "{" && tokens[j].text !== "*") break;
      }
    }
  }
  return found;
};

test("the tokenizer reads what the table says each embedded module imports", () => {
  assert.ok(Object.keys(table).length > 40, "the table lists the embedded modules");
  for (const [name, want] of Object.entries(table)) {
    const source = readFileSync(new URL(`../${name}`, import.meta.url), "utf8");
    assert.deepEqual(importsOf(source), want, name);
  }
});

test("the tokenizer is not fooled by comments, strings and regular expressions", () => {
  const source = [
    'import { a } from "./a.js";',
    '// import { x } from "./ghost.js";',
    '/* export { y } from "./ghost2.js"; */',
    'const url = "https://site.test/"; // from "./ghost3.js"',
    'const text = "import { z } from \'./ghost4.js\'";',
    "const re = /[\"'/]/g, half = 1 / 2;",
    "const t = `${a} from \"./ghost5.js\"`;",
    // A string nested in ${ }: the template still ends at its backtick.
    'const n = `${"a"}`;',
    'import { d } from "./d.js";',
    "export {",
    "  b,",
    '} from "./b.js";',
    "export const c = () => import(\"./c.js\");",
  ].join("\n");
  assert.deepEqual(importsOf(source), { static: ["a.js", "d.js", "b.js"], dynamic: ["c.js"] });
});
