// Flash messages in place (add-form-stay-flash-reset): the header
// X-Templstack-Flash of browser/testdata/flash.json, whose server side is
// ui/flashshared_test.go, and templstack:flash after a procedure's result.
// The stay and the 422 of a form are in form.stay.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { flashLimits, flashOf } from "../appEvents.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/flash.json", import.meta.url), "utf8"));

const withFlash = (value) => ({ headers: { get: (name) => (name === "X-Templstack-Flash" ? value : null) } });

test("flash.json holds only what this test knows", () => {
  assert.deepEqual(Object.keys(table).sort(), ["limits", "refused", "values"]);
  assert.deepEqual(flashLimits, table.limits);
});

// Scenario "Text outside ASCII": every value of the table carries its flash.
test("the runtime reads every flash of the shared table", (t) => {
  const errors = captureErrors(t);
  for (const { kind, text, value } of table.values) assert.deepEqual(flashOf(withFlash(value)), { kind, text }, value);
  assert.equal(flashOf(withFlash(null)), null, "no header");
  assert.deepEqual(errors, []);
});

// Scenario "Header that breaks the rules": none, reported in the console.
test("a refused flash is none and is reported", (t) => {
  const errors = captureErrors(t);
  const kind = "k".repeat(table.limits.kindBytes);
  const text = "é".repeat(table.limits.textBytes / 2);
  assert.deepEqual(flashOf(withFlash(`${kind}%3A${encodeURIComponent(text)}`)), { kind, text }, "at the limits");
  const over = [`${kind}k%3Ax`, `k%3A${encodeURIComponent(text)}x`];
  for (const value of [...table.refused, ...over]) {
    assert.equal(flashOf(withFlash(value)), null, value);
  }
  assert.equal(errors.length, table.refused.length + over.length);
  assert.ok(errors.every(([message]) => message === "templstack: the flash of an answer was refused"));
});

// The translated form of `n.Set(p.Call(n.Get()))`, and the texts of
// p.Pending() and p.Failed().
const exprs = {
  c: [
    [(n, p) => async () => { n.set((await p.call(n.get()))); }, "sp"],
    [(p) => String(p.pending()), "p"],
    [(p) => p.failed(), "p"],
  ],
};

// Scenario "Procedure result" (runtime side): templstack:flash on the
// document after the result is in, Failed() cleared and the call's
// bookkeeping ended (its policy turn, Pending(), the busy count), before the
// procedure's own events; no templstack:error is dispatched. The moment is
// pinned in frameworkEvents.test.mjs.
test("a procedure's result dispatches templstack:flash before its events", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, {});
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"], "p"]) });
  const pending = h("span", {}, comment(`ts$ c.1 ${JSON.stringify(["p"])}`), "false", comment("/ts$"));
  const failed = h("span", {}, comment(`ts$ c.2 ${JSON.stringify(["p"])}`), "", comment("/ts$"));
  const doc = makeDocument(button, pending, failed);
  const view = withWindow(doc);
  const log = [];
  const state = () => [pending.textContent, failed.textContent];
  doc.addEventListener("templstack:flash", (e) => log.push([e.type, e.detail, e.bubbles, e.cancelable]));
  doc.addEventListener("templstack:error", (e) => log.push([e.type, e.detail]));
  view.addEventListener("app:toast", (e) => log.push([e.type, e.detail]));
  start(doc, exprs, { fetch });
  button.dispatch("click");
  await settle();
  const headers = { "X-Templstack-Flash": "success%3ASaved", "X-Templstack-Emit": '[["app:toast","x"]]' };
  assert.deepEqual(state(), ["true", ""]);
  requests[0].respond(200, "application/json", JSON.stringify(["i", "5"]), "", headers);
  await settle();
  assert.deepEqual(state(), ["false", ""], "the call's bookkeeping ended");
  assert.deepEqual(log, [
    ["templstack:flash", { kind: "success", text: "Saved" }, false, false],
    ["app:toast", "x"],
  ]);
  assert.deepEqual(errors, []);
});
