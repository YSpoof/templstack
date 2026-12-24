// The rest of the test-only cap of the limit timers (limit.cap.test.mjs):
// a direct upload's part stall, which script elements announce the cap, the
// values it accepts, and that a capped timeout is never sent again.
//
// | group                                    | what is pinned                                                        |
// |------------------------------------------|-----------------------------------------------------------------------|
// | a. direct upload, part without progress  | tried again as uncapped: aborted at the cap, not at 60 s; progress    |
// |    under a cap of 250                    | re-arms it; after the tries the field fails, the begun are aborted    |
// | b. which elements are read               | only script[src] elements whose src is the runtime's (ownScript.js    |
// |                                          | ownScripts); two that disagree cap nothing and log nothing            |
// | c. the value                             | only whole ms from 1 to 2^31-1; others cap nothing, one console error |
// | d. after a capped timeout                | no request of the kind is sent again, 60 s later either               |
//
// The value " 250" fails today: ownScript.js readTimeCap reads it with Number,
// which trims it, so it caps at 250 instead of capping nothing with one
// console error.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { capLimits } from "../policy.js";
import { boot } from "../runtime.js";
import { readTimeCap, runtimeUrl } from "../ownScript.js";
import { bindForm, form } from "../form.js";
import { directLimits, uploadFailed } from "../formDirect.js";
import { createOwner } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { captureErrors, releaseEach, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { button, click, page0, posts, resourcePage, text } from "./resourceFake.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { timers } from "./limitFake.mjs";

releaseEach();

const capMs = 250;
const defaultLimit = 30_000;

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

const timedOut = (kind, name) => ({ kind, name, status: 0, reason: "timeout" });

// a. A direct upload's part stall -------------------------------------------

/**
 * uploadPage binds the form "post" with direct uploads of one file of one
 * part, through a fake server whose hooks answer at once and whose part
 * requests wait for the abort of their signal. puts are the part requests'
 * inits, hooks the hook words sent, errors the console errors.
 */
const uploadPage = async (t) => {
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
  const puts = [];
  const hooks = [];
  const json = (body) => new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } });
  const fetch = (url, init) => {
    const word = new URL(url).searchParams.get("_upload");
    if (word === null && init.method === "PUT") {
      const { promise, reject } = Promise.withResolvers();
      init.signal.addEventListener("abort", () => reject(init.signal.reason), { once: true });
      puts.push(init);
      return promise;
    }
    if (word === null) return Promise.resolve(new Response(null, { status: 204, headers: { "X-Templstack-Stay": "1" } }));
    hooks.push({ word, body: JSON.parse(init.body) });
    switch (word) {
      case "begin":
        return Promise.resolve(json({ token: "begun:a", partSize: 4, parts: 1, urls: ["https://store.test/a/1"], header: {}, collect: "", signs: false }));
      case "complete":
        return Promise.resolve(json({ stored: "stored:a", expires: Math.floor(Date.now() / 1000) + 86400 }));
      default:
        return Promise.resolve(new Response(null, { status: 204 }));
    }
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
  return { post, puts, hooks, failures };
};

test("a part without progress is aborted at the cap, not at 60 s, and tried again as uncapped", async (t) => {
  const clockOf = timers(t);
  const errors = captureErrors(t);
  capLimits(capMs);
  t.after(() => capLimits(null));
  const p = await uploadPage(t);
  assert.equal(p.puts.length, 1);
  assert.equal(clockOf.live(capMs), 1, "one stall timer, of the cap");
  assert.equal(clockOf.live(directLimits.stallMs), 0, "none of 60 s");
  await tick(capMs - 1);
  assert.equal(p.puts[0].signal.aborted, false, "not before the cap");
  await tick(1);
  assert.equal(p.puts[0].signal.aborted, true, "at the cap");
  // The waits before each try again (1000, 2000, 4000 ms) are not limits:
  // 250 + 1000 + 250 + 2000 + 250 + 4000 + 250 = 8000 ms in all.
  await tick(directLimits.waits[0] - 1);
  assert.equal(p.puts.length, 1);
  await tick(1);
  assert.equal(p.puts.length, 2, "the second try, after the first wait");
  assert.equal(clockOf.live(capMs), 1, "its stall timer is capped too");
  await tick(capMs);
  assert.equal(p.puts[1].signal.aborted, true);
  await tick(directLimits.waits[1]);
  assert.equal(p.puts.length, 3);
  await tick(capMs);
  assert.equal(p.puts[2].signal.aborted, true);
  await tick(directLimits.waits[2]);
  assert.deepEqual([p.post.pending(), p.puts.length], [true, 4], "pending until the last try's stall");
  await tick(capMs - 1);
  assert.equal(p.post.pending(), true);
  await tick(1);
  assert.deepEqual([p.post.pending(), p.post.error("Cover"), p.puts.length], [false, uploadFailed, 4]);
  assert.ok(
    p.puts.every((init) => init.signal.aborted),
    "every try aborted",
  );
  assert.deepEqual(
    p.hooks.filter((r) => r.word === "abort").map((r) => r.body),
    [{ tokens: ["begun:a"] }],
    "the uploads begun are aborted at the server",
  );
  assert.deepEqual(p.hooks.map((r) => r.word), ["begin", "abort"], "no complete");
  assert.deepEqual(errors, []);
  await tick(2 * defaultLimit);
  assert.equal(p.puts.length, 4, "nothing sent again");
  assert.equal(clockOf.all(), 0, "no timer left");
});

