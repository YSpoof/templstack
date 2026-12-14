// The form state of the fake DOM follows the browser's rules that the morph
// relies on: dirty flags, focus, selection and moveBefore.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h, makeDocument, moves, useMoveBefore } from "./fakeDom.mjs";

test("an untouched input follows its value attribute; a changed one keeps its value", () => {
  const untouched = h("input", { value: "a" });
  untouched.setAttribute("value", "b");
  assert.equal(untouched.value, "b");
  untouched.removeAttribute("value");
  assert.equal(untouched.value, "");

  const typed = h("input", { value: "a" });
  typed.typeInto("milk", 4);
  typed.setAttribute("value", "");
  assert.equal(typed.value, "milk");

  const written = h("input", { value: "a" });
  written.value = "w";
  written.setAttribute("value", "b");
  assert.equal(written.value, "w");
});

test("an untouched checkbox follows its checked attribute; a changed one keeps its state", () => {
  const untouched = h("input", { type: "checkbox" });
  untouched.setAttribute("checked", "");
  assert.equal(untouched.checked, true);
  untouched.removeAttribute("checked");
  assert.equal(untouched.checked, false);

  const changed = h("input", { type: "checkbox" });
  changed.checked = true;
  changed.removeAttribute("checked");
  assert.equal(changed.checked, true);
});

test("only inputs follow the value and checked attributes", () => {
  const div = h("div");
  div.setAttribute("value", "7");
  div.setAttribute("checked", "");
  assert.equal(div.value, "");
  assert.equal(div.checked, false);
});

test("an untouched textarea shows its text; a changed one keeps its value", () => {
  const area = h("textarea", {}, "first");
  assert.equal(area.value, "first");
  area.childNodes[0].data = "second";
  assert.equal(area.value, "second");
  area.typeInto("typed", 5);
  area.childNodes[0].data = "third";
  assert.equal(area.value, "typed");
});

test("selection: written by typing, setSelectionRange and a value write", () => {
  const input = h("input");
  input.typeInto("hello", 1, 3);
  assert.deepEqual([input.selectionStart, input.selectionEnd], [1, 3]);
  input.setSelectionRange(2, 4, "backward");
  assert.deepEqual([input.selectionStart, input.selectionEnd, input.selectionDirection], [2, 4, "backward"]);
  input.value = "abc";
  assert.deepEqual([input.selectionStart, input.selectionEnd], [3, 3]);
});

test("focus sets the active element; removing or inserting the focused node blurs it", () => {
  const input = h("input");
  const row = h("li", {}, input);
  const other = h("li");
  const list = h("ul", {}, other, row);
  const doc = makeDocument(list);
  input.focus({ preventScroll: true });
  assert.equal(doc.activeElement, input);
  assert.deepEqual(input.focusOptions, [{ preventScroll: true }]);
  list.insertBefore(row, other);
  assert.equal(doc.activeElement, null, "insertBefore takes the node out first");
  input.focus();
  list.removeChild(row);
  assert.equal(doc.activeElement, null);
});

test("moveBefore keeps focus, refuses a node of another tree, and can be switched off", (t) => {
  t.after(() => useMoveBefore(true));
  const input = h("input");
  const row = h("li", {}, input);
  const other = h("li");
  const list = h("ul", {}, other, row);
  const doc = makeDocument(list);
  input.focus();
  const before = moves.count;
  list.moveBefore(row, other);
  assert.deepEqual(list.childNodes, [row, other]);
  assert.equal(doc.activeElement, input);
  assert.equal(moves.count, before + 1);
  assert.throws(() => list.moveBefore(h("li"), null), { name: "HierarchyRequestError" });
  useMoveBefore(false);
  assert.equal("moveBefore" in list, false);
});
