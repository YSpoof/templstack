// Details of application events that are not texts: rx.DetailOf, which reads
// the detail of any script's event against a Go type, and rx.Dispatch of a
// structured value, sent as plain data.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { appEventLimits, dispatchedBytes, readUnits } from "../appEvents.js";
import { eventView } from "../handlers.js";
import { decodeValue, parseValueType } from "../wireValues.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";

const pairing = "{State:t,Peer:t,LAN:b,Code:t}";
const none = { State: "none", Peer: "", LAN: false, Code: "" };
const paired = { State: "paired", Peer: "Galaxy de Ana", LAN: true, Code: "4821" };

// read is DetailOf of an event with detail, as a handler on the window
// gets it.
const read = (detail, type, fallback) => $.detailOf(eventView(null, { detail }), fallback, type);

test("a detail that fits its type is the Go value", () => {
  assert.deepEqual(read(paired, pairing, none), paired);
  assert.deepEqual(read({ N: 3, R: 0.5, S: [{ T: "a" }, { T: "b" }], P: 4, Q: null }, "{N:i,R:f,S:[{T:t}],P:?i,Q:?t}", null), { N: 3n, R: 0.5, S: [{ T: "a" }, { T: "b" }], P: 4n, Q: null });
  assert.deepEqual(read([1, 2], "[i]", null), [1n, 2n]);
  assert.equal(read(true, "b", false), true);
  assert.equal(read(1.5, "f", 0), 1.5);
  // The order of the keys does not matter, nor a prototype of the script's.
  class State {
    constructor() {
      Object.assign(this, { Code: "4821", LAN: true, Peer: "Galaxy de Ana", State: "paired" });
    }
  }
  assert.deepEqual(read(new State(), pairing, none), paired);
});

test("a detail that differs anywhere gives the fallback itself", () => {
  const { Code, ...missing } = paired;
  assert.equal(Code, "4821");
  const cyclic = { ...paired };
  cyclic.Peer = cyclic;
  const throwing = Object.defineProperty({ ...paired }, "Peer", {
    enumerable: true,
    get: () => {
      throw new Error("getter");
    },
  });
  for (const [name, detail] of Object.entries({
    missing,
    extra: { ...paired, More: 1 },
    lowerCase: { state: "paired", peer: "", lan: true, code: "" },
    wrongType: { ...paired, LAN: "true" },
    undefinedField: { ...paired, Peer: undefined },
    tooLong: { ...paired, Peer: "x".repeat(readUnits) },
    cyclic,
    throwing,
    toJSON: {
      ...paired,
      toJSON: () => {
        throw new Error("toJSON");
      },
    },
    bigint: { ...paired, Peer: 1n },
    ownProto: JSON.parse(`{"__proto__":{"State":"x"},"Peer":"","LAN":true,"Code":""}`),
    extraProto: JSON.parse(`{"__proto__":1,"State":"","Peer":"","LAN":true,"Code":""}`),
    array: [paired],
    text: JSON.stringify(paired),
    number: 7,
    function: () => paired,
    symbol: Symbol("x"),
    null: null,
    undefined: undefined,
  })) {
    assert.equal(read(detail, pairing, none), none, name);
  }
  assert.equal(eventView(null, {}).detail(), "");
  assert.equal($.detailOf(eventView(null, {}), none, pairing), none, "an event without a detail");
  assert.equal(Object.prototype.State, undefined);
});

test("an int is a safe whole number, or its decimal text", () => {
  for (const [detail, want] of [
    [5, 5n],
    [-0, 0n],
    ["5", 5n],
    ["9223372036854775807", 9223372036854775807n],
    [9007199254740991, 9007199254740991n],
    [9007199254740992, -1n],
    [1.5, -1n],
    ["05", -1n],
    ["9223372036854775808", -1n],
    ["", -1n],
    [NaN, -1n],
    [true, -1n],
  ]) {
    assert.equal(read(detail, "i", -1n), want, String(detail));
    assert.equal(read({ N: detail }, "{N:i}", { N: -1n }).N, want, String(detail));
  }
});

