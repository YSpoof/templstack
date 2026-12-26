// A bound select shows its value (docs/bindings.md, "A bound select or
// textarea"): the builder's methods mark the first option that holds the
// value, as rx/ref OptionValueRef and OptionSelectedRef do on the server
// (TestOptionValueRefMarksTheFirstMatch and its kin), and a bound textarea
// without content gets the value; a value none of the options holds shows the
// server's option, as the page starts, but for an option the browser restored or
// the visitor chose, and later.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";
import { takeTable } from "../signalTable.js";
import { start } from "./testStart.mjs";
import { settle } from "./taskEnd.mjs";
import { bound, comment, h, makeDocument, withWindow } from "./fakeDom.mjs";

/** builder returns a render's builder and a signal that holds v. */
const builder = (v) => {
  const b = renderContext({ table: {}, token: "T", signals: new Map() }, null);
  return { b, s: { get: () => v } };
};

/** options writes the options of values in the select b has open. */
const options = (b, ...values) => values.map((v) => b.option(v));

test("the first option that holds the bound value is selected, a duplicate is not", () => {
  for (const [value, want] of [
    ["b", [` value="a"`, ` value="b" selected`, ` value="c"`, ` value="b"`]],
    ["z", [` value="a"`, ` value="b"`, ` value="c"`, ` value="b"`]],
    ["a", [` value="a" selected`, ` value="b"`, ` value="c"`, ` value="b"`]],
  ]) {
    const { b, s } = builder(value);
    b.bind("content", s, null, "");
    b.openSelect();
    assert.deepEqual(options(b, "a", "b", "c", "b"), want, value);
    b.closeSelect();
  }
});

test("an option outside a bound select writes its value alone; an int compares by its text", () => {
  const { b, s } = builder("2");
  assert.deepEqual(options(b, "a"), [` value="a"`]);
  b.bind("content", s, null, "");
  b.openSelect();
  assert.deepEqual(options(b, 1n, 2n), [` value="1"`, ` value="2" selected`]);
  b.closeSelect();
  assert.deepEqual(options(b, "2"), [` value="2"`]);
});

test("an option whose value is its text gets selected alone, its text stripped and collapsed", () => {
  const { b, s } = builder("sky blue");
  b.bind("content", s, null, "");
  b.openSelect();
  assert.deepEqual(["red", " sky\n\t blue ", "sky blue"].map((v) => b.optionText(v)), ["", " selected", ""]);
});

test("an option with a constant value compares it as written", () => {
  for (const [bound, want] of [
    ["", ["", " selected", "", ""]],
    ["a", ["", "", "", ""]],
    [" a ", ["", "", "", " selected"]],
  ]) {
    const { b, s } = builder(bound);
    b.bind("content", s, null, "");
    b.openSelect();
    assert.deepEqual([" ", "", "a b", " a "].map((v) => b.optionSelected(v)), want, JSON.stringify(bound));
  }
});

test("a bound textarea's content is the value of its binding", () => {
  const { b, s } = builder("a < b");
  b.bind("content", s, null, "");
  assert.equal(b.boundText(), "a < b");
});

test("a textarea's content that starts with a line break gets one \\n in front, as BoundTextRef writes it", () => {
  for (const [v, want] of [
    ["\nfoo", "\n\nfoo"],
    ["\r\nfoo", "\n\r\nfoo"],
    ["\n\n", "\n\n\n"],
    ["\rx", "\n\rx"],
    ["a\n", "a\n"],
    ["", ""],
  ]) {
    const { b, s } = builder(v);
    b.bind("content", s, null, "");
    assert.equal(b.boundText(), want, JSON.stringify(v));
  }
});

test("a form's select shows the first text a failed submission sent, none without one", () => {
  const { b } = builder("");
  const form = (outcome) => ({ outcome: () => outcome });
  b.formBound(form({ texts: { Plan: ["pro", "x"] } }), "Plan");
  b.openSelect();
  assert.deepEqual(options(b, "free", "pro"), [` value="free"`, ` value="pro" selected`]);
  b.formBound(form(null), "Plan");
  b.openSelect();
  assert.deepEqual(options(b, "free", "pro"), [` value="free"`, ` value="pro"`]);
  assert.equal(b.boundText(), "");
});

