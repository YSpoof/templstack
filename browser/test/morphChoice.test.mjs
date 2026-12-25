// Which radio button a group shows after a morph (morphChoice.js), as far as
// the fake DOM can tell: it knows the dirty flags, not that checking one radio
// button unchecks the others. What Chrome shows is in
// browser/e2e/liveState_e2e_test.go and liveRows_e2e_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { countWrites } from "./fakeWrites.mjs";

/** radios are the keyed radio buttons of words, those with "!" marked. */
const radios = (words, attributes = {}) =>
  words.split(" ").map((word) => {
    const value = word.replace("!", "");
    return h("input", { type: "radio", name: "g", value, "data-templstack-key": value, ...(value === word ? {} : { checked: "" }), ...attributes });
  });

/** page shows the radio buttons of words; update(words) morphs them. */
const page = (words, attributes) => {
  const [start, end] = [comment("start"), comment("end")];
  const root = h("main", {}, start, radios(words, attributes), end);
  makeDocument(root);
  return {
    of: (value) => root.childNodes.find((node) => node.nodeType === 1 && node.getAttribute("value") === value),
    update: (next) => morph(root, start, end, radios(next, attributes)),
    checked: () => root.childNodes.filter((node) => node.checked).map((node) => node.getAttribute("value")),
    marked: () => root.childNodes.filter((node) => node.nodeType === 1 && node.hasAttribute("checked")).map((node) => node.getAttribute("value")),
  };
};

/** pick has the visitor take from's place with to: both are dirty then, as in Chrome. */
const pick = (from, to) => {
  from.checked = false;
  to.checked = true;
  to.dispatch("click");
  to.dispatch("change");
};

test("the picked radio removed: the marked one shows, though dirty, and gives way to the next answer's", () => {
  const { of, update, checked, marked } = page("a! b");
  pick(of("a"), of("b"));
  update("a! c");
  assert.deepEqual([checked(), marked()], [["a"], ["a"]]);
  update("a c");
  assert.deepEqual([checked(), marked()], [[], []], "the answer showed it, not the visitor");
});

test("a radio the answer showed is the visitor's once they pick it", () => {
  const { of, update, checked } = page("a! b c");
  pick(of("a"), of("b"));
  update("a! c");
  pick(of("a"), of("c"));
  pick(of("c"), of("a"));
  update("a c");
  assert.deepEqual(checked(), ["a"]);
});

test("the picked radio stays checked when only its mark goes, an untouched one follows its mark", () => {
  const picked = page("a! b");
  pick(picked.of("a"), picked.of("b"));
  pick(picked.of("b"), picked.of("a"));
  picked.update("a b");
  assert.deepEqual([picked.checked(), picked.marked()], [["a"], []]);
  const untouched = page("a! b");
  untouched.update("a b");
  assert.deepEqual(untouched.checked(), []);
});

test("a group a script emptied stays empty while its mark does", () => {
  const { of, update, checked } = page("a! b");
  of("a").checked = false;
  update("a! b");
  assert.deepEqual(checked(), []);
  update("a b!");
  assert.deepEqual(checked(), ["b"]);
});

test("a group a signal writes is left to its binding", () => {
  const { of, update, checked } = page("a! b", { "data-ts-model": "" });
  pick(of("a"), of("b"));
  update("a!");
  assert.deepEqual(checked(), []);
});

test("an untouched group whose mark stays gets no attribute written", () => {
  const { of, update, checked } = page("a! b");
  const counted = countWrites([of("a"), of("b")]);
  update("a! b");
  assert.deepEqual([counted(), checked()], [0, ["a"]]);
});
