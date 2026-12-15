// Field bindings (add-bind-field): data-ts-model="[SIGNAL, [FIELD]]" binds a
// form field to one field of the struct a signal holds.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as waitFor } from "node:timers/promises";
import { effect } from "../reactive.js";
import { fieldTarget, liveViews } from "../keyedModel.js";
import { captureErrors, owner, start } from "./testStart.mjs";
import { h, makeDocument } from "./fakeDom.mjs";
import { pageTable } from "./markerFake.mjs";

const carType = "{Model:t,Cost:t,Year:i,Price:f,Used:b,Color:t}";
const wireCar = (fields = {}) => ({ Model: "Golf", Cost: "1.5", Year: "2020", Price: "0.1", Used: true, Color: "red", ...fields });
const entry = (fields) => [0, carType, wireCar(fields)];

// element builds a field of a spec "tag:type".
const element = (spec, attributes) => {
  const [tag, type] = spec.split(":");
  return h(tag, type ? { type, ...attributes } : attributes);
};

// bound is a field bound to the field of the struct of signal; options go
// after the payload.
const bound = (spec, signal, field, options = "") => {
  const payload = JSON.stringify([signal, [field]]);
  return element(spec, { "data-ts-model": options === "" ? payload : `${payload} ${options}` });
};

// page binds the fields and returns the signal of identity 0.
const page = (...fields) => start(makeDocument(...fields), {}, { dev: true }).signals.get("0");

for (const [spec, field, shown] of [
  ["input:text", "Model", "Golf"],
  ["textarea", "Model", "Golf"],
  ["select", "Color", "red"],
  ["input:number", "Year", "2020"],
  ["input:number", "Price", "0.1"],
  ["input:number", "Cost", "1.5"],
  ["input:range", "Price", "0.1"],
]) {
  test(`field binding shows the field: ${field} on ${spec}`, () => {
    const el = bound(spec, entry(), field);
    page(el);
    assert.equal(el.value, shown);
  });
}

test("typing writes a copy of the struct with that field changed, once", async () => {
  const el = bound("input:text", entry(), "Model");
  const s = page(el);
  const before = s.value();
  let runs = 0;
  effect(() => {
    s.get();
    runs++;
  });
  el.typeInto("Polo", 4);
  await settle();
  const after = s.value();
  assert.notEqual(after, before);
  assert.ok(Object.isFrozen(after));
  assert.deepEqual(after, { ...before, Model: "Polo" });
  assert.equal(runs, 2, "one run for the write");
  el.typeInto("Polo", 4);
  await settle();
  assert.equal(s.value(), after, "a write of the value the field holds changes nothing");
  assert.equal(runs, 2);
});

test("a write to the signal from elsewhere shows in the field", async () => {
  const el = bound("input:text", entry(), "Model");
  const s = page(el);
  s.set(Object.freeze({ ...s.value(), Model: "Up" }));
  await settle();
  assert.equal(el.value, "Up");
});

test("two fields of one signal keep each other's writes", async () => {
  const signal = entry();
  const model = bound("input:text", signal, "Model");
  const year = bound("input:number", signal, "Year");
  const s = page(model, year);
  model.typeInto("Polo", 4);
  year.typeInto("2021", 4);
  await settle();
  assert.deepEqual([s.value().Model, s.value().Year, s.value().Cost], ["Polo", 2021n, "1.5"]);
  s.set(Object.freeze({ ...s.value(), Model: "Up", Year: 1999n }));
  await settle();
  assert.deepEqual([model.value, year.value], ["Up", "1999"]);
});

test("two inputs of one field follow each other", async () => {
  const signal = entry();
  const one = bound("input:text", signal, "Model");
  const two = bound("textarea", signal, "Model");
  const s = page(one, two);
  one.typeInto("typed", 5);
  await settle();
  assert.deepEqual([two.value, s.value().Model], ["typed", "typed"]);
});

test("an int field takes what parses and keeps its value for what does not", () => {
  const el = bound("input:number", entry(), "Year");
  const s = page(el);
  for (const [typed, want] of [["2021", 2021n], ["20.5", 2021n], ["", 2021n], ["-7", -7n]]) {
    el.typeInto(typed, typed.length);
    assert.equal(s.value().Year, want, JSON.stringify(typed));
  }
});

