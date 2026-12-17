// recover.js (runtime-load-recovery): the classic script before the
// runtime's module script reloads the page once when that element's error
// fires, under the loop stop stale.js's goneStop keeps
// (testdata/gonereloads.json); a hidden page waits until it is shown; a
// page whose runtime started, a page without sessionStorage and an element
// that is not the runtime's never reload. It runs in a context of its own
// with a fake document, as the browser runs a classic script.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

const source = readFileSync(new URL("../recover.js", import.meta.url), "utf8");
const table = JSON.parse(readFileSync(new URL("../testdata/gonereloads.json", import.meta.url), "utf8"));
const dir = "https://site.test/_templstack/runtime-0123456789abcdef01234567/";

// listeners is an element or a document with addEventListener and fire.
const listeners = (target) => {
  const kept = new Map();
  target.addEventListener = (type, fn) => kept.set(type, [...(kept.get(type) ?? []), fn]);
  target.removeEventListener = (type, fn) => kept.set(type, (kept.get(type) ?? []).filter((f) => f !== fn));
  target.fire = (type) => (kept.get(type) ?? []).forEach((fn) => fn());
  target.count = (type) => (kept.get(type) ?? []).length;
  return target;
};

// run runs recover.js in a page whose next element after the script has
// src; storage is the tab's sessionStorage (a Map), or null when it throws.
const run = ({ src = `${dir}runtime.js`, storage = new Map(), now = 100000, hidden = false, started = false } = {}) => {
  const runtime = listeners({ src });
  const page = { reloads: 0, runtime, storage };
  page.document = listeners({
    currentScript: { src: `${dir}recover.js`, nextElementSibling: runtime },
    documentElement: { hasAttribute: (name) => started && name === "data-templstack" },
    visibilityState: hidden ? "hidden" : "visible",
  });
  const context = { document: page.document, location: { reload: () => page.reloads++ }, Date: { now: () => now }, URL };
  Object.defineProperty(context, "sessionStorage", {
    get() {
      if (storage === null) throw new Error("SecurityError");
      return { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) };
    },
  });
  runInNewContext(source, context);
  return page;
};

for (const c of table.cases) {
  test(`the loop stop: ${c.why}`, () => {
    const storage = c.storage === false ? null : new Map(c.stored === null ? [] : [[table.key, c.stored]]);
    const page = run({ storage, now: c.now });
    page.runtime.fire("error");
    assert.equal(page.reloads, c.reloads ? 1 : 0);
    if (storage !== null) assert.equal(storage.get(table.key) ?? null, c.after);
  });
}

test("the runtime's error reloads once; a second failure within a minute stays", () => {
  const storage = new Map();
  const first = run({ storage });
  first.runtime.fire("error");
  assert.equal(first.reloads, 1);
  const second = run({ storage, now: 159999 });
  second.runtime.fire("error");
  assert.equal(second.reloads, 0);
});

test("a hidden page reloads when it is shown, once", () => {
  const page = run({ hidden: true });
  page.runtime.fire("error");
  assert.equal(page.reloads, 0, "no reload in the background");
  page.document.fire("visibilitychange");
  assert.equal(page.reloads, 0, "still hidden");
  page.document.visibilityState = "visible";
  page.document.fire("visibilitychange");
  assert.equal(page.reloads, 1);
  assert.equal(page.document.count("visibilitychange"), 0, "the listener is gone");
});

test("a runtime that started does not reload", () => {
  const page = run({ started: true });
  page.runtime.fire("error");
  assert.equal(page.reloads, 0);
  assert.equal(page.storage.size, 0, "nothing recorded");
});

test("an element that is not the runtime's gets no listener", () => {
  for (const src of [`${dir}other.js`, "https://site.test/runtime.js", `https://other.test/_templstack/runtime-0123456789abcdef01234567/runtime.js`]) {
    assert.equal(run({ src }).runtime.count("error"), 0, src);
  }
});
