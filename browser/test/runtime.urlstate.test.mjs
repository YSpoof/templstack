// URL state in the page (add-url-state): the binding member of signal
// entries, checked strictly, registered per page and released with it;
// writes back to the address, with a fake clock.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { bound, comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { captureErrors, start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";
import { applyUrl, dropWrites, flushWrites, pauseWrites, queryWriteDelay, queryWriteGap, resumeWrites, setAddressWriter, stateKeys, stateSignals } from "../urlState.js";

// urlKeys returns the keys of the URL state of the page on screen.
const urlKeys = (doc) => [...stateSignals(doc, "q").keys()];

const table = { a: [[(s) => s.get(), "s"]] };
const read = (n) => ({ a: Array.from({ length: n }, () => table.a[0]) });

// page builds a document at href whose elements carry the given attributes
// and binds it. It records console errors and the writes of the address.
const page = (t, href, attributes, options = {}) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const doc = makeDocument(h("html", {}, h("body", {}, ...attributes.map((a) => h("p", a)))));
  const window = withWindow(doc, href);
  window.history = { state: null, replaceState: (state, _, url) => (window.location = new URL(url)) };
  const owner = start(doc, read(attributes.length), options);
  return { doc, window, owner, errors };
};
const q = (id, type, value, binding) => bound("title", `a.${id}`, [[id, type, value, ...(binding ? [binding] : [])]]);

// Scenarios "Shard content" and a page's release.
test("a bound signal is registered per page and released with it; an entry without a binding reuses it", (t) => {
  const s = page(t, "https://site.test/search?q=go", [q(0, "t", "go", ["q", "q", ""]), q(0, "t", "ignored")]);
  assert.deepEqual(urlKeys(s.doc), ["q"]);
  assert.deepEqual(s.errors, []);
  s.owner.dispose();
  assert.deepEqual(urlKeys(s.doc), []);
});

test("bindings are checked strictly: one signal per key, one binding per signal", (t) => {
  const s = page(t, "https://site.test/", [
    q(0, "t", "", ["q", "q", ""]),
    q(1, "t", "", ["q", "q", ""]), // the same key, another signal
    q(0, "t", "", ["q", "other", ""]), // another binding of a bound signal
    q(2, "t", "", ["q", "_form", ""]), // the key rule
    q(3, "t", "", ["q", "n", 5]), // an initial value not of the type
    q(4, "t", "", ["x", "k", ""]), // an unknown kind
    q(5, "i", "1", ["q", "page", "1", "extra"]),
  ]);
  assert.deepEqual(urlKeys(s.doc), ["q"]);
  assert.equal(s.errors.length, 6, s.errors.map((e) => String(e[1])).join("\n"));
});

// Scenario "Forged binding".
test("a marker without the page's token binds nothing", (t) => {
  const doc = makeDocument(h("html", {}, h("body", {}, h("p", { "data-ts-a.0": `FORGED b title ${JSON.stringify([[0, "t", "", ["q", "q", ""]]])}` }))));
  withWindow(doc, "https://site.test/");
  startRuntime(doc, table, { token: "T" });
  assert.deepEqual(urlKeys(doc), []);
});

// Scenarios "Typing" and "Back to the initial value".
test("a change is written 300 ms after the last one, replacing the entry; the initial value removes the key", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/search?sort=new", [q(0, "t", "", ["q", "q", ""]), q(1, "i", "1", ["q", "page", "1"])]);
  const written = [];
  setAddressWriter(s.doc, (url) => {
    written.push(url.href);
    s.window.location = url;
  });
  const [text, pageNumber] = [s.owner.signals.get("0"), s.owner.signals.get("1")];
  text.set("g");
  await settle();
  t.mock.timers.tick(200);
  text.set("go lang");
  await settle();
  t.mock.timers.tick(queryWriteDelay - 1);
  assert.deepEqual(written, []);
  t.mock.timers.tick(1);
  assert.deepEqual(written, ["https://site.test/search?sort=new&q=go+lang"]);
  pageNumber.set(2n);
  text.set("");
  await settle();
  t.mock.timers.tick(queryWriteGap); // a second after the last write
  assert.deepEqual(written.at(-1), "https://site.test/search?sort=new&page=2");
  pageNumber.set(1n);
  await settle();
  t.mock.timers.tick(queryWriteGap);
  assert.equal(written.at(-1), "https://site.test/search?sort=new");
  t.mock.timers.tick(1000);
  assert.equal(written.length, 3, "nothing written when nothing changed");
});

// Scenario "Link right after typing", and the drop on a traversal.
test("a waiting write is made at once by flushWrites, forgotten by dropWrites", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = page(t, "https://site.test/search", [q(0, "t", "", ["q", "q", ""])]);
  s.owner.signals.get("0").set("a");
  await settle();
  flushWrites(s.doc);
  assert.equal(s.window.location.href, "https://site.test/search?q=a");
  s.owner.signals.get("0").set("b");
  await settle();
  dropWrites(s.doc);
  t.mock.timers.tick(1000);
  assert.equal(s.window.location.href, "https://site.test/search?q=a");
});

