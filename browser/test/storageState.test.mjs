// Storage signals (add-storage-signals): read at bind, written back, one
// signal per area and key, events of other tabs and the back-forward cache,
// storage that is blocked or full, and the shared rules.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { bound, comment, fakeFetch, h, makeDocument, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { runtimeUrl } from "../bind.js";
import { createRun } from "../reactive.js";
import { boot } from "../runtime.js";
import { scopedSignals } from "../shardRequest.js";
import { isStorageKey, storedBytes, storedOf } from "../storageState.js";

const table = {
  a: [
    [(s) => s.get().join(","), "s"], // a.0: a list as text
    [(s) => s.get(), "s"], // a.1: a scalar
    [(s) => s.get().includes("7"), "s"], // a.2: a class toggle
    [(s) => (s.get().includes("7") ? "red" : "blue"), "s"], // a.3: a style toggle
  ],
};

/**
 * fakeStorage is a storage area holding entries; log records its writes.
 */
const fakeStorage = (entries = {}) => {
  const items = new Map(Object.entries(entries));
  const log = [];
  return {
    items,
    log,
    getItem: (key) => items.get(key) ?? null,
    setItem: (key, value) => {
      log.push(["set", key, value]);
      items.set(key, String(value));
    },
    removeItem: (key) => {
      log.push(["remove", key]);
      items.delete(key);
    },
  };
};

const favs = (id, binding = ["l", "favs"], initial = []) => [[id, "[t]", initial, ...(binding ? [binding] : [])]];
// title is a paragraph whose title shows the list, as the server rendered it.
const title = (id, binding, initial = []) => h("p", { title: initial.join(","), ...bound("title", "a.0", favs(id, binding, initial)) });

/**
 * page binds a document of nodes in a window whose storage areas are local
 * and session (fakeStorage), or of window when given.
 */
const page = (t, nodes, { local = fakeStorage(), session = fakeStorage(), window = null, fetch } = {}) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
  if (window === null) {
    window = withWindow(doc, "https://site.test/");
    window.localStorage = local;
    window.sessionStorage = session;
  } else doc.defaultView = window;
  const owner = start(doc, table, { fetch });
  const stored = (id) => storedOf.get(owner.signals.get(JSON.stringify(id)));
  return { doc, window, owner, errors, stored, local, session };
};

const titles = (doc) => doc.querySelectorAll("p").map((p) => p.getAttribute("title"));

// Requirement "Storage format", scenario "Data written before templstack".
test("a plain JSON array written before is read as it is, and the first run writes it", (t) => {
  const s = page(t, [title(0)], { local: fakeStorage({ favs: '["a","b"]' }) });
  assert.deepEqual(titles(s.doc), ["a,b"]);
  assert.deepEqual(s.stored(0).get(), ["a", "b"]);
  assert.deepEqual(s.owner.signals.get("0").get(), [], "the declaration's own signal keeps the initial value");
  assert.deepEqual(s.local.log, [], "a read writes nothing");
  assert.deepEqual(s.errors, []);
});

// Scenario "Malformed text".
test("text that does not decode or is too long reads as initial, untouched until the next write", async (t) => {
  for (const text of ["{bad", '"a"', "[1]", `[${JSON.stringify("x".repeat(storedBytes))}]`]) {
    const local = fakeStorage({ favs: text });
    const s = page(t, [title(0)], { local });
    assert.deepEqual(titles(s.doc), [""], text.slice(0, 10));
    assert.equal(local.items.get("favs"), text);
    s.stored(0).set(["x"]);
    await settle();
    assert.equal(local.items.get("favs"), '["x"]');
    s.owner.dispose();
  }
});

// Requirement "Writes to storage", scenarios "Back to initial" and
// "Optimistic value".
test("a value equal to initial removes the key, an equal value writes nothing, a guess is never written", async (t) => {
  const s = page(t, [title(0)]);
  const stored = s.stored(0);
  stored.set(["7"]);
  await settle();
  stored.set(["7"]); // a new array, the same text
  await settle();
  assert.deepEqual(s.local.log, [["set", "favs", '["7"]']]);
  const run = createRun();
  stored.optimistic(["guess"], run);
  await settle();
  assert.deepEqual(titles(s.doc), ["guess"]);
  assert.equal(s.local.items.get("favs"), '["7"]');
  stored.set([]);
  await settle();
  assert.deepEqual(s.local.log.at(-1), ["remove", "favs"]);
  assert.equal(s.local.items.has("favs"), false);
});

