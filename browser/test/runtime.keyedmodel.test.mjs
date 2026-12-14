// Keyed bindings (add-keyed-bind): data-ts-model="[SIGNAL, KEY, FIELD]" binds a
// field to one field of the row of a slice signal that has the key. The cases
// of browser/testdata/keyedbind.json are the ones rx/ref/bindat_test.go reads.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle, setTimeout as waitFor } from "node:timers/promises";
import { effect } from "../reactive.js";
import { keyedTarget, liveViews } from "../keyedModel.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // a field's form

const { cases } = JSON.parse(readFileSync(new URL("../testdata/keyedbind.json", import.meta.url), "utf8"));
const typeOf = (keyType) => `[{Key:${keyType},Note:t,Cost:t,Qty:i,Price:f,Done:b}]`;
const wireRow = (key, fields = {}) => ({ Key: String(key), Note: "", Cost: "", Qty: "0", Price: "0", Done: false, ...fields });

// element builds the field of a case's element, "tag:type".
const element = (spec, attributes) => {
  const [tag, type] = spec.split(":");
  if (tag === "select") return h(tag, type === "multiple" ? { multiple: "", ...attributes } : attributes);
  return h(tag, type ? { type, ...attributes } : attributes);
};

// bound is a field bound to the field of the row of key. options go after the
// payload.
const bound = (spec, rowsEntry, key, field, options = "") => {
  const payload = JSON.stringify([rowsEntry, key, field]);
  return element(spec, { "data-ts-model": options === "" ? payload : `${payload} ${options}` });
};

// page binds the fields to the signal of rowsEntry, and returns the signal.
const page = (rowsEntry, ...fields) => {
  const doc = makeDocument(...fields);
  const { signals } = start(doc, {}, { dev: true });
  return signals.get("0");
};

const entry = (keyType, rows) => [0, typeOf(keyType), rows];
const rowsOf = (s) => s.value();

for (const c of cases.filter((c) => !c.refused)) {
  test(`keyed binding: ${c.name}`, () => {
    const el = bound(c.element, entry(c.keyType, c.rows), c.key, c.field);
    page(entry(c.keyType, c.rows), el);
    if (c.checked !== undefined) assert.equal(el.checked, c.checked);
    else assert.equal(el.value, c.value);
  });
}

for (const c of cases.filter((c) => c.refused)) {
  test(`keyed binding refused: ${c.name}`, (t) => {
    const errors = captureErrors(t);
    const el = element(c.element, { "data-ts-model": JSON.stringify(c.marker), value: "untouched" });
    page(c.marker[0], el);
    assert.equal(errors.length, 1, "one report");
    assert.equal(errors[0][0], "templstack: binding data-ts-model skipped");
    const message = String(errors[0][1].message);
    // The key and the field's name are forged input: they stay out of the report.
    for (const forged of c.marker.slice(1, 3)) {
      if (typeof forged === "string" && forged.length > 1 && forged !== "Key") assert.ok(!message.includes(forged), message);
    }
    assert.equal(el.value, "untouched", "the field is left alone");
  });
}

test("typing writes a new slice with one row changed and the others the same", async () => {
  const rows = entry("i", [wireRow(1, { Note: "a" }), wireRow(2, { Note: "b" }), wireRow(3, { Note: "c" })]);
  const first = bound("input:text", rows, "1", "Note");
  const second = bound("input:text", rows, "2", "Note");
  const s = page(rows, first, second);
  const before = rowsOf(s);
  second.typeInto("ok", 2);
  const after = rowsOf(s);
  assert.notEqual(after, before);
  assert.ok(Object.isFrozen(after));
  assert.equal(after[0], before[0]);
  assert.equal(after[2], before[2]);
  assert.deepEqual(after[1], { ...before[1], Note: "ok" });
  assert.equal(first.value, "a");
});

