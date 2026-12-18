// Field bindings the browser renders (browser/blockMarkers.js): after a
// builder's render and the bind pass, BindField and BindAt work as on the
// server's page of the same template (browser/testdata/markertwins.json),
// through the same model (model.js, keyedModel.js); a block rendered again
// keeps them, with the focus and the caret of the field in use.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { awkward, person, render, row, rows, server, table, views } from "./blockMarkersFake.mjs";

/**
 * page binds the markup of a page region, the server's or a view's render
 * with its live list and signals, and returns the document, the signal of
 * an identity and the page's inputs.
 */
const page = (html, options = {}) => {
  const doc = makeDocument(h("html", {}, h("body", {}, comment("ts& T page"), ...parseFake(html), comment("/ts& T"))));
  parsing(doc);
  const owner = start(doc, table, { token: "T", ...options });
  return { doc, signal: (id) => owner.signals.get(JSON.stringify(id)), inputs: () => doc.querySelectorAll("input") };
};

/** both returns the server's page and the browser's of the case name. */
const both = (name) => {
  const view = render(views[name]);
  return [
    ["server", page(server(name))],
    ["browser", page(view.html, { signals: view.signals, live: view.live })],
  ];
};

const type = (el, value) => {
  el.value = value;
  el.dispatch("input");
};

const click = async (box, checked) => {
  box.checked = checked;
  box.dispatch("click", { defaultPrevented: false });
  box.dispatch("change");
  await sleep(5);
};

test("BindField: typing writes the field, a change of the state shows, as on the server's page", async (t) => {
  const errors = captureErrors(t);
  for (const [side, p] of both("BindField")) {
    const [name, age, score, admin] = p.inputs();
    const s = p.signal("0:0");
    assert.deepEqual([name.value, age.value, score.value, admin.checked], ["Ann", "3", "1.5", true], side);
    type(name, "Bo");
    type(age, "12");
    await click(admin, false);
    assert.deepEqual(s.get(), person("Bo", 12n, 1.5, false), side);
    // The number rule: text that means the value stays as typed while the
    // visitor is in the field.
    score.focus();
    type(score, "2.50");
    await settle();
    assert.deepEqual([s.get().Score, score.value], [2.5, "2.50"], side);
    score.blur?.();
    s.set(person(awkward, 5n, 0.25, true));
    await settle();
    assert.deepEqual([name.value, age.value, score.value, admin.checked], [awkward, "5", "0.25", true], side);
  }
  assert.deepEqual(errors, []);
});

test("BindField with Lazy writes on change only, as on the server's page", (t) => {
  const errors = captureErrors(t);
  for (const [side, p] of both("BindFieldForms")) {
    const [name] = p.inputs();
    type(name, "L");
    assert.equal(p.signal("0:0").get().Name, "Ann", side);
    name.dispatch("change");
    assert.equal(p.signal("0:0").get().Name, "L", side);
  }
  assert.deepEqual(errors, []);
});

test("BindAt: typing writes the row's field, a key no row has writes nothing, as on the server's page", async (t) => {
  const errors = captureErrors(t);
  for (const [side, p] of both("BindAt")) {
    const [note2, qty9, done1, done9] = p.inputs();
    const s = p.signal("0:0");
    assert.deepEqual([note2.value, qty9.value, done1.checked, done9.checked], ["y", "0", true, false], side);
    type(note2, "z");
    type(qty9, "4");
    await click(done1, false);
    assert.deepEqual(s.get(), rows(row(1n, { Note: "x", Qty: 2n, Price: 0.5 }), row(2n, { Note: "z" })), side);
    s.set(rows(row(2n, { Note: "w" }), row(9n, { Qty: 7n, Done: true })));
    await settle();
    assert.deepEqual([note2.value, qty9.value, done1.checked, done9.checked], ["w", "7", false, true], side);
  }
  assert.deepEqual(errors, []);
});

test("a block rendered again keeps the field in use bound, with its focus and caret, and binds the rows it adds", async (t) => {
  const errors = captureErrors(t);
  const p = page(server("BindAtRows"));
  const s = p.signal("0:0");
  const [note1] = p.inputs();
  note1.focus();
  type(note1, "xy");
  note1.setSelectionRange(1, 1);
  const writes = note1.valueWrites;
  await settle();
  assert.equal(s.get()[0].Note, "xy");
  const [kept] = p.inputs();
  assert.equal(kept, note1, "the row's input is the same element");
  assert.equal(p.doc.activeElement, note1, "the focus stays");
  assert.deepEqual([note1.value, note1.selectionStart, note1.selectionEnd, note1.valueWrites], ["xy", 1, 1, writes], "the caret stays: the value is not written again");
  assert.match(note1.getAttribute("data-ts-model"), /^T @\d+$/, "bound by the browser's render now");
  type(note1, "xyz");
  await settle();
  assert.equal(s.get()[0].Note, "xyz", "the binding of the new render writes");
  s.set(rows(...s.get(), row(3n, { Note: "<new>" })));
  await settle();
  const added = p.inputs()[4];
  assert.equal(added.value, "<new>");
  type(added, "typed");
  await settle();
  assert.deepEqual(s.get().map((r) => r.Note), ["xyz", awkward, "typed"]);
  assert.deepEqual(errors, []);
});

test("a row the block adds binds its own state, kept by its key when the rows move", async (t) => {
  const errors = captureErrors(t);
  const p = page(server("BindFieldRows"));
  const list = p.signal("0:0");
  list.set(Object.freeze(["a", awkward, "n"]));
  await settle();
  const added = p.inputs()[2];
  assert.equal(added.value, "n");
  type(added, "nn");
  list.set(Object.freeze(["n", "a"]));
  await settle();
  assert.deepEqual(p.inputs().map((el) => el.value), ["nn", "a"]);
  assert.equal(p.inputs()[0], added, "the row moved with its element");
  assert.deepEqual(errors, []);
});
