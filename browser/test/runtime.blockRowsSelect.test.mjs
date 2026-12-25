// A select whose options are rows of a block (blockRows.js), settled as
// after a morph. Which option the browser then shows on its own the fake DOM
// does not know: browser/e2e/optionRows_e2e_test.go has those cases.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

const table = {
  a: [
    // a.0: keyed options, those of the words that end in "!" marked.
    [
      (words) => (b) => {
        let o = b.list();
        for (const word of words.get()) {
          const name = word.replace("!", "");
          b.row(o.length, name);
          o += `<option value="${name}" data-templstack-key="${name}"${word === name ? "" : ' selected=""'}>${name}</option>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["s[t]"],
    ],
    // a.1: a string, a select's value.
    [(s) => s.get(), ["st"]],
  ],
};

/**
 * page binds a select with the options of words, and returns it with
 * show(words), which renders its rows again.
 */
const page = (t, words, attributes = {}) => {
  const errors = captureErrors(t);
  const options = words.map((word) => {
    const name = word.replace("!", "");
    return h("option", { value: name, "data-templstack-key": name, ...(word === name ? {} : { selected: "" }) }, name);
  });
  const select = h("select", attributes, comment(`ts% a.0 [[1,"[t]",${JSON.stringify(words)}]]`), comment(`ts%r ${testToken} `), ...options, comment(`/ts%r ${testToken}`), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, select)));
  doc.fragments = { get: (html) => () => parseFake(html) };
  const owner = start(doc, table);
  const show = async (next) => {
    owner.signals.get("1").set(next);
    await settle();
    assert.deepEqual(errors, []);
    assert.deepEqual(select.options.map((o) => o.getAttribute("value")), next.map((word) => word.replace("!", "")));
  };
  return { select, options, show };
};

/** oneWay are the attributes of a select whose value a signal holding b writes. */
const oneWay = () => ({ value: "b", "data-ts-a.1": `b value [[2,"t","b"]]` });

const selected = (select) => select.selectedOptions.map((o) => o.getAttribute("value"));

test("the chosen row removed: the marked one is selected, though the visitor had chosen it before", async (t) => {
  const { select, options, show } = page(t, ["a", "b!", "dory"]);
  const [, b, dory] = options;
  b.selected = false; // dirty: its mark no longer moves it
  dory.selected = true;
  await show(["a", "b!"]);
  assert.deepEqual(selected(select), ["b"]);
});

test("the chosen row stays selected, one added above does not arrive selected", async (t) => {
  const { select, options, show } = page(t, ["a", "dory"]);
  options[1].selected = true;
  await show(["qwen", "a", "dory"]);
  assert.deepEqual(selected(select), ["dory"]);
  assert.equal(select.options[2], options[1]);
});

test("a select a signal writes moves to the signal's option when that arrives, not from the visitor's choice", async (t) => {
  const arrives = page(t, ["a"], oneWay());
  await arrives.show(["a", "b"]);
  assert.equal(arrives.select.options[1].selected, true);
  const chosen = page(t, ["a", "b", "c"], oneWay());
  chosen.select.value = "c"; // the visitor's choice
  await chosen.show(["qwen", "a", "b", "c"]);
  assert.deepEqual(selected(chosen.select), ["c"]);
  await chosen.show(["a", "c"]);
  await chosen.show(["a", "b!", "c"]);
  assert.equal(chosen.options[2].selected, true, "the signal's option came back");
});

test("a value attribute alone, which HTML ignores on a select, is no signal's", async (t) => {
  const { select, show } = page(t, ["a"], { value: "b" });
  await show(["a", "b"]);
  assert.equal(select.options[1].selected, false);
});

test("a select a signal writes keeps the option it showed when the rows lose its mark", async (t) => {
  const { select, show } = page(t, ["a", "b!"], oneWay());
  await show(["qwen", "a", "b"]);
  assert.deepEqual(selected(select), ["b"]);
});
