import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { captureErrors, start } from "./testStart.mjs";
import { decodeValue, encodeValue, parseCaptureType, parseValueType } from "../wireValues.js";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const reactive = (ref, payload, text = "") => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const json = (value) => [200, "application/json", JSON.stringify(value)];

// ---------------------------------------------------------------------------
// Descriptors

test("descriptors parse in every form", () => {
  assert.deepEqual(parseValueType("i"), { kind: "i" });
  assert.deepEqual(parseValueType("[t]"), { kind: "slice", element: { kind: "t" } });
  assert.deepEqual(parseValueType("{}"), { kind: "struct", fields: [] });
  assert.deepEqual(parseValueType("{Name:t,Age:i,Tags:[t],Address:{City:t}}"), {
    kind: "struct",
    fields: [
      ["Name", { kind: "t" }],
      ["Age", { kind: "i" }],
      ["Tags", { kind: "slice", element: { kind: "t" } }],
      ["Address", { kind: "struct", fields: [["City", { kind: "t" }]] }],
    ],
  });
  assert.deepEqual(parseValueType("[[{A:f}]]"), {
    kind: "slice",
    element: { kind: "slice", element: { kind: "struct", fields: [["A", { kind: "f" }]] } },
  });
  assert.deepEqual(parseValueType("{Größe:i,名前:t,_x1:b}").fields.map(([n]) => n), ["Größe", "名前", "_x1"]);
  assert.deepEqual(parseCaptureType("s[i]"), { kind: "signal", value: { kind: "slice", element: { kind: "i" } } });
  assert.deepEqual(parseCaptureType("si"), { kind: "signal", value: { kind: "i" } });
  assert.deepEqual(parseCaptureType("p"), { kind: "procedure" });
});

test("malformed descriptors are rejected", () => {
  for (const text of ["", "x", "I", "[i", "[i]]", "{", "{A}", "{A:}", "{A:i,}", "{:i}", "{A:i,A:t}", "{1A:i}", "{A b:i}", "{A:i}x", "[si]", "{A:p}", "ss", "s", "si ", 5, null]) {
    assert.throws(() => parseCaptureType(text), Error, JSON.stringify(text));
  }
  for (const text of ["si", "p"]) assert.throws(() => parseValueType(text), Error, `${text} is no value type`);
});

test("descriptors must be strings, also after the same text was parsed", () => {
  parseValueType("i");
  parseCaptureType("si");
  for (const bad of [["i"], ["si"], { toString: () => "i" }, 1]) {
    assert.throws(() => parseValueType(bad), /type descriptor expected/);
    assert.throws(() => parseCaptureType(bad), /type descriptor expected/);
  }
});

test("descriptors nest at most 8 levels", () => {
  const nest = (n) => "[".repeat(n) + "i" + "]".repeat(n);
  const structs = (n) => "{A:".repeat(n) + "i" + "}".repeat(n);
  assert.doesNotThrow(() => parseValueType(nest(8)));
  assert.doesNotThrow(() => parseValueType(structs(8)));
  assert.doesNotThrow(() => parseCaptureType(`s${nest(8)}`), "the signal itself is no level");
  assert.throws(() => parseValueType(nest(9)), /more than 8 levels/);
  assert.throws(() => parseValueType(structs(9)), /more than 8 levels/);
  assert.throws(() => parseValueType(`[${structs(8)}]`), /more than 8 levels/);
});

// ---------------------------------------------------------------------------
// Values

const item = "{Name:t,Count:i,Score:f,Tags:[t],Empty:{}}";

test("nested values round-trip", () => {
  const type = parseValueType(`[${item}]`);
  const encoded = [
    { Name: "a", Count: "1152921504606846977", Score: "NaN", Tags: ["x", "y"], Empty: {} },
    { Name: "", Count: "-9223372036854775808", Score: "-0", Tags: [], Empty: {} },
  ];
  const value = decodeValue(type, encoded);
  assert.deepEqual(value, [
    { Name: "a", Count: 1152921504606846977n, Score: NaN, Tags: ["x", "y"], Empty: {} },
    { Name: "", Count: -9223372036854775808n, Score: -0, Tags: [], Empty: {} },
  ]);
  assert.ok(Object.is(value[1].Score, -0));
  assert.deepEqual(encodeValue(type, value), encoded);
  assert.deepEqual(decodeValue(parseValueType("[i]"), []), []);
  assert.deepEqual(encodeValue(parseValueType("{}"), {}), {});
});

