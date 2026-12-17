// The runtime's Trusted Types sinks, read from the source of every module of
// browser/ (add-trusted-types-policy). Comments are no tokens (jsTokens.mjs),
// so text in a comment counts for nothing, and a string is not a call.
//
// - An HTML sink's name (innerHTML, parseFromString, ...) as a property or a
//   string is allowed only where `allowed` says: the line of a sink must
//   call answerHtml (trusted.js), the function every HTML sink of the
//   runtime takes the server's HTML from, or stand on its pinned line: the
//   one innerHTML of parse (shardRequest.js), which takes answerHtml or
//   renderedHtml, and srcdoc's two lines, lists of names that are compared,
//   never written.
// - The block modules (block*.js), which parse markup the runtime built
//   from translated templates, name neither parseHtml nor answerHtml: they
//   parse through parseRendered, which no other module calls; renderedHtml
//   is called on parse's line alone.
// - Script sinks are refused anywhere: document.write and writeln,
//   execCommand, eval, Function, importScripts, Worker and SharedWorker, a
//   timer given a string, a script element created, an attribute written
//   under a constant name starting with "on"; .register( only in
//   workerRegister.js, with workerUrl().
// - A write whose attribute or property name is computed (set(el, name,
//   v), setAttribute(el, name, v), el[name] = v, call(el, method)) is
//   invisible to the rules above: each is pinned to its line, with the
//   guard that keeps the name from being a handler, script text or a URL
//   (`computed`); a new one fails until it is added here.
//
// Not seen: a sink reached through a variable holding the element or the
// name from elsewhere (const w = document.write), an index written on a
// variable not named as a node (nodeNames), a property assignment of a
// string to el.onclick (not a sink, ignored), the src, text or textContent
// of a script element written through a computed name or on an element the
// scan cannot tell is a script, and the generated exprs.js and pages.js.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { tokenize } from "./jsTokens.mjs";

const dir = new URL("../", import.meta.url);

const htmlSinks = new Set(["innerHTML", "outerHTML", "insertAdjacentHTML", "parseFromString", "setHTMLUnsafe", "parseHTMLUnsafe", "createContextualFragment", "srcdoc"]);
const scriptSinks = new Set(["execCommand", "eval", "Function", "importScripts", "Worker", "SharedWorker"]);

// allowed gives each HTML sink name a module may hold: the helper its line
// must call, or the exact line it stands on.
const allowed = {
  "shardRequest.js": { innerHTML: { line: 'set(context ?? template, "innerHTML", rendered ? renderedHtml(html) : answerHtml(html));' } }, // parse
  "parsePage.js": { parseFromString: { calls: "answerHtml" } }, // parsePage
  "morph.js": { srcdoc: { line: 'const frameAttributes = ["sandbox", "allow", "allowfullscreen", "referrerpolicy", "credentialless", "src", "srcdoc"];' } },
  "bind.js": { srcdoc: { line: 'const forbiddenAttributes = new Set(["srcdoc", "to", "from", "values", "by", "style", "class"]);' } },
};
const registers = { "workerRegister.js": { calls: "workerUrl" } };

// computed pins each write under a computed name to its line, by module.
const computed = {
  "bind.js": [
    "else setAttribute(el, name, next);", // a reactive attribute: mayBind refuses on..., srcdoc and the rest
    "if (el[name] !== live) el[name] = live;", // a form property: formProperties' names only
  ],
  "carryView.js": ["call(el, method);"], // opening: show or showModal
  "current.js": ["setAttribute(el, name, value);"], // setMark: the runtime's marks, constants
  "handlers.js": ["view[name] = () => {", "view[name] = () => {"], // functions of a plain object: geometry's names, then pointer's
  "keep.js": ["else if (getAttributeNS(to, null, name) !== value) setAttributeNS(to, null, name, value);"], // Keep's names: class, hidden, open, aria-*, data-*
  "live.js": ["else setAttribute(root, stateAttribute, state);"], // a constant
  "model.js": ["el[name] = next;"], // follow: value, checked or open
  "morph.js": ["if (a.name !== live && getAttributeNS(el, a.namespaceURI, a.localName) !== a.value) setAttributeNS(el, a.namespaceURI, a.name, a.value);"], // sameKind: newHandler replaces the element
  "refs.js": ['const result = typeof how === "function" ? how(el, ...args) : call(el, name, ...how);'], // methods: a fixed table of DOM methods and constant arguments
  "runtime.js": ["document[started] = true;"], // a symbol
  "navigateSwap.js": ["if (copiesAttribute(name) && getAttribute(html, name) !== value) setAttribute(html, name, value);"], // copiesAttribute leaves on... out
};

