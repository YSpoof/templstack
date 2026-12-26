// A block that reads a signal and renders a select the signal writes, its
// options rows (blockRows.js): the rows are changed after the select was bound
// anew. What Chrome shows is in browser/e2e/boundRows_e2e_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setFlagsFromString } from "node:v8";
import { runInNewContext } from "node:vm";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";

const table = {
  a: [
    // a.0: the select, bound one way to s, or not at all where that holds
    // "unbound", or two-way where it starts with "two", and its rows.
    [
      (s) => (b) => {
        const bound = { unbound: () => "", two: () => b.bind("content", s, null, "") }[s.get().split(" ")[0]] ?? (() => b.attr("value", false, "a.1", [s]));
        let o = `<select${bound()}>${b.list()}`;
        for (const name of ["a", "b"]) {
          b.row(o.length, name);
          o += `<option value="${name}" data-templstack-key="${name}">${name}</option>`;
          b.rowEnd(o.length);
        }
        return `${o}${b.listEnd()}</select>`;
      },
      ["st"],
    ],
    [(s) => s.get(), ["st"]],
    // a.2: the select bound to s, two-way where two holds "two", its options
    // plain markup, the second of the value name holds.
    [
      (s, two, name) => (b) => {
        const bound = two.get() === "two" ? b.bind("content", s, null, "") : b.attr("value", false, "a.1", [s]);
        return `<select${bound}><option value="a">a</option><option value="${name.get()}">x</option></select>`;
      },
      ["st", "st", "st"],
    ],
  ],
};

/** showing sets the signal, which starts at "a", to each of values and returns what the select shows after each. */
const showing = async (t, ...values) => {
  const errors = captureErrors(t);
  const options = ["a", "b"].map((name) => h("option", { value: name, "data-templstack-key": name }, name));
  const select = h("select", { value: "a", "data-ts-a.1": `b value [[1,"t","a"]]` }, comment(`ts%r ${testToken} `), ...options, comment(`/ts%r ${testToken}`));
  const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts% a.0 [[1,"t","a"]]`), select, comment("/ts%"))));
  doc.fragments = { get: (html) => () => parseFake(html) };
  const s = start(doc, table).signals.get("1");
  const seen = [];
  for (const value of values) {
    s.set(value);
    await settle();
    seen.push(select.value);
  }
  assert.deepEqual(errors, []);
  return seen;
};

test("a value no option holds shows the server's option, and a value one holds shows that again", async (t) => {
  assert.deepEqual(await showing(t, "b", "zz", "yy", "b"), ["b", "a", "a", "b"]);
});

test("a binding of the other kind to a new value no option holds shows the server's option too", async (t) => {
  assert.deepEqual(await showing(t, "b", "two", "b", "two more"), ["b", "a", "b", "a"]);
  assert.deepEqual(await showing(t, "two", "b", "zz"), ["a", "b", "a"]);
});

test("a select the render binds no more keeps the option it showed", async (t) => {
  assert.deepEqual(await showing(t, "b", "unbound"), ["b", "b"]);
});

test("the signal's option given another value in place shows no more, a one-way choice does", async (t) => {
  const errors = captureErrors(t);
  // The signal's first value, what the visitor chooses or the signal is set to
  // (both, in that order), whether the option is chosen before the start or after
  // another, and what the select shows once that option, of the value b, has the value c.
  for (const [kind, first, act, want] of [
    ["one", "a", "set", "a"],
    ["two", "a", "set", "a"],
    ["two", "a", "choose", "a"],
    ["one", "zz", "choose", "c"],
    ["one", "a", "choose set", "a"],
    ["one", "b", "early", "a"],
    ["one", "b", "again choose", "a"],
  ]) {
    const captures = `[[1,"t","${first}"],[2,"t","${kind}"],[3,"t","b"]]`;
    const bound = kind === "two" ? { "data-ts-model": `[[1,"t","${first}"]]` } : { value: first, "data-ts-a.1": `b value [[1,"t","${first}"]]` };
    const select = h("select", bound, h("option", { value: "a" }, "a"), h("option", { value: "b" }, "x"));
    const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts% a.2 ${captures}`), select, comment("/ts%"))));
    doc.fragments = { get: (html) => () => parseFake(html) };
    const pick = (value = "b") => select.options.forEach((option) => (option.selected = option.getAttribute("value") === value));
    const choose = (value) => {
      pick(value);
      for (const type of ["input", "change"]) select.dispatch(type);
    };
    if (act === "early") pick();
    const { signals } = start(doc, table);
    if (act.startsWith("again")) choose("a");
    if (act.includes("choose")) choose("b");
    if (act.endsWith("set")) signals.get("1").set("b");
    await settle();
    assert.equal(select.value, "b");
    const option = select.options[1];
    signals.get("3").set("c");
    await settle();
    assert.equal(select.options[1], option, "the option is kept");
    assert.deepEqual([select.value, signals.get("1").get()], [want, first === "zz" ? "zz" : "b"], `${kind} ${act}`);
  }
  assert.deepEqual(errors, []);
});

test("a select whose signal follows ever-new options has one listener and keeps none of the options that left", async (t) => {
  const errors = captureErrors(t);
  const select = h("select", { value: "0", "data-ts-a.1": `b value [[1,"t","0"]]` }, h("option", { value: "0" }, "0"));
  const doc = makeDocument(h("html", {}, h("body", {}, select)));
  const signal = start(doc, table).signals.get("1");
  const left = [];
  for (let i = 1; i <= 50; i++) {
    left.push(new WeakRef(select.options[0]));
    select.appendChild(h("option", { value: String(i) }, String(i)));
    signal.set(String(i));
    await settle();
    select.removeChild(select.options[0]);
  }
  assert.equal(select.value, "50");
  assert.equal(select.listenerCount("input"), 1);
  setFlagsFromString("--expose-gc");
  runInNewContext("gc")();
  await settle();
  assert.equal(left.filter((option) => option.deref() !== undefined).length, 0);
  assert.deepEqual(errors, []);
});
