// Which radio button a group shows after a morph (morphChoice.js), and what a
// select notes of the options shown in place of a choice, as far as
// the fake DOM can tell: it knows the dirty flags, not that checking one radio
// button unchecks the others. What Chrome shows is in
// browser/e2e/liveState_e2e_test.go and liveRows_e2e_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setFlagsFromString } from "node:v8";
import { runInNewContext } from "node:vm";
import { setImmediate as settle } from "node:timers/promises";
import { morph } from "../morph.js";
import { give, showDefault, showsChoice } from "../morphChoice.js";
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

/** kept counts the elements refs still reach after a garbage collection. */
const kept = async (refs) => {
  await settle();
  setFlagsFromString("--expose-gc");
  runInNewContext("gc")();
  await settle();
  return refs.filter((ref) => ref.deref() !== undefined).length;
};

test("a select nobody touches, shown ever-new defaults, has one listener and keeps none of the options that left", async () => {
  const select = h("select", {}, h("option", { value: "0" }));
  makeDocument(select);
  const left = [];
  for (let i = 1; i <= 50; i++) {
    showDefault(select);
    left.push(new WeakRef(select.options[0]));
    select.appendChild(h("option", { value: String(i) }));
    select.removeChild(select.options[0]);
  }
  showDefault(select);
  assert.deepEqual([select.value, select.listenerCount("input"), await kept(left)], ["50", 1, 0]);
});

test("a radio shown in place of a choice is not kept once it left", async () => {
  const shown = () => {
    const [radio] = radios("a!");
    give(radio, radio, "click");
    return new WeakRef(radio);
  };
  assert.equal(await kept(Array.from({ length: 50 }, shown)), 0);
});

test("every option shown as a select's default is no choice, until the visitor chooses", () => {
  const [a, b] = ["a", "b"].map((value) => h("option", { value }));
  const select = h("select", {}, a, b);
  makeDocument(select);
  const show = (option) => {
    for (const other of [a, b]) other.selected = other === option;
    return showsChoice(select);
  };
  assert.equal(show(b), true);
  showDefault(select);
  a.setAttribute("disabled", "");
  showDefault(select);
  a.removeAttribute("disabled");
  assert.deepEqual([show(a), show(b)], [false, false]);
  select.dispatch("input");
  assert.deepEqual([show(a), show(b)], [true, true]);
  showDefault(select);
  assert.deepEqual([show(a), show(b)], [false, true]);
});
