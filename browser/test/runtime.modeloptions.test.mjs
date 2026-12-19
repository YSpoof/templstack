// Two-way bindings with options (add-handler-options): data-ts-model="PAYLOAD
// lazy" or "PAYLOAD debounce:MS". The field shows what is typed at once;
// only the write to the signal waits.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { setImmediate as settle } from "node:timers/promises";
import { comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { listenerOptions } from "./fakeDomExtra.mjs";

const text = [0, "t", "a"];
const bound = (payload, options, attributes = {}) => ({ ...attributes, "data-ts-model": `${JSON.stringify(payload)} ${options}` });

// b0.0 copies the field's signal into a second signal when a handler runs.
const table = { b0: [[(s, out) => () => { out.set(s.get()); }, "ss"]] };
const copy = { "data-ts-b0.0": `e keydown ${JSON.stringify([text, [1, "t", ""]])}` };

// Scenario "Search box".
test("debounce writes the signal after the last input, while the field shows the typing", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("input", { type: "search", ...bound([text], "debounce:300") });
  const { signals } = start(makeDocument(el), {});
  const s = signals.get("0");
  el.typeInto("ab", 2);
  t.mock.timers.tick(200);
  el.typeInto("abc", 3);
  assert.equal(el.value, "abc");
  t.mock.timers.tick(299);
  assert.equal(s.get(), "a");
  t.mock.timers.tick(1);
  assert.equal(s.get(), "abc");
});

test("change writes a debounced field at once", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("input", bound([text], "debounce:300"));
  const { signals } = start(makeDocument(el), {});
  el.typeInto("ab", 2);
  el.dispatch("change");
  assert.equal(signals.get("0").get(), "ab");
});

// Scenario "Lazy field".
test("lazy writes on change only", () => {
  for (const [tag, attributes, payload, typed, want] of [
    ["input", {}, [text], "ax", "ax"],
    ["textarea", {}, [text], "ax", "ax"],
    ["input", { type: "number" }, [[0, "i", "1"]], "5", 5n],
  ]) {
    const el = h(tag, bound(payload, "lazy", attributes));
    const { signals } = start(makeDocument(el), {});
    const before = signals.get("0").get();
    el.typeInto(typed, typed.length);
    assert.equal(signals.get("0").get(), before, tag);
    el.dispatch("change");
    assert.equal(signals.get("0").get(), want, tag);
  }
});

// Scenario "Enter reads the typed text".
test("a handler of the field makes the waiting write first", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("input", { ...bound([text], "debounce:300"), ...copy });
  const { signals } = start(makeDocument(el), table);
  el.typeInto("ab", 2);
  el.dispatch("keydown", { key: "Enter" });
  assert.equal(signals.get("1").get(), "ab");
  assert.equal(signals.get("0").get(), "ab");
  t.mock.timers.tick(300);
  assert.equal(signals.get("0").get(), "ab", "written once");
});

// A shortcut on the window saves what is typed in the focused field.
test("a handler anywhere makes the waiting write of the focused field first", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const el = h("input", bound([text], "debounce:300"));
  const saver = h("div", { "data-ts-b0.0": `w keydown ${JSON.stringify([text, [1, "t", ""]])}` });
  const doc = makeDocument(el, saver);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  el.focus();
  el.typeInto("ab", 2);
  view.dispatch("keydown", { key: "s", ctrlKey: true });
  assert.equal(signals.get("1").get(), "ab");
});

// Scenario "Submit flushes": the form's submit runs the write in the capture
// phase, before every submit handler (checked in the browser by
// options_e2e_test.go).
test("the field's form flushes the waiting write on submit, in the capture phase", () => {
  const el = h("input", bound([text], "lazy"));
  const form = h("form", {}, el);
  const { signals } = start(makeDocument(form), {});
  assert.deepEqual(listenerOptions.get(form).get("submit"), [{ capture: true }]);
  el.typeInto("ab", 2);
  form.dispatch("submit");
  assert.equal(signals.get("0").get(), "ab");
});

// A released part's waiting write no new binding of the field takes over is
// made once the release is done (an update binds its new content in the
// same task), whether or not the field is still in the page.
test("a waiting write no binding takes over is made after the release, also once the field is gone", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  for (const connected of [true, false]) {
    const el = h("input", bound([text], "debounce:300"));
    const doc = makeDocument(el);
    const page = start(doc, {});
    el.typeInto("ab", 2);
    if (!connected) doc.removeChild(el);
    page.dispose();
    assert.equal(page.signals.get("0").get(), "a", `connected ${connected}: not during the release`);
    await settle();
    assert.equal(page.signals.get("0").get(), "ab", `connected ${connected}`);
    t.mock.timers.tick(1000);
    assert.equal(page.signals.get("0").get(), "ab", `connected ${connected}`);
  }
});

// The fake server renders the field from the value the request carries, as
// the server does: the request carries "a". The field's new binding takes
// the waiting write over: it is made on change, as before the update.
test("a shard rendered again keeps what was typed in its lazy field", async () => {
  const content = (value) => [h("input", bound([["1:0", "t", value]], "lazy"))];
  const { fetch } = fakeFetch((r) => [200, "text/html; charset=utf-8", `<p>${r.body.signals["1:0"][1]}</p>`]);
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[0, "t", ""]])}`), ...content("a"), comment("/ts#"));
  for (const value of ["a", "ab"]) doc.fragments.set(`<p>${value}</p>`, () => content(value));
  const owner = start(doc, {}, { fetch });
  const field = doc.querySelector("input");
  field.typeInto("ab", 2);
  owner.signals.get("0").set("again");
  await settle();
  await settle();
  assert.equal(doc.querySelector("input"), field, "the field is kept");
  assert.equal(field.value, "ab");
  assert.equal(owner.signals.get('"1:0"').get(), "a", "the write still waits");
  field.dispatch("change");
  assert.equal(owner.signals.get('"1:0"').get(), "ab");
});

test("options on a checkbox, radio button or select, or malformed options, skip the binding", (t) => {
  const errors = captureErrors(t);
  const cases = [
    ["input", { type: "checkbox" }, [[0, "b", "true"]], "lazy"],
    ["input", { type: "radio", value: "a" }, [text, "a"], "lazy"],
    ["select", {}, [text], "debounce:300"],
    ["input", {}, [text], "debounce:0"],
    ["input", {}, [text], "Lazy"],
    ["input", {}, [text], "lazy,debounce:300"],
  ];
  for (const [tag, attributes, payload, options] of cases) {
    const el = h(tag, bound(payload, options, attributes));
    start(makeDocument(el), {});
    assert.equal(el.listenerCount("input") + el.listenerCount("change") + el.listenerCount("click"), 0, `${tag} ${options}`);
  }
  assert.equal(errors.length, cases.length);
  for (const [message] of errors) assert.equal(message, "templstack: binding data-ts-model skipped");
});