test("text longer than the limit is not written and is reported once", async (t) => {
  const s = page(t, [title(0)]);
  for (const c of "ab") {
    s.stored(0).set([c.repeat(storedBytes)]);
    await settle();
  }
  assert.deepEqual(s.local.log, []);
  assert.equal(s.errors.length, 1);
  assert.match(String(s.errors[0][0]), /favs/);
  assert.equal(s.stored(0).get()[0].length, storedBytes, "the signal keeps it");
});

// Requirement "One signal per key", scenario "Hearts of one listing".
test("100 declarations of one key share one signal and update together", async (t) => {
  const ids = Array.from({ length: 100 }, (_, i) => i);
  const s = page(
    t,
    ids.map((id) => title(id)),
    { local: fakeStorage({ favs: '["7"]' }) },
  );
  const one = s.stored(0);
  assert.ok(ids.every((id) => s.stored(id) === one));
  assert.ok(titles(s.doc).every((text) => text === "7"));
  s.stored(42).set(["7", "8"]);
  await settle();
  assert.ok(titles(s.doc).every((text) => text === "7,8"));
  assert.deepEqual(s.local.log, [["set", "favs", '["7","8"]']]);
  // Another area is another signal.
  const other = page(t, [title(0, ["t", "favs"]), title(1, ["l", "favs"])]);
  assert.notEqual(other.stored(0), other.stored(1));
});

// Scenario "Disagreeing declarations", across renders.
test("a declaration with another type or initial value is reported once and works in memory", async (t) => {
  const s = page(t, [title(0, ["l", "favs"], []), title(1, ["l", "favs"], ["x"]), title(2, ["l", "favs"], ["x"])], { local: fakeStorage({ favs: '["7"]' }) });
  assert.deepEqual(titles(s.doc), ["7", "x", "x"]);
  assert.equal(s.errors.length, 1);
  assert.equal(s.stored(1), undefined);
  s.owner.signals.get("1").set(["y"]);
  await settle();
  assert.deepEqual(s.local.log, []);
});

test("an entry without a binding, and a malformed binding, resolve as the rules say", (t) => {
  const s = page(t, [title(0), title(0, null), title(1, ["l", "templstack:x"]), title(2, ["x", "k"]), title(3, ["l"])], { local: fakeStorage({ favs: '["7"]' }) });
  assert.deepEqual(titles(s.doc), ["7", "7", "", "", ""]);
  assert.equal(s.errors.length, 3);
});

// Requirement "Changes from other tabs and the back-forward cache".
test("a storage event of the area and key sets the signal without writing back", async (t) => {
  const s = page(t, [title(0), title(1, ["l", "other"]), title(2, ["t", "favs"])]);
  const event = (storageArea, key, newValue) => s.window.dispatchEvent({ type: "storage", storageArea, key, newValue });
  event(s.local, "favs", '["9"]');
  event(s.session, "other", '["9"]'); // another area
  event(s.local, "unrelated", '["9"]');
  await settle();
  assert.deepEqual(titles(s.doc), ["9", "", ""]);
  event(s.local, "favs", null);
  await settle();
  assert.deepEqual(titles(s.doc), ["", "", ""]);
  event(s.local, "favs", '["1"]');
  event(s.local, "other", '["2"]');
  event(s.session, "favs", '["3"]');
  await settle();
  assert.deepEqual(titles(s.doc), ["1", "2", "3"]);
  event(s.local, null, null); // the other tab cleared localStorage
  await settle();
  assert.deepEqual(titles(s.doc), ["", "", "3"]);
  assert.deepEqual([...s.local.log, ...s.session.log], [], "nothing written back");
  // A change after the event is written.
  s.stored(0).set(["4"]);
  await settle();
  assert.deepEqual(s.local.log, [["set", "favs", '["4"]']]);
});

