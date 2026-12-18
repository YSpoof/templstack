// A handler that captures a page's optional string (*string, type ?t): the
// generator's table entry for `func() { shown.Set(*lang) }` and its payload
// as the server writes it, null or the string (render/payload.go), bound
// and run by the runtime.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";

// e1: `shown.Set(*lang)`, captures shown (a string signal) and lang.
const table = { e1: [[(shown, lang) => () => { shown.set($.deref(lang)); }, ["st", "?t"]]] };

/** page binds a button whose handler has the payload's optional string lang. */
const page = (t, lang) => {
  const errors = captureErrors(t);
  const button = h("button", { ...on("click", "e1.0", [[0, "t", ""], lang]) });
  const owner = start(makeDocument(button), table);
  return { errors, shown: owner.signals.get("0"), click: () => button.dispatch("click") };
};

test("the payload's string is the handler's *lang", async (t) => {
  for (const lang of ["pt-BR é😀", ""]) {
    const { errors, shown, click } = page(t, lang);
    click();
    await settle();
    assert.deepEqual([shown.get(), errors], [lang, []]);
  }
});

test("the payload's null is a nil *lang: the handler panics as Go does and sets nothing", async (t) => {
  const { errors, shown, click } = page(t, null);
  click();
  await settle();
  assert.equal(shown.get(), "");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0].join(" ")), /nil pointer dereference/);
});

test("a payload that is neither null nor a string skips the binding", async (t) => {
  for (const lang of [5, false, [], {}, ["x"]]) {
    const { errors, shown, click } = page(t, lang);
    click();
    await settle();
    assert.equal(shown.get(), "", JSON.stringify(lang));
    assert.match(String(errors[0]?.join(" ")), /string expected/, JSON.stringify(lang));
  }
});