test("a write of the value the field holds notifies nobody", async () => {
  const rows = entry("i", [wireRow(1, { Note: "a" })]);
  const el = bound("input:text", rows, "1", "Note");
  const s = page(rows, el);
  let runs = 0;
  effect(() => {
    s.get();
    runs++;
  });
  const before = rowsOf(s);
  el.typeInto("a", 1);
  await settle();
  assert.equal(runs, 1);
  assert.equal(rowsOf(s), before);
  el.typeInto("b", 1);
  await settle();
  assert.equal(runs, 2, "a change notifies once");
});

test("a handler's write to the signal shows in the field", async () => {
  const rows = entry("i", [wireRow(1), wireRow(2, { Note: "old" })]);
  const el = bound("input:text", rows, "2", "Note");
  const s = page(rows, el);
  s.set(Object.freeze(rowsOf(s).map((r) => (r.Key === 2n ? Object.freeze({ ...r, Note: "new" }) : r))));
  await settle();
  assert.equal(el.value, "new");
});

test("a middle row removed leaves the other inputs on their own rows", async () => {
  const rows = entry("i", [wireRow(1, { Note: "a" }), wireRow(2, { Note: "b" }), wireRow(3, { Note: "c" })]);
  const [one, two, three] = ["1", "2", "3"].map((key) => bound("input:text", rows, key, "Note"));
  const s = page(rows, one, two, three);
  s.set(Object.freeze(rowsOf(s).filter((r) => r.Key !== 2n)));
  await settle();
  assert.deepEqual([one.value, three.value], ["a", "c"]);
  three.typeInto("9", 1);
  assert.deepEqual(rowsOf(s).map((r) => [r.Key, r.Note]), [[1n, "a"], [3n, "9"]]);
  assert.equal(one.value, "a");
});

test("a repeated key reads and writes the first row", async () => {
  const rows = entry("i", [wireRow(1, { Note: "first" }), wireRow(1, { Note: "second" })]);
  const el = bound("input:text", rows, "1", "Note");
  const s = page(rows, el);
  assert.equal(el.value, "first");
  el.typeInto("typed", 5);
  assert.deepEqual(rowsOf(s).map((r) => r.Note), ["typed", "second"]);
});

test("a string key finds its row too", async () => {
  const rows = entry("t", [wireRow("a", { Note: "x" }), wireRow("b", { Note: "y" })]);
  const el = bound("input:text", rows, "b", "Note");
  const s = page(rows, el);
  assert.equal(el.value, "y");
  el.typeInto("z", 1);
  assert.deepEqual(rowsOf(s).map((r) => [r.Key, r.Note]), [["a", "x"], ["b", "z"]]);
});

test("typing in the input of a key no row has changes nothing, and development says so once", async (t) => {
  const errors = captureErrors(t);
  const rows = entry("i", [wireRow(1, { Note: "a" })]);
  const el = bound("input:text", rows, "2", "Note");
  const s = page(rows, el);
  const before = rowsOf(s);
  assert.equal(el.value, "");
  el.typeInto("x", 1);
  el.typeInto("xy", 2);
  assert.equal(rowsOf(s), before, "no row added");
  assert.equal(errors.length, 1);
  assert.ok(!String(errors[0][0]).includes("2"), "the key stays out of the report");
});

test("a row removed under its input: typing is dropped, a row coming back shows", async (t) => {
  captureErrors(t);
  const rows = entry("i", [wireRow(1), wireRow(2, { Note: "b" })]);
  const el = bound("input:text", rows, "2", "Note");
  const s = page(rows, el);
  s.set(Object.freeze(rowsOf(s).filter((r) => r.Key !== 2n)));
  await settle();
  assert.equal(el.value, "", "the zero value");
  el.typeInto("late", 4);
  assert.deepEqual(rowsOf(s).map((r) => r.Key), [1n]);
  s.set(Object.freeze([...rowsOf(s), Object.freeze({ ...rowsOf(s)[0], Key: 2n, Note: "back" })]));
  await settle();
  assert.equal(el.value, "back");
});