test("decoded structs and slices are frozen all the way down", () => {
  const value = decodeValue(parseValueType(`[${item}]`), [{ Name: "a", Count: "1", Score: "1", Tags: ["x"], Empty: {} }]);
  for (const part of [value, value[0], value[0].Tags, value[0].Empty]) assert.ok(Object.isFrozen(part));
  assert.throws(() => value.push(1), TypeError);
  assert.throws(() => {
    value[0].Name = "b";
  }, TypeError);
});

test("decoding is strict", () => {
  const type = parseValueType("{A:i,B:[b]}");
  for (const bad of [
    { A: "1" }, // missing field
    { A: "1", B: [], C: "x" }, // extra field
    { A: 1, B: [] }, // a JSON number for an int
    { A: "1", B: ["true"] }, // a string for a bool
    { A: "1", B: {} }, // an object for a slice
    [["A", "1"]], // an array for a struct
    { A: "9223372036854775808", B: [] }, // outside 64 bits
    null,
  ]) {
    assert.throws(() => decodeValue(type, bad), Error, JSON.stringify(bad));
  }
  assert.throws(() => decodeValue(parseValueType("[{A:i}]"), [{ A: "1" }, { A: "18446744073709551616" }]), /64-bit/);
});

test("an int outside 64 bits is refused before it is sent", async (t) => {
  for (const v of [2n ** 63n, -(2n ** 63n) - 1n]) {
    assert.throws(() => encodeValue(parseValueType("[i]"), [v]), /outside the signed 64-bit range/);
  }
  assert.deepEqual(encodeValue(parseValueType("i"), 2n ** 63n - 1n), "9223372036854775807");
  const errors = captureErrors(t);
  const table = { a: [[(p) => async () => { await p.call({ N: 2n ** 64n }); }, ["p"]]] };
  const { fetch, requests } = fakeFetch(() => json(["b", true]));
  const button = h("button", { "data-ts-a.0": `e click ${JSON.stringify(["p"])}` });
  start(makeDocument(button), table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(requests.length, 0, "nothing was sent");
  assert.match(errors[0][1].message, /argument 1: int 18446744073709551616 is outside the signed 64-bit range/);
});

test("encoding reads frozen values and changes nothing", () => {
  const type = parseValueType("{A:[i]}");
  const value = decodeValue(type, { A: ["1", "2"] });
  assert.deepEqual(encodeValue(type, value), { A: ["1", "2"] });
  assert.throws(() => encodeValue(type, { A: [1] }), /int expected/);
  assert.throws(() => encodeValue(type, {}), /field A missing/);
});

// ---------------------------------------------------------------------------
// Signals, derived values, procedures and shards

const person = "{Name:t,Age:i}";

test("two bindings read fields of one struct signal", async () => {
  const runs = { name: 0, age: 0 };
  const table = {
    a: [
      [(p) => (runs.name++, p.get().Name), [`s${person}`]],
      [(p) => (runs.age++, p.get().Age), [`s${person}`]],
    ],
  };
  const entry = [0, person, { Name: "Ann", Age: "30" }];
  const doc = makeDocument(reactive("a.0", [entry], "Ann"), "|", reactive("a.1", [entry], "30"));
  const { signals } = start(doc, table);
  const s = signals.get("0");
  assert.equal(s.get(), signals.get("0").get());
  s.set(Object.freeze({ Name: "Bob", Age: 30n }));
  await settle();
  assert.equal(doc.textContent, "Bob|30");
  assert.deepEqual(runs, { name: 2, age: 2 });
  s.set(s.get()); // the same object
  await settle();
  assert.deepEqual(runs, { name: 2, age: 2 });
});

test("a derived value over a slice signal", async () => {
  const table = {
    a: [
      [(xs) => xs.get().reduce((sum, x) => sum + x, 0n), ["s[i]"]], // a.0
      [(d) => d.get(), ["si"]], // a.1
    ],
  };
  const derived = [1, "=", "a.0", [[0, "[i]", ["1", "2"]]]];
  const doc = makeDocument(reactive("a.1", [derived], "3"));
  const { signals } = start(doc, table);
  signals.get("0").set([...signals.get("0").get(), 4n]);
  await settle();
  assert.equal(doc.textContent, "7");
});

test("a procedure takes a struct and a slice and returns a struct", async () => {
  let got;
  const table = { a: [[(p, who) => async () => { got = await p.call(who.get(), [1n, 2.5]); }, ["p", `s${person}`]]] };
  const { fetch, requests } = fakeFetch(() => json(["{Greeting:t,Ids:[i]}", { Greeting: "hi", Ids: ["9007199254740993"] }]));
  const button = h("button", { "data-ts-a.0": `e click ${JSON.stringify(["greet", [0, person, { Name: "Ann", Age: "30" }]])}` });
  start(makeDocument(button), table, { fetch });
  button.dispatch("click");
  await settle();
  assert.deepEqual(requests[0].body, [{ Name: "Ann", Age: "30" }, ["1", "2.5"]]);
  assert.deepEqual(got, { Greeting: "hi", Ids: [9007199254740993n] });
  assert.ok(Object.isFrozen(got) && Object.isFrozen(got.Ids));
});

test("a procedure result is decoded strictly", async (t) => {
  const errors = captureErrors(t);
  const table = { a: [[(p) => async () => { await p.call(); }, ["p"]]] };
  const { fetch } = fakeFetch(() => json(["{A:i}", { A: "1", B: "2" }]));
  const button = h("button", { "data-ts-a.0": `e click ${JSON.stringify(["p"])}` });
  start(makeDocument(button), table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(errors.length, 1);
  assert.match(errors[0][1].message, /malformed response/);
});

test("a shard request carries a struct signal", async () => {
  const { fetch, requests } = fakeFetch();
  const query = "{Q:t,Page:i}";
  const doc = makeDocument(
    comment(`ts# search 1 ${JSON.stringify([[0, query, { Q: "go", Page: "1" }], { Limit: "10" }])}`),
    comment("/ts#"),
    reactive("a.0", [["1:0", "[t]", ["a"]]]),
  );
  const { signals } = start(doc, { a: [[(x) => x.get().length, ["s[t]"]]] }, { fetch });
  signals.get("0").set({ Q: "go", Page: 2n });
  await settle();
  assert.deepEqual(requests[0].body, {
    instance: "1",
    args: [[0, query, { Q: "go", Page: "2" }], { Limit: "10" }],
    signals: { "1:0": ["[t]", ["a"]] },
  });
});

test("the old one-letter table form still works", async () => {
  const seen = [];
  const old = { a: [[(n, i, f, t, b) => (seen.push([n.get(), i, f, t, b]), ""), "siftb"]] };
  const typed = { a: [[(n, i, f, t, b) => (seen.push([n.get(), i, f, t, b]), ""), ["si", "i", "f", "t", "b"]]] };
  const payload = [[0, "i", "1"], "2", "0.5", "x", true];
  start(makeDocument(reactive("a.0", payload)), old);
  start(makeDocument(reactive("a.0", payload)), typed);
  assert.deepEqual(seen, [
    [1n, 2n, 0.5, "x", true],
    [1n, 2n, 0.5, "x", true],
  ]);
});

test("a signal entry must hold the type the expression expects", (t) => {
  const errors = captureErrors(t);
  const table = { a: [[(xs) => xs.get().length, ["s[i]"]]] };
  start(makeDocument(reactive("a.0", [[0, "i", "1"]])), table);
  start(makeDocument(reactive("a.0", [[0, "[t]", ["1"]]])), table);
  assert.equal(errors.length, 2);
  for (const [message] of errors) assert.equal(message, "templstack: binding a.0 skipped");
});

test("a struct or slice is not shown as text, nor bound two-way", (t) => {
  const errors = captureErrors(t);
  const table = { a: [[(p) => p.get(), [`s${person}`]]] };
  start(makeDocument(reactive("a.0", [[0, person, { Name: "A", Age: "1" }]], "?")), table);
  const input = h("input", { "data-ts-model": JSON.stringify([[0, "[t]", []]]) });
  start(makeDocument(input), {});
  assert.deepEqual(
    errors.map(([message]) => message),
    ["templstack: binding a.0 skipped", "templstack: binding data-ts-model skipped"],
  );
});