test("pageshow from the back-forward cache reads every key again", async (t) => {
  const s = page(t, [title(0)]);
  s.local.items.set("favs", '["5"]');
  s.window.dispatchEvent({ type: "pageshow", persisted: false });
  await settle();
  assert.deepEqual(titles(s.doc), [""]);
  s.window.dispatchEvent({ type: "pageshow", persisted: true });
  await settle();
  assert.deepEqual(titles(s.doc), ["5"]);
  assert.deepEqual(s.local.log, []);
  s.owner.dispose();
  s.window.dispatchEvent({ type: "storage", storageArea: s.local, key: "favs", newValue: '["6"]' });
  assert.equal(s.window.listenerCount("storage"), 0, "released with the page");
});

// Requirement "Storage that is unavailable".
test("blocked storage keeps the values in memory for the window, reported once", async (t) => {
  const first = page(t, [title(0)]);
  Object.defineProperty(first.window, "localStorage", {
    get() {
      throw new DOMException("denied", "SecurityError");
    },
  });
  first.owner.dispose();
  const s = page(t, [title(0)], { window: first.window });
  s.stored(0).set(["7"]);
  await settle();
  assert.deepEqual(titles(s.doc), ["7"]);
  assert.equal(s.errors.length, 1);
  s.owner.dispose();
  // A navigation in place binds a new page in the same window.
  const next = page(t, [title(3)], { window: first.window });
  assert.deepEqual(titles(next.doc), ["7"]);
});

test("a refused write moves the key to memory, reported once", async (t) => {
  const local = fakeStorage();
  local.setItem = () => {
    throw new DOMException("full", "QuotaExceededError");
  };
  const s = page(t, [title(0)], { local });
  s.stored(0).set(["7"]);
  await settle();
  s.stored(0).set(["8"]);
  await settle();
  assert.equal(s.errors.length, 1);
  s.owner.dispose();
  const next = page(t, [title(0)], { window: s.window });
  assert.deepEqual(titles(next.doc), ["8"]);
  next.stored(0).set([]);
  await settle();
  next.owner.dispose();
  assert.deepEqual(titles(page(t, [title(0)], { window: s.window }).doc), [""]);
});

// A key kept in memory after a refused write is the other tab's again once
// it writes or clears: a navigation in place reads storage, not memory.
test("a storage event drops the key, or the cleared area, from memory", async (t) => {
  const local = fakeStorage();
  const setItem = local.setItem;
  local.setItem = () => {
    throw new DOMException("full", "QuotaExceededError");
  };
  const s = page(t, [title(0), title(1, ["l", "other"])], { local });
  s.stored(0).set(["7"]);
  s.stored(1).set(["8"]);
  await settle();
  local.setItem = setItem;
  local.items.set("favs", '["9"]');
  s.window.dispatchEvent({ type: "storage", storageArea: local, key: "favs", newValue: '["9"]' });
  s.owner.dispose();
  let next = page(t, [title(0), title(1, ["l", "other"])], { window: s.window });
  assert.deepEqual(titles(next.doc), ["9", "8"]);
  next.window.dispatchEvent({ type: "storage", storageArea: local, key: null, newValue: null });
  next.owner.dispose();
  next = page(t, [title(0), title(1, ["l", "other"])], { window: s.window });
  assert.deepEqual(titles(next.doc), ["9", ""], "storage holds favs still, other only in memory");
});

// Requirement "Read when the page is bound", scenario "No flash after bind".
test("text, attribute, class and style bindings and a bound field show the stored value on their first run", (t) => {
  const entry = favs(0);
  const s = page(
    t,
    [
      ...reactive("a.0", entry, ""),
      h("p", { class: "heart", "data-ts-a.2": `c active ${JSON.stringify(entry)}` }),
      h("p", { style: "color: blue", "data-ts-a.3": `y color ${JSON.stringify(entry)}` }),
      h("input", { value: "", "data-ts-model": JSON.stringify([[1, "t", "", ["t", "name"]]]) }),
      h("span", bound("title", "a.1", [[2, "b", false, ["l", "seen"]]])),
    ],
    { local: fakeStorage({ favs: '["7"]', seen: "true" }), session: fakeStorage({ name: '"Ana"' }) },
  );
  const body = s.doc.querySelectorAll("body")[0];
  assert.equal(body.childNodes[1].data, "7");
  assert.equal(s.doc.querySelectorAll("p")[0].getAttribute("class"), "heart active");
  assert.equal(s.doc.querySelectorAll("p")[1].style.getPropertyValue("color"), "red");
  assert.equal(s.doc.querySelectorAll("input")[0].value, "Ana");
  assert.equal(s.doc.querySelectorAll("span")[0].getAttribute("title"), "", "true writes the attribute, absent as rendered");
  assert.deepEqual(s.errors, []);
});