test("the reset of a form writes the field's reset value into its row, and drops it for a missing key", async (t) => {
  captureErrors(t);
  const rows = entry("i", [wireRow(1, { Note: "a" }), wireRow(2, { Note: "b" })]);
  const kept = bound("input:text", rows, "1", "Note");
  const gone = bound("input:text", rows, "2", "Note");
  kept.setAttribute("value", "reset");
  const form = h("form", {}, kept, gone);
  const { signals } = start(makeDocument(form), {});
  const s = signals.get("0");
  kept.typeInto("typed", 5);
  s.set(Object.freeze(rowsOf(s).filter((r) => r.Key !== 2n)));
  await settle();
  const before = rowsOf(s);
  form.reset();
  assert.equal(kept.value, "reset");
  await waitFor(5);
  assert.deepEqual(rowsOf(s).map((r) => [r.Key, r.Note]), [[1n, "reset"]]);
  assert.notEqual(rowsOf(s), before);
});

test("Debounce writes the row once, after the last key; Lazy on change", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const rows = entry("i", [wireRow(1), wireRow(2)]);
  const debounced = bound("input:text", rows, "1", "Note", "debounce:300");
  const lazy = bound("input:text", rows, "2", "Note", "lazy");
  const s = page(rows, debounced, lazy);
  let runs = 0;
  effect(() => {
    s.get();
    runs++;
  });
  debounced.typeInto("a", 1);
  debounced.typeInto("ab", 2);
  debounced.typeInto("abc", 3);
  t.mock.timers.tick(299);
  await settle();
  assert.deepEqual([rowsOf(s)[0].Note, runs], ["", 1]);
  t.mock.timers.tick(1);
  await settle();
  assert.deepEqual([rowsOf(s)[0].Note, runs], ["abc", 2]);
  lazy.typeInto("x", 1);
  await settle();
  assert.equal(rowsOf(s)[1].Note, "");
  lazy.dispatch("change");
  await settle();
  assert.equal(rowsOf(s)[1].Note, "x");
  assert.equal(runs, 3);
});

test("a debounced write that finds its row gone is dropped", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  captureErrors(t);
  const rows = entry("i", [wireRow(1), wireRow(2)]);
  const el = bound("input:text", rows, "2", "Note", "debounce:300");
  const s = page(rows, el);
  el.typeInto("late", 4);
  s.set(Object.freeze(rowsOf(s).filter((r) => r.Key !== 2n)));
  t.mock.timers.tick(300);
  assert.deepEqual(rowsOf(s).map((r) => r.Key), [1n]);
});

// click plays a click on a checkbox as a browser does (runtime.model.test.mjs).
const click = (el, checked, prevent = false) => {
  const before = el.checked;
  el.checked = checked;
  const event = el.dispatch("click", { defaultPrevented: false });
  if (prevent) event.defaultPrevented = true;
  if (event.defaultPrevented) el.checked = before;
  el.dispatch("change");
};

test("a click on a checkbox of a bool field writes the row; a cancelled click leaves it as it was", async () => {
  const rows = entry("i", [wireRow(1), wireRow(2)]);
  const box = bound("input:checkbox", rows, "2", "Done");
  const s = page(rows, box);
  click(box, true);
  await waitFor(5);
  assert.deepEqual(rowsOf(s).map((r) => r.Done), [false, true]);
  click(box, false, true);
  await waitFor(5);
  assert.deepEqual(rowsOf(s).map((r) => r.Done), [false, true]);
  assert.equal(box.checked, true);
});

test("an int field takes what parses and keeps its value for what does not", async () => {
  const rows = entry("i", [wireRow(1, { Qty: "3" })]);
  const el = bound("input:number", rows, "1", "Qty");
  const s = page(rows, el);
  for (const [typed, want] of [["12", 12n], ["4.5", 12n], ["", 12n], ["1e3", 12n], ["-7", -7n]]) {
    el.typeInto(typed, typed.length);
    assert.equal(rowsOf(s)[0].Qty, want, JSON.stringify(typed));
  }
});