test("a form's select over a bool or an int marks the option of the text sent, as sent", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  // The author's selected on "true" comes before the option sent: it stays,
  // and the browser keeps the last selected option.
  for (const [sent, want] of [
    ["false", [" selected", " selected", ""]],
    ["on", [" selected", "", " selected"]],
  ]) {
    const { b } = builder("");
    b.formBound(form({ texts: { Yes: [sent] } }), "Yes");
    b.openSelect();
    assert.deepEqual(["true", "false", "on"].map((v) => b.optionSelected(v) + b.optionInitial(v === "true")), want, sent);
  }
  const { b } = builder("");
  b.formBound(form({ texts: { Count: ["2"] } }), "Count");
  b.openSelect();
  assert.deepEqual(options(b, 1n, 2n), [` value="1"`, ` value="2" selected`]);
});

/** page binds a select with options to a signal that holds value. */
const page = (value, ...children) => {
  const el = h("select", { "data-ts-model": JSON.stringify([[0, "t", value]]) }, ...children);
  const { signals } = start(makeDocument(el), {});
  return { el, s: signals.get("0") };
};

test("as the page starts, a select whose options hold none of the value is left alone", () => {
  const { el, s } = page("z", h("option", { value: "a" }, "a"), h("option", { value: "b" }, "b"));
  assert.equal(el.valueWrites, 0);
  assert.equal(s.get(), "z", "the signal stays");
  const other = page("sky blue", h("option", { value: "a" }, "a"), h("option", {}, " sky\n blue "));
  assert.equal(other.el.valueWrites, 1, "an option without a value holds its text");
});

test("as the page starts, the mark of the server's value does not show for a stored one no option holds, a choice made before does", async () => {
  // Which option is dirty before the start, and what the select then shows.
  for (const [early, want] of [[undefined, "a"], ["b", "b"], ["c", "c"]]) {
    const options = ["a", "b", "c"].map((value) => h("option", { value, ...(value === "b" ? { selected: "" } : {}) }, value));
    const el = h("select", { "data-ts-model": JSON.stringify([[0, "t", "b", ["l", "pick"]]]) }, ...options);
    const doc = makeDocument(h("html", {}, h("body", {}, el)));
    const written = [];
    withWindow(doc, "https://site.test/").localStorage = { getItem: () => '"z"', setItem: (...entry) => written.push(entry), removeItem: () => {} };
    if (early !== undefined) for (const o of options) o.selected = o.getAttribute("value") === early;
    start(doc, {});
    await settle();
    assert.deepEqual([el.value, written, options[1].getAttribute("selected")], [want, [], ""]);
  }
});

test("after the start a value no option holds shows the server's option, and the signal keeps it", async () => {
  const option = (value, more = {}) => h("option", { value, ...more }, value);
  for (const [options, want] of [
    [[option("a"), option("b"), option("c")], "a"],
    [[option("a"), option("b", { selected: "" }), option("c")], "b"],
  ]) {
    const { el, s } = page("a", ...options);
    for (const [value, shows] of [["c", "c"], ["z", want], ["y", want], ["c", "c"]]) {
      s.set(value);
      await settle();
      assert.deepEqual([el.value, s.get()], [shows, value]);
    }
  }
});

test("the mark on the option of the value the server rendered is no author's", async () => {
  const option = (value, more = {}) => h("option", { value, ...more }, value);
  // A string, a struct's field and a keyed row's: [payload, value -> the signal's].
  for (const [payload, holding] of [
    [[[0, "t", "b"]], (v) => v],
    [[[0, "{Plan:t}", { Plan: "b" }], ["Plan"]], (Plan) => Object.freeze({ Plan })],
    [[[0, "[{Key:t,Plan:t}]", [{ Key: "k", Plan: "b" }]], "k", "Plan"], (Plan) => Object.freeze([Object.freeze({ Key: "k", Plan })])],
  ]) {
    const el = h("select", { "data-ts-model": JSON.stringify(payload) }, option("a"), option("b", { selected: "" }), option("c"));
    const s = start(makeDocument(el), {}).signals.get("0");
    for (const [value, shows] of [["c", "c"], ["z", "a"], ["b", "b"], ["y", "a"]]) {
      s.set(holding(value));
      await settle();
      assert.equal(el.value, shows);
    }
  }
});

