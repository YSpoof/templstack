// A second reading of the embedded modules' imports (add-runtime-bundle):
// the preload links of ui.Scripts come from regular expressions in
// ui/preload.go, which must agree with a tokenizer that knows strings,
// template literals, comments and regular expression literals. Both match
// browser/testdata/imports.json (ui/preload_test.go checks the Go side), so
// a module that one of them misreads fails a test.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const table = JSON.parse(readFileSync(new URL("../testdata/imports.json", import.meta.url), "utf8"));

// A token: { kind: "name" | "string" | "punct" | "regexp" | "template", text }.
// A slash starts a regular expression unless the token before it ends an
// expression: a name that is not a keyword, a string, a number, ")" or "]".
const keywordsBeforeExpression = new Set(["return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw", "case", "do", "else", "yield", "await"]);

const tokenize = (source) => {
  const tokens = [];
  let i = 0;
  const endsExpression = () => {
    const last = tokens.at(-1);
    if (last === undefined) return false;
    if (last.kind === "name") return !keywordsBeforeExpression.has(last.text);
    if (last.kind === "punct") return last.text === ")" || last.text === "]" || last.text === "}";
    return true;
  };
  // skipQuoted moves past a quoted string or a template literal starting
  // at i, with its ${ } parts read as code, and leaves i after its closing
  // quote.
  const skipQuoted = (quote) => {
    i++;
    while (i < source.length && source[i] !== quote) {
      if (source[i] === "\\") i++;
      else if (quote === "`" && source.startsWith("${", i)) {
        i += 2;
        let depth = 1;
        while (i < source.length && depth > 0) {
          if (source[i] === '"' || source[i] === "'" || source[i] === "`") {
            // skipQuoted leaves i after the closing quote.
            skipQuoted(source[i]);
            continue;
          }
          if (source[i] === "{") depth++;
          else if (source[i] === "}") depth--;
          i++;
        }
        // i is after the closing brace: look at it again.
        continue;
      }
      i++;
    }
    i++;
  };
  while (i < source.length) {
    const c = source[i];
    if (/\s/.test(c)) {
      i++;
    } else if (source.startsWith("//", i)) {
      while (i < source.length && source[i] !== "\n") i++;
    } else if (source.startsWith("/*", i)) {
      const end = source.indexOf("*/", i + 2);
      i = end < 0 ? source.length : end + 2;
    } else if (c === '"' || c === "'" || c === "`") {
      const start = i;
      skipQuoted(c);
      tokens.push({ kind: c === "`" ? "template" : "string", text: source.slice(start + 1, i - 1) });
    } else if (c === "/" && !endsExpression()) {
      i++;
      let inClass = false;
      while (i < source.length && (inClass || source[i] !== "/")) {
        if (source[i] === "\\") i++;
        else if (source[i] === "[") inClass = true;
        else if (source[i] === "]") inClass = false;
        i++;
      }
      i++;
      while (/[a-z]/.test(source[i] ?? "")) i++;
      tokens.push({ kind: "regexp", text: "" });
    } else if (/[A-Za-z_$0-9]/.test(c)) {
      const start = i;
      while (/[A-Za-z_$0-9]/.test(source[i] ?? "")) i++;
      tokens.push({ kind: "name", text: source.slice(start, i) });
    } else {
      tokens.push({ kind: "punct", text: c });
      i++;
    }
  }
  return tokens;
};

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
