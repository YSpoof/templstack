// Snapshots (add-snapshots): the record rule of testdata/snapshots.json,
// the bindings of kind s, storing and restoring with a fake storage, the
// limits, a full storage and the memory fallback.
import { test } from "node:test";
import assert from "node:assert/strict";
import { leaveByPress } from "./fakePress.mjs";
import { readFileSync } from "node:fs";
import { bound, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { captureErrors, start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";
import { adoptVisitor, applyRecord, dropSnapshot, restoreSnapshot, snapshotBytes, snapshotEntries, storeSnapshot } from "../snapshot.js";
import { stateSignals } from "../urlState.js";
import { encodeValue, parseValueType } from "../wireValues.js";
import { createRun, endRun } from "../reactive.js";

const table = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));

test("records are decoded by the shared table", () => {
  const { cases, ...rest } = table("snapshots.json");
  assert.deepEqual(Object.keys(rest), []);
  for (const c of cases) {
    assert.deepEqual(Object.keys(c).sort(), ["applied", "build", "declared", "record", "url", "visitor", "why"]);
    const got = applyRecord(c.record, c.declared, c.build, new URL(c.url), c.visitor);
    const encoded = Object.fromEntries(Object.entries(got).map(([key, v]) => [key, encodeValue(parseValueType(c.declared[key]), v)]));
    assert.deepEqual(encoded, c.applied, c.why);
  }
  const limits = table("limits.json");
  assert.deepEqual([snapshotBytes, snapshotEntries], [limits.snapshotBytes, limits.snapshotEntries]);
});

// fakeStorage is a session storage; full(n) makes it refuse to hold more
// than n characters in all.
const fakeStorage = () => {
  const items = new Map();
  let room = Infinity;
  const used = () => [...items.values()].reduce((n, v) => n + v.length, 0);
  return {
    items,
    full: (n) => (room = n),
    getItem: (key) => items.get(key) ?? null,
    setItem(key, value) {
      const before = items.get(key);
      items.set(key, String(value));
      if (used() > room) {
        if (before === undefined) items.delete(key);
        else items.set(key, before);
        throw new DOMException("full", "QuotaExceededError");
      }
    },
    removeItem: (key) => items.delete(key),
  };
};

const snap = (id, type, value, key) => bound("title", `a.${id}`, [[id, type, value, ["s", key]]]);

// page builds a document at href with the given marker attributes, bound,
// with storage as its session storage (a function: a getter that throws).
const page = (t, attributes, storage = fakeStorage()) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("html", {}, h("body", {}, ...attributes.map((a) => h("p", a)))));
  const window = withWindow(doc, "https://site.test/edit?id=3");
  Object.defineProperty(window, "sessionStorage", { get: typeof storage === "function" ? storage : () => storage, configurable: true });
  const owner = start(doc, { a: attributes.map(() => [(s) => s.get(), "s"]) });
  return { doc, owner, storage, errors, url: new URL("https://site.test/edit?id=3#top") };
};

// Scenario "Forged binding", and one signal per key.
test("snapshot bindings are checked strictly", (t) => {
  const s = page(t, [snap(0, "t", "", "draft"), snap(1, "t", "", "draft")]);
  assert.deepEqual([...stateSignals(s.doc, "s").keys()], ["draft"]);
  assert.equal(s.errors.length, 1, "a second signal for the key");
  const forged = makeDocument(h("html", {}, h("body", {}, h("p", { "data-ts-a.0": `FORGED b title ${JSON.stringify([[0, "t", "", ["s", "draft"]]])}` }))));
  withWindow(forged, "https://site.test/");
  startRuntime(forged, { a: [[(x) => x.get(), "s"]] }, { token: "T" });
  assert.equal(stateSignals(forged, "s").size, 0);
});

