import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { bound, comment, h, makeDocument, on, serialize, testToken, withToken } from "./fakeDom.mjs";

// sameNodes reports whether two node lists hold the very same nodes.
const sameNodes = (a, b) => a.length === b.length && a.every((n, i) => n === b[i]);

// The counter of design decision 6: a click handler and a reactive text.
const counter = () => {
  const calls = { text: 0 };
  const table = {
    c: [
      [(count) => () => count.set($.add(count.get(), 1n)), "s"],
      [(count) => (calls.text++, count.get()), "s"],
    ],
  };
  return { calls, table };
};

// ---------------------------------------------------------------------------
// Scenarios of the browser-runtime spec

test("same signal in two bindings", async () => {
  const { table } = counter();
  const button = h("button", { ...on("click", "c.0", [[7, "i", "1"]]) }, "+");
  const doc = makeDocument(button, h("p", {}, reactive("c.1", [[7, "i", "1"]], "1")));
  const { signals } = start(doc, table);
  assert.equal(signals.size, 1);
  button.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "+2");
});

test("nothing changes on load", async () => {
  const { table } = counter();
  const table2 = { ...table, e: [[(u) => u.get(), "s"], [(open) => !open.get(), "s"]] };
  const doc = withToken(
    makeDocument(
      h(
        "div",
        {},
        h("a", { href: "#", ...bound("href", "e.0", [[1, "t", "javascript:x"]]) }, "link"),
        h("p", { ...bound("hidden", "e.1", [[2, "b", true]]) }, "shown"),
        h("p", { hidden: "", ...bound("hidden", "e.1", [[3, "b", false]]) }, "hidden"),
        reactive("c.1", [[0, "i", "5"]], "5"),
      ),
    ),
  );
  const before = serialize(doc);
  const nodes = doc.firstChild.childNodes.slice();
  start(doc, table2);
  await settle();
  assert.equal(serialize(doc), before);
  assert.ok(sameNodes(doc.firstChild.childNodes, nodes));
});

test("counter text changes from 1 to 2", async () => {
  const { table } = counter();
  const doc = makeDocument(h("span", {}, reactive("c.1", [[0, "i", "1"]], "1")));
  const { signals } = start(doc, table);
  signals.get("0").set(2n);
  await settle();
  assert.equal(doc.textContent, "2");
});

test("a binding that does not read the changed signal is not evaluated", async () => {
  const calls = { a: 0, b: 0 };
  const table = { c: [[(a) => (calls.a++, a.get()), "s"], [(b) => (calls.b++, b.get()), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "t", "a"]], "a"), reactive("c.1", [[1, "t", "b"]], "b"));
  const { signals } = start(doc, table);
  signals.get("0").set("a2");
  await settle();
  assert.deepEqual(calls, { a: 2, b: 1 });
  assert.equal(doc.textContent, "a2b");
});

test("hidden is removed when its expression becomes false", async () => {
  const table = { c: [[(open) => !open.get(), "s"]] };
  const p = h("p", { hidden: "", ...bound("hidden", "c.0", [[0, "b", false]]) });
  const { signals } = start(makeDocument(p), table);
  signals.get("0").set(true);
  await settle();
  assert.equal(p.getAttribute("hidden"), null);
  signals.get("0").set(false);
  await settle();
  assert.equal(p.getAttribute("hidden"), "");
});

test("two-way input keeps the cursor where the user typed", async () => {
  const table = {
    c: [
      [(name) => name.get(), "s"],
      [(name) => (e) => name.set(e.value()), "s"],
    ],
  };
  const input = h("input", {
    value: "abc",
    ...bound("value", "c.0", [[0, "t", "abc"]]),
    ...on("input", "c.1", [[0, "t", "abc"]]),
  });
  start(makeDocument(input), table);
  input.typeInto("abXc", 3);
  await settle();
  assert.equal(input.getAttribute("value"), "abXc");
  assert.equal(input.value, "abXc");
  assert.equal(input.valueWrites, 0);
  assert.equal(input.selectionStart, 3);
});

test("a click handler runs on every click", async () => {
  const { table } = counter();
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"]]) });
  const { signals } = start(makeDocument(button), table);
  button.dispatch("click");
  button.dispatch("click");
  assert.equal(signals.get("0").get(), 2n);
});