const isPunct = (token, text) => token?.kind === "punct" && token.text === text;
// The variable names the runtime gives a node or a window: an index written
// on one of these is a computed write.
const nodeNames = new Set(["el", "element", "node", "control", "target", "root", "html", "body", "doc", "document", "template", "parent", "view", "window"]);

/**
 * argumentsAt returns the arguments of the call whose "(" is tokens[open],
 * each a list of tokens, and the index of its ")".
 */
const argumentsAt = (tokens, open) => {
  const list = [[]];
  let depth = 0;
  for (let j = open + 1; j < tokens.length; j++) {
    const t = tokens[j];
    if (t.kind === "punct" && "([{".includes(t.text)) depth++;
    else if (t.kind === "punct" && ")]}".includes(t.text)) {
      if (depth === 0) return { list: list[0].length === 0 && list.length === 1 ? [] : list, close: j };
      depth--;
    }
    if (depth === 0 && isPunct(t, ",")) list.push([]);
    else list.at(-1).push(t);
  }
  return { list, close: tokens.length };
};

const literal = (arg) => (arg?.length === 1 && arg[0].kind === "string" ? arg[0].text : null);

// The attribute or property name's argument of a write, by function: the
// dom.js forms take the node first.
const nameArgument = { set: 1, setAttribute: 1, setAttributeNS: 2 };
const methodNameArgument = { setAttribute: 0, setAttributeNS: 1 };

/**
 * scan reads one module and returns { html, script, computed }: the HTML
 * sink names found as { name, line, text, calls } (calls: the names called
 * on the line), the script sinks as "line: what", and the computed writes as
 * their trimmed line texts.
 */
export const scan = (source) => {
  const tokens = tokenize(source);
  const lines = source.split("\n");
  const text = (token) => lines[token.line - 1].trim();
  const callsOn = (line) => new Set(tokens.filter((t, i) => t.line === line && t.kind === "name" && isPunct(tokens[i + 1], "(")).map((t) => t.text));
  const found = { html: [], script: [], computed: [] };
  tokens.forEach((t, i) => {
    const before = tokens[i - 1];
    const after = tokens[i + 1];
    const member = isPunct(before, ".");
    const called = isPunct(after, "(");
    if ((t.kind === "name" || t.kind === "string") && htmlSinks.has(t.text)) found.html.push({ name: t.text, line: t.line, text: text(t), calls: callsOn(t.line) });
    if ((t.kind === "name" || t.kind === "string") && scriptSinks.has(t.text)) found.script.push(`${t.line}: ${t.text}`);
    if (t.kind === "string" && (t.text === "write" || t.text === "writeln")) found.script.push(`${t.line}: ${t.text}`);
    if (t.kind === "name" && member && called && (t.text === "write" || t.text === "writeln")) found.script.push(`${t.line}: .${t.text}(`);
    if (t.kind === "name" && member && called && t.text === "register") found.script.push(`${t.line}: .register( ${[...callsOn(t.line)].includes("workerUrl") ? "with workerUrl" : "without workerUrl"}`);
    // call(doc, "createElement", "script")
    const created = t.kind === "string" && t.text.startsWith("createElement") && isPunct(after, ",") && literal([tokens[i + 2]])?.toLowerCase() === "script";
    if (created) found.script.push(`${t.line}: a script element created`);
    if (t.kind !== "name" || !called) return;
    const { list, close } = argumentsAt(tokens, i + 1);
    if ((t.text === "setTimeout" || t.text === "setInterval") && (list[0]?.[0]?.kind === "string" || list[0]?.[0]?.kind === "template")) found.script.push(`${t.line}: ${t.text} with a string`);
    if ((t.text === "createElement" || t.text === "createElementNS") && list.some((arg) => literal(arg)?.toLowerCase() === "script")) found.script.push(`${t.line}: a script element created`);
    // A method definition, set(next) { ... }, writes nothing.
    const definition = isPunct(tokens[close + 1], "{");
    const at = member ? methodNameArgument[t.text] : nameArgument[t.text];
    if (at !== undefined && !definition && list.length > at) {
      const name = literal(list[at]);
      if (name === null) found.computed.push(text(t));
      else if (name.toLowerCase().startsWith("on")) found.script.push(`${t.line}: ${t.text} of ${name}`);
    }
    if (t.text === "call" && !member && !definition && list.length >= 2 && literal(list[1]) === null) found.computed.push(text(t));
  });
  // el[name] = v on a variable named as a node or window holds: a computed
  // member written. An index of an array or of a plain object is no sink.
  tokens.forEach((t, i) => {
    if (!isPunct(t, "]") || !isPunct(tokens[i + 1], "=") || isPunct(tokens[i + 2], "=") || isPunct(tokens[i + 2], ">")) return;
    let depth = 0;
    let open = i;
    for (; open >= 0; open--) {
      if (isPunct(tokens[open], "]")) depth++;
      else if (isPunct(tokens[open], "[") && --depth === 0) break;
    }
    const lead = tokens[open - 1];
    if (lead?.kind === "name" && nodeNames.has(lead.text) && !isPunct(tokens[open - 2], ".")) found.computed.push(text(t));
  });
  return found;
};