// Scenarios "Link after typing" and "Back to the draft", with a struct.
test("values are stored for an entry and restored from it", (t) => {
  const post = { Title: "a", Tags: ["x"] };
  const s = page(t, [snap(0, "t", "", "draft"), bound("title", "a.1", [[1, "{Title:t,Tags:[t]}", post, ["s", "post"]]])]);
  s.owner.signals.get("0").set("half a comment");
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  const record = JSON.parse(s.storage.getItem("templstack:snapshot:k1"));
  assert.deepEqual(record, { build: "b1", url: "/edit?id=3", visitor: "v1", values: { draft: ["t", "half a comment"], post: ["{Title:t,Tags:[t]}", post] } });
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "v1");
  assert.equal(s.owner.signals.get("0").get(), "half a comment");
  restoreSnapshot(s.doc, "k1", s.url, "b2", "v1");
  dropSnapshot(s.doc, "k1");
  assert.equal(s.storage.getItem("templstack:snapshot:k1"), null);
  assert.equal(s.storage.getItem("templstack:snapshots"), "[]");
});

// Scenario "Guess while leaving".
test("a snapshot stores the real value, never a guess", (t) => {
  const s = page(t, [snap(0, "t", "real", "draft")]);
  const run = createRun();
  s.owner.signals.get("0").optimistic("guess", run);
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  endRun(run);
  assert.deepEqual(JSON.parse(s.storage.getItem("templstack:snapshot:k1")).values.draft, ["t", "real"]);
});

test("a page without snapshot signals removes the entry's record", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  const bare = page(t, [bound("title", "a.0", [[0, "t", ""]])], s.storage);
  storeSnapshot(bare.doc, "k1", bare.url, "b1", "v1");
  assert.equal(s.storage.getItem("templstack:snapshot:k1"), null);
});

// Scenario "Many entries".
test("at most 50 records, the oldest dropped first", (t) => {
  const s = page(t, [snap(0, "t", "x", "draft")]);
  for (let i = 0; i < 60; i++) storeSnapshot(s.doc, `k${i}`, s.url, "b1", "v1");
  const index = JSON.parse(s.storage.getItem("templstack:snapshots"));
  assert.deepEqual([index.length, index[0], index.at(-1)], [50, "k10", "k59"]);
  assert.equal(s.storage.getItem("templstack:snapshot:k9"), null);
  assert.equal(s.storage.items.size, 52, "the records, the index and the visitor");
});

test("a record over the limit is not stored and is reported once", async (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  s.owner.signals.get("0").set("a".repeat(snapshotBytes));
  for (const key of ["k1", "k2"]) storeSnapshot(s.doc, key, s.url, "b1", "v1");
  assert.equal(s.storage.getItem("templstack:snapshot:k1"), null);
  assert.equal(s.errors.filter((e) => String(e[0]).includes("longer than")).length, 1);
});

test("a full storage drops the oldest records and tries again", (t) => {
  const s = page(t, [snap(0, "t", "x".repeat(100), "draft")]);
  for (let i = 0; i < 5; i++) storeSnapshot(s.doc, `k${i}`, s.url, "b1", "v1");
  s.storage.full(500);
  storeSnapshot(s.doc, "k5", s.url, "b1", "v1");
  assert.notEqual(s.storage.getItem("templstack:snapshot:k5"), null);
  assert.equal(s.storage.getItem("templstack:snapshot:k0"), null);
});

// Scenario "Storage blocked".
test("without session storage the records are kept in memory", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")], () => {
    throw new DOMException("blocked", "SecurityError");
  });
  s.owner.signals.get("0").set("kept");
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "v1");
  assert.equal(s.owner.signals.get("0").get(), "kept");
});

// Finding 1 of the review: another visitor's records are never restored,
// and a page of another visitor drops them all.
test("records are kept for one visitor", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  s.owner.signals.get("0").set("A's draft");
  for (const key of ["k1", "k2"]) storeSnapshot(s.doc, key, s.url, "b1", "va");
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "vb");
  assert.equal(s.owner.signals.get("0").get(), "", "not restored for another visitor");
  assert.deepEqual([...s.storage.items.keys()], [], "and dropped, not kept for later");
  storeSnapshot(s.doc, "k1", s.url, "b1", "vb");
  adoptVisitor(s.doc, "vb");
  assert.notEqual(s.storage.getItem("templstack:snapshot:k1"), null, "the same visitor keeps them");
  adoptVisitor(s.doc, "");
  assert.deepEqual([...s.storage.items.keys()], [], "a page without a session drops them");
  storeSnapshot(s.doc, "k1", s.url, "b1", null);
  assert.equal(s.storage.getItem("templstack:snapshot:k1"), null, "a page whose tag is unknown stores nothing");
  s.storage.items.clear();
  adoptVisitor(s.doc, "vc");
  assert.deepEqual([...s.storage.items.keys()], [], "without records nothing is written");
});

