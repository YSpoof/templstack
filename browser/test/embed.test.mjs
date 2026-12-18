// Every module an embedded module imports must be embedded too: a missing
// one answers 404 in the browser, and no page binds. This reads the
// //go:embed line of embed.go, the import specifiers of each embedded file,
// and the imports ui/assets.go writes into the generated exprs.js.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const here = (name) => new URL(`../${name}`, import.meta.url);

// embedded returns the file names of the //go:embed line.
const embedded = () => {
  const line = readFileSync(here("embed.go"), "utf8")
    .split("\n")
    .find((l) => l.startsWith("//go:embed "));
  return line.slice("//go:embed ".length).trim().split(/\s+/);
};

// The modules boot loads by name (load("…")); every name must be one of
// these, and each must be a literal. bootView.js loads, as a code module
// does, only for a page the browser renders at boot (ssr=false).
const loadable = new Set(["exprs.js", "pages.js", "navigate.js", "dev.js", "workerRegister.js", "bootView.js"]);

// withoutComments removes block comments and whole-line comments, so that
// prose about imports is not read as one. Strings stay as they are.
const withoutComments = (source) => source.replace(/\/\*[^]*?\*\//g, "").replace(/^\s*\/\/.*$/gm, "");

const quoted = String.raw`(['"])((?:(?!\1)[^\\\n])*)\1`;

// specifiers returns what source imports: { static: [...], dynamic: [...],
// loads: [...] }, with null for an argument that is not a string literal.
export const specifiers = (source) => {
  const code = withoutComments(source);
  const found = { static: [], dynamic: [], loads: [] };
  // import … from "x", export … from "x", across lines.
  for (const m of code.matchAll(new RegExp(String.raw`\b(?:import|export)\b[^;'"()]*?\bfrom\s*${quoted}`, "g"))) found.static.push(m[2]);
  // import "x"
  for (const m of code.matchAll(new RegExp(String.raw`\bimport\s*${quoted}`, "g"))) found.static.push(m[2]);
  // import(…) and load(…): the argument must be one literal string.
  for (const [kind, name] of [
    ["dynamic", "import"],
    ["loads", "load"],
  ]) {
    for (const m of code.matchAll(new RegExp(String.raw`\b${name}\s*\(([^)]*)\)`, "g"))) {
      const literal = new RegExp(String.raw`^\s*${quoted}\s*$`).exec(m[1]);
      // A definition such as `load = (name) =>` is not a call.
      if (kind === "loads" && /^\s*[A-Za-z_$][\w$]*\s*$/.test(m[1]) && /=>\s*$/.test(code.slice(m.index + m[0].length, m.index + m[0].length + 4))) continue;
      found[kind].push(literal === null ? null : literal[2]);
    }
  }
  return found;
};

// local returns the file a specifier names beside the modules, or null for
// one that leaves the directory or is not relative.
const local = (specifier) => (/^\.\/[^/]+$/.test(specifier) ? specifier.slice(2) : null);

const generated = new Set(["exprs.js", "pages.js"]); // written by the server, not embedded

// The one module that imports a computed name: code.js, a section's code
// module, which the server writes per directory with middleware, as it
// writes exprs.js, after checking the name against the code module form.
const computed = new Set(["code.js"]);

test("every module an embedded module imports is embedded", () => {
  const files = embedded();
  assert.ok(files.includes("runtime.js"));
  const problems = [];
  for (const file of files) {
    const found = specifiers(readFileSync(here(file), "utf8"));
    for (const specifier of [...found.static, ...found.dynamic]) {
      if (specifier === null) {
        if (!computed.has(file)) problems.push(`${file}: a dynamic import of a computed name`);
        continue;
      }
      const name = local(specifier);
      if (name === null) problems.push(`${file}: ${specifier} is not a module beside it`);
      else if (!files.includes(name) && !generated.has(name)) problems.push(`${file} imports ${name}, which is not embedded`);
    }
    for (const name of found.loads) {
      if (name === null || !loadable.has(name)) problems.push(`${file}: load(${name}) is not a known module`);
      else if (!files.includes(name) && !generated.has(name)) problems.push(`${file} loads ${name}, which is not embedded`);
    }
  }
  assert.deepEqual(problems, []);
});

test("the modules the generated exprs.js imports are embedded", () => {
  // ui/assets.go writes exprs.js; its imports are Go string literals there.
  const assets = readFileSync(here("../ui/assets.go"), "utf8");
  const names = [...assets.matchAll(/(?:import|from)[^"`\n]*?\\?["'](\.\/[^"'\\]+)\\?["']/g)].map((m) => local(m[1]));
  assert.ok(names.length > 0, "found the imports ui/assets.go writes");
  for (const name of names) assert.ok(name !== null && embedded().includes(name), `exprs.js imports ${name}`);
});

test("the specifier reader finds every form and refuses computed names", () => {
  const source = [
    'import { a } from "./one.js";',
    "import * as $ from './two.js';",
    'export { b } from "./three.js";',
    "import {\n  c,\n  d,\n} from \"./four.js\";",
    'import "./five.js";',
    'const m = await import("./six.js");',
    "const n = await import('./seven.js');",
    "const o = await import(`./${x}`);",
    'await load("navigate.js");',
    "await load(name);",
    "// import { z } from \"./commented.js\";",
    'import { up } from "../outside.js";',
  ].join("\n");
  const found = specifiers(source);
  assert.deepEqual(found.static.sort(), ["../outside.js", "./five.js", "./four.js", "./one.js", "./three.js", "./two.js"]);
  assert.deepEqual(found.dynamic, ["./six.js", "./seven.js", null]);
  assert.deepEqual(found.loads, ["navigate.js", null]);
  assert.equal(local("../outside.js"), null);
  assert.equal(local("./a/b.js"), null);
});