test("a handler writing twice updates each binding once with the last value", async () => {
  const calls = { text: 0 };
  const table = {
    c: [
      [(n) => () => (n.set(1n), n.set(2n)), "s"],
      [(n) => (calls.text++, n.get()), "s"],
    ],
  };
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"]]) });
  const doc = makeDocument(button, reactive("c.1", [[0, "i", "0"]], "0"));
  start(doc, table);
  button.dispatch("click");
  await settle();
  assert.equal(calls.text, 2);
  assert.equal(doc.textContent, "2");
});

test("a panic in one binding does not stop the others", async (t) => {
  const errors = captureErrors(t);
  const table = { c: [[(n) => $.div(10n, n.get()), "s"], [(n) => n.get(), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "i", "1"]], "10"), "|", reactive("c.1", [[0, "i", "1"]], "1"));
  const { signals } = start(doc, table);
  signals.get("0").set(0n);
  await settle();
  assert.equal(doc.textContent, "10|0");
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /c\.0/);
  assert.ok(errors[0][1] instanceof $.Panic);
});

// ---------------------------------------------------------------------------
// Payload decoding

// decode starts a page with one reactive text capturing entry with the given
// type code, and returns the decoded capture.
const decode = (code, entry) => {
  let got;
  const table = { c: [[(v) => ((got = v), ""), code]] };
  start(makeDocument(reactive("c.0", [entry])), table);
  return got;
};

test("decodes every scalar code", () => {
  assert.equal(decode("i", "9007199254740993"), 9007199254740993n);
  assert.equal(decode("i", "-9223372036854775808"), -9223372036854775808n);
  assert.equal(decode("i", "9223372036854775807"), 9223372036854775807n);
  const original = console.error;
  console.error = () => {};
  try {
    for (const text of ["-0", "01", "+1"]) assert.equal(decode("i", text), undefined, `${text}: only the canonical form, as the server reads it`);
  } finally {
    console.error = original;
  }
  assert.equal(decode("f", "1.7976931348623157e+308"), Number.MAX_VALUE);
  assert.equal(decode("f", "1.5"), 1.5);
  assert.equal(decode("f", "1e+21"), 1e21);
  assert.equal(decode("f", "5e-324"), 5e-324);
  assert.ok(Number.isNaN(decode("f", "NaN")));
  assert.ok(Object.is(decode("f", "-0"), -0));
  assert.equal(decode("f", "-Infinity"), -Infinity);
  assert.equal(decode("t", "<&☃>"), "<&☃>");
  assert.equal(decode("b", false), false);
});

test("decodes signals of every code", () => {
  assert.equal(decode("s", [0, "i", "9007199254740993"]).get(), 9007199254740993n);
  assert.ok(Object.is(decode("s", [0, "f", "-0"]).get(), -0));
  assert.equal(decode("s", [0, "t", "x"]).get(), "x");
  assert.equal(decode("s", [0, "b", true]).get(), true);
});

test("a repeated signal id reuses the first signal and ignores its value", () => {
  const got = [];
  const table = { c: [[(a, b) => (got.push(a, b), ""), "ss"]] };
  const doc = makeDocument(reactive("c.0", [[4, "i", "1"], [4, "i", "99"]]), reactive("c.0", [[4, "i", "7"], [5, "i", "2"]]));
  const { signals } = start(doc, table);
  assert.equal(got[0], got[1]);
  assert.equal(got[0], got[2]);
  assert.equal(got[0].get(), 1n);
  assert.equal(signals.size, 2);
});

test("each start call has its own registry unless one is passed", () => {
  const table = { c: [[(a) => a.get(), "s"]] };
  const first = start(makeDocument(reactive("c.0", [[0, "i", "1"]], "1")), table).signals;
  const second = start(makeDocument(reactive("c.0", [[0, "i", "1"]], "1")), table).signals;
  assert.notEqual(first.get("0"), second.get("0"));
  const shared = start(makeDocument(reactive("c.0", [[0, "i", "1"]], "1")), table, { signals: first });
  assert.equal(shared.signals, first);
  assert.equal(first.size, 1);
});

