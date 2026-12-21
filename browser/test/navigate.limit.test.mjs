// The time limit of a navigation in place (navigatePending.js
// prepareLimit): a destination whose preparation (its fetch, a prefetched
// answer taken, its view, its code modules) has not settled within it loads
// as a document, through the fallback every failed navigation takes; a
// newer navigation wins at once; nothing of the limit stays behind.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { prepareLimit } from "../navigatePending.js";
import { pendingAttribute } from "../navigatePage.js";
import { installCode } from "../code.js";
import { clock, taskEnd } from "./taskEnd.mjs";
import { comment, h, on, testBuild } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { start } from "./testStart.mjs";
import { origin, quiet, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi, tokens } from "./navigateApiFake.mjs";
import { settle as settleView, setup as setupView, viewRegion } from "./navigateViewFake.mjs";

const flush = async () => {
  for (let i = 0; i < 20; i++) await setImmediate();
};

const moduleA = `code-${"a".repeat(24)}.js`;
const token = "BBBBBBBBBBBBBBBBBBBBBBBBBB";

/**
 * limitTimers records the timers of the limit (setTimeout of prepareLimit
 * ms set by navigatePending.js) that are neither cleared nor fired: live().
 * Call it after the clock is on.
 */
const limitTimers = (t) => {
  const { setTimeout: set, clearTimeout: clear } = globalThis;
  const live = new Set();
  globalThis.setTimeout = (fn, ms, ...rest) => {
    if (ms !== prepareLimit || !new Error().stack.includes("navigatePending.js")) return set(fn, ms, ...rest);
    const id = set(
      (...args) => {
        live.delete(id);
        fn(...args);
      },
      ms,
      ...rest,
    );
    live.add(id);
    return id;
  };
  globalThis.clearTimeout = (id) => {
    live.delete(id);
    clear(id);
  };
  t.after(() => Object.assign(globalThis, { setTimeout: set, clearTimeout: clear }));
  return { live: () => live.size };
};

/**
 * hangingCode makes the pages of paths name moduleA in their table, under
 * the token announced on their framework script, and installs for doc a
 * loader whose import of moduleA settles only when the test says so:
 * resolve(); imports lists the names asked for.
 */
const hangingCode = (t, doc, paths) => {
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const next = new DOMParser().parseFromString(text);
      if (paths.includes(text)) {
        next.querySelector("script").setAttribute("data-templstack-token", tokens[text] ?? token);
        next.body.appendChild(comment(`ts= ${tokens[text] ?? token} {"m":["${moduleA}"]}`));
      }
      return next;
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
  const imports = [];
  const held = Promise.withResolvers();
  installCode(doc, {}, (name) => (imports.push(name), held.promise));
  return { imports, resolve: () => held.resolve({ default: {} }) };
};

/**
 * abortListeners records the abort listeners the limit (bounded,
 * navigatePending.js) puts on a navigation's signal that are not removed
 * yet: live().
 */
const abortListeners = (t) => {
  const live = new Set();
  const { addEventListener: add, removeEventListener: remove } = EventTarget.prototype;
  AbortSignal.prototype.addEventListener = function (type, listener, options) {
    if (type === "abort" && new Error().stack.includes("at bounded ")) live.add(listener);
    return add.call(this, type, listener, options);
  };
  AbortSignal.prototype.removeEventListener = function (type, listener, options) {
    live.delete(listener);
    return remove.call(this, type, listener, options);
  };
  t.after(() => {
    delete AbortSignal.prototype.addEventListener;
    delete AbortSignal.prototype.removeEventListener;
  });
  return { live: () => live.size };
};

const marked = (doc) => doc.documentElement.hasAttribute(pendingAttribute) || doc.querySelectorAll("a").some((a) => a.hasAttribute(pendingAttribute));
const gets = (requests, path) => requests.filter((r) => new URL(r.url).pathname === path && (r.init.method ?? "GET") === "GET").length;

// ---------------------------------------------------------------------------
// History driver