/** choose has the visitor choose the option of value in the select el. */
const choose = (el, value) => {
  for (const o of el.options) o.selected = o.getAttribute("value") === value;
  for (const type of ["input", "change"]) el.dispatch(type);
};

test("a choice a handler takes back at once gives way to the server's option", async () => {
  const { el, s } = page("a", ...["a", "b"].map((value) => h("option", { value }, value)));
  s.set("z");
  await settle();
  choose(el, "b");
  assert.equal(s.get(), "b");
  s.set("z");
  await settle();
  assert.deepEqual([el.value, s.get()], ["a", "z"]);
});

test("a value written one way that is computed anew and stays the same leaves the visitor's choice, but where an option holds it", async () => {
  const table = { a: [[(s, t) => (t.get(), s.get()), "ss"]] };
  const el = h("select", { value: "b", ...bound("value", "a.0", [[0, "t", "b"], [1, "t", ""]]) }, ...["a", "b", "c"].map((value) => h("option", { value }, value)));
  const { signals } = start(makeDocument(el), table);
  // What the signal is set to, what it shows, and what stays of the choice c.
  for (const [value, shows, after] of [["z", "a", "c"], ["b", "b", "b"], ["y", "a", "c"]]) {
    signals.get("0").set(value);
    await settle();
    assert.equal(el.value, shows);
    choose(el, "c");
    signals.get("1").set(value);
    await settle();
    assert.equal(el.value, after, value);
  }
});

/**
 * oneWayPage binds the value of a select with options one way to a signal of
 * entry; stored is what every key of localStorage holds.
 */
const oneWayPage = (entry, options, stored = null) => {
  const el = h("select", { value: entry[2], ...bound("value", "a.0", [entry]) }, ...options);
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  withWindow(doc, "https://site.test/").localStorage = { getItem: () => stored, setItem: () => {}, removeItem: () => {} };
  const { signals } = start(doc, { a: [[(s) => s.get(), "s"]] });
  return { el, s: signals.get("0") };
};

test("as the page starts, a select bound one way whose options hold none of the value is left alone", async () => {
  const [a, b, marked] = [["a"], ["b"], ["b", { selected: "" }]].map(([value, more]) => () => h("option", { value, ...more }, value));
  // A storage signal's value, which the server never knows, is written on the
  // first run: its attribute is, the select is not.
  for (const [name, entry, stored] of [
    ["page state", [0, "t", "z"], null],
    ["a storage signal without a stored value", [0, "t", "z", ["l", "pick"]], null],
    ["a storage signal with one", [0, "t", "y", ["l", "pick"]], '"z"'],
  ]) {
    for (const [options, want] of [
      [[a(), b()], "a"],
      [[a(), marked()], "b"],
    ]) {
      const { el } = oneWayPage(entry, options, stored);
      assert.deepEqual([el.valueWrites, el.value, el.getAttribute("value")], [0, want, "z"], name);
    }
  }
  const stored = oneWayPage([0, "t", "a", ["l", "pick"]], [a(), b()], '"b"');
  assert.equal(stored.el.value, "b", "a value an option holds is written");
  const { el, s } = oneWayPage([0, "t", "z"], [a(), b()]);
  for (const [value, want] of [["b", "b"], ["y", "a"]]) {
    s.set(value);
    await settle();
    assert.equal(el.value, want, "after the start a value no option holds shows the server's option");
  }
});

test("an option of a block inside a bound select is not marked; a select inside a block marks its own", () => {
  const s = { get: () => "a" };
  // c.0 is a block's function: an option, then a select of its own.
  const body = () => (inner) => {
    let o = inner.option("a");
    inner.bind("content", s, null, "");
    inner.openSelect();
    o += "|" + inner.option("a");
    inner.closeSelect();
    return o;
  };
  const b = renderContext({ table: { c: [[body, ""]] }, token: "T", signals: new Map() }, { ids: () => [] });
  b.bind("content", s, null, "");
  b.openSelect();
  const html = b.block("c.0", []);
  assert.match(html, / value="a"\| value="a" selected<!--/);
});

