// What a change of one row costs where many rows of the block, or of the page
// around it, hold radio buttons (morphChoice.js settlingRadios): no attribute
// of a group the change does not touch is written, not even to ask.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import { countWrites } from "./fakeWrites.mjs";

/** markup is the row of "NAME:TEXT", with a group of its own when NAME starts with r. */
const markup = (row) => {
  const [name, text] = row.split(":");
  const group = `<input type="radio" name="${name}" value="a" checked=""><input type="radio" name="${name}" value="b">`;
  return `<li data-templstack-key="${name}">${text}${name.startsWith("r") ? group : ""}</li>`;
};

/** listed renders rows as a list after o. */
const listed = (b, o, rows) => {
  o += b.list();
  for (const row of rows) {
    b.row(o.length, row.split(":")[0]);
    o += markup(row);
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

const table = {
  a: [
    [(rows) => (b) => listed(b, "", rows.get()), ["s[t]"]],
    // a.1: the first of the rows is a text above the list, in an element of its own.
    [(rows) => (b) => `${listed(b, `${above(rows.get()[0])}<ul>`, rows.get().slice(1))}</ul>`, ["s[t]"]],
  ],
};

/** above is the markup of the text above a nested list. */
const above = (row) => `<p>${row.split(":")[1]}</p>`;

/**
 * written counts the attributes written on the elements shown before, as the
 * block goes from the rows before to the rows after. With nested the first
 * row is the text above the list.
 */
const written = async (t, before, after, nested = false) => {
  const errors = captureErrors(t);
  const beside = h("input", { type: "radio", name: "beside", value: "a", checked: "" });
  const rows = before.slice(nested ? 1 : 0).flatMap((row) => parseFake(markup(row)));
  const marked = [comment(`ts%r ${testToken} `), ...rows, comment(`/ts%r ${testToken}`)];
  const content = nested ? [parseFake(above(before[0])), h("ul", {}, marked)] : marked;
  const list = h("main", {}, beside, comment(`ts% a.${nested ? 1 : 0} [[1,"[t]",${JSON.stringify(before)}]]`), content, comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, list)));
  doc.fragments = { get: (html) => () => parseFake(html) };
  const owner = start(doc, table);
  const counted = countWrites(list.querySelectorAll("*"));
  owner.signals.get("1").set(after);
  await settle();
  const count = counted();
  assert.deepEqual(errors, []);
  assert.deepEqual(list.querySelectorAll("p,li").map((el) => el.textContent), after.map((row) => row.split(":")[1]));
  return count;
};

const many = Array.from({ length: 100 }, (_, i) => `r${i}:x`);

test("a changed row with a group writes no attribute of the other rows' groups", async (t) => {
  assert.equal(await written(t, many, many.with(50, "r50:y")), 0);
});

test("a changed row without radio buttons writes no attribute of the rows that have some", async (t) => {
  assert.equal(await written(t, [...many, "p:x"], [...many, "p:y"]), 0);
});

test("a dropped row asks about its own group alone", async (t) => {
  assert.equal(await written(t, many, many.toSpliced(50, 1)), 2); // its mark, off and on
});

test("a changed text above a nested list writes no attribute of the rows", async (t) => {
  assert.equal(await written(t, ["count:1", ...many], ["count:2", ...many], true), 0);
});

test("a changed text above a nested list with a changed row writes no attribute of the other rows", async (t) => {
  assert.equal(await written(t, ["count:1", ...many], ["count:2", ...many.with(50, "r50:y")], true), 0);
});