// JSON writes null for what it has no form for, and null is nil for a
// pointer: such a value must not pass for one.
test("a value without a JSON form gives the fallback, for a pointer too", () => {
  const holes = [1];
  holes.length = 2;
  for (const bad of [NaN, Infinity, -Infinity, new Number(NaN), undefined, () => 1, Symbol("x"), { toJSON: () => undefined }]) {
    for (const [detail, type] of [
      [bad, "?i"],
      [bad, "?f"],
      [[bad], "[?i]"],
      [{ P: bad }, "{P:?f}"],
      [{ In: [{ P: bad }] }, "{In:[{P:?t}]}"],
    ]) {
      const fallback = { kept: true };
      assert.equal(read(detail, type, fallback), fallback, `${type} ${typeof bad} ${String(bad)}`);
    }
  }
  assert.equal(read(holes, "[?i]", none), none, "a hole");
  assert.deepEqual(read([null, 1], "[?i]", none), [null, 1n], "null itself is nil");
});

test("a float64 is finite, also as a text", () => {
  for (const text of ["NaN", "Infinity", "-Infinity"]) {
    assert.equal(read(text, "f", 7), 7, text);
    assert.equal(read(text, "?f", 7), 7, text);
    assert.equal(read({ In: [{ R: text }] }, "{In:[{R:f}]}", none), none, text);
    assert.deepEqual(read({ S: text }, "{S:t}", none), { S: text }, "a string field holds the word");
    // The shared decoder takes them, for storage and the wire.
    assert.equal(decodeValue(parseValueType("f"), text), Number(text));
  }
  assert.equal(read("1.5", "f", 7), 1.5);
  assert.ok(Object.is(read("-0", "f", 7), -0));
});

test("a detail of another shape or behaviour is read as its JSON, or not at all", () => {
  const trapped = [];
  const proxy = (target) => new Proxy(target, { get: (o, key) => (trapped.push(key), Reflect.get(o, key)) });
  const got = read(proxy({ ...paired }), pairing, none);
  assert.deepEqual(got, paired);
  trapped.length = 0;
  assert.equal(got.State, "paired");
  assert.deepEqual(trapped, [], "what the handler holds is no proxy");
  const revoked = Proxy.revocable({}, {});
  revoked.revoke();
  assert.equal(read(revoked.proxy, pairing, none), none);
  assert.deepEqual(read({ toJSON: () => paired }, pairing, none), paired, "toJSON gives another value");
  assert.equal(read({ ...paired, toJSON: () => 1 }, pairing, none), none);
  assert.equal(read({ ...paired, constructor: "x" }, pairing, none), none);
  for (const n of [0, 1]) assert.equal(read({ ...paired, LAN: n }, pairing, none), none);
  assert.equal(read({ 0: 1, 1: 2, length: 2 }, "[i]", none), none);
  assert.equal(read({ 0: 1 }, "[i]", none), none);
});

test("a handler sees one detail, whatever the event's getter gives next", () => {
  let reads = 0;
  const event = Object.defineProperty({}, "detail", { get: () => (++reads === 1 ? { N: 1 } : { N: 2 }) });
  const view = eventView(null, event);
  assert.deepEqual($.detailOf(view, none, "{N:i}"), { N: 1n });
  assert.deepEqual($.detailOf(view, none, "{N:i}"), { N: 1n });
  assert.equal(view.detail(), "");
  assert.equal(reads, 1);
});

// A UIEvent's own detail is a number: for a click, the count of clicks.
test("a click's detail reads as an int, and as no struct", () => {
  const click = eventView(null, { type: "click", detail: 2 });
  assert.equal($.detailOf(click, 0n, "i"), 2n);
  assert.equal($.detailOf(click, none, pairing), none);
  assert.equal(click.detail(), "");
});

test("DetailOf of a string is e.Detail(), of any length", () => {
  for (const detail of ["", "x", '{"a":1}', "x".repeat(readUnits + 1), "\ud800", 7, null, undefined, { a: 1 }, new Date(0)]) {
    const view = eventView(null, { detail });
    assert.equal($.detailOf(view, "", "t"), view.detail());
  }
  assert.equal(read(7, "t", "none"), "none");
  assert.equal(read("x", "?t", null), "x");
});

test("a detail is read up to the limit of its JSON text", () => {
  const fits = "x".repeat(readUnits - 4); // ["..."]
  assert.deepEqual(read([fits], "[t]", null), [fits]);
  assert.equal(read([`${fits}x`], "[t]", null), null);
});

test("what DetailOf returns does not follow the script's object", () => {
  const detail = { State: "a", Tags: ["x"] };
  const got = read(detail, "{State:t,Tags:[t]}", null);
  detail.State = "b";
  detail.Tags.push("y");
  assert.deepEqual(got, { State: "a", Tags: ["x"] });
});

