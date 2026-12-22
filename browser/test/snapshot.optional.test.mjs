// Snapshots of optional values (?t, ?b, ?i, ?f): a nil optional is stored as
// [descriptor, null] and restored as null, a set one as its scalar; a record
// entry of another descriptor, or one that does not decode, is left out alone
// (applyRecord, snapshot.js); a plain kind never takes null.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { restoreSnapshot, storeSnapshot } from "../snapshot.js";

const storage = () => {
  const items = new Map();
  return { items, getItem: (key) => items.get(key) ?? null, setItem: (key, value) => items.set(key, String(value)), removeItem: (key) => items.delete(key) };
};

const href = "https://site.test/edit?id=3";
const recordKey = "templstack:snapshot:k1";

// page binds one snapshot signal per [type, initial(wire), key] of signals,
// signal "0" first, with items as its session storage.
const page = (t, signals, items = storage()) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const attributes = signals.map(([type, initial, key], i) => bound("title", `a.${i}`, [[i, type, initial, ["s", key]]]));
  const doc = makeDocument(h("html", {}, h("body", {}, ...attributes.map((a) => h("p", a)))));
  const window = withWindow(doc, href);
  Object.defineProperty(window, "sessionStorage", { get: () => items, configurable: true });
  const owner = start(doc, { a: signals.map(() => [(s) => s.get(), "s"]) });
  const signal = (i = 0) => owner.signals.get(String(i));
  return { doc, items, errors, signal, url: new URL(href) };
};

const store = (s) => storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
const restore = (s) => restoreSnapshot(s.doc, "k1", s.url, "b1", "v1");
const recorded = (s) => JSON.parse(s.items.getItem(recordKey)).values;

// seed writes a record of build b1, visitor v1, for the page's address.
const seed = (items, values) => {
  items.setItem(recordKey, JSON.stringify({ build: "b1", url: "/edit?id=3", visitor: "v1", values }));
  items.setItem("templstack:snapshots", JSON.stringify(["k1"]));
  items.setItem("templstack:snapshotVisitor", "v1");
};

// Each kind: its descriptor, a wire initial and value that are set, the
// signal's value for them, and the wire forms of a set value.
const kinds = [
  { type: "?t", wireInitial: "x", initial: "x", wireSet: "a", set: "a" },
  { type: "?b", wireInitial: false, initial: false, wireSet: true, set: true },
  { type: "?i", wireInitial: "7", initial: 7n, wireSet: "3", set: 3n },
  { type: "?f", wireInitial: "2.5", initial: 2.5, wireSet: "1.5", set: 1.5 },
];

for (const k of kinds) {
  // (a) null is stored, not dropped and not turned into a zero value; the
  // restore only replaces a signal still at its initial value.
  test(`${k.type}: null is stored and restored as null`, (t) => {
    const s = page(t, [[k.type, k.wireInitial, "v"]]);
    assert.equal(s.signal().get(), k.initial);
    s.signal().set(null);
    store(s);
    assert.deepEqual(recorded(s), { v: [k.type, null] });
    const next = page(t, [[k.type, k.wireInitial, "v"]], s.items);
    restore(next);
    assert.equal(next.signal().get(), null);
    assert.deepEqual(next.errors, []);
  });

  test(`${k.type}: a nil initial stays null across a restore of null`, (t) => {
    const s = page(t, [[k.type, null, "v"]]);
    assert.equal(s.signal().get(), null);
    store(s);
    assert.deepEqual(recorded(s), { v: [k.type, null] });
    const next = page(t, [[k.type, null, "v"]], s.items);
    restore(next);
    assert.equal(next.signal().get(), null);
  });

  // (b) a set value is stored in the scalar's wire form and restored equal.
  test(`${k.type}: a set value is stored and restored`, (t) => {
    const s = page(t, [[k.type, null, "v"]]);
    s.signal().set(k.set);
    store(s);
    assert.deepEqual(recorded(s), { v: [k.type, k.wireSet] });
    const next = page(t, [[k.type, null, "v"]], s.items);
    restore(next);
    assert.equal(next.signal().get(), k.set);
    assert.deepEqual(next.errors, []);
  });

  // (c) the entry's record is replaced by each store.
  test(`${k.type}: set then null, and null then set, across stores of one entry`, (t) => {
    const s = page(t, [[k.type, k.wireInitial, "v"]]);
    s.signal().set(k.set);
    store(s);
    const first = page(t, [[k.type, k.wireInitial, "v"]], s.items);
    restore(first);
    assert.equal(first.signal().get(), k.set, "set");
    s.signal().set(null);
    store(s);
    const second = page(t, [[k.type, k.wireInitial, "v"]], s.items);
    restore(second);
    assert.equal(second.signal().get(), null, "set, then null");
    s.signal().set(k.set);
    store(s);
    const third = page(t, [[k.type, k.wireInitial, "v"]], s.items);
    restore(third);
    assert.equal(third.signal().get(), k.set, "null, then set");
    assert.deepEqual(third.errors, []);
  });

  test(`${k.type}: a value moved off its initial is not overwritten, null or not`, (t) => {
    const s = page(t, [[k.type, k.wireInitial, "v"]]);
    s.signal().set(null);
    store(s);
    const next = page(t, [[k.type, k.wireInitial, "v"]], s.items);
    next.signal().set(k.set);
    restore(next);
    assert.equal(next.signal().get(), k.set);
  });
}