test("a form's select keeps the author's selected unless an earlier option holds the text sent", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  for (const [outcome, want] of [
    [null, ["", " selected", ""]],
    [{ texts: { Plan: ["pro"] } }, [" selected", "", ""]],
    [{ texts: { Plan: ["free"] } }, ["", " selected", ""]],
    [{ texts: { Plan: ["team"] } }, ["", " selected", " selected"]],
    [{ texts: { Plan: ["gold"] } }, ["", " selected", ""]],
  ]) {
    const { b } = builder("");
    b.formBound(form(outcome), "Plan");
    b.openSelect();
    const got = [["pro", false], ["free", true], ["team", false]].map(([v, initial]) => b.optionSelected(v) + b.optionInitial(initial));
    assert.deepEqual(got, want, JSON.stringify(outcome));
  }
});

test("a form's select keeps the author's selected for a field not sent and for a sent text no option holds", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  // A disabled placeholder, the author's initial, then two options.
  for (const [texts, want] of [
    [{ Other: ["x"] }, [" selected", "", ""]],
    [{ Plan: [""] }, [" selected", "", ""]],
    [{ Plan: ["pro"] }, [" selected", "", " selected"]],
    [{ Plan: ["Choose…"] }, [" selected", "", ""]],
    [{ Plan: ["gold"] }, [" selected", "", ""]],
  ]) {
    const { b } = builder("");
    b.formBound(form({ texts }), "Plan");
    b.openSelect();
    assert.deepEqual([["Choose…", true], ["free", false], ["pro", false]].map(([v, initial]) => b.optionText(v) + b.optionInitial(initial)), want, JSON.stringify(texts));
  }
});

test("a form's multiple select marks every option sent; its author's selected holds while the page shows no outcome", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  // a and c are the author's; b comes twice, its value sent once marks both.
  for (const [outcome, want] of [
    [null, [" selected", "", " selected", ""]],
    [{ texts: { Other: ["x"] } }, ["", "", "", ""]],
    [{ texts: { Tags: ["b", "c", "zz"] } }, ["", " selected", " selected", " selected"]],
    [{ texts: { Tags: ["a"] } }, [" selected", "", "", ""]],
  ]) {
    const { b } = builder("");
    b.formBound(form(outcome), "Tags");
    b.openMultiple(false);
    const got = [["a", true], ["b", false], ["c", true], ["b", false]].map(([v, initial]) => b.optionSelected(v) + b.multipleInitial(initial, false));
    b.closeSelect();
    assert.deepEqual(got, want, JSON.stringify(outcome));
  }
  // An option's value and text compare as the single select's do.
  const { b } = builder("");
  b.formBound(form({ texts: { Nums: ["2", "3"] } }), "Nums");
  b.openMultiple(false);
  assert.deepEqual([...options(b, 1n, 2n), b.optionText(" sky\n blue "), b.optionText(3n)], [` value="1"`, ` value="2" selected`, "", " selected"]);
  // The next form's select marks one option again.
  b.formBound(form({ texts: { Plan: ["pro"] } }), "Plan");
  b.openSelect();
  assert.deepEqual(options(b, "pro", "pro"), [` value="pro" selected`, ` value="pro"`]);
});

test("a disabled form's multiple select, or a disabled option, keeps its author's selected beside the options sent", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  // [select disabled, outcome, want]: a, b and the author's disabled x.
  for (const [disabled, outcome, want] of [
    [true, null, [" selected", "", " selected"]],
    [true, { texts: { Other: ["x"] } }, [" selected", "", " selected"]],
    [true, { texts: { Tags: ["b"] } }, [" selected", " selected", " selected"]],
    [false, { texts: { Tags: ["b"] } }, ["", " selected", " selected"]],
    [false, { texts: { Other: ["x"] } }, ["", "", " selected"]],
    [true, { texts: { Tags: ["a", "x"] } }, [" selected", "", " selected"]],
    [false, { texts: { Tags: ["x"] } }, ["", "", " selected"]],
  ]) {
    const { b } = builder("");
    b.formBound(form(outcome), "Tags");
    b.openMultiple(disabled);
    const got = [["a", true, false], ["b", false, false], ["x", true, true]].map(([v, initial, own]) => b.optionSelected(v) + b.multipleInitial(initial, own));
    b.closeSelect();
    assert.deepEqual(got, want, JSON.stringify([disabled, outcome]));
  }
});