test("a float64 field takes what parses and keeps its value for what does not", async () => {
  const rows = entry("i", [wireRow(1, { Price: "0.1" })]);
  const el = bound("input:number", rows, "1", "Price");
  const s = page(rows, el);
  for (const [typed, want] of [["1e3", 1000], ["abc", 1000], ["", 1000], ["2.5", 2.5], ["-0", -0]]) {
    el.typeInto(typed, typed.length);
    assert.ok(Object.is(rowsOf(s)[0].Price, want), JSON.stringify(typed));
  }
});

test("a string field on a number input holds the text as reported, empty for no number", async () => {
  const rows = entry("i", [wireRow(1, { Cost: "1.5" })]);
  const el = bound("input:number", rows, "1", "Cost");
  const s = page(rows, el);
  el.typeInto("1e3", 3);
  assert.equal(rowsOf(s)[0].Cost, "1e3");
  el.typeInto("", 0); // what a number input reports for text that is no number
  assert.equal(rowsOf(s)[0].Cost, "");
  s.set(Object.freeze([Object.freeze({ ...rowsOf(s)[0], Cost: "2.5" })]));
  await settle();
  assert.equal(el.value, "2.5");
});

// The optimistic layers are the slice signal's.
test("a layer on the slice shows in the field and typing ends it", async () => {
  const never = Promise.withResolvers().promise;
  const table = { c: [[(rows) => async (e$, run$) => { rows.optimistic(Object.freeze([Object.freeze({ ...rows.value()[0], Note: "Draft" })]), run$); await never; }, "s"]] };
  const rows = entry("i", [wireRow(1, { Note: "a" })]);
  const button = h("button", on("click", "c.0", [rows]));
  const el = bound("input:text", rows, "1", "Note");
  const { signals } = start(makeDocument(button, el), table);
  const s = signals.get("0");
  button.dispatch("click");
  await settle();
  assert.equal(el.value, "Draft");
  assert.equal(rowsOf(s)[0].Note, "a");
  el.typeInto("Typed", 5);
  await settle();
  assert.deepEqual([rowsOf(s)[0].Note, s.get()[0].Note, el.value], ["Typed", "Typed", "Typed"]);
});

test("two inputs of one row field follow each other", async () => {
  const rows = entry("i", [wireRow(1, { Note: "a" })]);
  const one = bound("input:text", rows, "1", "Note");
  const two = bound("textarea", rows, "1", "Note");
  const s = page(rows, one, two);
  one.typeInto("typed", 5);
  await settle();
  assert.equal(two.value, "typed");
  assert.equal(rowsOf(s)[0].Note, "typed");
});

/**
 * owner is a part of the page that bindings belong to: dispose runs what they
 * registered.
 */
const owner = () => {
  const stops = [];
  return {
    onDispose: (fn) => {
      stops.push(fn);
      return () => {};
    },
    dispose: () => stops.splice(0).forEach((fn) => fn()),
  };
};

test("a view lives while a binding of its key and field does, and a rebound key reports again", (t) => {
  const errors = captureErrors(t);
  const rows = entry("i", [wireRow(1)]);
  const [first, second] = [owner(), owner()];
  const ctx = { signals: new Map(), dev: true };
  const payload = [rows, "7", "Note"]; // no row has the key
  const a = keyedTarget(payload, { ...ctx, owner: first });
  const b = keyedTarget(payload, { ...ctx, owner: second });
  assert.equal(a.s, b.s, "the bindings of a pair share a view");
  const slice = ctx.signals.get("0");
  assert.equal(liveViews(slice), 1);
  a.s.set("x");
  b.s.set("y");
  assert.equal(errors.length, 1, "one report for the view");
  first.dispose();
  assert.equal(liveViews(slice), 1, "the second binding keeps it");
  second.dispose();
  assert.equal(liveViews(slice), 0, "the last one's disposal removes it");
  const again = keyedTarget(payload, { ...ctx, owner: owner() });
  assert.notEqual(again.s, a.s);
  again.s.set("z");
  assert.equal(errors.length, 2, "a rebound key reports a dropped write again");
});
