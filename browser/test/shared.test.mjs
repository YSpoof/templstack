// The rules and limits the runtime shares with the server, checked against
// the tables both sides read (browser/testdata/names.json, limits.json and
// redirects.json; the Go side: internal/render/shared_test.go,
// internal/render/redirect_test.go, ui/shared_test.go and
// ui/redirect_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { isMarkerKind, isUrlAttribute, mayBind, safeClassName, safeStyleProperty, safeStyleValue, safeUrl } from "../bind.js";
import { parseHandlerOptions, parseModelOptions, parseTrigger } from "../options.js";
import { shardLimits } from "../procedure.js";
import { inScope, instanceForm, isIdentity, reference } from "../wire.js";
import { isFloatText, isIntText, maxDepth, parseValueType } from "../wireValues.js";
import { headMarker } from "../navigatePage.js";
import { regionMarker } from "../region.js";
import { destinationForm, isPageList, maxDestination } from "../navigateRules.js";
import { keepable } from "../keep.js";
import { parseStyle } from "../style.js";
import { start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";
import { bindingKinds, isStateKey } from "../urlState.js";
import { queryValueBytes } from "../urlQuery.js";
import { storageKinds } from "../storageState.js";

const table = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));
const names = table("names.json");
const limits = table("limits.json");

// The keys and case members this test knows: a table that grows a key one
// side ignores fails here.
const known = [
  "classNames",
  "styleProperties",
  "styleValues",
  "staticStyles",
  "eventNames",
  "urlAttributes",
  "urlSchemes",
  "safeUrls",
  "boundAttributes",
  "fieldNames",
  "references",
  "signalIdentities",
  "shardInstances",
  "inScope",
  "pagePatterns",
  "intTexts",
    "floatTexts",
  "stateKeys",
  "keepNames",
  "storedKeys",
];

// parses reports whether fn runs without throwing.
const parses = (fn) => {
  try {
    fn();
    return true;
  } catch {
    return false;
  }
};
const limitKeys = ["bodyBytes", "elementsPerValue", "signalsPerScope", "valueDepth", "fieldsPerStruct", "descriptorBytes", "queryValueBytes", "snapshotBytes", "snapshotEntries", "storedBytes"];

test("the shared tables hold only keys this test knows", () => {
  assert.deepEqual(Object.keys(names).sort(), [...known].sort());
  assert.deepEqual(Object.keys(limits).sort(), [...limitKeys].sort());
  for (const key of known) {
    for (const c of names[key]) {
      for (const member of Object.keys(c)) assert.ok(["value", "valid"].includes(member), `${key}: ${member}`);
    }
  }
});

for (const [list, valid] of [
  ["classNames", safeClassName],
  ["styleProperties", safeStyleProperty],
  ["styleValues", safeStyleValue],
  // A style attribute in the server's form, as the runtime parses it.
  ["staticStyles", (text) => parseStyle(text) !== null],
  ["urlAttributes", isUrlAttribute],
  ["urlSchemes", (scheme) => safeUrl(`${scheme}:x`)],
  ["safeUrls", safeUrl],
  ["boundAttributes", mayBind],
  // A field name inside a struct descriptor.
  ["fieldNames", (name) => parses(() => parseValueType(`{${name}:i}`))],
  ["references", (ref) => reference.test(ref)],
  // The JSON text of an identity as a payload carries it.
  ["signalIdentities", (text) => isIdentity(JSON.parse(text))],
  ["shardInstances", (instance) => instanceForm.test(instance)],
  // "IDENTITY INSTANCE": whether the identity belongs to the instance's scope.
  ["inScope", (pair) => inScope(...pair.split(" "))],
  ["pagePatterns", (pattern) => isPageList([pattern])],
  ["intTexts", isIntText],
  ["floatTexts", isFloatText],
  ["keepNames", keepable],
]) {
  test(`${list} follow the shared table`, () => {
    assert.ok(names[list].length > 10);
    for (const c of names[list]) assert.equal(valid(c.value), c.valid, JSON.stringify(c.value));
  });
}

// The runtime has no rule of its own for event names: the server refuses
// the others. A valid one binds and runs its handler.
test("every valid event name of the shared table binds", async () => {
  const valid = names.eventNames.filter((c) => c.valid);
  assert.ok(valid.length > 3);
  for (const { value } of valid) {
    const el = h("div", { "data-ts-a.0": `e ${value} [[0,"i","0"]]` });
    const { signals } = start(makeDocument(el), { a: [[(n) => () => n.set(n.get() + 1n), "s"]] });
    el.dispatch(value);
    await settle();
    assert.equal(signals.get("0").get(), 1n, value);
  }
});

// The marker kinds the runtime binds are the server's (markers.json; the
// server side: rx/ref/kinds_test.go).
test("the runtime's marker kinds are the shared table's", () => {
  const markers = table("markers.json");
    assert.deepEqual(Object.keys(markers).sort(), ["handlerOptions", "kinds", "modelOptions", "signalBindings", "triggers"]);
  assert.ok(markers.kinds.filter((c) => c.valid).length >= 6);
  for (const c of markers.kinds) {
    assert.deepEqual(Object.keys(c).sort(), ["valid", "value"]);
    assert.equal(isMarkerKind(c.value), c.valid, JSON.stringify(c.value));
  }
});

