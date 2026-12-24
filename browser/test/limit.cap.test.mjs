// The test-only cap of every time limit (policy.js capLimits, set from the
// page's data-templstack-timecap): no limit timer waits longer than the cap,
// a shorter declared limit still holds, ui.NoLimit stays unlimited, and a
// capped timer fails as the uncapped one does. Without the option, or with a
// malformed one, nothing changes.
//
// | request                                           | with a cap of 250 ms (capMs)           |
// |---------------------------------------------------|----------------------------------------|
// | procedure call, shard, resource, form             | timeout at 250 ms, declared or not     |
// | declared 100 ms                                   | timeout at 100 ms                      |
// | declared no limit (0)                             | no timer                               |
// | submission with files, no progress                | timeout at 250 ms, at every restart    |
// | direct-upload hook                                | its file fails at 250 ms               |
// | code import                                       | timeout at 250 ms                      |
// | cap 0, -1, 1.5, "200", 2^31                       | none, one console error                |
// | no option                                         | the 30 s default                       |
// | start-up under the page's option                  | its code module fails at 250 ms      |
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { capLimits, timeLimit } from "../policy.js";
import { boot } from "../runtime.js";
import { codeLimit, installCode } from "../code.js";
import { createRefresh } from "../navigateRefresh.js";
import { prepareLimit } from "../navigatePending.js";
import { runtimeUrl } from "../ownScript.js";
import { bindForm, form } from "../form.js";
import { uploadFetch } from "../upload.js";
import { uploadFailed } from "../formDirect.js";
import { createOwner } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { captureErrors, reactive, releaseEach, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { button, click, page0, posts, resourcePage, text } from "./resourceFake.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { timers } from "./limitFake.mjs";
import "./fakeDomExtra.mjs"; // the scrolling element

releaseEach();

// 250, not 200: the busy mark of a pending request waits 200 ms (busy.js),
// which the counts of timers would meet.
const capMs = 250;

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

// cap sets the cap for the rest of the test, and lifts it after.
const cap = (t, ms) => {
  capLimits(ms);
  t.after(() => capLimits(null));
};

const timedOut = (kind, name) => ({ kind, name, status: 0, reason: "timeout" });

// 1. The four kinds whose requests a declaration limits -------------------

const procedureTable = { c: [[(p) => async () => { await p.call(); }, "p"]] };

// Each kind's open(t, declared) binds a page whose request is under way, with
// the declaration's limit (undefined: none declared, 0: ui.NoLimit), and
// returns its templstack:error events.
const kinds = [
  {
    kind: "procedure",
    name: "app.save",
    open: async (t, declared) => {
      captureErrors(t);
      const entry = declared === undefined ? "app.save" : ["app.save", "overlap", declared];
      const click = h("button", on("click", "c.0", [entry]));
      const doc = realEvents(makeDocument(click));
      withWindow(doc);
      const events = [];
      doc.addEventListener("templstack:error", (e) => events.push(e.detail));
      start(doc, procedureTable, { fetch: fakeFetch(null).fetch });
      click.dispatch("click");
      await flush();
      return events;
    },
  },
  {
    kind: "shard",
    name: "stats",
    open: async (t, declared) => {
      const words = declared === undefined ? ["defer"] : ["defer", `limit=${declared}`];
      const doc = realEvents(makeDocument(...shard("stats", "1", words, [], h("p", {}, "old"))));
      withWindow(doc);
      const events = [];
      doc.addEventListener("templstack:error", (e) => events.push(e.detail));
      start(doc, {}, { fetch: fakeFetch(null).fetch });
      await flush();
      return events;
    },
  },
  {
    kind: "resource",
    name: posts,
    open: async (t, declared) => {
      const entry = declared === undefined ? posts : [posts, `limit=${declared}`];
      const p = resourcePage(t, () => [text("c.0", [entry, page0()], "first"), text("c.1", [entry], "idle"), text("c.2", [entry], ""), button("c.13", [page0()])], { r: [[entry, ["1"], "t", "first"]] });
      click(p);
      await flush();
      return p.failures;
    },
  },
  {
    kind: "form",
    name: "add",
    open: async (t, declared) => (await formPage(t, declared === undefined ? '["add"]' : `["add",0,"",[],[],[],[],${declared}]`)).failures,
  },
];

const ofKind = (name) => kinds.find((k) => k.kind === name);

for (const { kind, name, open } of kinds) {
  test(`${kind}: under a cap a request without a declared limit fails with timeout at 250 ms, not before`, async (t) => {
    const clockOf = timers(t);
    cap(t, capMs);
    const events = await open(t, undefined);
    assert.equal(clockOf.live(capMs), 1, "one timer, of the cap");
    assert.equal(clockOf.live(timeLimit), 0);
    await tick(capMs - 1);
    assert.deepEqual(events, []);
    await tick(1);
    assert.deepEqual(events, [timedOut(kind, name)]);
    assert.equal(clockOf.live(capMs), 0);
  });

  test(`${kind}: a declared limit of 5000 is capped to the cap`, async (t) => {
    const clockOf = timers(t);
    cap(t, capMs);
    const events = await open(t, 5000);
    assert.equal(clockOf.live(capMs), 1);
    await tick(capMs - 1);
    assert.deepEqual(events, []);
    await tick(1);
    assert.deepEqual(events, [timedOut(kind, name)]);
  });

  test(`${kind}: a declared limit of 100 under a cap still fails at 100 ms`, async (t) => {
    const clockOf = timers(t);
    cap(t, capMs);
    const events = await open(t, 100);
    assert.equal(clockOf.live(100), 1);
    await tick(99);
    assert.deepEqual(events, []);
    await tick(1);
    assert.deepEqual(events, [timedOut(kind, name)]);
  });

  test(`${kind}: a declared no limit stays unlimited under a cap`, async (t) => {
    const clockOf = timers(t);
    cap(t, capMs);
    const events = await open(t, 0);
    assert.equal(clockOf.live(capMs) + clockOf.live(timeLimit), 0, "no limit timer armed");
    await tick(10 * 60_000);
    assert.deepEqual(events, []);
  });

  test(`${kind}: without the option the default 30 s holds`, async (t) => {
    const clockOf = timers(t);
    const events = await open(t, undefined);
    assert.equal(clockOf.live(timeLimit), 1);
    await tick(timeLimit - 1);
    assert.deepEqual(events, []);
    await tick(1);
    assert.deepEqual(events, [timedOut(kind, name)]);
  });
}

for (const bad of [0, -1, 1.5, "200", 2 ** 31]) {
  test(`a malformed cap, ${JSON.stringify(bad)}, caps nothing and logs once`, async (t) => {
    const clockOf = timers(t);
    const errors = captureErrors(t);
    capLimits(bad);
    t.after(() => capLimits(null));
    const events = await ofKind("shard").open(t, undefined);
    assert.equal(errors.length, 1, "one console error");
    assert.equal(clockOf.live(timeLimit), 1, "the default timer");
    await tick(timeLimit);
    assert.deepEqual(events, [timedOut("shard", "stats")]);
  });
}

test("the largest cap, 2^31-1, caps nothing a limit reaches", async (t) => {
  const clockOf = timers(t);
  cap(t, 2 ** 31 - 1);
  await ofKind("shard").open(t, undefined);
  assert.equal(clockOf.live(timeLimit), 1);
});

// 2. A submission with files ----------------------------------------------

class CountingFormData {
  [Symbol.iterator]() {
    return [["Title", "Holiday"]][Symbol.iterator]();
  }
}

/**
 * formPage binds the form of marker, whose requests wait for an answer and
 * reject when aborted (through replaces that fetch), and records
 * templstack:error in failures.
 */
const formPage = async (t, marker, through = null) => {
  const original = globalThis.FormData;
  globalThis.FormData = CountingFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Title", value: "Holiday" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/add");
  const requests = [];
  const waiting = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    requests.push({ url, init, respond: (status) => resolve(new Response(null, { status })) });
    return promise;
  };
  const fetch = through ?? waiting;
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
  const handle = form([JSON.parse(marker)[0], {}], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  el.dispatchEvent(new SubmitEvent());
  await flush();
  return { handle, requests, failures };
};