const history = async (t, options = {}) => {
  quiet(t);
  clock(t);
  const timers = limitTimers(t);
  const s = await setupHistory(t, "/a", options);
  const code = hangingCode(t, s.doc, ["/b"]);
  return { ...s, ...code, timers };
};

test("history: a destination whose code module never loads loads as a document after the limit", async (t) => {
  const s = await history(t);
  s.click("to/b");
  await flush();
  assert.deepEqual(s.imports, [moduleA]);
  mock.timers.tick(prepareLimit - 1);
  await flush();
  assert.deepEqual(s.window.loads, [], "not before the limit");
  mock.timers.tick(1);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.equal(gets(s.requests, "/b"), 1, "no second fetch in place");
  assert.equal(marked(s.doc), false, "the marks end as the document load starts");
  assert.equal(s.doc.body.getAttribute("class"), "/a");
});

test("history: a second click during the wait wins at once; the first leaves no timer", async (t) => {
  const s = await history(t);
  s.click("to/b");
  await flush();
  s.click("to/c");
  await flush();
  assert.equal(s.path(), "/c", "shown at once");
  assert.equal(s.timers.live(), 0);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, []);
});

test("history: a preparation that settles before the limit swaps in place and leaves no timer", async (t) => {
  const s = await history(t);
  s.click("to/b");
  await flush();
  mock.timers.tick(prepareLimit - 1);
  s.resolve();
  await flush();
  assert.equal(s.path(), "/b");
  assert.equal(s.doc.body.getAttribute("class"), "/b");
  assert.equal(s.timers.live(), 0);
  mock.timers.tick(1);
  await flush();
  assert.deepEqual(s.window.loads, []);
});

test("history: a back to an entry whose page never loads its code loads that entry as a document after the limit", async (t) => {
  const s = await history(t);
  s.click("to/c");
  await flush();
  assert.equal(new URL(s.window.location.href).pathname, "/c");
  s.click("to/b");
  await flush();
  s.resolve(); // /b shown once
  await flush();
  assert.equal(s.path(), "/b");
  // A new document's loader: the import of moduleA hangs again.
  const again = Promise.withResolvers().promise;
  installCode(s.doc, {}, () => again);
  s.history.back();
  await flush();
  s.history.forward();
  await flush();
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads.at(-1), ["replace", `${origin}/b`], "the entry's own address, no new entry");
});

/**
 * withForm puts on the page of s a form submitted in place, whose answer
 * redirects to /b: the destination is fetched in place (a GET). It returns
 * submit() and posted, the paths each POST went to.
 */
const withForm = (t, s) => {
  const originals = { FormData: globalThis.FormData };
  globalThis.FormData = class {
    *[Symbol.iterator]() {
      yield ["Name", "Ann"];
    }
  };
  t.after(() => Object.assign(globalThis, originals));
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  s.doc.body.appendChild(form);
  const posted = [];
  const fetch = async (url) => {
    posted.push(new URL(url).pathname);
    const headers = { "x-templstack-redirect": "/b" };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  start(s.doc.body, {}, { fetch });
  return { posted, submit: () => form.dispatchEvent(new SubmitEvent()) };
};

/**
 * redirectingTo answers a fetch of /r with a redirect answer to /b, every
 * other path with its page.
 */
const redirectingTo = (r) => {
  const path = new URL(r.url).pathname;
  return path === "/r" ? [204, "", "", "", { "X-Templstack-Redirect": "/b", "X-Templstack-Page": testBuild }] : [200, "text/html", path, "", { "X-Templstack-Page": testBuild }];
};

// One that is not ready within the limit loads as a document, a GET of the
// destination: the POST is never sent again.
test("history: a form's redirect whose destination never answers loads the destination as a document, never a second POST", async (t) => {
  const s = await history(t, {
    answer: () => null, // the destination never answers
    before: (window) => Object.setPrototypeOf(window, { dispatchEvent: (event) => window.fire(event.type, event) }),
  });
  const { posted, submit } = withForm(t, s);
  submit();
  await flush();
  assert.equal(posted.length, 1);
  assert.equal(gets(s.requests, "/b"), 1, "the destination fetched in place");
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.equal(posted.length, 1, "no second POST");
});

// The document load goes to the address the preparation had reached: a
// redirect's destination is loaded, the address first asked for (a
// one-time link, say) is not asked again.
test("history: a redirect followed in place to a destination that hangs loads the redirect's destination as a document", async (t) => {
  const s = await history(t, { answer: redirectingTo });
  s.doc.body.appendChild(h("a", { href: "/r", id: "toR" }));
  s.click("toR");
  await flush();
  assert.deepEqual(s.imports, [moduleA], "the destination's code is loading");
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.equal(gets(s.requests, "/r"), 1, "the first address asked once");
});

test("history: a replacing link whose destination hangs replaces the entry with the document load", async (t) => {
  const s = await history(t);
  s.doc.getElementById("to/b").setAttribute("data-templstack-replace", "");
  s.click("to/b");
  await flush();
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["replace", `${origin}/b`]]);
});

