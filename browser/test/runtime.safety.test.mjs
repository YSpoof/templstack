import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { safeClassName, safeStyleProperty, safeStyleValue } from "../bind.js";
import { encodeValue, parseValueType } from "../wireValues.js";
import { comment, fakeFetch, h, makeDocument, svg } from "./fakeDom.mjs";

const marker = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });
const reactive = (ref, payload, text = "") => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const table = { a: [[(s) => s.get(), "s"]] };

// ---------------------------------------------------------------------------
// Style values

test("style values are checked: characters and length", () => {
  for (const ok of ["red", "#f00", "10px", "1.5em", "50%", "0 auto", "-2px", "+1", "a_b", "x".repeat(200)]) {
    assert.equal(safeStyleValue(ok), true, ok);
  }
  for (const bad of ["url(https://x)", "red;", "a:b", "'x'", '"x"', "\\66", "x".repeat(201), "rgb(1,2,3)", "a\nb", "é"]) {
    assert.equal(safeStyleValue(bad), false, JSON.stringify(bad).slice(0, 30));
  }
});

test("a refused style value leaves the style alone and is reported once, without the value", async (t) => {
  const errors = captureErrors(t);
  const el = h("p", { style: "color: red", ...marker("y", "color", "a.0", [[0, "t", "red"]]) });
  const { signals } = start(makeDocument(el), table);
  const before = new Map(el.style.properties);
  signals.get("0").set("url(https://x)");
  await settle();
  assert.deepEqual(el.style.properties, before, "the style object is untouched");
  signals.get("0").set("x".repeat(201));
  await settle();
  assert.deepEqual(el.style.properties, before);
  assert.deepEqual(errors, [["templstack: a.0 refused a style value"]]);
  signals.get("0").set("x".repeat(200));
  await settle();
  assert.equal(el.style.getPropertyValue("color"), "x".repeat(200));
  signals.get("0").set("");
  await settle();
  assert.equal(el.style.properties.has("color"), false, "the empty string removes the property");
  assert.equal(errors.length, 1);
});

test("style property names are checked when bound", (t) => {
  const errors = captureErrors(t);
  for (const ok of ["color", "margin-top", "--accent", "--accent-2", "--Accent", "--card_id", "z-index"]) assert.equal(safeStyleProperty(ok), true, ok);
  const refused = ["--a'b", "Color", "-webkit-x", "--", "1x", "a:b", "x;y", "--a;b"];
  for (const name of refused) assert.equal(safeStyleProperty(name), false, name);
  const elements = refused.map((name) => h("p", marker("y", name, "a.0", [[0, "t", "red"]])));
  start(makeDocument(...elements), table);
  assert.equal(errors.length, refused.length);
  for (const [message, error] of errors) {
    assert.equal(message, "templstack: binding a.0 skipped");
    assert.match(error.message, /is not an allowed style property/);
  }
});

test("custom properties keep their case: --cardId and --cardid are two", async () => {
  const both = { a: [[(s) => s.get(), "s"]], b: [[(s) => s.get(), "s"]] };
  const el = h("p", { style: "--cardId:a1;--cardid:b1;", ...marker("y", "--cardId", "a.0", [[0, "t", "a1"]]), ...marker("y", "--cardid", "b.0", [[1, "t", "b1"]]) });
  const { signals } = start(makeDocument(el), both);
  signals.get("0").set("a2");
  await settle();
  assert.equal(el.style.getPropertyValue("--cardId"), "a2");
  assert.equal(el.style.getPropertyValue("--cardid"), "b1", "the other case keeps its own value");
  signals.get("1").set("b2");
  await settle();
  assert.equal(el.style.getPropertyValue("--cardId"), "a2");
  assert.equal(el.style.getPropertyValue("--cardid"), "b2");
});

// ---------------------------------------------------------------------------
// Class names

test("turning a class toggle off reports nothing", async (t) => {
  const errors = captureErrors(t);
  const el = h("p", { class: "on", ...marker("c", "on", "a.0", [[0, "b", true]]) });
  const { signals } = start(makeDocument(el), table);
  signals.get("0").set(false);
  await settle();
  assert.equal(el.getAttribute("class"), "");
  assert.deepEqual(errors, []);
});

