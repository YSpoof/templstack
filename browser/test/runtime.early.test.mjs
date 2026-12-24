// A redirect answer is never dropped: before navigate.js installs its
// navigation, when that module does not load, and on a page that shows
// nothing in place, the destination loads as a document (client-navigation,
// "A redirect answer is never dropped"). The page binds before navigate.js
// loads, so a form, a procedure, a stream, a shard or ui.Go in a handler can
// answer in that window. The request that started a document load stays
// pending until the page is left (forms, "Redirect after an enhanced
// submission").
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { boot } from "../runtime.js";
import { documentNavigation } from "../navigateDocument.js";
import { runtimeUrl } from "../ownScript.js";
import { documentLoadPending, documentLoadStarted, releaseDelay } from "../documentLoad.js";
import { EmptyFormData, SubmitEvent, response } from "./formFake.mjs";
import { comment, h, makeDocument, on, testToken, withToken } from "./fakeDom.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";

// The translated handlers and texts.
const exprs = {
  default: {
    e: [
      [(save) => async () => { await save.call(); }, "p"], // e.0: a call
      [() => () => { $.go("/went", false); }, ""], // e.1: ui.Go
      [(save) => (save.pending() ? "busy" : "idle"), "p"], // e.2
      [(feed) => async () => { await feed.each(() => {}); }, "p"], // e.3: a stream
      [(q) => () => { q.set(q.get() + "b"); }, "s"], // e.4: renders the shard again
      [() => () => { $.go("/went/again?x=1", true); }, ""], // e.5: ui.Replace
    ],
  },
};

// destinations maps each request's path to where its redirect answer goes.
const destinations = { "/_templstack/call/app.save": "/called", "/_templstack/call/app.once": "/once", "/_templstack/stream/app.feed": "/streamed", "/_templstack/shard/inbox": "/shard" };

// arrange boots a page at https://site.test/form with a form, a call (the
// default policy, and app.once with drop), a stream, a shard, ui.Go and
// ui.Replace; every request is answered with a redirect. navigate is what
// loading navigate.js gives: a promise the test settles. The window records
// the document loads and fires pagehide after each, in a later task, unless
// window.holdUnload; the console's errors are kept.
const arrange = (t, navigate) => {
  const loads = [];
  const errors = [];
  const sent = [];
  const originals = { fetch: globalThis.fetch, FormData: globalThis.FormData, error: console.error };
  globalThis.fetch = async (url) => {
    const path = new URL(url, origin).pathname;
    sent.push(path);
    return response(204, { "X-Templstack-Redirect": destinations[path] ?? "/saved" });
  };
  globalThis.FormData = EmptyFormData;
  console.error = (...args) => errors.push(String(args[0]));
  t.after(() => {
    Object.assign(globalThis, { fetch: originals.fetch, FormData: originals.FormData });
    console.error = originals.error;
    $.navigateWith(null);
    window.fire("pagehide", { persisted: false }); // a held load ends with the test
  });
  const listeners = new Map();
  const window = {
    holdUnload: false,
    location: { href: `${origin}/form` },
    history: { back: () => loads.push(["back"]) },
    addEventListener: (type, fn) => listeners.set(type, [...(listeners.get(type) ?? []), fn]),
    removeEventListener: (type, fn) => listeners.set(type, (listeners.get(type) ?? []).filter((l) => l !== fn)),
    fire: (type, event) => (listeners.get(type) ?? []).forEach((fn) => fn(event)),
  };
  for (const kind of ["assign", "replace"]) {
    window.location[kind] = (url) => {
      loads.push([kind, url]);
      if (!window.holdUnload) setTimeout(() => window.fire("pagehide", { persisted: false }));
    };
  }
  const el = {
    form: withToken(h("form", { method: "post", "data-ts-form": '["save"]' })),
    call: withToken(h("button", on("click", "e.0", ["app.save"]))),
    once: withToken(h("button", on("click", "e.0", [["app.once", "drop"]]))),
    go: withToken(h("button", on("click", "e.1", []))),
    stream: withToken(h("button", on("click", "e.3", ["app.feed"]))),
    shard: withToken(h("button", on("click", "e.4", [[0, "t", "a"]]))),
    replace: withToken(h("button", on("click", "e.5", []))),
    pending: h("p", {}, comment(`ts$ ${testToken} e.2 ["app.save"]`), "idle", comment(`/ts$ ${testToken}`)),
  };
  const shard = [comment(`ts# ${testToken} inbox 1 [[0,"t","a"]]`), h("p", {}, "inbox"), comment(`/ts# ${testToken}`)];
  const doc = makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })), h("body", {}, ...Object.values(el), ...shard)));
  doc.defaultView = window;
  const booted = boot(doc, async (name) => {
    if (name === "exprs.js") return exprs;
    if (name === "pages.js") return { default: null };
    if (name === "navigate.js") return navigate;
    throw new Error(`no ${name} here`);
  });
  const submit = () => el.form.dispatchEvent(new SubmitEvent());
  const click = (name) => el[name].dispatch("click");
  // all submits the form, then clicks the call's, ui.Go's, the stream's,
  // the shard's and ui.Replace's buttons, each once the one before was
  // answered and its page left.
  const all = async () => {
    for (const run of [submit, ...["call", "go", "stream", "shard", "replace"].map((name) => () => click(name))]) {
      run();
      await answered();
    }
  };
  return { doc, window, loads, errors, sent, booted, submit, click, all, pending: () => el.pending.textContent };
};