// The listener the limit puts on the navigation's signal goes once the
// preparation settles.
test("history: the limit's abort listener goes once the preparation settles", async (t) => {
  const listeners = abortListeners(t);
  const s = await history(t);
  s.click("to/b");
  await flush();
  assert.equal(listeners.live(), 1);
  s.resolve();
  await flush();
  assert.equal(s.path(), "/b");
  assert.equal(listeners.live(), 0);
});

// A page restored from the back-forward cache shows no navigation under
// way (end): the limit of a preparation still pending stops with it, so it
// loads nothing later.
test("history: a page restored from the back-forward cache drops the limit of a pending preparation", async (t) => {
  const s = await history(t);
  s.click("to/b");
  await flush();
  s.window.fire("pageshow", { persisted: true });
  await flush();
  assert.equal(s.timers.live(), 0);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, []);
});

// A back during the wait ends it at once (popped aborts the navigation): the
// limit's timer goes with it and no document is loaded at the limit.
test("history: a back during the wait ends it at once: no document load at the limit, no timer left", async (t) => {
  const s = await history(t);
  s.click("to/c");
  await flush();
  assert.equal(s.path(), "/c");
  s.click("to/b");
  await flush();
  assert.deepEqual(s.imports, [moduleA], "the wait is under way");
  assert.equal(s.timers.live(), 1);
  s.history.back();
  await flush();
  assert.equal(s.path(), "/a", "the entry reached");
  assert.equal(s.timers.live(), 0);
  assert.equal(marked(s.doc), false);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, []);
  assert.equal(gets(s.requests, "/b"), 1);
});

/**
 * withProcedure puts on the page of s a button whose click calls the
 * procedure "p", answered with a 204 that redirects to /b (a procedure's
 * redirect, not a form's). It returns click() and posted, the paths each
 * POST went to.
 */