test("a value longer than the limit is not written and is reported once", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = page(t, "https://site.test/search?q=old", [q(0, "t", "old", ["q", "q", ""])]);
  for (const value of ["a".repeat(1025), "b".repeat(1025)]) {
    s.owner.signals.get("0").set(value);
    await settle();
    t.mock.timers.tick(queryWriteDelay);
  }
  assert.equal(s.window.location.href, "https://site.test/search?q=old");
  assert.equal(s.errors.length, 1);
  assert.equal(s.owner.signals.get("0").get(), "b".repeat(1025), "the signal keeps it");
});

test("applyUrl sets the signals from a URL, the initial value where it holds none", (t) => {
  const s = page(t, "https://site.test/search?q=a&page=3", [q(0, "t", "a", ["q", "q", ""]), q(1, "i", "3", ["q", "page", "1"])]);
  applyUrl(s.doc, new URL("https://site.test/search?page=x"));
  assert.deepEqual([s.owner.signals.get("0").get(), s.owner.signals.get("1").get()], ["", 1n]);
});

// Scenario "Shard content": a shard rendered again writes its argument's
// entry without the binding.
test("a shard's new content reuses the bound signal", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] }); // no write
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<p>"]);
  const doc = makeDocument(h("html", {}, h("body", {}, h("p", q(0, "t", "", ["q", "q", ""])), comment(`ts# results 1 ${JSON.stringify([[0, "t", ""]])}`), comment("/ts#"))));
  withWindow(doc, "https://site.test/");
  doc.fragments.set("<p>", () => h("p", q(0, "t", "")));
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("x");
  for (let i = 0; i < 5; i++) await settle();
  assert.equal(requests.length, 1, "rendered again");
  assert.deepEqual(urlKeys(doc), ["q"]);
});

// With optimistic writes (add-optimistic) the URL gets the real value: a
// guess never travels in a link, and a guess taken back changes nothing.
test("a guess is never written to the URL; the real value is", async (t) => {
  const { createRun, endRun } = await import("../reactive.js");
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = page(t, "https://site.test/search", [q(0, "t", "", ["q", "q", ""])]);
  const signal = s.owner.signals.get("0");
  const run = createRun();
  signal.optimistic("guess", run);
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(s.window.location.href, "https://site.test/search", "the guess is not written");
  endRun(run);
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(s.window.location.href, "https://site.test/search", "taken back: nothing written");
  const second = createRun();
  signal.optimistic("guess", second);
  signal.set("real");
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(s.window.location.href, "https://site.test/search?q=real", "the real value under a guess");
  endRun(second);
});

// A shard answer carries the argument's entry with the server's value: the
// URL-state signal is the page's, so it keeps its value and the address
// stays.
test("a shard answer does not change a URL-state signal", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "<p>"]);
  const doc = makeDocument(h("html", {}, h("body", {}, h("p", q(0, "t", "a", ["q", "q", ""])), comment(`ts# results 1 ${JSON.stringify([[0, "t", "a"]])}`), comment("/ts#"))));
  const window = withWindow(doc, "https://site.test/?q=a");
  window.history = { state: null, replaceState: (state, _, url) => (window.location = new URL(url)) };
  doc.fragments.set("<p>", () => h("p", q(0, "t", "from the server")));
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set("b");
  for (let i = 0; i < 5; i++) await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(requests.length, 1, "rendered again");
  assert.deepEqual([owner.signals.get("0").get(), window.location.href], ["b", "https://site.test/?q=b"]);
});

// Review finding 7: a browser that refuses a write (its limit on
// replaceState) is reported once and stops nothing; writes are at least a
// second apart, so a value that changes every 400 ms stays far below
// Safari's 100 writes in 30 s.
test("a refused write is reported once; writes are spaced a second apart", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/search", [q(0, "t", "", ["q", "q", ""])]);
  const written = [];
  setAddressWriter(s.doc, (url) => {
    written.push(url.href);
    s.window.location = url;
  });
  const signal = s.owner.signals.get("0");
  for (let i = 1; i <= 10; i++) {
    signal.set(`v${i}`);
    await settle();
    t.mock.timers.tick(400);
  }
  t.mock.timers.tick(2000);
  assert.ok(written.length <= 5, `${written.length} writes in 6 s`);
  assert.equal(written.at(-1), "https://site.test/search?q=v10", "the last value is written");
  setAddressWriter(s.doc, () => {
    throw new DOMException("too many calls", "SecurityError");
  });
  for (const value of ["x", "y"]) {
    signal.set(value);
    await settle();
    t.mock.timers.tick(2000);
  }
  assert.equal(s.errors.length, 1, "reported once");
});