// answered lets the requests, the redirects and a pagehide after them run.
const answered = async () => {
  for (let i = 0; i < 5; i++) await settle();
  await sleep(1);
  for (let i = 0; i < 5; i++) await settle();
};

const earlyLoads = [
  ["assign", `${origin}/saved`],
  ["assign", `${origin}/called`],
  ["assign", `${origin}/went`],
  ["assign", `${origin}/streamed`],
  ["replace", `${origin}/shard`],
  ["replace", `${origin}/went/again?x=1`],
];

test("before navigate.js is installed, every redirect answer, ui.Go and ui.Replace load their destination as a document", async (t) => {
  const held = Promise.withResolvers();
  const { doc, loads, errors, booted, all } = arrange(t, held.promise);
  await answered();
  assert.equal(doc.documentElement.getAttribute("data-templstack"), null, "not ready: navigate.js is on its way");
  await all();
  assert.deepEqual(loads, earlyLoads);
  assert.deepEqual(errors, []);

  // Once installed, the driver's navigation takes them.
  const gone = [];
  held.resolve({ install: () => $.navigateWith({ go: async (to, options) => gone.push([to, options]) }) });
  await booted;
  assert.equal(doc.documentElement.getAttribute("data-templstack"), "ready");
  await all();
  const redirect = { external: true, redirect: true };
  assert.deepEqual(gone, [
    ["/saved", { replace: false, ...redirect }],
    ["/called", { replace: false, ...redirect }],
    ["/went", { replace: false, external: false }],
    ["/streamed", { replace: false, ...redirect }],
    ["/shard", { replace: true, ...redirect }],
    ["/went/again?x=1", { replace: true, external: false }],
  ]);
  assert.equal(loads.length, earlyLoads.length, "no document load once the driver is there");
  assert.deepEqual(errors, []);
});

test("when navigate.js does not load, a redirect still loads its destination as a document", async (t) => {
  // An install that fails half way, after setting its navigation, leaves
  // the document navigation in place too.
  for (const navigate of [Promise.reject(new Error("404")), Promise.resolve({ install: () => { $.navigateWith({ go: async () => {} }); throw new Error("half way"); } })]) {
    navigate.catch(() => {});
    const { loads, errors, booted, all } = arrange(t, navigate);
    await booted;
    await all();
    assert.deepEqual(loads, earlyLoads);
    assert.deepEqual(errors, ["templstack: navigation is not available"]);
    $.navigateWith(null);
  }
});

test("before navigate.js is installed, the destination rules still hold", async (t) => {
  const { loads, errors } = arrange(t, Promise.withResolvers().promise);
  await answered();
  // A handler's absolute URL that is not a constant is refused, as by the
  // drivers; a move within the page unloads nothing; ui.Back is the
  // browser's.
  $.go("https://elsewhere.example/", false);
  $.go("/form#part", true);
  $.back();
  await answered();
  assert.deepEqual(loads, [["replace", `${origin}/form#part`], ["back"]]);
  assert.equal(errors.length, 1);
  assert.match(errors[0], /refused: it is an absolute URL/);
});

test("a page that shows nothing in place loads a redirect's destination as a document", async (t) => {
  const { window } = await setupHistory(t, "/a", { patterns: null });
  t.after(() => $.navigateWith(null));
  assert.equal(await $.follow("/b", { replace: false, external: true, redirect: true }), "document");
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
});

// ---------------------------------------------------------------------------
// Pending until the page is left.

test("after a redirect that loads a document, a second submit is refused until pagehide", async (t) => {
  const s = arrange(t, Promise.withResolvers().promise);
  s.window.holdUnload = true;
  await answered();
  s.submit();
  await answered();
  s.submit();
  s.submit();
  await answered();
  assert.deepEqual(s.sent, ["/form"], "one submission while the destination loads");
  s.window.fire("pagehide", { persisted: false });
  await answered();
  s.submit();
  await answered();
  assert.deepEqual(s.sent, ["/form", "/form"], "released once the page is left");
});

