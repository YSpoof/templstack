// A reset of a form (the runtime's after a stay, a reset button, a script's
// form.reset()) puts its fields back without an input event; the signals
// bound to them follow a task later (model.js, followReset).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as waitFor } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // a field's form

// inForm binds field, built with the server's default in its attributes, to
// signal 0 of payload, inside a form, and returns the form and the signal.
const inForm = (t, field, payload) => {
  captureErrors(t);
  field.setAttribute("data-ts-model", JSON.stringify(payload));
  const form = h("form", {}, field);
  const { signals } = start(makeDocument(form), {});
  return { form, s: signals.get("0") };
};

test("a text field's signal follows a reset of its form", async (t) => {
  const el = h("input", { name: "Name", value: "a" });
  const { form, s } = inForm(t, el, [[0, "t", "a"]]);
  el.typeInto("typed", 5);
  assert.equal(s.get(), "typed");
  await settle(); // the field shows the signal, as long before a reset
  form.reset();
  assert.equal(el.value, "a");
  await waitFor(5);
  assert.equal(s.get(), "a");
});

test("a checkbox's signal follows a reset of its form", async (t) => {
  const el = h("input", { name: "Terms", type: "checkbox" });
  const { form, s } = inForm(t, el, [[0, "b", false]]);
  el.checked = true;
  el.dispatch("change");
  assert.equal(s.get(), true);
  await settle();
  form.reset();
  assert.equal(el.checked, false);
  await waitFor(5);
  assert.equal(s.get(), false);
});

test("a select's signal follows a reset of its form", async (t) => {
  const el = h("select", { name: "Size" }, h("option", { value: "s", selected: "" }, "S"), h("option", { value: "m" }, "M"));
  const { form, s } = inForm(t, el, [[0, "t", "s"]]);
  el.value = "m";
  el.dispatch("change");
  assert.equal(s.get(), "m");
  await settle();
  form.reset();
  assert.equal(el.value, "s");
  await waitFor(5);
  assert.equal(s.get(), "s");
});

// main's Bind rule: an element that writes its own value carries the marker
// alone; its attribute is the default a reset returns to, and the signal
// follows it.
test("a field with its own value attribute: the signal follows the reset to it", async (t) => {
  const el = h("input", { name: "Name", value: "own" });
  const { form, s } = inForm(t, el, [[0, "t", "signal"]]);
  await settle();
  assert.equal(el.value, "signal");
  form.reset();
  await waitFor(5);
  assert.deepEqual([el.value, s.get()], ["own", "own"]);
});

test("a released field no longer follows a reset", async (t) => {
  const el = h("input", { name: "Name", value: "a" });
  captureErrors(t);
  el.setAttribute("data-ts-model", JSON.stringify([[0, "t", "a"]]));
  const form = h("form", {}, el);
  const owner = start(makeDocument(form), {});
  const s = owner.signals.get("0");
  el.typeInto("typed", 5);
  await settle();
  form.reset();
  owner.dispose();
  await waitFor(5);
  assert.equal(s.get(), "typed");
});
