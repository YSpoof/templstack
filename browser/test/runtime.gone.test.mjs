// A start-up module that fails to load (add-runtime-bundle): the runtime of
// a deploy that upgraded the framework. The page reloads once, through the
// leave guard and a loop stop of one reload a minute; a hidden page waits
// until it is shown; a page whose document load is under way does not
// reload; on-demand modules never reload.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { reloadForGone } from "../stale.js";
import { documentLoadStarted } from "../documentLoad.js";
import { createPages } from "../navigatePage.js";
import { runtimeUrl } from "../bind.js";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

// tab is the session storage of one browser tab, shared by its documents.
const tab = () => {
  const storage = new Map();
  return { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) };
};

// page is a document of the tab, with a window that counts its reloads;
// attributes go on the runtime's script element.
const page = (sessionStorage, attributes = {}) => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, ...attributes })),
        h("body", {}, comment('ts$ a.0 [[0,"t","x"]]'), "x", comment("/ts$")),
      ),
    ),
  );
  const view = { reloads: 0, sessionStorage, location: { href: "https://site.test/" } };
  view.location.reload = () => view.reloads++;
  doc.defaultView = view;
  return doc;
};

const exprs = { default: { a: [[(s) => s.get(), ["st"]]] } };

// loader serves every module but the one named, which fails.
const loader = (failing) => async (name) => {
  if (name === failing) throw new Error(`cannot load ${name}`);
  if (name === "exprs.js") return exprs;
  if (name === "pages.js") return { default: [] };
  if (name === "navigate.js") return { install: () => {} };
  return { install: () => {}, register: () => {} };
};

const captureErrors = (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(String(args[0]));
  t.after(() => (console.error = original));
  return errors;
};

const settled = async () => {
  for (let i = 0; i < 10; i++) await settle();
};

for (const failing of ["exprs.js", "pages.js", "navigate.js"]) {
  test(`${failing} that fails to load reloads the page once; a second failure within a minute stays`, async (t) => {
    const errors = captureErrors(t);
    const storage = tab();
    const first = page(storage);
    boot(first, loader(failing));
    await settled();
    assert.equal(first.defaultView.reloads, 1, "the first page reloads");
    assert.deepEqual(errors, [], "nothing is reported before the page goes");

    // The reloaded page meets the same gone module: it stays, as before
    // this change.
    const second = page(storage);
    const stays = boot(second, loader(failing)).then(
      (owner) => ({ owner }),
      (error) => ({ error }),
    );
    await settled();
    assert.equal(second.defaultView.reloads, 0, "the second page stays");
    switch (failing) {
      case "exprs.js":
        // Nothing binds; boot fails once, as before ("start failed").
        assert.match(String((await stays).error), /cannot load exprs\.js/);
        assert.equal(second.documentElement.getAttribute("data-templstack"), null);
        break;
      case "pages.js": {
        // Bindings and navigation work; navigation reports the page list.
        const { owner } = await stays;
        assert.equal(owner.signals.get("0").get(), "x");
        assert.equal(second.documentElement.getAttribute("data-templstack"), "ready");
        break;
      }
      default: {
        // Bindings work; links and redirects load documents.
        const { owner } = await stays;
        assert.equal(owner.signals.get("0").get(), "x");
        assert.equal(second.documentElement.getAttribute("data-templstack"), "ready");
        assert.deepEqual(errors, ["templstack: navigation is not available"]);
      }
    }
    assert.equal(first.defaultView.reloads, 1, "no reload in a loop");
  });
}