test("a form's radio keeps the author's checked while nothing was sent for its field", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  for (const [outcome, want] of [
    [null, " checked"],
    [{ texts: { Other: ["x"] } }, " checked"],
    [{ texts: { Plan: ["pro"] } }, ""],
    [{ texts: { Plan: [""] } }, ""],
  ]) {
    const { b } = builder("");
    b.formBound(form(outcome), "Plan");
    assert.equal(b.checkedInitial(true), want, JSON.stringify(outcome));
    assert.equal(b.checkedInitial(false), "");
  }
});

test("a form's checkbox keeps the author's checked while the page shows no outcome of its form, or while written disabled", () => {
  const form = (outcome) => ({ outcome: () => outcome });
  for (const [outcome, disabled, want] of [
    [null, false, " checked"],
    [{ texts: {} }, false, ""],
    [{ texts: { Terms: ["true"] } }, false, ""],
    [null, true, " checked"],
    [{ texts: {} }, true, " checked"],
  ]) {
    const { b } = builder("");
    b.formBound(form(outcome), "Terms");
    assert.equal(b.checkboxInitial(true, disabled), want, JSON.stringify([outcome, disabled]));
    assert.equal(b.checkboxInitial(false, false), "");
  }
});

// A row's sensitive field, which the form's descriptor names without its
// index (Users.Pin), is sensitive in every row: its multiple select keeps
// the author's selected after a failure, as the server's does
// (FormOutcome.Sensitive); a row's other field gives way.
test("a sensitive row field's multiple select keeps the author's selected in every row", () => {
  const data = JSON.stringify({ d: [["boundSelect.rows", false, 0, null, ["Users.Pin"], null, null]] });
  assert.equal(takeTable([makeDocument(h("body", {}, comment(`ts= T ${data}`)))], "T")[0].problem, null);
  const form = { name: "boundSelect.rows", outcome: () => ({ texts: { "Users.0.Name": [] } }) };
  for (const [path, want] of [
    ["Users.0.Pin", ["", " selected"]],
    ["Users.7.Pin", ["", " selected"]],
    ["Users.0.Name", ["", ""]],
  ]) {
    const { b } = builder("");
    b.formBound(form, path);
    b.openMultiple(false);
    const got = [["a", false], ["b", true]].map(([v, initial]) => b.optionSelected(v) + b.multipleInitial(initial, false));
    b.closeSelect();
    assert.deepEqual(got, want, path);
  }
});

// A single select of a row's sensitive field (Users.0.Pin, listed as
// Users.Pin): the server gives no text of it back, so the block's render
// marks nothing and keeps the author's selected; a row's other field shows
// what was sent.
test("a sensitive row field's single select marks nothing and keeps the author's selected", () => {
  const data = JSON.stringify({ d: [["boundSelect.rowsSingle", false, 0, null, ["Users.Pin"], null, null]] });
  assert.equal(takeTable([makeDocument(h("body", {}, comment(`ts= T ${data}`)))], "T")[0].problem, null);
  const form = { name: "boundSelect.rowsSingle", outcome: () => ({ texts: { "Users.0.Name": ["a"] } }) };
  for (const [path, want] of [
    ["Users.0.Pin", ["", " selected"]],
    ["Users.7.Pin", ["", " selected"]],
    ["Users.0.Name", [" selected", ""]],
  ]) {
    const { b } = builder("");
    b.formBound(form, path);
    b.openSelect();
    const got = [["a", false], ["b", true]].map(([v, initial]) => b.optionSelected(v) + b.optionInitial(initial));
    b.closeSelect();
    assert.deepEqual(got, want, path);
  }
});