test("files: a submission with no upload progress fails at the cap, and each progress restarts a capped timer", async (t) => {
  const clockOf = timers(t);
  cap(t, capMs);
  const p = await formPage(t, '["upload",8388608]');
  assert.equal(clockOf.live(capMs), 1, "the 60 s stall is capped");
  const { init } = p.requests[0];
  await tick(capMs - 100);
  init.onProgress(10, 100);
  assert.equal(clockOf.live(capMs), 1, "a progress arms the cap again, not 60 s");
  assert.equal(clockOf.live(60_000), 0);
  await tick(capMs - 100);
  assert.deepEqual(p.failures, [], "before the cap after the progress");
  await tick(100);
  assert.deepEqual(p.failures, [timedOut("form", "upload")]);
  assert.equal(init.signal.aborted, true);
});

test("files: the answer's wait once the body is sent is capped too", async (t) => {
  const clockOf = timers(t);
  cap(t, capMs);
  const p = await formPage(t, '["upload",8388608]');
  const { init } = p.requests[0];
  init.onProgress(100, 100);
  init.onSent();
  assert.equal(clockOf.live(capMs), 1);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(capMs - 1);
  assert.deepEqual(p.failures, []);
  await tick(1);
  assert.deepEqual(p.failures, [timedOut("form", "upload")]);
});