test("pagehide releases a document load and clears its timer", async (t) => {
  const timers = { set: [], cleared: [] };
  const originals = { setTimeout: globalThis.setTimeout, clearTimeout: globalThis.clearTimeout };
  globalThis.setTimeout = (...args) => {
    const id = originals.setTimeout(...args);
    timers.set.push(id);
    return id;
  };
  globalThis.clearTimeout = (id) => {
    timers.cleared.push(id);
    originals.clearTimeout(id);
  };
  t.after(() => Object.assign(globalThis, originals));
  const listeners = [];
  const window = {
    addEventListener: (type, fn) => type === "pagehide" && listeners.push(fn),
    removeEventListener: (type, fn) => type === "pagehide" && listeners.splice(listeners.indexOf(fn), 1),
  };
  const released = documentLoadStarted(window);
  assert.equal(documentLoadPending(), released);
  for (const fn of [...listeners]) fn({ persisted: true }); // into the back-forward cache
  await released;
  assert.equal(documentLoadPending(), null);
  assert.equal(timers.set.length, 1);
  assert.deepEqual(timers.cleared, timers.set, "the 30-second timer is cleared");
  assert.deepEqual(listeners, []);
});

test("30 seconds without pagehide release the request (a 204, a download, Stop)", async (t) => {
  const s = arrange(t, Promise.withResolvers().promise);
  s.window.holdUnload = true;
  await answered();
  t.mock.timers.enable({ apis: ["setTimeout"] });
  s.submit();
  for (let i = 0; i < 10; i++) await settle();
  t.mock.timers.tick(releaseDelay - 1);
  s.submit();
  for (let i = 0; i < 10; i++) await settle();
  assert.equal(s.sent.length, 1);
  t.mock.timers.tick(1);
  for (let i = 0; i < 10; i++) await settle();
  s.submit();
  for (let i = 0; i < 10; i++) await settle();
  assert.equal(s.sent.length, 2);
  t.mock.timers.tick(releaseDelay);
});

test("a procedure that redirects to a document load stays pending until pagehide; with drop a second call is refused", async (t) => {
  const s = arrange(t, Promise.withResolvers().promise);
  s.window.holdUnload = true;
  await answered();
  s.click("call");
  await answered();
  assert.equal(s.pending(), "busy", "the default policy: pending while the page is left");
  s.click("once");
  await answered();
  s.click("once");
  await answered();
  assert.deepEqual(s.sent, ["/_templstack/call/app.save", "/_templstack/call/app.once"], "drop: the second call is not sent");
  s.window.fire("pagehide", { persisted: false });
  await answered();
  assert.equal(s.pending(), "idle");
  s.click("once");
  await answered();
  assert.equal(s.sent.length, 3);
});

// A move within the page unloads nothing; the same URL without the
// fragment it has now loads a document, which suspends the leave guard
// (its wake listeners are there) and keeps the request pending until
// pagehide: under the document navigation and under a driver.
test("only a move to a fragment of the page is no document load", async (t) => {
  const plain = (path) => {
    const listeners = new Map();
    const window = {
      location: { href: origin + path, assign() {}, replace() {} },
      addEventListener: (type, fn) => listeners.set(type, [...(listeners.get(type) ?? []), fn]),
      removeEventListener: (type, fn) => listeners.set(type, (listeners.get(type) ?? []).filter((l) => l !== fn)),
      listens: (type) => (listeners.get(type) ?? []).length > 0,
      fire: (type, event) => (listeners.get(type) ?? []).forEach((fn) => fn(event)),
    };
    const doc = makeDocument();
    doc.defaultView = window;
    $.navigateWith(documentNavigation(doc));
    return window;
  };
  const history = async (path) => {
    const { window } = await setupHistory(t, path);
    window.holdUnload = true;
    return window;
  };
  t.after(() => $.navigateWith(null));
  for (const open of [plain, history]) {
    for (const [from, to, loads] of [
      ["/form#x", "/form", true],
      ["/form", "/form#x", false],
      ["/form#x", "/form#y", false],
    ]) {
      const window = await open(from);
      let settled = false;
      const going = $.follow(to, { replace: false, external: true, redirect: true }).then(() => (settled = true));
      for (let i = 0; i < 10; i++) await settle();
      const what = `${open.name}: ${from} to ${to}`;
      assert.equal(settled, !loads, `${what}: pending until pagehide`);
      assert.equal(window.listens("pointerdown"), loads, `${what}: the guard suspended`);
      window.fire("pagehide", { persisted: false });
      await going;
    }
  }
});