test("a part with progress every 200 ms is not aborted; the cap counts from its last progress", async (t) => {
  const clockOf = timers(t);
  capLimits(capMs);
  t.after(() => capLimits(null));
  const p = await uploadPage(t);
  const [init] = p.puts;
  for (let i = 0; i < 10; i++) {
    await tick(200);
    init.onProgress(i + 1, 40);
  }
  assert.deepEqual([init.signal.aborted, p.puts.length, p.post.pending()], [false, 1, true], "2 s with progress, past 250 ms without");
  assert.equal(clockOf.live(capMs), 1, "one timer, of the cap, armed again by each progress");
  assert.equal(clockOf.live(directLimits.stallMs), 0);
  await tick(capMs - 1);
  assert.equal(init.signal.aborted, false);
  await tick(1);
  assert.equal(init.signal.aborted, true, "250 ms after the last progress");
});

test("without a cap a part keeps its 60 s", async (t) => {
  const clockOf = timers(t);
  const p = await uploadPage(t);
  assert.equal(clockOf.live(directLimits.stallMs), 1);
  await tick(directLimits.stallMs - 1);
  assert.equal(p.puts[0].signal.aborted, false);
  await tick(1);
  assert.equal(p.puts[0].signal.aborted, true);
});

// b. Which script elements announce the cap -------------------------------

