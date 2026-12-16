// The runtime's Trusted Types policy (add-trusted-types-policy). Each test
// evaluates its own copy of trusted.js (a query in the specifier) with the
// factory it puts on the global, as a document evaluates the module once.
import { test } from "node:test";
import assert from "node:assert/strict";
import { serverUrl } from "../procedure.js";
import { Trusted, fakeTrustedTypes } from "./fakeTrustedTypes.mjs";
import { captureErrors } from "./testStart.mjs";

let copies = 0;

// load evaluates a new copy of trusted.js with factory as trustedTypes.
const load = async (t, factory) => {
  const had = Object.hasOwn(globalThis, "trustedTypes");
  const original = globalThis.trustedTypes;
  globalThis.trustedTypes = factory;
  t.after(() => {
    if (had) globalThis.trustedTypes = original;
    else delete globalThis.trustedTypes;
  });
  return import(`../trusted.js?copy=${++copies}`);
};

const worker = serverUrl("/_templstack/serviceWorker.js");

// Addresses that are not the worker's: another origin, another path, a
// query or a fragment (which a server may read), data: and blob: URLs, the
// path alone, and what is not a string.
const others = [
  "https://elsewhere.test/_templstack/serviceWorker.js",
  serverUrl("/_templstack/serviceWorkerBuild.js"),
  serverUrl("/serviceWorker.js"),
  serverUrl("/_templstack/runtime.js"),
  `${worker}?v=2`,
  `${worker}?`,
  `${worker}#x`,
  `${new URL(worker).origin}/_templstack/./serviceWorker.js`,
  `${new URL(worker).origin}/_TEMPLSTACK/serviceWorker.js`,
  "data:text/javascript,self.close()",
  `blob:${new URL(worker).origin}/0c1e2d3f-0000-4000-8000-000000000000`,
  "/_templstack/serviceWorker.js",
  "",
  new URL(worker),
  null,
];

test("the policy is created once, named templstack, without createScript", async (t) => {
  const factory = fakeTrustedTypes();
  const trusted = await load(t, factory);
  assert.equal(factory.created.length, 1);
  const [{ name, rules }] = factory.created;
  assert.equal(name, "templstack");
  assert.deepEqual(Object.keys(rules).sort(), ["createHTML", "createScriptURL"]);
  trusted.answerHtml("<p>a</p>");
  trusted.renderedHtml("<p>b</p>");
  trusted.workerUrl();
  assert.equal(factory.created.length, 1, "no creation per call");
  assert.deepEqual(Object.keys(trusted).sort(), ["answerHtml", "renderedHtml", "workerUrl"]);
});

test("answerHtml and renderedHtml hand back the policy's TrustedHTML of the text unchanged", async (t) => {
  const trusted = await load(t, fakeTrustedTypes());
  const html = '<p onclick="x()">a</p><script>alert(1)</script>';
  for (const value of [trusted.answerHtml(html), trusted.renderedHtml(html)]) {
    assert.ok(value instanceof Trusted);
    assert.equal(value.kind, "TrustedHTML");
    assert.equal(value.text, html, "a funnel, not a sanitizer");
  }
});

test("workerUrl blesses the worker's address; the policy refuses any other script URL", async (t) => {
  const factory = fakeTrustedTypes();
  const trusted = await load(t, factory);
  const value = trusted.workerUrl();
  assert.ok(value instanceof Trusted);
  assert.equal(value.kind, "TrustedScriptURL");
  assert.equal(value.text, worker);
  const [{ rules }] = factory.created;
  assert.equal(rules.createScriptURL(worker), worker);
  for (const url of others) assert.throws(() => rules.createScriptURL(url), TypeError, String(url));
});

test("without Trusted Types the helpers return plain strings", async (t) => {
  const trusted = await load(t, undefined);
  assert.equal(trusted.answerHtml("<p>a</p>"), "<p>a</p>");
  assert.equal(trusted.renderedHtml("<p>b</p>"), "<p>b</p>");
  assert.equal(trusted.workerUrl(), worker);
});

test("a refused policy is reported once and the helpers fall back to strings", async (t) => {
  const errors = captureErrors(t);
  const refused = new TypeError("Refused to create a TrustedTypePolicy named 'templstack'");
  const factory = fakeTrustedTypes({ refuse: refused });
  const trusted = await load(t, factory);
  assert.equal(factory.created.length, 1);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /^templstack: the Trusted Types policy templstack was refused; add it to the Content-Security-Policy as trusted-types templstack/);
  assert.equal(errors[0][1], refused);
  assert.equal(trusted.answerHtml("<p>a</p>"), "<p>a</p>");
  assert.equal(trusted.renderedHtml("<p>b</p>"), "<p>b</p>");
  assert.equal(trusted.workerUrl(), worker);
  assert.equal(errors.length, 1, "once, not per call");
});