test("bad payloads are reported with the reference and skipped", async (t) => {
  const errors = captureErrors(t);
  const bad = [
    ["i", 3],
    ["i", "1.5"],
    ["i", "9223372036854775808"],
    ["f", 1.5],
    ["f", "abc"],
    ["f", ""],
    ["t", 1],
    ["b", "true"],
    ["s", [0, "i"]],
    ["s", [-1, "i", "1"]],
    ["s", [0, "x", "1"]],
    ["s", [0, "i", 1]],
    ["x", "1"],
  ];
  for (const [code, entry] of bad) assert.equal(decode(code, entry), undefined, `${code} ${JSON.stringify(entry)}`);
  assert.equal(errors.length, bad.length);
  for (const [message] of errors) assert.match(message, /binding c\.0 skipped/);
});

test("malformed markers are reported and the walk continues", async (t) => {
  const errors = captureErrors(t);
  const table = { c: [[(a) => a.get(), "s"]] };
  const doc = makeDocument(
    comment("ts$ c.0"), // no payload
    comment("ts$ c.0 [[0,"), // bad JSON
    reactive("c.9", [[0, "i", "1"]]), // unknown index
    reactive("zz.0", [[0, "i", "1"]]), // unknown key
    reactive("toString.0", [[0, "i", "1"]]), // inherited, not a key
    reactive("c", [[0, "i", "1"]]), // not key.index
    reactive("c.0", []), // wrong length
    h("b", { "data-ts-c.0": "b title" }), // attribute without payload
    h("b", { ...on("click", "c.0", [[0, "i", "1"]]) }), // handler is not a function
    comment("ts$ c.0 [[1,\"i\",\"1\"]]"), // no end comment
    h("i", {}, reactive("c.0", [[2, "i", "1"]], "stale")),
  );
  const { signals } = start(doc, table);
  const refs = errors.map(([message]) => /binding (\S*) skipped/.exec(message)?.[1]);
  assert.deepEqual(refs, ["c.0", "c.0", "c.9", "zz.0", "toString.0", "c", "c.0", "c.0", "c.0", "c.0"]);
  assert.equal(doc.childNodes.at(-1).textContent, "stale", "the first run does not write");
  signals.get("2").set(3n);
  await settle();
  assert.equal(doc.childNodes.at(-1).textContent, "3");
});

// ---------------------------------------------------------------------------
// Text bindings

test("text binding leaves the nodes alone when the text matches", () => {
  const table = { c: [[(a) => a.get(), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "t", "ab"]], "a", "b"));
  const nodes = doc.childNodes.slice();
  start(doc, table);
  assert.ok(sameNodes(doc.childNodes, nodes));
});

test("text binding replaces everything between the comments with one text node", async () => {
  const table = { c: [[(a) => a.get(), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "t", "x"]], "stale", h("b", {}, "x")));
  const { signals } = start(doc, table);
  assert.equal(doc.childNodes.length, 4, "the first run does not write");
  signals.get("0").set("");
  await settle();
  assert.equal(doc.childNodes.length, 3);
  assert.equal(doc.childNodes[1].data, "");
  assert.equal(serialize(doc), `<!--ts$ ${testToken} c.0 [[0,"t","x"]]-->` + `<!--/ts$ ${testToken}-->`);
});

test("text binding keeps the spaces templ writes around the comments", async () => {
  const table = { c: [[(a) => a.get(), "s"], [(a) => a.get(), "s"]] };
  const p = h("p", {}, "Total: ", reactive("c.0", [[0, "i", "3"]], "3"), " ", reactive("c.1", [[0, "i", "3"]], "3"), " items");
  const doc = makeDocument(p);
  const { signals } = start(doc, table);
  assert.equal(p.textContent, "Total: 3 3 items");
  signals.get("0").set(10n);
  await settle();
  assert.equal(p.textContent, "Total: 10 10 items");
});

test("the first run writes nothing, also where the text differs", () => {
  const table = { c: [[(a) => a.get(), "s"], [(a) => a.get(), "s"]] };
  // The HTML parser turns "a\r\nb" into "a\nb"; the server's text is trusted.
  const p = h("p", { title: "a\nb", ...bound("title", "c.1", [[0, "t", "a\r\nb"]]) });
  const doc = withToken(makeDocument(reactive("c.0", [[0, "t", "a\r\nb"]], "a\nb"), p));
  const nodes = doc.childNodes.slice();
  const before = serialize(doc);
  start(doc, table);
  assert.ok(sameNodes(doc.childNodes, nodes));
  assert.equal(serialize(doc), before);
});