// Finding 3 of the review: a field bound with Lazy or Debounce whose write
// still waits (the visitor typed and pressed Back at once) is written before
// the store, as a handler makes it first.
test("the waiting write of the focused field, or of one a press left, is made before the store", (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  for (const [options, pressed] of [["lazy", false], ["debounce:300", false], ["lazy", true], ["debounce:300", true]]) {
    const field = h("textarea", { "data-ts-model": `${JSON.stringify([[0, "t", "", ["s", "draft"]]])} ${options}` });
    const doc = makeDocument(h("html", {}, h("body", {}, h("p", snap(0, "t", "", "draft")), field)));
    const window = withWindow(doc, "https://site.test/edit?id=3");
    const storage = fakeStorage();
    Object.defineProperty(window, "sessionStorage", { get: () => storage, configurable: true });
    start(doc, { a: [[(s) => s.get(), "s"]] });
    field.focus();
    if (pressed) leaveByPress(doc, field, "typed", doc.querySelector("p"));
    else field.typeInto("typed", 5);
    storeSnapshot(doc, "k1", new URL("https://site.test/edit?id=3"), "b1", "v1");
    assert.deepEqual(JSON.parse(storage.getItem("templstack:snapshot:k1")).values.draft, ["t", "typed"], `${options}, pressed ${pressed}`);
  }
});

// Finding 4 of the review: an application without snapshots never writes
// to the storage, and a storage that refuses writes neither throws out of
// the store nor loses the values: they go to memory, reported once.
test("a page without snapshot signals writes nothing", (t) => {
  const s = page(t, [bound("title", "a.0", [[0, "t", ""]])]);
  const writes = [];
  const setItem = s.storage.setItem;
  s.storage.setItem = (...args) => writes.push(args) && setItem(...args);
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  dropSnapshot(s.doc, "k1");
  assert.deepEqual(writes, []);
});

test("a storage that refuses writes keeps the values in memory", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  s.storage.setItem = () => {
    throw new DOMException("full", "QuotaExceededError");
  };
  s.owner.signals.get("0").set("kept");
  for (const key of ["k1", "k2"]) storeSnapshot(s.doc, key, s.url, "b1", "v1");
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "v1");
  assert.equal(s.owner.signals.get("0").get(), "kept");
  assert.equal(s.errors.filter((e) => String(e[0]).includes("in memory")).length, 1);
});

// A record is dropped through the index alone (adopt): one the storage took
// while it refused the index that names it would stay for the next visitor
// of the tab. The index is written first.
test("a storage that refuses the index holds no record the index does not name", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  const setItem = s.storage.setItem;
  s.storage.setItem = (key, value) => {
    if (key === "templstack:snapshots") throw new DOMException("full", "QuotaExceededError");
    setItem(key, value);
  };
  s.owner.signals.get("0").set("of the first visitor");
  storeSnapshot(s.doc, "k1", s.url, "b1", "va");
  assert.deepEqual([...s.storage.items.keys()].filter((key) => key.startsWith("templstack:snapshot:")), []);
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "va");
  assert.equal(s.owner.signals.get("0").get(), "of the first visitor", "the values went to memory");
});

// A storage left for memory holds nothing of the entry: its older record
// would stay while the window adopts in memory alone, for the next visitor
// of the tab too, and a document load would restore it over newer values.
test("a storage that refuses an entry's new record does not keep its old one", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  s.owner.signals.get("0").set("old");
  storeSnapshot(s.doc, "k1", s.url, "b1", "va");
  assert.notEqual(s.storage.getItem("templstack:snapshot:k1"), null);
  s.storage.full(0);
  s.owner.signals.get("0").set("new");
  storeSnapshot(s.doc, "k1", s.url, "b1", "va");
  assert.equal(s.storage.getItem("templstack:snapshot:k1"), null);
  s.owner.signals.get("0").set("");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "va");
  assert.equal(s.owner.signals.get("0").get(), "new", "the values went to memory");
});