// The loop stop's table, shared with recover.js (recover.test.mjs).
const goneTable = JSON.parse(readFileSync(new URL("../testdata/gonereloads.json", import.meta.url), "utf8"));
for (const c of goneTable.cases) {
  test(`the loop stop: ${c.why}`, async (t) => {
    t.mock.method(Date, "now", () => c.now);
    const stored = new Map(c.stored === null ? [] : [[goneTable.key, c.stored]]);
    const doc = page({ getItem: (key) => stored.get(key) ?? null, setItem: (key, value) => stored.set(key, String(value)) });
    if (c.storage === false) {
      Object.defineProperty(doc.defaultView, "sessionStorage", {
        get() {
          throw new Error("SecurityError");
        },
      });
    }
    reloadForGone(doc, async () => (doc.defaultView.reloads++, true));
    await settled();
    assert.equal(doc.defaultView.reloads, c.reloads ? 1 : 0);
    if (c.storage !== false) assert.equal(stored.get(goneTable.key) ?? null, c.after);
  });
}

test("exprs.js and pages.js failing together reload once", async (t) => {
  captureErrors(t);
  const doc = page(tab());
  boot(doc, async (name) => {
    throw new Error(`cannot load ${name}`);
  });
  await settled();
  assert.equal(doc.defaultView.reloads, 1);
});

test("a hidden page reloads when it is shown", async (t) => {
  captureErrors(t);
  const doc = page(tab());
  doc.visibilityState = "hidden";
  boot(doc, loader("navigate.js"));
  await settled();
  assert.equal(doc.defaultView.reloads, 0, "no reload in the background");
  doc.visibilityState = "visible";
  doc.dispatch("visibilitychange");
  await settled();
  assert.equal(doc.defaultView.reloads, 1);
});

test("a page whose document load is under way does not reload", async (t) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.after(() => mock.timers.reset());
  const errors = captureErrors(t);
  const listeners = new Map();
  const leaving = { addEventListener: (type, fn) => listeners.set(type, fn), removeEventListener: () => {} };
  documentLoadStarted(leaving); // a redirect answer started it
  const doc = page(tab());
  const owner = await boot(doc, loader("navigate.js"));
  assert.equal(doc.defaultView.reloads, 0);
  assert.equal(owner.signals.get("0").get(), "x");
  assert.deepEqual(errors, ["templstack: navigation is not available"]);
  listeners.get("pagehide")();
});

test("a visitor who keeps the page at the leave guard keeps it, and a later failure may reload", async () => {
  const storage = tab();
  const kept = page(storage);
  assert.equal(await reloadForGone(kept, async () => false), false);
  assert.equal(await reloadForGone(kept, async () => true), false, "one decision per document");
  const later = page(storage);
  reloadForGone(later, async () => (later.defaultView.location.reload(), true));
  await settled();
  assert.equal(later.defaultView.reloads, 1, "the kept page's reload was not counted");
});

test("development and worker modules that fail to load do not reload", async (t) => {
  const errors = captureErrors(t);
  for (const failing of ["dev.js", "workerRegister.js"]) {
    const doc = page(tab(), { "data-templstack-dev": "one", "data-templstack-worker": "" });
    await boot(doc, loader(failing));
    await settled();
    assert.equal(doc.defaultView.reloads, 0, failing);
  }
  assert.deepEqual(errors, ["templstack: development reload is not available", "templstack: the service worker is not available"]);
});

test("pages.js failing again: navigation reports the page list once, the bindings work", async (t) => {
  const errors = captureErrors(t);
  const storage = tab();
  boot(page(storage), loader("pages.js"));
  await settled();
  // The reloaded page meets the same gone page list; the stop refuses.
  const doc = page(storage, { "data-templstack-build": "b1" });
  doc.defaultView.addEventListener = () => {};
  const owner = await boot(doc, async (name) => {
    if (name === "navigate.js") return { install: (document, startPage, patterns) => void createPages(document, startPage, "history", patterns) };
    return loader("pages.js")(name);
  });
  await settled();
  assert.equal(doc.defaultView.reloads, 0);
  assert.equal(owner.signals.get("0").get(), "x");
  assert.equal(doc.documentElement.getAttribute("data-templstack"), "ready");
  assert.deepEqual(errors, ["templstack: the page list did not load; links load as documents"]);
});