const modules = readdirSync(dir).filter((name) => name.endsWith(".js"));
const read = (file) => readFileSync(new URL(file, dir), "utf8");
const scanned = Object.fromEntries(modules.map((file) => [file, scan(read(file))]));

test("every HTML sink of the runtime calls answerHtml or stands on its pinned line, and srcdoc is only compared", () => {
  assert.ok(modules.includes("runtime.js") && modules.includes("trusted.js"));
  const problems = [];
  const used = new Map();
  for (const [file, { html }] of Object.entries(scanned)) {
    for (const { name, line, text, calls } of html) {
      const rule = allowed[file]?.[name];
      if (rule === undefined) problems.push(`${file}:${line}: ${name} outside the allowlist`);
      else if (rule.calls !== undefined && !calls.has(rule.calls)) problems.push(`${file}:${line}: ${name} without a call of ${rule.calls}`);
      else if (rule.line !== undefined && text !== rule.line) problems.push(`${file}:${line}: ${name} on another line than the pinned one: ${text}`);
      used.set(`${file} ${name}`, (used.get(`${file} ${name}`) ?? 0) + 1);
    }
  }
  assert.deepEqual(problems, []);
  // Each allowed name stands once in its module: an entry nothing uses any
  // more goes too.
  const entries = Object.entries(allowed).flatMap(([file, rule]) => Object.keys(rule).map((name) => `${file} ${name}`));
  assert.deepEqual(Object.fromEntries(entries.map((e) => [e, used.get(e) ?? 0])), Object.fromEntries(entries.map((e) => [e, 1])));
});

test("no module of the runtime reaches a script sink, but the worker's registration", () => {
  const found = Object.fromEntries(Object.entries(scanned).filter(([, { script }]) => script.length > 0).map(([file, { script }]) => [file, script.map((s) => s.replace(/^\d+: /, ""))]));
  assert.deepEqual(
    found,
    Object.fromEntries(Object.keys(registers).map((file) => [file, [".register( with workerUrl"]])),
  );
});

// callsOf returns the lines of the calls of the function name in tokens: no
// method, no definition.
const callsOf = (tokens, name) => tokens.flatMap((t, i) => (t.kind === "name" && t.text === name && isPunct(tokens[i + 1], "(") && !isPunct(tokens[i - 1], ".") ? [t.line] : []));

test("the block modules parse through parseRendered alone, and only they call it", () => {
  const tokensOf = Object.fromEntries(modules.map((file) => [file, tokenize(read(file))]));
  const blockModules = modules.filter((file) => file.startsWith("block"));
  assert.ok(blockModules.includes("block.js") && blockModules.includes("blockRender.js"));
  const problems = [];
  for (const [file, tokens] of Object.entries(tokensOf)) {
    const block = blockModules.includes(file);
    if (block) {
      for (const t of tokens) if (t.kind === "name" && (t.text === "parseHtml" || t.text === "answerHtml")) problems.push(`${file}:${t.line}: ${t.text} in a block module`);
    } else {
      for (const line of callsOf(tokens, "parseRendered")) problems.push(`${file}:${line}: parseRendered outside the block modules`);
    }
    if (file !== "shardRequest.js") for (const line of callsOf(tokens, "renderedHtml")) problems.push(`${file}:${line}: renderedHtml outside parse`);
  }
  assert.deepEqual(problems, []);
  // One parse helper per block, for the development check, the render of
  // the whole region and its fresh parse, and the rows rendered alone; one
  // parse of a page view's render for its development check, and one for a
  // navigation (design-views-navigate.md 2.4).
  assert.deepEqual(
    Object.fromEntries(blockModules.map((file) => [file, callsOf(tokensOf[file], "parseRendered").length])),
    Object.fromEntries(blockModules.map((file) => [file, ["block.js", "blockPage.js", "blockNavigate.js"].includes(file) ? 1 : 0])),
  );
  const lines = read("shardRequest.js").split("\n");
  assert.deepEqual(
    callsOf(tokensOf["shardRequest.js"], "renderedHtml").map((line) => lines[line - 1].trim()),
    [allowed["shardRequest.js"].innerHTML.line],
  );
});

test("every write under a computed name is pinned to its guarded line", () => {
  const found = Object.fromEntries(Object.entries(scanned).filter(([, s]) => s.computed.length > 0).map(([file, s]) => [file, s.computed]));
  assert.deepEqual(found, computed);
});