// Finding 7 of the review: after a document load the restore waits for the
// page list; a value the visitor changed meanwhile is kept, the others are
// restored.
test("a value changed since the page was bound is not overwritten", (t) => {
  const s = page(t, [snap(0, "t", "", "draft"), snap(1, "t", "", "title")]);
  s.owner.signals.get("0").set("stored draft");
  s.owner.signals.get("1").set("stored title");
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  const next = page(t, [snap(0, "t", "", "draft"), snap(1, "t", "", "title")], s.storage);
  next.owner.signals.get("0").set("typed meanwhile");
  restoreSnapshot(next.doc, "k1", next.url, "b1", "v1");
  assert.deepEqual([next.owner.signals.get("0").get(), next.owner.signals.get("1").get()], ["typed meanwhile", "stored title"]);
});

// Missing tests of the review: a record whose key the page no longer
// declares restores the others; a restore is an ordinary change, so
// bindings update and a shard that takes two snapshot signals is rendered
// again in one request.
test("a key the page no longer declares is left out", (t) => {
  const s = page(t, [snap(0, "t", "", "draft"), snap(1, "t", "", "title")]);
  s.owner.signals.get("0").set("old draft");
  s.owner.signals.get("1").set("old title");
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  const next = page(t, [snap(0, "t", "", "title")], s.storage);
  restoreSnapshot(next.doc, "k1", next.url, "b1", "v1");
  assert.deepEqual([next.owner.signals.get("0").get(), next.errors], ["old title", []]);
});

test("a restore updates bindings and renders a shard of two snapshot signals once", async (t) => {
  const { comment, fakeFetch } = await import("./fakeDom.mjs");
  const { setImmediate } = await import("node:timers/promises");
  const { fetch, requests } = fakeFetch(() => [200, "text/html; charset=utf-8", "<li>x</li>"]);
  const first = h("p", snap(0, "t", "", "a"));
  const doc = makeDocument(
    h("html", {}, h("body", {}, first, h("p", snap(1, "t", "", "b")), comment(`ts# pair 1 ${JSON.stringify([[0, "t", ""], [1, "t", ""]])}`), h("li", {}, "none"), comment("/ts#"))),
  );
  doc.fragments.set("<li>x</li>", () => [h("li", {}, "x")]);
  const window = withWindow(doc, "https://site.test/edit?id=3");
  const storage = fakeStorage();
  Object.defineProperty(window, "sessionStorage", { get: () => storage, configurable: true });
  storage.setItem("templstack:snapshot:k1", JSON.stringify({ build: "b1", url: "/edit?id=3", visitor: "v1", values: { a: ["t", "A"], b: ["t", "B"] } }));
  storage.setItem("templstack:snapshots", JSON.stringify(["k1"]));
  storage.setItem("templstack:snapshotVisitor", "v1");
  start(doc, { a: [[(s) => s.get(), "s"], [(s) => s.get(), "s"]] }, { fetch });
  restoreSnapshot(doc, "k1", new URL("https://site.test/edit?id=3"), "b1", "v1");
  for (let i = 0; i < 5; i++) await setImmediate();
  assert.equal(first.getAttribute("title"), "A");
  assert.deepEqual(requests.map((r) => r.body.args), [[[0, "t", "A"], [1, "t", "B"]]]);
});

// Finding 1 of the audit: on a page a shared cache may keep (tag "?") the
// runtime stores and restores nothing and keeps the records.
test("a page of the unknown visitor keeps the records and touches none", (t) => {
  const s = page(t, [snap(0, "t", "", "draft")]);
  s.owner.signals.get("0").set("mine");
  storeSnapshot(s.doc, "k1", s.url, "b1", "v1");
  const before = new Map(s.storage.items);
  adoptVisitor(s.doc, "?");
  s.owner.signals.get("0").set("other");
  storeSnapshot(s.doc, "k1", s.url, "b1", "?");
  storeSnapshot(s.doc, "k2", s.url, "b1", "?");
  restoreSnapshot(s.doc, "k1", s.url, "b1", "?");
  assert.deepEqual([s.storage.items, s.owner.signals.get("0").get()], [before, "other"]);
});