const withProcedure = (t, s) => {
  const table = { c: [[(p) => async () => { await p.call(); }, "p"]] };
  const button = h("button", { ...on("click", "c.0", ["p"]) });
  s.doc.body.appendChild(button);
  const posted = [];
  const fetch = async (url, init = {}) => {
    posted.push(`${init.method} ${new URL(url).pathname}`);
    const headers = { "x-templstack-redirect": "/b" };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  start(s.doc.body, table, { fetch });
  return { posted, click: () => button.dispatch("click") };
};

// The procedure's POST is sent once; the destination, which hangs, loads as
// a document, a GET.
test("history: a procedure's redirect whose destination hangs loads the destination as a document, the POST sent once", async (t) => {
  const s = await history(t);
  const { posted, click } = withProcedure(t, s);
  click();
  await flush();
  assert.deepEqual(posted, ["POST /_templstack/call/p"]);
  assert.deepEqual(s.imports, [moduleA], "the destination is prepared in place");
  assert.equal(gets(s.requests, "/b"), 1);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.equal(gets(s.requests, "/b"), 1, "no second fetch in place");
  assert.equal(posted.length, 1, "no second POST");
});

// The History driver aborts the navigation it gives up for a document load,
// also a plain server-rendered fetch (no view): a late answer swaps nothing.
test("history: after the limit's document load, the plain fetch of the destination is aborted and a late answer swaps nothing", async (t) => {
  const s = await history(t, { answer: () => null }); // the destination never answers
  s.window.holdUnload = true; // the page stays, as for a 204 or a download
  s.click("to/b");
  await flush();
  const request = s.requests.find((r) => new URL(r.url).pathname === "/b");
  assert.equal(request.aborted, false, "still waited for");
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.equal(request.aborted, true, "the abandoned fetch stops");
  request.respond(200, "text/html", "/b", "", { "X-Templstack-Page": testBuild });
  await flush();
  assert.equal(s.doc.body.getAttribute("class"), "/a", "nothing swapped");
  assert.equal(s.path(), "/a");
});

// ---------------------------------------------------------------------------
// Navigation API driver

for (const precommit of [true, false]) {
  const name = precommit ? "api" : "api without precommit";
  const api = async (t, options = {}) => {
    quiet(t);
    clock(t);
    const timers = limitTimers(t);
    const s = await setupApi(t, { precommit, answer: (r) => [200, "text/html", new URL(r.url).pathname, "", { "X-Templstack-Page": testBuild }], ...options });
    const code = hangingCode(t, s.doc, ["/b"]);
    // A link of the test's to /d, on whatever page is shown.
    const toD = () => s.window.go({ url: "/d", sourceElement: s.doc.body.appendChild(h("a", { href: "/d" })) });
    return { ...s, ...code, timers, toD };
  };

  test(`${name}: a destination whose code module never loads loads as a document after the limit`, async (t) => {
    const s = await api(t);
    s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
    await flush();
    assert.deepEqual(s.imports, [moduleA]);
    mock.timers.tick(prepareLimit - 1);
    await flush();
    assert.deepEqual(s.window.loads, []);
    mock.timers.tick(1);
    await flush();
    assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
    assert.equal(gets(s.requests, "/b"), 1);
    assert.equal(marked(s.doc), false);
  });

  test(`${name}: a second navigation during the wait wins at once; the first leaves no timer`, async (t) => {
    const s = await api(t);
    s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
    await flush();
    s.toD();
    await flush();
    assert.equal(s.path(), "/d");
    assert.equal(s.timers.live(), 0);
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, []);
  });

  test(`${name}: a back to an entry whose page never loads its code reloads that entry after the limit`, async (t) => {
    const s = await api(t);
    s.resolve();
    await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
    await s.toD();
    assert.equal(s.path(), "/d");
    installCode(s.doc, {}, () => Promise.withResolvers().promise); // a new document's loader
    s.window.go({ url: "/b", navigationType: "traverse", key: s.window.entries[1].key, cancelable: false });
    await flush();
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads.at(-1)?.[0], "reload", "the entry reached loads as a document");
  });

  test(`${name}: a redirect followed in place to a destination that hangs loads the redirect's destination as a document`, async (t) => {
    const s = await api(t, { answer: redirectingTo });
    s.window.go({ url: "/r", sourceElement: s.doc.body.appendChild(h("a", { href: "/r" })) });
    await flush();
    assert.deepEqual(s.imports, [moduleA]);
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
    assert.equal(gets(s.requests, "/r"), 1);
  });

  test(`${name}: a replacing navigation whose destination hangs replaces the entry with the document load`, async (t) => {
    const s = await api(t);
    s.window.go({ url: "/b", navigationType: "replace", sourceElement: link(s.doc, "toB") });
    await flush();
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, [["replace", `${origin}/b`]]);
  });

  test(`${name}: a form's redirect whose destination hangs loads the destination as a document, never a second POST`, async (t) => {
    const s = await api(t);
    s.window.dispatchEvent ??= (event) => s.window.fire(event.type, event);
    const { posted, submit } = withForm(t, s);
    submit();
    await flush();
    assert.deepEqual([posted.length, gets(s.requests, "/b")], [1, 1]);
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
    assert.equal(posted.length, 1, "no second POST");
  });

  // The browser's Stop aborts event.signal in the middle of the wait: the
  // wait ends at once. Without a precommit handler the address had changed
  // already, and the page it shows is loaded (abandoned, navigateApi.js), once
  // and at once; nothing is left for the limit to do later.
  test(`${name}: a Stop during the wait ends it at once: no document load at the limit, no timer left`, async (t) => {
    const s = await api(t);
    const controller = new AbortController();
    const pending = s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }, controller);
    await flush();
    assert.deepEqual(s.imports, [moduleA], "the wait is under way");
    assert.equal(s.timers.live(), 1);
    s.window.stop(controller);
    await pending;
    assert.equal(s.timers.live(), 0, "at once");
    await taskEnd(); // the marks end, and the page the address shows is loaded, once the task is over
    await flush();
    assert.equal(marked(s.doc), false);
    const loads = [...s.window.loads];
    assert.deepEqual(loads, precommit ? [] : [["reload", `${origin}/b`]], "at once, or never");
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, loads, "nothing at the limit");
    assert.equal(gets(s.requests, "/b"), 1);
  });

  // A procedure's redirect (go with redirect true after a call's 204): the
  // POST is sent once, the destination, which hangs, loads as a document.
  test(`${name}: a procedure's redirect whose destination hangs loads the destination as a document, the POST sent once`, async (t) => {
    const s = await api(t);
    s.window.dispatchEvent ??= (event) => s.window.fire(event.type, event);
    const { posted, click } = withProcedure(t, s);
    click();
    await flush();
    assert.deepEqual(posted, ["POST /_templstack/call/p"]);
    assert.equal(gets(s.requests, "/b"), 1);
    mock.timers.tick(prepareLimit);
    await flush();
    assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
    assert.equal(gets(s.requests, "/b"), 1, "no second fetch in place");
    assert.equal(posted.length, 1, "no second POST");
  });
}

