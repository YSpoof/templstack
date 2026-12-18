// The action of a form in a render the browser makes is the server's
// (browser/testdata/formaction.json; the Go side:
// internal/render/formaction_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { formAction } from "../formAction.js";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/formaction.json", import.meta.url), "utf8"));

/** split returns the location parts of a request target, as the server cuts it. */
const split = (target) => {
  const [address] = target.split("#", 1);
  const at = address.indexOf("?");
  return at < 0 ? { pathname: address, search: "" } : { pathname: address.slice(0, at), search: address.slice(at) };
};

test("the action is the server's for each case of formaction.json", () => {
  assert.ok(cases.length >= 30);
  for (const c of cases) {
    assert.equal(formAction(split(c.target), c.name, c.key), c.action, JSON.stringify(c));
  }
});

test("each target that is not raw is what a browser's location holds", () => {
  for (const c of cases.filter((c) => !c.raw)) {
    const u = new URL(`http://example.test${c.target}`);
    assert.equal(u.pathname + u.search + u.hash, c.target, c.target);
    assert.equal(formAction(u, c.name, c.key), c.action, c.target);
  }
});

test("an empty search is no query", () => {
  assert.equal(formAction({ pathname: "/p", search: "?" }, "f", ""), "/p?_form=f");
});

// A long address is the visitor's (a link someone wrote): the server writes
// its action, and so must the browser. Spreading the bytes of a pair's key
// or of the path as arguments overflows the stack from some hundred
// thousand on (65536 in one engine), which stopped the render.
test("a long path or query pair gives the action, as on the server", () => {
  const long = "a".repeat(600000);
  assert.equal(formAction({ pathname: "/p", search: `?${long}` }, "f", ""), `/p?${long}&_form=f`);
  assert.equal(formAction({ pathname: "/p", search: `?${long}=1&_form=x` }, "f", ""), `/p?${long}=1&_form=f`);
  assert.equal(formAction({ pathname: `/${long}`, search: "" }, "f", ""), `/${long}?_form=f`);
  assert.equal(formAction({ pathname: `/_templstack/${long}`, search: "" }, "f", ""), "?_form=f");
});