// The options of handler and model markers (markers.json; the server side:
// internal/render/options_test.go). A case is "KIND OPTIONS" for a handler.
test("the runtime's marker options are the shared table's", () => {
  const markers = table("markers.json");
  assert.ok(markers.handlerOptions.length > 40 && markers.modelOptions.length > 10);
  for (const c of markers.handlerOptions) {
    assert.deepEqual(Object.keys(c).sort(), ["valid", "value"]);
    const space = c.value.indexOf(" ");
    const [kind, options] = space < 0 ? [c.value, ""] : [c.value.slice(0, space), c.value.slice(space + 1)];
    assert.equal(parses(() => parseHandlerOptions(kind, options)), c.valid, JSON.stringify(c.value));
  }
  for (const c of markers.modelOptions) assert.equal(parses(() => parseModelOptions(c.value)), c.valid, JSON.stringify(c.value));
  assert.ok(markers.triggers.length > 20);
  for (const c of markers.triggers) assert.equal(parses(() => parseTrigger(c.value)), c.valid, JSON.stringify(c.value));
});

test("the runtime's limits are the shared table's", () => {
  assert.equal(shardLimits.bytes, limits.bodyBytes);
  assert.equal(shardLimits.elements, limits.elementsPerValue);
  assert.equal(shardLimits.signals, limits.signalsPerScope);
  assert.equal(maxDepth, limits.valueDepth);
  // fieldsPerStruct and descriptorBytes have no counterpart in the runtime:
  // the server checks them.
  assert.ok(Number.isInteger(limits.fieldsPerStruct) && Number.isInteger(limits.descriptorBytes));
});

// Every header and attribute name of the protocol the runtime's sources
// write is in protocol.json, spelled the same, and so is the kind of the
// head region's marker comments; the server's test checks its sources
// against the same file.
test("the runtime's protocol names are the shared table's", () => {
  const protocol = table("protocol.json");
  assert.deepEqual(Object.keys(protocol).sort(), ["attributes", "failures", "headMarker", "headers", "regionMarker", "stale", "transitionTypes", "visitor"]);
  assert.equal(headMarker, protocol.headMarker, "the kind of the head region's marker comments");
  assert.equal(regionMarker, protocol.regionMarker, "the kind of the page region's marker comments");
  const names = new Set([...protocol.headers, ...protocol.attributes]);
  const used = new Set();
  // The runtime's modules and the end-to-end drivers, which name them too.
  for (const dir of [new URL("../", import.meta.url), new URL("../e2e/", import.meta.url)]) {
    for (const file of readdirSync(dir).filter((f) => f.endsWith(".js"))) {
      const source = readFileSync(new URL(file, dir), "utf8");
      for (const [name] of source.matchAll(/\bx-templstack(?:-[a-z]+)+|\bdata-templstack(?:-[a-z]+)*/gi)) used.add(name);
    }
  }
  assert.ok(used.size >= 8, [...used].join(" "));
  for (const name of used) assert.ok(names.has(name), `${name} is not in protocol.json`);
});

// The answers of a chosen failure (ui.Fail, cx.Fail) by request kind, which
// the tests that fake the server answer with (navigate.fail.test.mjs,
// runtime.fail.test.mjs); ui/failshared_test.go checks them against the
// server's handlers.
test("the failure answers of the shared table are well formed", () => {
  const { failures } = table("protocol.json");
  assert.deepEqual([...new Set(failures.map((row) => row.request))].sort(), ["document", "navigate", "procedure", "shard"]);
  for (const row of failures) {
    for (const key of Object.keys(row)) assert.ok(["request", "errorPage", "status", "type", "body", "headers"].includes(key), key);
    assert.ok(row.status >= 400 && row.status <= 599, String(row.status));
    assert.equal(typeof (row.errorPage ? row.type : row.body), "string");
    // An answer carries the page header exactly when it is an error page.
    assert.equal(row.headers["X-Templstack-Page"] === "BUILD", row.errorPage === true, JSON.stringify(row));
  }
});

// The form rule of redirect destinations. admitted is the server's: the
// browser never sees the origins AllowRedirect admitted, so it only reads
// the key.
test("redirect destinations follow the shared table", () => {
  const redirects = table("redirects.json");
  assert.deepEqual(Object.keys(redirects).sort(), ["admitted", "destinations", "maxBytes"]);
  // At most maxBytes as written, in either form.
  assert.equal(redirects.maxBytes, maxDestination);
  for (const [prefix, form] of [["/", "path"], ["/signin?next=", "path"], ["https://pay.example/", "absolute"]]) {
    const long = (n) => prefix + "a".repeat(n - prefix.length);
    assert.equal(destinationForm(long(redirects.maxBytes)), form, `${prefix} at the limit`);
    assert.equal(destinationForm(long(redirects.maxBytes + 1)), "refused", `${prefix} over the limit`);
  }
  assert.ok(redirects.admitted.every((origin) => destinationForm(origin) === "absolute"));
  const counts = { path: 0, absolute: 0, refused: 0 };
  for (const c of redirects.destinations) {
    assert.deepEqual(Object.keys(c).sort(), ["form", "value"]);
    assert.equal(destinationForm(c.value), c.form, JSON.stringify(c.value));
    counts[c.form]++;
  }
  for (const [form, n] of Object.entries(counts)) assert.ok(n >= 8, `${form}: ${n} cases`);
});

// The keys of URL state and snapshots, the kinds of a signal's binding and
// the length limit of a query value are the server's (add-url-state; the
// server side: internal/render/shared_test.go, options_test.go).
test("the runtime's URL-state rules are the shared tables'", () => {
  assert.ok(names.stateKeys.length >= 10);
  for (const c of names.stateKeys) assert.equal(isStateKey(c.value), c.valid, JSON.stringify(c.value));
  for (const c of table("markers.json").signalBindings) assert.equal([...bindingKinds, ...storageKinds].includes(c.value), c.valid, JSON.stringify(c.value));
  assert.equal(queryValueBytes, limits.queryValueBytes);
});