// ---------------------------------------------------------------------------
// A prefetch of a page the browser renders, taken by the click while its
// view's module still loads (prefetch.viewClaim.test.mjs).

const viewTaken = async (t) => {
  quiet(t);
  const s = await setupView(t, { loaded: false, module: Promise.withResolvers().promise });
  clock(t);
  const timers = limitTimers(t);
  s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById("to/b"), button: 0, pointerType: "mouse" });
  await settleView();
  s.click("to/b");
  await settleView();
  return { ...s, timers };
};

test("a taken prefetch whose view module never loads: the destination loads as a document after the limit", async (t) => {
  const s = await viewTaken(t);
  assert.deepEqual(s.window.loads, []);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(s.methods(), [], "nothing fetched in place");
});

test("a taken prefetch whose view module never loads: a second click wins at once and the first leaves no timer", async (t) => {
  const s = await viewTaken(t);
  s.click("to/c");
  await flush();
  assert.equal(new URL(s.window.location.href).pathname, "/c");
  assert.equal(s.timers.live(), 0);
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, []);
});

// The History driver aborts the navigation it gives up for a document load:
// a preparation still running stops, so a late answer renders nothing and
// prepares no owner that nothing would dispose.
test("history: after the limit's document load, a late answer of the view's request renders nothing", async (t) => {
  quiet(t);
  const s = await setupView(t, { post: (path) => (path === "/a" ? false : undefined) }); // the request of /a waits
  clock(t);
  s.window.holdUnload = true; // the page stays, as for a 204 or a download
  const renders = viewRegion.seen.length;
  const shown = () => s.doc.querySelector("h1").getAttribute("class"); // the region's page
  assert.equal(shown(), "/b");
  s.click("to/a");
  await settleView();
  const request = s.requests.at(-1);
  assert.equal(request.init.method, "POST");
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, [["assign", `${origin}/a`]]);
  assert.equal(request.aborted, true, "the abandoned preparation stops");
  request.respond(200, "text/html", "view /a", "", { "X-Templstack-View": "1", "X-Templstack-Page": testBuild });
  await flush();
  assert.equal(viewRegion.seen.length, renders, "nothing rendered");
  assert.equal(shown(), "/b", "nothing swapped");
});