// A marker before the page's first element (an effect written before
// <!DOCTYPE html>) binds its URL state like any other.
test("a URL-state signal first read by a marker before the first element is bound", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const errors = captureErrors(t);
  const effects = { e: [[(s) => s.get(), "s"], [() => () => {}, ""]] };
  const effect = comment(`ts! e.0 e.1 ${JSON.stringify([[[0, "t", "a", ["q", "load", "a"]]], []])}`);
  const doc = makeDocument(effect, h("html", {}, h("body", {}, h("p", {}, "text"))));
  const window = withWindow(doc, "https://site.test/?load=b");
  const written = [];
  setAddressWriter(doc, (url) => {
    written.push(url.href);
    window.location = url;
  });
  const owner = start(doc, effects);
  assert.deepEqual(urlKeys(doc), ["load"]);
  owner.signals.get("0").set("c");
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.deepEqual(written, ["https://site.test/?load=c"]);
  assert.deepEqual(errors, []);
});

// Presence flags (add-query-flag): Query's binding with the member "flag".
const flag = (id, value, key = "add") => q(id, "b", value, ["q", key, false, "flag"]);

test("a flag binds in Query's key space, checked strictly", (t) => {
  const s = page(t, "https://site.test/", [
    flag(0, false),
    q(1, "t", "", ["q", "add", ""]), // a Query on the flag's key
    flag(2, false, "q"),
    q(3, "t", "", ["q", "q", ""]), // a flag's key taken by a Query
    q(4, "t", "", ["q", "t", "", "flag"]), // a flag of another type
    q(5, "b", false, ["q", "on", true, "flag"]), // a flag true at first
    q(6, "b", false, ["q", "x", false, "flags"]),
    q(7, "b", false, ["q", "y", false, "flag", 1]),
  ]);
  assert.deepEqual(urlKeys(s.doc), ["add", "q"]);
  assert.equal(s.errors.length, 6, s.errors.map((e) => String(e[1])).join("\n"));
});

// Scenarios "Open", "Close" and "A value is kept".
test("a flag writes key= when set true and removes the key when set false; a pair that reads true stays", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/?sort=new", [flag(0, false), q(1, "t", "", ["q", "q", ""])]);
  const written = [];
  setAddressWriter(s.doc, (url) => {
    written.push(url.href);
    s.window.location = url;
  });
  const [add, text] = [s.owner.signals.get("0"), s.owner.signals.get("1")];
  add.set(true);
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.deepEqual(written, ["https://site.test/?sort=new&add="]);
  add.set(false);
  await settle();
  t.mock.timers.tick(queryWriteGap);
  assert.equal(written.at(-1), "https://site.test/?sort=new");
  s.window.location = new URL("https://site.test/?add=1");
  applyUrl(s.doc, s.window.location);
  assert.equal(add.get(), true);
  text.set("go");
  await settle();
  t.mock.timers.tick(queryWriteGap);
  assert.equal(written.at(-1), "https://site.test/?add=1&q=go", "add=1 stays");
  assert.deepEqual(s.errors, []);
});

test("applyUrl sets a flag by the presence of its key", (t) => {
  const s = page(t, "https://site.test/?add=", [flag(0, true)]);
  const add = s.owner.signals.get("0");
  for (const [search, want] of [["", false], ["?add", true], ["?add=false", true], ["?add&add", false], ["?b=1", false]]) {
    applyUrl(s.doc, new URL(`https://site.test/${search}`));
    assert.equal(add.get(), want, search);
  }
});

// Render keys: Query's binding, a flag's too, with the member "render"
// last; only the keys without it change in a navigation without a render.
test("a render key binds in Query's key space, checked strictly, and is no state key", (t) => {
  const s = page(t, "https://site.test/", [
    q(0, "i", "1", ["q", "page", "1", "render"]),
    flag(1, false),
    q(2, "b", false, ["q", "open", false, "flag", "render"]),
    q(3, "t", "", ["q", "a", "", "render", "flag"]), // the words out of order
    q(4, "t", "", ["q", "b", "", "render", "render"]),
    q(5, "t", "", ["s", "c", "render"]), // a snapshot is no URL state
  ]);
  assert.deepEqual([urlKeys(s.doc), stateKeys(s.doc)], [["page", "add", "open"], ["add"]]);
  assert.equal(s.errors.length, 3, s.errors.map((e) => String(e[1])).join("\n"));
});

// dropWrites forgets a change held back while writes were paused too: back
// or forward changed the entry it was for, so resuming writes nothing.
test("dropWrites forgets a change held back while writes are paused", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/?q=a", [q(0, "t", "a", ["q", "q", ""])]);
  pauseWrites(s.doc);
  s.owner.signals.get("0").set("b");
  await settle();
  dropWrites(s.doc);
  resumeWrites(s.doc);
  t.mock.timers.tick(queryWriteGap + queryWriteDelay);
  assert.equal(s.window.location.href, "https://site.test/?q=a");
});