test("class names are checked when bound", (t) => {
  const errors = captureErrors(t);
  const ok = ["active", "md:w-1/2", "w-[10%]", "_x", "-x", "--x", "a.b", "%x", "A9", "-1x", "1x", "a{b}", "a;b", "[&>p]:mt-2", "!p-4"];
  for (const name of ok) assert.equal(safeClassName(name), true, name);
  for (const bad of ["a b", "a\"b", "a'b", "a`b", "a\\b", "a<b", "", "a\tb", "a\x7Fb", "é"]) assert.equal(safeClassName(bad), false, JSON.stringify(bad));
  const elements = ["a<b", "a'b", "a\\b", "é"].map((name) => h("p", marker("c", name, "a.0", [[0, "b", true]])));
  start(makeDocument(...elements), table);
  assert.equal(errors.length, 4);
  for (const [message, error] of errors) {
    assert.equal(message, "templstack: binding a.0 skipped");
    assert.match(error.message, /is not an allowed class name/);
  }
});

// ---------------------------------------------------------------------------
// Attribute bindings on style and class

test("the attribute names the server refuses are refused: style, class, htmx handlers, the framework's markers", async (t) => {
  const errors = captureErrors(t);
  const names = ["style", "STYLE", "class", "hx-on:click", "data-hx-on-click", "data-ts-x", "onclick", "srcdoc"];
  const elements = names.map((name) => h("p", { class: "a", ...marker("b", name, "a.0", [[0, "t", "x"]]) }));
  const { signals } = start(makeDocument(...elements), table);
  assert.equal(signals.has("0"), false, "the refused bindings declared nothing");
  assert.equal(elements[2].getAttribute("class"), "a", "a class changes through class toggles only");
  assert.deepEqual(
    errors.map(([message, error]) => [message, error.message]),
    names.map((name) => ["templstack: binding a.0 skipped", `attribute ${name} may not be bound`]),
  );
});

test("an attribute that loads code or a document is refused on the elements that load it; the rendered value stays", async (t) => {
  const errors = captureErrors(t);
  const refused = [
    [h, "script", "src"],
    [h, "iframe", "src"],
    [h, "embed", "src"],
    [h, "link", "href"],
    [h, "base", "href"],
    [h, "object", "data"],
    [h, "SCRIPT", "SRC"],
    [svg, "script", "href"],
    [svg, "script", "xlink:href"],
  ];
  const allowed = [
    [h, "img", "src"],
    [h, "a", "href"],
    [h, "script", "href"],
    [svg, "a", "href"],
    [h, "object", "type"],
  ];
  const field = ([make, tag, name]) => make(tag, { [name]: "/kept", ...marker("b", name, "a.0", [[0, "t", "/kept"]]) });
  const blocked = refused.map(field);
  const bound = allowed.map(field);
  const { signals } = start(makeDocument(...blocked, ...bound), table);
  signals.get("0").set("/new");
  await settle();
  for (const [i, [, tag, name]] of refused.entries()) assert.equal(blocked[i].getAttribute(name), "/kept", `${tag} ${name}`);
  for (const [i, [, tag, name]] of allowed.entries()) assert.equal(bound[i].getAttribute(name), "/new", `${tag} ${name}`);
  assert.deepEqual(
    errors.map(([message, error]) => [message, error.message]),
    refused.map(([, , name]) => ["templstack: binding a.0 skipped", `attribute ${name} may not be bound`]),
  );
});


test("every attribute templ treats as one URL gets # for an unsafe update", async () => {
  const names = ["data-src", "DATA-SRC", "background", "codebase", "manifest", "xmlns:x", "iconurl", "redirect_uri", "ping"];
  const elements = names.map((name) => h("p", { [name]: "/kept", ...marker("b", name, "a.0", [[0, "t", "/kept"]]) }));
  const { signals } = start(makeDocument(...elements), table);
  signals.get("0").set("javascript:alert(1)");
  await settle();
  for (const [i, name] of names.entries()) assert.equal(elements[i].getAttribute(name), "#", name);
  signals.get("0").set("/new");
  await settle();
  for (const [i, name] of names.entries()) assert.equal(elements[i].getAttribute(name), "/new", name);
});

