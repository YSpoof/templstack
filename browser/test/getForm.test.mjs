// GET forms (add-navigation-hooks): the rule of testdata/getforms.json and
// what is read from a form and its submitter.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { getFormDestination, submissionOf } from "../getForm.js";
import { followsInPlace } from "../navigateRules.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/getforms.json", import.meta.url), "utf8"));
const keys = ["method", "formMethod", "target", "formTarget", "baseTarget", "action", "formAction", "base", "reload", "fields"];

test("GET form submissions follow the shared table", () => {
  assert.deepEqual(Object.keys(table).sort(), ["base", "cases", "location", "patterns"]);
  for (const c of table.cases) {
    const location = { href: c.location ?? table.location };
    // location, when given, is the document's own for this case.
    assert.deepEqual(Object.keys(c).filter((key) => key !== "location").sort(), ["submission", "url", "why"]);
    for (const key of Object.keys(c.submission)) assert.ok(keys.includes(key), `${c.why}: ${key}`);
    const submission = { method: null, formMethod: null, target: null, formTarget: null, baseTarget: "", action: null, formAction: null, base: table.base, reload: false, ...c.submission };
    const follows = (link) => followsInPlace(link, location, table.patterns);
    assert.equal(getFormDestination(submission, location, follows)?.href ?? null, c.url, c.why);
  }
  for (const verdict of [true, false]) assert.ok(table.cases.filter((c) => (c.url !== null) === verdict).length >= 10);
});

// The entries themselves come from the browser's FormData(form, submitter),
// which the fake DOM does not have: _charset_, dirname, an image button's
// coordinates, select multiple, disabled and unchecked controls, and
// controls joined with form="id" are the browser's rules, not this
// module's. The test below checks only that the submitter is passed on.
test("a submission is read from the form, its submitter, the base element and the ancestors", () => {
  const button = h("button", { formaction: "/find", formmethod: "get", formtarget: "_self", name: "go", value: "1" });
  const plain = h("button", {});
  const form = h("form", { method: "post", action: "/search", target: "_blank" }, plain, button);
  const doc = makeDocument(h("html", {}, h("head", {}, h("base", { target: "frame" })), h("body", {}, h("div", { "data-templstack-replace": "", "data-templstack-noscroll": "x" }, form))));
  const window = withWindow(doc, "https://site.test/a");
  window.FormData = class {
    constructor(form, submitter) {
      this.entries = [["q", "x"], ...(submitter === undefined ? [] : [[submitter.getAttribute("name"), submitter.getAttribute("value")]])];
    }
    [Symbol.iterator]() {
      return this.entries[Symbol.iterator]();
    }
  };
  const read = submissionOf(form, button, doc);
  assert.deepEqual(read, {
    method: "post",
    formMethod: "get",
    target: "_blank",
    formTarget: "_self",
    baseTarget: "frame",
    action: "/search",
    formAction: "/find",
    base: doc.baseURI,
    reload: false,
    fields: [["q", "x"], ["go", "1"]],
    replace: true,
    noscroll: true,
  });
  const alone = submissionOf(form, null, doc);
  assert.deepEqual([alone.formMethod, alone.formAction, alone.fields], [null, null, [["q", "x"]]]);
  assert.equal(submissionOf(form, plain, doc).formTarget, null, "a submitter without its own attributes");
});