// (d) an entry of another descriptor, or one that does not decode as the
// declared one, is left out alone: no error, the page's other keys are
// restored (the rule of testdata/snapshots.json, "a value of another type is
// ignored alone"). The same for a plain kind.
const mismatches = [
  { type: "?t", wireInitial: "x", initial: "x", entries: [["t", "a"], ["?i", "3"], ["?b", true], ["?t", 5], ["?t", true], ["?t", ["a"]], ["i", "3"], ["?f", "1.5"]] },
  { type: "?b", wireInitial: false, initial: false, entries: [["b", true], ["?t", "true"], ["?b", "true"], ["?b", 1], ["?b", "yes"], ["?i", "1"], ["t", "x"]] },
  { type: "?i", wireInitial: "7", initial: 7n, entries: [["i", "3"], ["?t", "3"], ["?f", "3"], ["?i", "1.5"], ["?i", 3], ["?i", "03"], ["?i", "abc"], ["?i", true], ["?b", false]] },
  { type: "?f", wireInitial: "2.5", initial: 2.5, entries: [["f", "1.5"], ["?i", "1"], ["?t", "1.5"], ["?f", 1.5], ["?f", "abc"], ["?f", true], ["?b", true]] },
  { type: "t", wireInitial: "x", initial: "x", entries: [["?t", "a"], ["?t", null], ["i", "3"], ["t", 5], ["t", true]] },
  { type: "i", wireInitial: "7", initial: 7n, entries: [["?i", "3"], ["?i", null], ["t", "3"], ["i", "1.5"], ["i", 3]] },
  { type: "b", wireInitial: false, initial: false, entries: [["?b", true], ["?b", null], ["t", "true"], ["b", "true"], ["b", 1]] },
  { type: "f", wireInitial: "2.5", initial: 2.5, entries: [["?f", "1.5"], ["?f", null], ["t", "1.5"], ["f", 1.5], ["f", "abc"]] },
];

for (const m of mismatches) {
  test(`${m.type}: a record entry of another descriptor or form is left out alone`, (t) => {
    for (const entry of m.entries) {
      const s = page(t, [[m.type, m.wireInitial, "v"], ["t", "", "w"]]);
      seed(s.items, { v: entry, w: ["t", "kept"] });
      restore(s);
      const why = JSON.stringify(entry);
      assert.equal(s.signal(0).get(), m.initial, `not restored: ${why}`);
      assert.equal(s.signal(1).get(), "kept", `the other key is: ${why}`);
      assert.deepEqual(s.errors, [], why);
    }
  });
}

// (e) a plain kind takes no null, however the entry is written.
for (const [type, wireInitial, initial] of [["t", "x", "x"], ["b", false, false], ["i", "7", 7n], ["f", "2.5", 2.5]]) {
  test(`${type}: a plain declaration is not restored from null`, (t) => {
    const s = page(t, [[type, wireInitial, "v"]]);
    seed(s.items, { v: [type, null] });
    restore(s);
    assert.equal(s.signal().get(), initial);
    assert.deepEqual(s.errors, []);
  });
}

// A page that once declared the plain kind and now the optional (or the
// reverse): the stored descriptor decides, nothing is converted.
test("a record of the plain kind is not read by the optional declaration, nor the reverse", (t) => {
  const plain = page(t, [["t", "x", "v"]]);
  plain.signal().set("typed");
  store(plain);
  const optional = page(t, [["?t", "x", "v"]], plain.items);
  restore(optional);
  assert.equal(optional.signal().get(), "x", "t record, ?t page");
  optional.signal().set(null);
  store(optional);
  const back = page(t, [["t", "x", "v"]], plain.items);
  restore(back);
  assert.equal(back.signal().get(), "x", "?t record, t page");
  assert.deepEqual([plain.errors, optional.errors, back.errors], [[], [], []]);
});