test("a binding whose first run threw writes on its next run", async (t) => {
  const errors = captureErrors(t);
  const table = { c: [[(a) => $.div(10n, a.get()), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "i", "0"]], "server"));
  const { signals } = start(doc, table);
  assert.equal(errors.length, 1);
  signals.get("0").set(5n);
  await settle();
  assert.equal(doc.textContent, "2");
});

test("a text binding whose end comment was moved stops without removing nodes", async (t) => {
  const errors = captureErrors(t);
  let runs = 0;
  const table = { c: [[(a) => (runs++, a.get()), "s"]] };
  const [start_, middle, end] = reactive("c.0", [[0, "t", "x"]], "x");
  const box = h("div", {});
  const doc = makeDocument(start_, middle, h("b", {}, "keep"), end, box);
  const { signals } = start(doc, table);
  box.appendChild(end);
  signals.get("0").set("y");
  await settle();
  assert.equal(doc.textContent, "xkeep");
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /binding c\.0 stopped/);
  signals.get("0").set("z");
  await settle();
  assert.equal(runs, 2, "the stopped binding does not run again");
  assert.equal(errors.length, 1);
});

test("text binding uses the shared text form", async () => {
  const table = { c: [[(a) => a.get(), "s"]] };
  const doc = makeDocument(reactive("c.0", [[0, "f", "0.1"]], "0.1"));
  const { signals } = start(doc, table);
  signals.get("0").set(1e21);
  await settle();
  assert.equal(doc.textContent, "1e+21");
});

// ---------------------------------------------------------------------------
// Event handlers

test("the event object reads the element of the handler and the key", () => {
  const got = [];
  const table = { c: [[() => (e) => got.push([e.value(), e.checked(), e.key()]), ""]] };
  const input = h("input", { ...on("keydown", "c.0", []) });
  start(makeDocument(input), table);
  input.value = "typed";
  input.checked = true;
  input.dispatch("keydown", { key: "Enter" });
  input.dispatch("keydown", { key: 13 });
  // The event started on another element: the handler's element still counts.
  input.dispatch("keydown", { target: { value: "other", checked: false } });
  assert.deepEqual(got, [
    ["typed", true, "Enter"],
    ["typed", true, ""],
    ["typed", true, ""],
  ]);
});

test("the event object reads the element a handler is attached to", () => {
  const got = [];
  const table = { c: [[() => (e) => got.push([e.value(), e.checked()]), ""]] };
  const span = h("span", {}, "inner");
  const button = h("button", { value: "outer", ...on("click", "c.0", []) }, span);
  start(makeDocument(button), table);
  // A click on the span bubbles to the button.
  button.dispatch("click", { target: span });
  const element = h("li", { ...on("click", "c.0", []) });
  start(makeDocument(element), table);
  element.dispatch("click");
  assert.deepEqual(got, [
    ["outer", false],
    ["", false],
  ]);
});

test("the event object is a snapshot taken when the event fires", () => {
  let view;
  const table = { c: [[() => (e) => (view = e), ""]] };
  const input = h("input", { type: "checkbox", value: "a", checked: "", ...on("change", "c.0", []) });
  start(makeDocument(input), table);
  input.dispatch("change", { key: "x" });
  input.value = "b";
  input.checked = false;
  assert.deepEqual([view.value(), view.checked(), view.key()], ["a", true, "x"]);
});

test("a throwing handler is reported and keeps working", async (t) => {
  const errors = captureErrors(t);
  let runs = 0;
  const table = {
    c: [
      [
        () => () => {
          runs++;
          throw new $.Panic("boom");
        },
        "",
      ],
    ],
  };
  const button = h("button", { ...on("click", "c.0", []) });
  start(makeDocument(button), table);
  button.dispatch("click");
  button.dispatch("click");
  assert.equal(runs, 2);
  assert.equal(errors.length, 2);
  assert.match(errors[0][0], /handler c\.0 failed/);
});

test("the handler is built once per element from its captures", () => {
  let builds = 0;
  const table = { c: [[(n) => (builds++, () => n), "i"]] };
  const button = h("button", { ...on("click", "c.0", ["1"]) });
  start(makeDocument(button), table);
  button.dispatch("click");
  button.dispatch("click");
  assert.equal(builds, 1);
});

test("start binds the root element itself", () => {
  const { table } = counter();
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"]]) });
  const { signals } = start(button, table);
  button.dispatch("click");
  assert.equal(signals.get("0").get(), 1n);
});