// 3. A direct-upload hook -------------------------------------------------

test("a direct-upload hook that never answers fails its file at the cap", async (t) => {
  const clockOf = timers(t);
  cap(t, capMs);
  const original = globalThis.FormData;
  globalThis.FormData = class {
    [Symbol.iterator]() {
      return [["Cover", new File([new Uint8Array(4)], "a.png", { type: "image/png" })]][Symbol.iterator]();
    }
  };
  t.after(() => {
    globalThis.FormData = original;
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const marker = '["post",0,"",["Cover"]]';
  const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Cover", type: "file" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/post");
  const fetch = (url, init) => {
    const word = new URL(url).searchParams.get("_upload");
    if (word !== "begin") return Promise.resolve(new Response(null, { status: 204 }));
    const { promise, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason));
    return promise;
  };
  const owner = createOwner(new Map());
  t.after(() => owner.dispose());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch, loadFetch: fetch };
  const post = form(["post", {}], ctx);
  bindForm(el, marker, ctx);
  const failures = [];
  doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  el.dispatchEvent(new SubmitEvent());
  await flush();
  assert.equal(clockOf.live(capMs), 1);
  assert.equal(clockOf.live(timeLimit), 0);
  await tick(capMs - 1);
  assert.deepEqual([post.pending(), failures], [true, []]);
  await tick(1);
  assert.deepEqual([post.pending(), post.failed(), post.error("Cover"), failures], [false, "", uploadFailed, []]);
});

// 4. A shard answer's code modules ---------------------------------------

const moduleA = `code-${"a".repeat(24)}.js`;

// answerPage is a page whose deferred shard (no limit of its own) gets an
// answer that names moduleA, whose import settles when imported.resolve()
// is called; it returns the document's templstack:error events.
const answerPage = async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const answer = `<p>new</p><!--ts= {"m":["${moduleA}"]}-->`;
  const doc = realEvents(makeDocument(comment("ts# panel 1 defer limit=0 []"), "loading", comment("/ts#")));
  doc.fragments.set(answer, () => [h("p", {}, ...reactive("aaaa.0", [], "new")), comment(`ts= {"m":["${moduleA}"]}`)]);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(`${e.detail.reason} ${e.detail.status}`));
  const imported = Promise.withResolvers();
  installCode(doc, {}, () => imported.promise);
  start(doc, {}, { fetch });
  await flush();
  requests[0].respond(200, "text/html", answer);
  await flush();
  return { events, doc, imported };
};

test("a shard answer's wait for a module that takes 1000 ms fails with timeout at the cap, its message naming it", async (t) => {
  const clockOf = timers(t);
  cap(t, capMs);
  const { events, doc, imported } = await answerPage(t);
  assert.equal(clockOf.live(capMs), 1);
  assert.equal(clockOf.live(codeLimit), 0);
  await tick(capMs - 1);
  assert.deepEqual(events, []);
  await tick(1);
  assert.deepEqual(events, ["timeout 0"]);
  assert.equal(doc.textContent, "loading");
  imported.resolve({ default: {} });
});

