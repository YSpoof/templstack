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
import { loadCode } from "../code.js";
import { follow, navigateWith } from "../expr.js";
import { runtimeUrl } from "../ownScript.js";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

// tab is the session storage of one browser tab, shared by its documents.
const tab = () => {
  const storage = new Map();
  return { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) };
};

// page is a document of the tab, with a window that counts its reloads;
// attributes go on the runtime's script element.
const page = (sessionStorage, attributes = {}, ...more) => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, ...attributes })),
        h("body", {}, comment('ts$ a.0 [[0,"t","x"]]'), "x", comment("/ts$"), ...more),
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

// A code module of the page that fails to import at start-up, beside an
// exprs.js that loaded, is probed: first a HEAD of the reserved probe name
// in the page's runtime directory, which alone the framework answers 404
// with its build, before any middleware, then, only when that build is the page's, a
// HEAD of the module's own address. The page stays unbound, without a
// reload, only when the build is the page's and the module's address
// answers neither 2xx nor 5xx; anything uncertain reloads as before.
const codeModule = `code-${"c".repeat(24)}.js`;
const buildProbe = `code-${"0".repeat(24)}.js`;
const codePage = (storage) => page(storage, { "data-templstack-build": "b1" }, comment(`ts= {"m":["${codeModule}"]}`));

const answer = (status, build) => () => new Response(null, { status, headers: build === undefined ? {} : { "X-Templstack-Page": build } });
const opaque = () => ({ type: "opaqueredirect", status: 0, headers: new Headers() });
const offline = () => {
  throw new TypeError("network");
};
const notFoundOf = (build) => answer(404, build);

// probed mocks fetch: the build probe gets build(), the module's address
// module(); it returns the requests made.
const probed = (t, build, module) => {
  const asked = [];
  t.mock.method(globalThis, "fetch", async (url, init) => {
    const name = String(url).split("/").pop();
    asked.push({ name, init });
    return (name === buildProbe ? build : module)();
  });
  return asked;
};

const head = { method: "HEAD", cache: "no-store", redirect: "manual", credentials: "same-origin" };
const probes = [
  { why: "the build probe gets no answer", build: offline, asks: [buildProbe], gone: true },
  { why: "the build probe names another build", build: notFoundOf("b2"), asks: [buildProbe], gone: true },
  { why: "the build probe names no build", build: notFoundOf(undefined), asks: [buildProbe], gone: true },
  { why: "the module answers 200: a transient failure", build: notFoundOf("b1"), module: answer(200), gone: true },
  { why: "the module answers 401", build: notFoundOf("b1"), module: answer(401), gone: false },
  { why: "the module answers 403", build: notFoundOf("b1"), module: answer(403), gone: false },
  { why: "the module answers 404", build: notFoundOf("b1"), module: answer(404), gone: false },
  { why: "the module's address redirects", build: notFoundOf("b1"), module: opaque, gone: false },
  { why: "the module answers 503: a failing gate", build: notFoundOf("b1"), module: answer(503), gone: true },
  { why: "the module's probe gets no answer", build: notFoundOf("b1"), module: offline, gone: true },
];
for (const c of probes) {
  test(`a code module that fails at start-up: ${c.why}`, async (t) => {
    const errors = captureErrors(t);
    const asked = probed(t, c.build, c.module);
    const doc = codePage(tab());
    const result = boot(doc, loader(codeModule)).then(
      (owner) => ({ owner }),
      (error) => ({ error }),
    );
    await settled();
    assert.deepEqual(asked, (c.asks ?? [buildProbe, codeModule]).map((name) => ({ name, init: head })));
    assert.equal(doc.defaultView.reloads, c.gone ? 1 : 0);
    assert.deepEqual(errors, []);
    if (c.gone) return;
    // Unbound as a page that met a gone module twice: boot fails, and its
    // one report ("start failed") names the module and the way out.
    const { error } = await result;
    assert.match(String(error), new RegExp(`${codeModule}.*refused`));
    assert.match(String(error), /csr=false/);
    assert.match(String(error), /docs\/middlewarecode\.md/);
    assert.equal(doc.documentElement.getAttribute("data-templstack"), null);
  });
}

test("exprs.js failing beside a refused code module reloads without a probe", async (t) => {
  captureErrors(t);
  const asked = probed(t, notFoundOf("b1"), answer(403));
  const doc = codePage(tab());
  boot(doc, async (name) => {
    throw new Error(`cannot load ${name}`);
  });
  await settled();
  assert.equal(doc.defaultView.reloads, 1);
  assert.deepEqual(asked, []);
});

test("a code module that fails after start-up, for a navigation or a shard, sends no probe", async (t) => {
  captureErrors(t);
  const asked = probed(t, notFoundOf("b1"), answer(403));
  const doc = page(tab(), { "data-templstack-build": "b1" });
  await boot(doc, loader(codeModule));
  await assert.rejects(loadCode(doc, [codeModule]), /cannot load/);
  await settled();
  assert.deepEqual(asked, []);
  assert.equal(doc.defaultView.reloads, 0);
});

// docs/middlewarecode.md: a page whose code module the gate refuses "shows
// without binding, and its links load documents". boot throws before it
// loads navigate.js or installs any navigation: no click handler is on the
// document, so a link is the browser's own, a document load, and the next
// click goes through the gate. A redirect or ui.Go (follow) has no
// navigation either, and reports so instead of loading a document; nothing
// is bound on such a page to call it.
test("a refused code module at start-up installs no navigation: a link is the browser's own document load", async (t) => {
  const errors = captureErrors(t);
  navigateWith(null); // a fresh document: the tests before it installed theirs
  t.mock.method(globalThis, "fetch", async (url) => (String(url).split("/").pop() === buildProbe ? notFoundOf("b1")() : answer(403)()));
  const link = h("a", { href: "/next", id: "next" });
  const doc = page(tab(), { "data-templstack-build": "b1" }, comment(`ts= {"m":["${codeModule}"]}`), link);
  const loaded = [];
  const load = async (name) => {
    loaded.push(name);
    return loader(codeModule)(name);
  };
  await assert.rejects(boot(doc, load), /refused/);
  assert.equal(doc.defaultView.reloads, 0);
  assert.equal(loaded.includes("navigate.js"), false, "navigate.js never loaded");
  const click = { type: "click", target: link, button: 0, defaultPrevented: false, preventDefault: () => (click.defaultPrevented = true) };
  doc.dispatchEvent(click);
  await settled();
  assert.equal(click.defaultPrevented, false, "nothing took the click over: the browser loads the document");
  assert.deepEqual(errors, []);
  // Not a document load: a redirect answer or ui.Go finds no navigation.
  await follow("/next", {});
  assert.deepEqual(errors, ["templstack: navigation is not available on this page"]);
  assert.equal(doc.defaultView.location.href, "https://site.test/");
});
