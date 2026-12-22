// A page's own script that writes a bound field (an input mask, a custom
// select): what it dispatches so that the signal follows, and what a write
// from the signal dispatches on the field (docs/bindings.md, "Form fields").
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";

// model binds the fields built by h(tag, attributes, model) to the signal 0
// and returns the fields and the signal.
const model = (...fields) => {
  const els = fields.map(([tag, attributes, value]) => h(tag, { ...attributes, "data-ts-model": value }));
  const { signals } = start(makeDocument(...els), {});
  return { els, s: signals.get("0") };
};

const text = JSON.stringify([[0, "t", "a"]]);

test("a script sets a text field's value and dispatches input or change: the signal follows", () => {
  for (const [tag, attributes] of [["input", {}], ["input", { type: "search" }], ["textarea", {}], ["select", {}]]) {
    for (const event of ["input", "change"]) {
      const { els: [el], s } = model([tag, attributes, text]);
      el.value = "b";
      assert.equal(s.get(), "a", `${tag}: setting value alone writes nothing`);
      el.dispatch(event);
      assert.equal(s.get(), "b", `${tag} after ${event}`);
    }
  }
});

test("a script sets a number field's value and dispatches input: the signal follows; change alone does not", () => {
  const { els: [el], s } = model(["input", { type: "number" }, JSON.stringify([[0, "i", "1"]])]);
  el.value = "7";
  el.dispatch("change");
  assert.equal(s.get(), 1n, "a number field writes on input");
  el.dispatch("input");
  assert.equal(s.get(), 7n);
});

test("a script sets checked and dispatches change: a checkbox's and a radio group's signal follow; input does not", () => {
  const { els: [box], s } = model(["input", { type: "checkbox" }, JSON.stringify([[0, "b", false]])]);
  box.checked = true;
  box.dispatch("input");
  assert.equal(s.get(), false);
  box.dispatch("change");
  assert.equal(s.get(), true);

  const radio = (value) => ["input", { type: "radio", name: "size" }, JSON.stringify([[0, "t", "s"], value])];
  const { els: [small, medium], s: size } = model(radio("s"), radio("m"));
  small.checked = false;
  medium.checked = true;
  medium.dispatch("change");
  assert.equal(size.get(), "m");
});

// A script that unchecks every radio of a group and dispatches change (the
// runtime emptying a sensitive group after a 422, form.js) empties the
// signal: the next render checks none.
test("a script unchecks a radio group and dispatches change: its signal is emptied", () => {
  const radio = (value) => ["input", { type: "radio", name: "size" }, JSON.stringify([[0, "t", "s"], value])];
  const { els: [small], s: size } = model(radio("s"), radio("m"));
  small.checked = false;
  small.dispatch("input");
  assert.equal(size.get(), "s");
  small.dispatch("change");
  assert.equal(size.get(), "");
});

test("with Lazy, a script dispatches change: input alone leaves the signal", () => {
  for (const [attributes, payload, before, typed, want] of [
    [{}, [[0, "t", "a"]], "a", "b", "b"],
    [{ type: "number" }, [[0, "i", "1"]], 1n, "7", 7n],
  ]) {
    const { els: [el], s } = model(["input", attributes, `${JSON.stringify(payload)} lazy`]);
    el.value = typed;
    el.dispatch("input");
    assert.equal(s.get(), before, "input alone waits");
    el.dispatch("change");
    assert.equal(s.get(), want);
  }
});

test("with Debounce, a script's input writes after the delay and change at once", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const { els: [el], s } = model(["input", {}, `${text} debounce:300`]);
  el.value = "b";
  el.dispatch("input");
  t.mock.timers.tick(299);
  assert.equal(s.get(), "a", "input waits for the delay");
  t.mock.timers.tick(1);
  assert.equal(s.get(), "b");
  el.value = "c";
  el.dispatch("input");
  el.dispatch("change");
  assert.equal(s.get(), "c", "change writes at once");
});

test("a write from the signal into the field dispatches no event on it", async () => {
  for (const [tag, attributes, payload, next, read] of [
    ["input", {}, [[0, "t", "a"]], "b", (el) => el.value],
    ["select", {}, [[0, "t", "a"]], "b", (el) => el.value],
    ["input", { type: "number" }, [[0, "i", "1"]], 7n, (el) => el.value],
    ["input", { type: "checkbox" }, [[0, "b", false]], true, (el) => el.checked],
  ]) {
    const { els: [el], s } = model([tag, attributes, JSON.stringify(payload)]);
    const seen = [];
    for (const type of ["input", "change"]) el.addEventListener(type, () => seen.push(type));
    s.set(next);
    await settle();
    assert.equal(String(read(el)), String(next), `${tag} ${attributes.type ?? ""} shows the signal`);
    assert.deepEqual(seen, [], `${tag} ${attributes.type ?? ""}: no event`);
  }
});