test("a float64 field on a range input and a string field on a number input", () => {
  const range = bound("input:range", entry(), "Price");
  const cost = bound("input:number", entry(), "Cost");
  const s = page(range, cost);
  range.typeInto("0.25", 4);
  cost.typeInto("1e3", 3);
  assert.deepEqual([s.value().Price, s.value().Cost], [0.25, "1e3"]);
  cost.typeInto("", 0); // what a number input reports for text that is no number
  assert.equal(s.value().Cost, "");
});

test("a select writes its field", () => {
  const el = bound("select", entry(), "Color");
  const s = page(el);
  el.value = "blue";
  el.dispatch("change");
  assert.equal(s.value().Color, "blue");
});

test("a click on a checkbox of a bool field writes it", async () => {
  const box = bound("input:checkbox", entry({ Used: false }), "Used");
  const s = page(box);
  assert.equal(box.checked, false);
  box.checked = true;
  box.dispatch("click", { defaultPrevented: false });
  box.dispatch("change");
  await waitFor(5);
  assert.deepEqual([s.value().Used, s.value().Model], [true, "Golf"]);
});

test("Debounce writes the field once, after the last key; Lazy on change", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const signal = entry();
  const debounced = bound("input:text", signal, "Model", "debounce:300");
  const lazy = bound("input:text", signal, "Color", "lazy");
  const s = page(debounced, lazy);
  debounced.typeInto("a", 1);
  debounced.typeInto("ab", 2);
  t.mock.timers.tick(299);
  assert.equal(s.value().Model, "Golf");
  t.mock.timers.tick(1);
  assert.equal(s.value().Model, "ab");
  lazy.typeInto("x", 1);
  assert.equal(s.value().Color, "red");
  lazy.dispatch("change");
  assert.deepEqual([s.value().Model, s.value().Color], ["ab", "x"]);
});

test("a signal of the page's signal table binds by its reference", async () => {
  const p = pageTable();
  const car = p.sig(0, carType, wireCar());
  const model = bound("input:text", car, "Model");
  const year = bound("input:number", car, "Year");
  const s = page(h("body", {}, model, year, p.comment()));
  assert.deepEqual([model.value, year.value], ["Golf", "2020"]);
  model.typeInto("Polo", 4);
  await settle();
  assert.equal(s.value().Model, "Polo");
});

for (const [name, spec, marker] of [
  ["a signal of a string", "input:text", [[0, "t", "a"], ["Secret"]]],
  ["a signal of a slice", "input:text", [[0, "[t]", ["a"]], ["Secret"]]],
  ["an unknown field", "input:text", [entry(), ["Secret"]]],
  ["two fields", "input:text", [entry(), ["Model", "Secret"]]],
  ["no field", "input:text", [entry(), []]],
  ["a field name that is no string", "input:text", [entry(), [7]]],
  ["a field that holds a slice", "input:text", [[0, "{Secret:[t]}", { Secret: [] }], ["Secret"]]],
  ["a bool field on a text input", "input:text", [entry(), ["Used"]]],
  ["a string field on a checkbox", "input:checkbox", [entry(), ["Model"]]],
]) {
  test(`field binding refused: ${name}`, (t) => {
    const errors = captureErrors(t);
    const el = element(spec, { "data-ts-model": JSON.stringify(marker), value: "untouched" });
    page(el);
    assert.equal(errors.length, 1, "one report");
    assert.equal(errors[0][0], "templstack: binding data-ts-model skipped");
    assert.ok(!String(errors[0][1].message).includes("Secret"), "the field's name stays out of the report");
    assert.equal(el.value, "untouched", "the field is left alone");
  });
}

test("a view lives while a binding of its field does", () => {
  const ctx = { signals: new Map(), dev: true };
  const [first, second] = [owner(), owner()];
  const a = fieldTarget([entry(), ["Model"]], { ...ctx, owner: first });
  const b = fieldTarget([entry(), ["Model"]], { ...ctx, owner: second });
  const other = fieldTarget([entry(), ["Year"]], { ...ctx, owner: second });
  assert.equal(a.s, b.s, "the bindings of a field share a view");
  assert.notEqual(a.s, other.s);
  const s = ctx.signals.get("0");
  assert.equal(liveViews(s), 2);
  first.dispose();
  assert.equal(liveViews(s), 2, "the second binding keeps it");
  second.dispose();
  assert.equal(liveViews(s), 0);
});
