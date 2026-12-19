// A waiting write (Debounce) is taken over only by a new binding of the
// same target: the same signal, and for a keyed binding the same row and
// field. An unkeyed list pairs its rows by position, so an update that
// removes or reorders rows gives a row's kept field to another row; a field
// may be bound to another record. Then the write goes into its own target
// once the update is bound, and the field shows its new target's value:
// never one row's text under another row.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors } from "./testStart.mjs";
import { h } from "./fakeDom.mjs";
import { effectComment, shardPage, typeInto, update } from "./handoverFake.mjs";

// e.0 reads a signal; e.1 records each value it saves, with the row's tag.
const saved = [];
const table = {
  e: [
    [(s) => s.get(), "s"], // e.0
    [(tag) => (v) => saved.push(`${tag}=${v}`), "t"], // e.1
  ],
};

const recordA = [3, "t", "a"];
const recordB = [4, "t", "b"];
const field = (entry) => h("input", { "data-ts-model": `${JSON.stringify([entry])} debounce:400` });
const saver = (tag, entry) => effectComment("e.0", "e.1", [entry], [tag]);

// row is a list item with a field bound to the record and an effect that
// saves it; key, when given, keys the row.
const row = (tag, entry, key = null) => h("li", key === null ? {} : { "data-templstack-key": key }, field(entry), saver(tag, entry));
const rowA = (key) => row("A", recordA, key);
const rowB = (key) => row("B", recordB, key);
const list = (...rows) => h("ul", {}, ...rows);

const begin = (t, nodes) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  saved.length = 0;
  const errors = captureErrors(t);
  return { errors, page: shardPage(table, nodes) };
};

const inputs = (page) => page.doc.querySelectorAll("input");

test("an unkeyed row removed inside the debounce: its field, now the next row's, shows that row; the text goes to its own record", async (t) => {
  const { errors, page } = begin(t, [list(rowA(), rowB())]);
  const [typed] = inputs(page);
  typeInto(page.doc, typed, "fooA");
  t.mock.timers.tick(100);
  await update(page, () => [list(rowB())]);
  assert.equal(inputs(page)[0], typed, "the morph gives A's field to B");
  assert.equal(typed.value, "b");
  assert.equal(page.signals.get("4").get(), "b");
  assert.equal(page.signals.get("3").get(), "fooA", "A's record gets what was typed into it");
  t.mock.timers.tick(5000);
  await settle();
  assert.equal(page.signals.get("4").get(), "b");
  assert.equal(typed.value, "b");
  assert.deepEqual(saved, [], "A's effect left with its row; B's saves nothing");
  assert.deepEqual(errors, []);
});

test("unkeyed rows reordered inside the debounce: A's text goes to A, whose effect is called once; each field shows its row", async (t) => {
  const { errors, page } = begin(t, [list(rowA(), rowB())]);
  const [typed] = inputs(page);
  typeInto(page.doc, typed, "fooA");
  t.mock.timers.tick(100);
  await update(page, () => [list(rowB(), rowA())]);
  const [first, second] = inputs(page);
  assert.equal(first, typed);
  assert.deepEqual([first.value, second.value], ["b", "fooA"]);
  assert.deepEqual(saved, ["A=fooA"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["A=fooA"]);
  assert.deepEqual([page.signals.get("3").get(), page.signals.get("4").get()], ["fooA", "b"]);
  assert.deepEqual(errors, []);
});

test("keyed rows reordered inside the debounce: the field moves with its row and its write waits on", async (t) => {
  const { errors, page } = begin(t, [list(rowA("a"), rowB("b"))]);
  const [typed] = inputs(page);
  typeInto(page.doc, typed, "fooA");
  t.mock.timers.tick(100);
  await update(page, () => [list(rowB("b"), rowA("a"))]);
  assert.equal(inputs(page)[1], typed);
  assert.equal(typed.value, "fooA");
  assert.deepEqual(saved, []);
  t.mock.timers.tick(300);
  await settle();
  assert.deepEqual(saved, ["A=fooA"]);
  assert.deepEqual([page.signals.get("3").get(), page.signals.get("4").get()], ["fooA", "b"]);
  assert.deepEqual(errors, []);
});

test("a field bound to another record inside the debounce: the old record gets the text, the field shows the new one", async (t) => {
  const editor = (entry) => () => [field(entry), saver("A", recordA), saver("B", recordB)];
  const { errors, page } = begin(t, editor(recordA)());
  const [typed] = inputs(page);
  typeInto(page.doc, typed, "fooA");
  t.mock.timers.tick(100);
  await update(page, editor(recordB));
  assert.equal(inputs(page)[0], typed);
  assert.equal(typed.value, "b");
  assert.deepEqual(saved, ["A=fooA"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["A=fooA"]);
  assert.deepEqual([page.signals.get("3").get(), page.signals.get("4").get()], ["fooA", "b"]);
  assert.deepEqual(errors, []);
});

// Keyed bindings into one list of the shard's scope, in rows the list does
// not key: the server's next render drops the row "a".
const rowsType = "[{Key:t,Name:t}]";
const rowsEntry = (rows) => ["1:6", rowsType, rows];
const named = (keys) => keys.map((key) => ({ Key: key, Name: `n${key}` }));
const keyedList = (keys) => () => [h("ul", {}, ...keys.map((key) => h("li", {}, h("input", { "data-ts-model": `${JSON.stringify([rowsEntry(named(keys)), key, "Name"])} debounce:400` }))))];

test("a keyed binding's row removed inside the debounce: the next row's binding does not take its text; it is dropped, silently", async (t) => {
  const { errors, page } = begin(t, keyedList(["a", "b"])());
  const [typed] = inputs(page);
  typeInto(page.doc, typed, "fooA");
  t.mock.timers.tick(100);
  await update(page, keyedList(["b"]));
  assert.equal(inputs(page)[0], typed);
  assert.equal(typed.value, "nb");
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(page.signals.get('"1:6"').get(), named(["b"]));
  assert.equal(typed.value, "nb");
  assert.deepEqual(errors, []);
});