// dispatched runs rx.Dispatch of value and returns the event's detail.
const dispatched = (value) => {
  const target = new EventTarget();
  const seen = [];
  target.addEventListener("app:x", (e) => seen.push(e.detail));
  // The target stands for an element: the runtime reads members through
  // their prototypes, which EventTarget has.
  $.dispatch({ target }, "app:x", value);
  assert.equal(seen.length, 1);
  return seen[0];
};

test("rx.Dispatch of a structured value sends plain data of its own", () => {
  const value = Object.freeze({ ID: 7n, Price: 1.5, OK: true, Title: null, Tracks: Object.freeze([Object.freeze({ Name: "a", N: -2n })]) });
  const detail = dispatched(value);
  assert.deepEqual(detail, { ID: 7, Price: 1.5, OK: true, Title: null, Tracks: [{ Name: "a", N: -2 }] });
  for (const o of [detail, detail.Tracks[0]]) {
    assert.equal(Object.getPrototypeOf(o), Object.prototype);
    for (const p of Object.values(Object.getOwnPropertyDescriptors(o))) assert.ok(p.enumerable && p.writable && "value" in p);
    assert.deepEqual(Reflect.ownKeys(o), Object.keys(o));
  }
  // A listener that changes it changes nothing of the handler's.
  detail.Tracks[0].Name = "changed";
  assert.equal(value.Tracks[0].Name, "a");
  assert.notEqual(dispatched(value), detail);
  assert.equal(dispatched(3n), 3);
  assert.equal(dispatched(false), false);
  assert.equal(dispatched(null), null);
  assert.deepEqual(dispatched([1n]), [1]);
  assert.equal(dispatched("x".repeat(300)).length, 300, "over the 256 bytes of a server's event");
});

test("rx.Dispatch fails for an int a number cannot hold, and never sends it as a text", () => {
  assert.equal(dispatched(9007199254740991n), 9007199254740991);
  for (const n of [9007199254740992n, -9007199254740993n]) {
    assert.throws(() => dispatched({ N: [n] }), { message: `rx.Dispatch of app:x: the int ${n} is beyond 2^53-1, which a JavaScript number cannot hold; send it as a string` });
  }
});

test("a dispatched detail is limited to 64 KiB of UTF-8", () => {
  assert.equal(dispatchedBytes, 65536);
  assert.equal(appEventLimits.detailBytes, 256, "a server's event keeps its own limit");
  const over = { message: "rx.Dispatch of app:x: a detail over 65536 bytes" };
  assert.equal(dispatched("é".repeat(32768)).length, 32768);
  assert.throws(() => dispatched("é".repeat(32769)), over);
  const fits = "é".repeat(32764); // {"T":"..."} adds 8 bytes
  assert.equal(dispatched({ T: fits }).T, fits);
  assert.throws(() => dispatched({ T: `${fits}x` }), over);
});

// The translated forms of a page that pairs: a button's handler that
// dispatches a struct, and a window handler that keeps what it reads.
const table = {
  c: [
    [() => (e$) => { $.dispatch(e$, "app:state", { State: "paired", Peer: "Ana", LAN: true, Code: "1", N: 5n, P: 6n }); }, ""],
    [(s) => (e) => { s.set($.detailOf(e, { State: "none", Peer: "", LAN: false, Code: "", N: 0n, P: null }, "{State:t,Peer:t,LAN:b,Code:t,N:i,P:?i}")); }, "s"],
  ],
};

test("a dispatched struct comes back equal through DetailOf", async (t) => {
  const errors = captureErrors(t);
  const start0 = { State: "", Peer: "", LAN: false, Code: "", N: "0", P: null };
  const sender = h("button", { ...on("click", "c.0", []) });
  const reader = h("div", { "data-ts-c.1": `w app:state ${JSON.stringify([[0, "{State:t,Peer:t,LAN:b,Code:t,N:i,P:?i}", start0]])}` });
  const doc = makeDocument(sender, reader);
  const view = withWindow(doc);
  const { signals } = start(doc, table);
  // The fake DOM does not bubble: this carries the event to the window.
  sender.addEventListener("app:state", (e) => view.dispatchEvent(new CustomEvent(e.type, { detail: e.detail })));
  sender.dispatch("click");
  await settle();
  assert.deepEqual(errors, []);
  assert.deepEqual(signals.get("0").get(), { State: "paired", Peer: "Ana", LAN: true, Code: "1", N: 5n, P: 6n });
  view.dispatchEvent(new CustomEvent("app:state", { detail: { State: "paired" } }));
  await settle();
  assert.equal(signals.get("0").get().State, "none");
  assert.deepEqual(errors, []);
});