// Requirement "Storage signals as shard arguments".
test("a shard's scope leaves out storage declarations, and its answer queues no second request", async (t) => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<list>"]);
  const shard = [comment(`ts# list 1 ${JSON.stringify([[0, "t", ""]])}`), title("1:0"), h("b", bound("title", "a.1", [["1:1", "t", "kept"]])), comment("/ts#")];
  const s = page(t, shard, { local: fakeStorage({ favs: '["7"]' }), fetch });
  s.doc.fragments.set("<list>", () => [title("1:0"), h("b", bound("title", "a.1", [["1:1", "t", "kept"]]))]);
  assert.deepEqual(Object.keys(scopedSignals(s.owner.signals, "1")), ["1:1"]);
  s.owner.signals.get("0").set("go");
  for (let i = 0; i < 8; i++) await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(Object.keys(requests[0].body.signals), ["1:1"]);
  assert.deepEqual(titles(s.doc), ["7"], "the answer's binding writes the stored value");
  assert.deepEqual(s.errors, []);
});

test("a deferred shard's first request carries the stored value", async (t) => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<grid>"]);
  const nodes = [title(0), comment(`ts# grid 1 defer ${JSON.stringify(favs(0))}`), comment("/ts#")];
  const s = page(t, nodes, { local: fakeStorage({ favs: '["7","8"]' }), fetch });
  s.doc.fragments.set("<grid>", () => ["grid"]);
  for (let i = 0; i < 4; i++) await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "[t]", ["7", "8"]]]);
});

// A shard placed before declares the key first; the grid's request still
// names the page's own declaration, which the server rebuilds.
test("a shard argument is sent under its own identity, not the first declaration's", async (t) => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<grid>"]);
  const nodes = [comment("ts# list 2 []"), title("2:0"), comment("/ts#"), comment(`ts# grid 3 defer ${JSON.stringify(favs(0))}`), comment("/ts#")];
  const s = page(t, nodes, { local: fakeStorage({ favs: '["7"]' }), fetch });
  s.doc.fragments.set("<grid>", () => ["grid"]);
  for (let i = 0; i < 4; i++) await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "[t]", ["7"]]]);
});

// The shared tables (testdata/names.json, limits.json); the binding kinds are
// shared.test.mjs's.
test("the key rule and the limit are the shared tables'", () => {
  const read = (name) => JSON.parse(readFileSync(new URL(`../testdata/${name}`, import.meta.url), "utf8"));
  const names = read("names.json");
  assert.ok(names.storedKeys.length >= 10);
  for (const c of names.storedKeys) assert.equal(isStorageKey(c.value), c.valid, JSON.stringify(c.value));
  assert.equal(storedBytes, read("limits.json").storedBytes);
});

// Scenario "No flash after bind": the mark is set once the first page is
// bound, before navigation's module has loaded.
test("html carries data-templstack-stored after the first page is bound", async (t) => {
  captureErrors(t);
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })), h("body", {}, title(0)))));
  const window = withWindow(doc, "https://site.test/");
  window.localStorage = fakeStorage({ favs: '["7"]' });
  const navigation = Promise.withResolvers();
  const booted = boot(doc, async (name) => {
    if (name === "exprs.js") return { default: table };
    if (name === "navigate.js") return navigation.promise;
    throw new Error(`cannot load ${name}`);
  });
  for (let i = 0; i < 4; i++) await settle();
  assert.equal(doc.documentElement.getAttribute("data-templstack-stored"), "");
  assert.equal(doc.documentElement.getAttribute("data-templstack"), null, "before navigation loads");
  assert.deepEqual(titles(doc), ["7"]);
  // A navigation's swap copies the html element's attributes from the new
  // page, which has none of the runtime's marks: each page sets it again.
  let startPage = null;
  navigation.resolve({ install: (_, bind) => (startPage = bind) });
  await booted;
  doc.documentElement.removeAttribute("data-templstack-stored");
  startPage(doc.querySelectorAll("body")[0], testToken);
  assert.equal(doc.documentElement.getAttribute("data-templstack-stored"), "");
});