test("srcset attributes, lists of URLs, are refused; the rendered value stays", async (t) => {
  const errors = captureErrors(t);
  const names = ["srcset", "SRCSET", "imagesrcset", "data-srcset", "xlink:srcset"];
  const elements = names.map((name) => h("img", { [name]: "/kept 1x", ...marker("b", name, "a.0", [[0, "t", "/kept 1x"]]) }));
  const { signals } = start(makeDocument(...elements), table);
  assert.equal(signals.has("0"), false, "the refused bindings declared nothing");
  for (const [i, name] of names.entries()) assert.equal(elements[i].getAttribute(name), "/kept 1x", name);
  assert.deepEqual(
    errors.map(([message, error]) => [message, error.message]),
    names.map((name) => ["templstack: binding a.0 skipped", `attribute ${name} may not be bound`]),
  );
});

// ---------------------------------------------------------------------------
// Derived values written in short form

const calls = { plus: 0, times: 0, sum: 0, shown: 0 };
const derived = {
  d: [
    [(n) => (calls.plus++, n.get() + 1n), "s"], // d.0
    [(n) => (calls.times++, n.get() * 10n), "s"], // d.1
    [(a, b) => (calls.sum++, a.get() + b.get()), "ss"], // d.2
    [(sum, a, b) => (calls.shown++, `${sum.get()}=${a.get()}+${b.get()}`), "sss"], // d.3
  ],
};

test("a diamond written with short references evaluates each derived value once per change", async () => {
  const n = [0, "i", "1"];
  // In full once each, left to right and depth first; then by [id, "="].
  const payload = [
    [3, "=", "d.2", [[1, "=", "d.0", [n]], [2, "=", "d.1", [n]]]],
    [1, "="],
    [2, "="],
  ];
  const doc = makeDocument(reactive("d.3", payload, "12=2+10"));
  const { signals } = start(doc, derived);
  assert.equal(signals.get("1"), signals.get("1"));
  for (const key of Object.keys(calls)) calls[key] = 0;
  signals.get("0").set(2n);
  await settle();
  assert.equal(doc.textContent, "23=3+20");
  assert.deepEqual(calls, { plus: 1, times: 1, sum: 1, shown: 1 });
});

test("a short reference to a derived value not declared before skips the binding", (t) => {
  const errors = captureErrors(t);
  const n = [0, "i", "1"];
  const cases = [
    [[1, "="], [1, "="], [1, "="]], // never declared
    [[1, "="], [1, "=", "d.0", [n]], [1, "="]], // declared after its first use
    [[0, "="], n, n], // its identity is declared later, and is a signal
    [[1, "=", "d.0", [n]], n, [0, "="]], // a signal, not a derived value
  ];
  for (const payload of cases) start(makeDocument(reactive("d.3", payload)), derived);
  assert.equal(errors.length, cases.length);
  for (const [message, error] of errors) {
    assert.equal(message, "templstack: binding d.3 skipped");
    assert.match(error.message, /is not declared before/);
  }
});

// ---------------------------------------------------------------------------
// Strings sent to the server

test("a lone surrogate in a procedure argument arrives as U+FFFD", async () => {
  const { fetch, requests } = fakeFetch(() => [200, "application/json", '["b",true]']);
  const t2 = { ab: [[(p) => async () => { await p.call("a\uD800b", { Name: "\uDC00x" }, ["ok \u{1F600}"]); }, ["p"]]] };
  const button = h("button", { "data-ts-ab.0": `e click ${JSON.stringify(["save"])}` });
  start(makeDocument(button), t2, { fetch });
  button.dispatch("click");
  await settle();
  assert.deepEqual(requests[0].body, ["a�b", { Name: "�x" }, ["ok \u{1F600}"]]);
});

test("strings in shard requests are made well formed, also without toWellFormed", (t) => {
  const type = parseValueType("{A:t,B:[t]}");
  const value = { A: "\uD83Dx", B: ["\uDE00", "\u{1F600}"] };
  const want = { A: "�x", B: ["�", "\u{1F600}"] };
  assert.deepEqual(encodeValue(type, value), want);
  // The fallback for engines without String.prototype.toWellFormed.
  const native = Object.getOwnPropertyDescriptor(String.prototype, "toWellFormed");
  delete String.prototype.toWellFormed;
  t.after(() => Object.defineProperty(String.prototype, "toWellFormed", native));
  assert.deepEqual(encodeValue(type, value), want);
  assert.equal(encodeValue(parseValueType("t"), "􏿿\uD800"), "􏿿�");
});