// scripts bind with the runtime's own src: ownScript.js ownScripts keeps the
// elements of the document that match the CSS selector script[src] and whose
// src, resolved against the document's address or its base, is the runtime's
// URL without its query. ownScript.js soleAnnouncement then takes the one value
// the own elements carry, null when none or two values differ.
const own = (attributes = {}) => h("script", { type: "module", src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1", ...attributes });
const cap = (value) => ({ "data-templstack-timecap": value });

const pageOf = (head, body = []) => {
  const doc = realEvents(withToken(makeDocument(h("html", {}, h("head", {}, ...head), h("body", {}, ...body, ...shard("stats", "1", ["defer"], [], h("p", {}, "old")))))));
  const storage = new Map();
  doc.defaultView = { reloads: 0, location: { href: "https://site.test/", reload() {} }, sessionStorage: { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) } };
  return doc;
};

const load = async (name) => {
  if (name === "exprs.js") return { default: {} };
  if (name === "pages.js") return { default: [] };
  return { install: () => {}, register: () => {} };
};

// hanging replaces fetch with one that waits for the abort of its signal and
// returns the urls asked.
const hanging = (t) => {
  const urls = [];
  t.mock.method(globalThis, "fetch", (url, init) => {
    urls.push(String(url));
    const { promise, reject } = Promise.withResolvers();
    init?.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    return promise;
  });
  return urls;
};

/**
 * bootShard starts the runtime on doc, whose deferred shard "stats" has a
 * request under way, and returns the shard's timeout events and the console
 * errors at the end of start-up (the shard's own failure logs one later).
 */
const bootShard = async (t, doc) => {
  const errors = captureErrors(t);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  t.after(() => capLimits(null));
  hanging(t);
  const booted = boot(doc, load);
  await flush();
  assert.notEqual(await booted, null);
  return { events, atBoot: errors.slice() };
};

// capped and uncapped return the console errors written by start-up.
const capped = async (t, doc) => {
  const { events, atBoot } = await bootShard(t, doc);
  await tick(capMs - 1);
  assert.deepEqual(events, []);
  await tick(1);
  assert.deepEqual(events, [timedOut("shard", "stats")], "at the cap");
  return atBoot;
};

const uncapped = async (t, doc) => {
  const { events, atBoot } = await bootShard(t, doc);
  await tick(capMs);
  assert.deepEqual(events, [], "nothing at the cap");
  await tick(defaultLimit - capMs - 1);
  assert.deepEqual(events, [], "nothing before 30 s");
  await tick(1);
  assert.deepEqual(events, [timedOut("shard", "stats")], "the 30 s default");
  return atBoot;
};

// [title, head scripts, body scripts]
const disagreeing = [
  ["the runtime's own 250 beside another own script element with 9", [own(cap("250")), own(cap("9"))], []],
  ["the reverse: 9 first, the runtime's own 250 after", [own(cap("9")), own(cap("250"))], []],
  ["the runtime's own without the attribute beside an injected own script element with 1", [own(), own(cap("1"))], []],
  ["the runtime's own 250 beside an injected one with 1 in the body", [own(cap("250"))], [own(cap("1"))]],
];

for (const [title, head, body] of disagreeing) {
  test(`announcements that disagree cap nothing and log nothing: ${title}`, async (t) => {
    timers(t);
    const doc = pageOf(head, body);
    assert.equal(readTimeCap(doc), null, "read as none");
    assert.deepEqual(await uncapped(t, doc), [], "no console error at start-up");
  });
}

test("announcements that agree cap", async (t) => {
  timers(t);
  const doc = pageOf([own(cap("250")), own(cap("250"))]);
  assert.equal(readTimeCap(doc), 250);
  assert.deepEqual(await capped(t, doc), []);
});

// notRead are elements that carry data-templstack-timecap and are not read:
// ownScript.js ownScripts' selector script[src] is a script with a src, and the
// src names the runtime's URL, on this origin, query apart.
const notRead = [
  ["a div element with the runtime's src", () => h("div", { src: runtimeUrl, ...cap("9") })],
  ["a link element with the runtime's src", () => h("link", { src: runtimeUrl, ...cap("9") })],
  ["a script element without a src (an inline script)", () => h("script", { type: "module", ...cap("9") })],
  ["a script element of another file", () => h("script", { type: "module", src: "/_templstack/other.js", ...cap("9") })],
  ["a script element of the runtime's path on another origin", () => h("script", { type: "module", src: `https://elsewhere.test${new URL(runtimeUrl).pathname}`, ...cap("9") })],
  ["a script element of the runtime's path under another prefix", () => h("script", { type: "module", src: `/sub${new URL(runtimeUrl).pathname}`, ...cap("9") })],
];

for (const [title, element] of notRead) {
  test(`not read, so it does not disagree with the runtime's 250: ${title}`, async (t) => {
    timers(t);
    const doc = pageOf([own(cap("250")), element()]);
    assert.equal(readTimeCap(doc), 250);
    assert.deepEqual(await capped(t, doc), []);
  });

  test(`not read, so it sets no cap either: ${title}`, async (t) => {
    timers(t);
    const doc = pageOf([own(), element()]);
    assert.equal(readTimeCap(doc), null);
    assert.deepEqual(await uncapped(t, doc), []);
  });
}

test("the runtime's src with a query counts as own: an element of it that disagrees caps nothing", async (t) => {
  timers(t);
  const doc = pageOf([own(cap("250")), own({ src: `${runtimeUrl}?v=2`, ...cap("9") })]);
  assert.equal(readTimeCap(doc), null);
  assert.deepEqual(await uncapped(t, doc), []);
});

test("the script's type is not looked at: a script of another type with the runtime's src counts as own", () => {
  const doc = pageOf([own(cap("250")), own({ type: "text/plain", ...cap("9") })]);
  assert.equal(readTimeCap(doc), null);
});

// c. The value ----------------------------------------------------------------

const malformed = ["", "abc", "1.5", "0", "-5", " 250", "250ms", "2147483648"];

for (const value of malformed) {
  test(`data-templstack-timecap=${JSON.stringify(value)} caps nothing and logs one console error`, async (t) => {
    timers(t);
    const atBoot = await uncapped(t, pageOf([own(cap(value))]));
    assert.equal(atBoot.length, 1, "one console error");
    assert.match(String(atBoot[0][0]), /^templstack: the time-limit cap .* is not whole milliseconds from 1 to 2147483647; nothing is capped$/);
  });
}

for (const value of ["250", "2147483647"]) {
  test(`data-templstack-timecap=${JSON.stringify(value)} caps, with no console error`, async (t) => {
    timers(t);
    const doc = pageOf([own(cap(value))]);
    assert.equal(readTimeCap(doc), Number(value));
    const { events, atBoot } = await bootShard(t, doc);
    assert.deepEqual(atBoot, []);
    // 2^31-1 is above the 30 s default, which then holds.
    const waits = Math.min(Number(value), defaultLimit);
    await tick(waits - 1);
    assert.deepEqual(events, []);
    await tick(1);
    assert.deepEqual(events, [timedOut("shard", "stats")]);
  });
}

// d. Nothing is sent again after a capped timeout -------------------------

const procedureTable = { c: [[(p) => async () => { await p.call(); }, "p"]] };

const counting = {
  procedure: {
    name: "app.save",
    open: async (t) => {
      captureErrors(t);
      const { fetch, requests } = fakeFetch(null);
      const click = h("button", on("click", "c.0", ["app.save"]));
      const doc = realEvents(makeDocument(click));
      withWindow(doc);
      const events = [];
      doc.addEventListener("templstack:error", (e) => events.push(e.detail));
      start(doc, procedureTable, { fetch });
      click.dispatch("click");
      await flush();
      return { events, sent: () => requests.length };
    },
  },
  shard: {
    name: "stats",
    open: async (t) => {
      const { fetch, requests } = fakeFetch(null);
      const doc = realEvents(makeDocument(...shard("stats", "1", ["defer"], [], h("p", {}, "old"))));
      withWindow(doc);
      const events = [];
      doc.addEventListener("templstack:error", (e) => events.push(e.detail));
      start(doc, {}, { fetch });
      await flush();
      return { events, sent: () => requests.length };
    },
  },
  resource: {
    name: posts,
    open: async (t) => {
      const p = resourcePage(t, () => [text("c.0", [posts, page0()], "first"), text("c.1", [posts], "idle"), text("c.2", [posts], ""), button("c.13", [page0()])], { r: [[posts, ["1"], "t", "first"]] });
      click(p);
      await flush();
      return { events: p.failures, sent: () => p.requests.length };
    },
  },
  form: {
    name: "add",
    open: async (t) => {
      const original = globalThis.FormData;
      globalThis.FormData = class {
        [Symbol.iterator]() {
          return [["Title", "Holiday"]][Symbol.iterator]();
        }
      };
      t.after(() => {
        globalThis.FormData = original;
      });
      const marker = '["add"]';
      const el = h("form", { method: "post", "data-ts-form": marker }, h("input", { name: "Title", value: "Holiday" }));
      const doc = makeDocument(h("html", {}, h("body", {}, el)));
      const view = withWindow(doc, "http://localhost/add");
      const requests = [];
      const fetch = (url, init) => {
        const { promise, reject } = Promise.withResolvers();
        init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
        requests.push(url);
        return promise;
      };
      const owner = createOwner(new Map());
      t.after(() => owner.dispose());
      const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, fetch), view, fetch };
      form(["add", {}], ctx);
      bindForm(el, marker, ctx);
      const events = [];
      doc.addEventListener("templstack:error", (e) => events.push(e.detail));
      el.dispatchEvent(new SubmitEvent());
      await flush();
      return { events, sent: () => requests.length };
    },
  },
};

for (const [kind, { name, open }] of Object.entries(counting)) {
  test(`${kind}: after its capped timeout no request is sent again for the next 60 s`, async (t) => {
    timers(t);
    capLimits(capMs);
    t.after(() => capLimits(null));
    const page = await open(t);
    const sent = page.sent();
    assert.ok(sent >= 1, "the request is under way");
    await tick(capMs);
    assert.deepEqual(page.events, [timedOut(kind, name)]);
    assert.equal(page.sent(), sent, "none at the timeout");
    for (let i = 0; i < 60; i++) await tick(1000);
    assert.equal(page.sent(), sent, "none in the next 60 s");
    assert.equal(page.events.length, 1, "one event only");
  });
}
