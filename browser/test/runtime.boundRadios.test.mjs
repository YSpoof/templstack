// A group of radio buttons a signal writes, in a block that renders again
// (blockRows.js, morphChoice.js settlingRadios): it shows the signal, not the
// radio button the visitor had picked. The fake DOM does not uncheck the others
// of a group: browser/e2e/boundRadios_e2e_test.go has what Chrome shows.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as delay } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

const values = ["a", "b"];

/** bound writes what binds the radio button of value to the signal pick, by form. */
const bound = {
  oneWay: (b, pick, value) => ` value="${value}"${b.attr("checked", false, "a.2", [pick, value])}`,
  twoWay: (b, pick, value) => b.bind("group", pick, value, ""),
  unbound: (b, pick, value) => ` value="${value}"${value === "a" ? ' checked=""' : ""}`,
};

/** attributes are those of the same radio button in the page, pick at a. */
const attributes = {
  oneWay: (value) => ({ "data-ts-a.2": `b checked [[2,"t","a"],"${value}"]` }),
  twoWay: (value) => ({ "data-ts-model": `[[2,"t","a"],"${value}"]` }),
  unbound: () => ({}),
};

/** block renders the group beside text, in a row of a list or above the list. */
const block = (form, inRow) => (text, pick) => (b) => {
  const group = () => `<p data-templstack-key="group">${text.get()}${values.map((value) => `<input type="radio" name="g"${bound[form](b, pick, value)}>`).join("")}</p>`;
  let o = inRow ? "" : group();
  o += b.list();
  b.row(o.length, "row");
  o += inRow ? group() : `<p data-templstack-key="row">row</p>`;
  b.rowEnd(o.length);
  return o + b.listEnd();
};

for (const [form, want] of Object.entries({ oneWay: ["a"], twoWay: ["a"], unbound: ["b"] })) {
  for (const inRow of [true, false]) {
    test(`${form}, ${inRow ? "in a row" : "outside the rows"}: the group shows ${want} after the pick of b`, async (t) => {
      const errors = captureErrors(t);
      const radios = values.map((value) => h("input", { type: "radio", name: "g", value, ...(value === "a" ? { checked: "" } : {}), ...attributes[form](value) }));
      const group = h("p", { "data-templstack-key": "group" }, "x", radios);
      const row = inRow ? group : h("p", { "data-templstack-key": "row" }, "row");
      const main = h("main", {}, comment(`ts% a.0 [[1,"t","x"],[2,"t","a"]]`), inRow ? [] : group, comment(`ts%r ${testToken} `), row, comment(`/ts%r ${testToken}`), comment("/ts%"));
      const doc = makeDocument(h("html", {}, h("body", {}, main)));
      doc.fragments = { get: (html) => () => parseFake(html) };
      const table = { a: [[block(form, inRow), ["st", "st"]], [(s) => s.get(), ["st"]], [(pick, value) => pick.get() === value, ["st", "t"]]] };
      const { signals } = start(doc, table);

      // The bindings a render made run after their block, the page's before.
      signals.get("1").set("y");
      await delay(5);
      const [a, b] = radios;
      a.checked = false;
      b.checked = true;
      b.dispatch("click");
      b.dispatch("change");
      if (form === "oneWay") signals.get("2").set("b");
      await delay(5);
      if (form !== "unbound") signals.get("2").set("a");
      signals.get("1").set("z");
      await delay(5);

      assert.deepEqual(errors, []);
      assert.match(main.textContent, /z/);
      assert.deepEqual(main.querySelectorAll("input").filter((radio) => radio.checked).map((radio) => radio.getAttribute("value")), want);
    });
  }
}