test("a shard answer's wait without the cap is the 30 s", async (t) => {
  const clockOf = timers(t);
  const { events } = await answerPage(t);
  assert.equal(clockOf.live(codeLimit), 1);
  await tick(codeLimit);
  assert.deepEqual(events, ["timeout 0"]);
});

// 5. Start-up and the page refresh are never capped -------------------------

const codeModule = `code-${"c".repeat(24)}.js`;

const startPage = (attributes) => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1", ...attributes })),
        h("body", {}, comment('ts$ a.0 [[0,"t","x"]]'), "x", comment("/ts$"), comment(`ts= {"m":["${codeModule}"]}`)),
      ),
    ),
  );
  const storage = new Map();
  const view = { reloads: 0, location: { href: "https://site.test/", reload: () => view.reloads++ }, sessionStorage: { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) } };
  doc.defaultView = view;
  return doc;
};

// slowLoad serves every module at once but the code module, which settles
// when module.resolve() is called.
const slowLoad = () => {
  const module = Promise.withResolvers();
  const load = async (name) => {
    if (name === codeModule) return module.promise;
    if (name === "exprs.js") return { default: { a: [[(s) => s.get(), ["st"]]] } };
    if (name === "pages.js") return { default: [] };
    return { install: () => {}, register: () => {} };
  };
  return { load, module };
};

test("start-up reads the page's data-templstack-timecap once, and its module that takes 1000 ms still binds normally", async (t) => {
  const clockOf = timers(t);
  captureErrors(t);
  t.mock.method(globalThis, "fetch", async () => {
    throw new TypeError("network");
  });
  t.after(() => capLimits(null));
  const doc = startPage({ "data-templstack-timecap": String(capMs) });
  const { load, module } = slowLoad();
  const booted = boot(doc, load);
  await flush();
  assert.equal(clockOf.live(capMs), 0, "no capped timer");
  assert.equal(clockOf.live(codeLimit), 1, "start-up waits its own 30 s");
  await tick(1000);
  assert.equal(doc.defaultView.reloads, 0, "no reload");
  module.resolve({ default: { m: 1 } });
  await flush();
  assert.notEqual(await booted, null, "bound");
});

for (const attributes of [{}, { "data-templstack-timecap": "abc" }, { "data-templstack-timecap": "0" }, { "data-templstack-timecap": "1.5" }]) {
  test(`start-up with the attributes ${JSON.stringify(attributes)} caps nothing and a malformed option logs once`, async (t) => {
    timers(t);
    const errors = captureErrors(t);
    t.after(() => capLimits(null));
    boot(startPage(attributes), slowLoad().load).catch(() => {});
    await flush();
    assert.equal(errors.length, Object.keys(attributes).length);
  });
}

/**
 * refresher returns createRefresh's refresh of a fake page whose fetch
 * answers when fetched.resolve() is called; reloads records the document
 * loads it falls back to.
 */
const refresher = (t) => {
  const doc = makeDocument(h("html", {}, h("body", {})));
  withWindow(doc, "http://localhost/list");
  const reloads = [];
  const shown = [];
  t.mock.method(console, "warn", () => {});
  const fetched = Promise.withResolvers();
  const steps = {
    busy: () => false,
    active: () => true,
    begin() {},
    end() {},
    fetchPage: () => fetched.promise,
    parse: async () => ({}),
    show: (page) => shown.push(page),
    announce() {},
    reload: (options) => {
      reloads.push(options);
      return true;
    },
  };
  return { ...createRefresh(doc, steps), reloads, shown, fetched };
};

test("a page refresh whose answer takes 1000 ms completes in place under the cap, and past navigation's own limit loads the document", async (t) => {
  const clockOf = timers(t);
  cap(t, capMs);
  const r = refresher(t);
  r.refresh();
  await flush();
  assert.equal(clockOf.live(capMs), 0, "no capped timer");
  assert.equal(clockOf.live(prepareLimit), 1);
  await tick(1000);
  assert.deepEqual(r.reloads, []);
  r.fetched.resolve({});
  await flush();
  assert.deepEqual([r.shown.length, r.reloads], [1, []]);
  const late = refresher(t);
  late.refresh();
  await flush();
  await tick(prepareLimit);
  assert.deepEqual(late.reloads, [{ ask: true }]);
});
