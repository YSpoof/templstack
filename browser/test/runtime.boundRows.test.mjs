// A block that reads a signal and renders a select the signal writes, its
// options rows (blockRows.js): the rows are changed after the select was bound
// anew. What Chrome shows is in browser/e2e/boundRows_e2e_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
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
