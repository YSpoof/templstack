// recover.js (runtime-load-recovery): the classic script before the
// runtime's module script reloads the page once when that element's error
// fires, under the loop stop stale.js's goneStop keeps
// (testdata/gonereloads.json); a hidden page waits until it is shown; a
// page whose runtime started, a page without sessionStorage and an element
// that is not the runtime's never reload; markup that shadows the document's
// members changes none of it. It runs in a context of its own with a fake
// document, as the browser runs a classic script.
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
// The document has its members where a browser's has them, on its
// prototypes; named holds what elements of the markup shadow, by name: a
// named element is a property of the document itself.
const run = ({ src = `${dir}runtime.js`, storage = new Map(), now = 100000, hidden = false, started = false, named = {} } = {}) => {
  const runtime = listeners({ src });
  const page = { reloads: 0, runtime, storage, hidden, events: listeners({}) };
  class EventTarget {
    addEventListener(...args) {
      page.events.addEventListener(...args);
    }
    removeEventListener(...args) {
      page.events.removeEventListener(...args);
    }
  }
  class Document extends EventTarget {
    get currentScript() {
      return { src: `${dir}recover.js`, nextElementSibling: runtime };
    }
    get documentElement() {
      return { hasAttribute: (name) => started && name === "data-templstack" };
    }
    get visibilityState() {
      return page.hidden ? "hidden" : "visible";
    }
  }
  const document = new Document();
  for (const [name, value] of Object.entries(named)) Object.defineProperty(document, name, { value, configurable: true });
  const context = { document, Document, location: { reload: () => page.reloads++ }, Date: { now: () => now }, URL };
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
  page.events.fire("visibilitychange");
  assert.equal(page.reloads, 0, "still hidden");
  page.hidden = false;
  page.events.fire("visibilitychange");
  assert.equal(page.reloads, 1);
  assert.equal(page.events.count("visibilitychange"), 0, "the listener is gone");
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

// The members recover.js reads of the document, each shadowed by an element
// of the markup (<img name="currentScript">): the document's named elements
// override every member of its prototypes.
for (const name of ["currentScript", "documentElement", "visibilityState", "addEventListener", "removeEventListener"]) {
  const element = { hasAttribute: () => true }; // an <img name=... data-templstack>
  test(`an element named ${name} hides nothing from the recovery`, () => {
    const page = run({ hidden: true, named: { [name]: element } });
    page.runtime.fire("error");
    assert.equal(page.reloads, 0, "no reload in the background");
    page.hidden = false;
    page.events.fire("visibilitychange");
    assert.equal(page.reloads, 1);
    assert.equal(page.events.count("visibilitychange"), 0, "the listener is gone");
  });
}