test("the guards the computed writes rely on still hold", () => {
  const source = (file) => read(file);
  // handlers.js: the view's functions are named by two constant lists.
  const handlers = source("handlers.js");
  assert.ok(handlers.includes("for (const name of geometry) {") && handlers.includes("for (const name of pointer) {"));
  // bind.js: a reactive attribute passes mayBind, which refuses on...; a
  // form property is one of formProperties' names.
  const bind = source("bind.js");
  assert.ok(bind.includes('const forbiddenPrefixes = ["on", '));
  assert.ok(bind.includes('if (kind === "b" && (!mayBind(target) || loads(el, target))) return `attribute ${target} may not be bound`;'));
  assert.ok(bind.includes("if (!isHtml(el) || !formProperties.get(name)?.includes(localName(el))) return;"));
  const properties = /const formProperties = new Map\(\[\n((?:.*\n)*?)\]\);/.exec(bind)[1];
  assert.deepEqual([...properties.matchAll(/^ {2}\["(\w+)",/gm)].map((m) => m[1]), ["value", "checked", "selected"]);
  // model.js: follow writes the property each call names, a constant.
  const tokens = tokenize(source("model.js"));
  const names = [];
  tokens.forEach((t, i) => {
    if (t.kind !== "name" || t.text !== "follow" || !isPunct(tokens[i + 1], "(") || isPunct(tokens[i - 1], ".")) return;
    const { list, close } = argumentsAt(tokens, i + 1);
    if (isPunct(tokens[i - 1], "=") || isPunct(tokens[close + 1], "=")) return; // its definition
    names.push(literal(list[1]));
  });
  assert.deepEqual([...new Set(names)].sort(), ["checked", "open", "value"]);
  // morph.js and navigateSwap.js: no handler is written on a kept element.
  assert.ok(source("morph.js").includes("declaresShadow(next) || newHandler(old, next)) return false;"));
  assert.ok(source("navigateSwap.js").includes('&& !name.startsWith("on");'));
});

test("the scan sees sinks in code, and nothing in comments or strings", () => {
  const sinks = scan(
    [
      "x.innerHTML = evil; // answerHtml(",
      'y.innerHTML = "answerHtml(";',
      "/* el.outerHTML = z */",
      'set(el, "srcdoc", y);',
      "z.innerHTML = answerHtml(t);",
    ].join("\n"),
  ).html;
  assert.deepEqual(
    sinks.map(({ name, line, calls }) => [name, line, calls.has("answerHtml")]),
    [
      ["innerHTML", 1, false],
      ["innerHTML", 2, false],
      ["srcdoc", 4, false],
      ["innerHTML", 5, true],
    ],
  );
  const scripts = scan(
    [
      "document.write(a); doc.writeln(b);",
      'call(document, "write", a);',
      "new Function(a); eval(b);",
      'setTimeout("x()", 1); setInterval(`y()`, 1); setTimeout(() => {}, 1);',
      'importScripts("a.js"); new Worker(u); new SharedWorker(u);',
      'document.execCommand("insertHTML", false, h);',
      'call(doc, "createElement", "script"); doc.createElement("SCRIPT"); call(doc, "createElement", "template");',
      'setAttribute(el, "onclick", v); el.setAttribute("onload", v); setAttributeNS(el, null, "onerror", v); set(el, "onclick", f);',
      "navigator.serviceWorker.register(url);",
      "// eval(x); document.write(y)",
      'const text = "eval(x)";',
    ].join("\n"),
  ).script;
  assert.deepEqual(scripts, [
    "1: .write(",
    "1: .writeln(",
    "2: write",
    "3: Function",
    "3: eval",
    "4: setTimeout with a string",
    "4: setInterval with a string",
    "5: importScripts",
    "5: Worker",
    "5: SharedWorker",
    "6: execCommand",
    "7: a script element created",
    "7: a script element created",
    "8: setAttribute of onclick",
    "8: setAttribute of onload",
    "8: setAttributeNS of onerror",
    "8: set of onclick",
    "9: .register( without workerUrl",
  ]);
  const writes = scan(
    [
      "set(el, name, v);",
      'set(el, "value", v);',
      "el.setAttribute(name, v);",
      "el[name] = v;",
      "list[i] = v;",
      "const [a, b] = pair;",
      "[a, b] = pair;",
      "call(el, method);",
      "const box = { set(next) { s = next; } };",
      "s.set(next);",
    ].join("\n"),
  ).computed;
  assert.deepEqual(writes, ["set(el, name, v);", "el.setAttribute(name, v);", "call(el, method);", "el[name] = v;"]);
});
