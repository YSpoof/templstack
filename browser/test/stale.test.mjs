// A page of another build (add-build-check): the build on runtime requests,
// the reload once, its loop stop.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { staleAnswer, staleFetch, staleText } from "../stale.js";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../bind.js";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

const runtimeInit = { method: "POST", headers: { "Content-Type": "application/json", "X-Templstack-Request": "1" } };

// fakeView is a window with a location that counts reloads and a session
// storage (null: none).
const fakeView = (storage = new Map()) => ({
  reloads: 0,
  location: {
    reload() {
      this.owner.reloads++;
    },
  },
  sessionStorage:
    storage === null
      ? null
      : { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)), removeItem: (key) => storage.delete(key) },
});
const view = (storage) => {
  const v = fakeView(storage);
  v.location.owner = v;
  return v;
};

// going reloads view and reports that the page goes.
const going = (v) => async () => (v.location.reload(), true);

const answer = (status, build = null) => ({ status, headers: { get: (name) => (name === "X-Templstack-Page" ? build : null) } });

const captureErrors = (t) => {
  const calls = [];
  const original = console.error;
  console.error = (...args) => calls.push(args);
  t.after(() => {
    console.error = original;
  });
  return calls;
};

// Scenario "Procedure call": the build on runtime requests only.
test("runtime requests carry the page's build; other requests do not", async () => {
  const sent = [];
  const v = view();
  const fetch = staleFetch(async (url, init) => (sent.push(init.headers ?? {}), answer(200)), "b1", v, going(v));
  await fetch("/_templstack/call/x", runtimeInit);
  await fetch("/other", { headers: { Accept: "text/html" } });
  await fetch("/plain");
  assert.equal(sent[0]["X-Templstack-Page"], "b1");
  assert.equal(sent[0]["X-Templstack-Request"], "1");
  assert.equal(sent[1]["X-Templstack-Page"], undefined);
  assert.equal(sent[2]["X-Templstack-Page"], undefined);
  const none = [];
  await staleFetch(async (url, init) => (none.push(init.headers), answer(200)), null, v, going(v))("/_templstack/call/x", runtimeInit);
  assert.equal(none[0]["X-Templstack-Page"], undefined, "a page without a build sends none");
});

// Scenario "Deploy while the page is open".
test("a 412 of another build reloads once and leaves the request unsettled", async () => {
  const v = view();
  const fetch = staleFetch(async () => answer(412, "b2"), "b1", v, going(v));
  let settled = false;
  fetch("/_templstack/call/x", runtimeInit).then(
    () => (settled = true),
    () => (settled = true),
  );
  await settle();
  assert.equal(v.reloads, 1);
  assert.equal(settled, false);
});

test("a 412 of the page's own build or without a build is handed on", async () => {
  const v = view();
  for (const build of ["b1", null]) {
    const response = await staleFetch(async () => answer(412, build), "b1", v, going(v))("/_templstack/call/x", runtimeInit);
    assert.equal(response.status, 412);
  }
  assert.equal(v.reloads, 0);
});

// Scenario "Old page served again", and no sessionStorage.
// A rolling deploy behind a load balancer: each new page meets a server of
// the other build. No more than two reloads within a minute, whatever the
// builds; then the request fails as stale, reported once.
test("no reload loop: at most two reloads within a minute, whatever the builds", async (t) => {
  const errors = captureErrors(t);
  const storage = new Map();
  const loads = [];
  for (const [page, server] of [["b1", "b2"], ["b2", "b1"], ["b1", "b2"]]) {
    const v = view(storage);
    const fetch = staleFetch(async () => answer(412, server), page, v, going(v));
    const settled = Promise.race([fetch("/_templstack/shard/x", runtimeInit), settle().then(() => "pending")]);
    loads.push([await settled, v.reloads]);
  }
  assert.deepEqual(loads.slice(0, 2), [["pending", 1], ["pending", 1]]);
  assert.equal(loads[2][0].status, 412, "the third fails as stale");
  assert.equal(loads[2][1], 0);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /reloaded 2 times within a minute/);
});

// A page restored from the back-forward cache reloads although its build
// was reloaded for long ago.
test("an older page restored later reloads: only recent reloads count", async () => {
  const storage = new Map([["templstack.staleReloads", JSON.stringify([Date.now() - 120_000, Date.now() - 61_000])]]);
  const v = view(storage);
  staleFetch(async () => answer(412, "b2"), "b1", v, going(v))("/_templstack/call/x", runtimeInit);
  await settle();
  assert.equal(v.reloads, 1);
});

test("without sessionStorage, or when it throws, no reload: the request fails as stale", async (t) => {
  const errors = captureErrors(t);
  const without = view(null);
  const handed = await staleFetch(async () => answer(412, "b2"), "b1", without, going(without))("/_templstack/call/x", runtimeInit);
  assert.equal(handed.status, 412);
  assert.equal(without.reloads, 0);
  const throwing = view();
  throwing.sessionStorage = { getItem: () => { throw new Error("denied"); }, setItem: () => { throw new Error("denied"); } };
  const refused = await staleFetch(async () => answer(412, "b2"), "b1", throwing, going(throwing))("/_templstack/call/x", runtimeInit);
  assert.equal(refused.status, 412);
  assert.equal(throwing.reloads, 0);
  assert.equal(errors.length, 2);
});

// Two requests in flight both answered 412: one reload; both stay pending,
// also a request sent after the reload began. Kept, both fail as stale.
test("requests answered 412 together share one reload", async (t) => {
  const errors = captureErrors(t);
  const v = view();
  let asked = 0;
  const reload = Promise.withResolvers();
  const fetch = staleFetch(async () => answer(412, "b2"), "b1", v, () => (asked++, reload.promise));
  const states = [fetch("/_templstack/call/x", runtimeInit), fetch("/_templstack/shard/y", runtimeInit)].map((p) => p.then((r) => r.status));
  await settle();
  const late = fetch("/_templstack/call/z", runtimeInit).then((r) => r.status);
  await settle();
  assert.equal(asked, 1);
  reload.resolve(false);
  assert.deepEqual(await Promise.all([...states, late]), [412, 412, 412]);
  assert.deepEqual(errors, [], "no false report of a reload loop");
  const gone = view();
  const going2 = staleFetch(async () => answer(412, "b2"), "b1", gone, async () => (gone.location.reload(), true));
  let settled = 0;
  for (const p of [going2("/a", runtimeInit), going2("/b", runtimeInit)]) p.then(() => settled++);
  await settle();
  await settle();
  assert.equal(gone.reloads, 1);
  assert.equal(settled, 0);
});

// A reload the visitor stopped: the page is still there after ten seconds,
// so the waiting requests fail as stale instead of hanging; a page that
// goes (pagehide) leaves them pending.
test("a reload the visitor stopped fails the waiting requests after ten seconds", async (t) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.after(() => mock.timers.reset());
  const listeners = new Map();
  const withEvents = (v) => Object.assign(v, { addEventListener: (type, fn) => listeners.set(type, fn) });
  const stopped = withEvents(view());
  const request = staleFetch(async () => answer(412, "b2"), "b1", stopped, going(stopped))("/_templstack/call/x", runtimeInit);
  await settle();
  assert.equal(stopped.reloads, 1);
  mock.timers.tick(10_000);
  assert.equal((await request).status, 412);
  const left = withEvents(view());
  let settled = false;
  staleFetch(async () => answer(412, "b2"), "b1", left, going(left))("/_templstack/call/x", runtimeInit).then(() => (settled = true));
  await settle();
  listeners.get("pagehide")();
  mock.timers.tick(10_000);
  await settle();
  assert.equal(settled, false);
});

// A leave guard's question: the visitor keeps the page. It is asked once;
// the stale page's requests then fail, with a text of their own.
test("a kept stale page is asked once; its requests fail as a stale page", async () => {
  const v = view();
  let asked = 0;
  const fetch = staleFetch(async () => answer(412, "b2"), "b1", v, async () => (asked++, false));
  const first = await fetch("/_templstack/call/x", runtimeInit);
  const second = await fetch("/_templstack/shard/y", runtimeInit);
  assert.equal(asked, 1);
  assert.equal(first.status, 412);
  assert.equal(second.status, 412);
  assert.equal(staleAnswer(first), true);
  assert.equal(v.sessionStorage.getItem("templstack.staleReloads"), "[]", "no reload was recorded");
  assert.equal(staleAnswer(answer(412)), false, "a 412 the application chose is not stale");
});

test("the text of a stale page's failure is the shared table's", () => {
  assert.equal(staleText, JSON.parse(readFileSync(new URL("../testdata/protocol.json", import.meta.url), "utf8")).stale.failed);
});

// Scenario "Poll": boot wraps both fetches it hands to start.
test("boot sends the page's build on calls and on deferred loads", async (t) => {
  const sent = [];
  const original = globalThis.fetch;
  globalThis.fetch = async (url, init) => {
    sent.push(init.headers["X-Templstack-Page"]);
    return new Response("<p>x</p>", { headers: { "Content-Type": "text/html", "X-Templstack-Token": testToken } });
  };
  t.after(() => (globalThis.fetch = original));
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1" })),
        h("body", {}, comment("ts# report 1 defer []"), comment("/ts#")),
      ),
    ),
  );
  doc.defaultView = view();
  doc.defaultView.location.href = "https://site.test/";
  doc.fragments.set("<p>x</p>", () => [h("p", {}, "x")]);
  doc.markerToken = testToken;
  await boot(doc, async (name) => {
    if (name === "exprs.js") return { default: {} };
    if (name === "pages.js") return { default: null };
    return { install: () => {} };
  });
  await settle();
  await settle();
  assert.deepEqual(sent, ["b1"]);
});

// What the visitor sees on a stale page they kept: Failed() reads "stale
// page" for a call and for a shard; a 412 the application chose reads
// "status 412".
test("Failed() reads stale page for a call and a shard answered as stale", async (t) => {
  const { start } = await import("./testStart.mjs");
  const { fakeFetch, on } = await import("./fakeDom.mjs");
  captureErrors(t);
  const stale = [412, "text/plain", "", "", { "X-Templstack-Page": "b2" }];
  const { fetch } = fakeFetch((r) => (r.url.includes("/call/chosen") ? [412, "text/plain", ""] : stale));
  const table = {
    a: [
      [(p) => async () => { await p.call(); }, "p"],
      [(p) => p.failed(), "p"],
      [(s) => s.failed(), "h"],
    ],
  };
  const text = (ref, payload) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), "", comment("/ts$")];
  const call = h("button", { ...on("click", "a.0", ["save"]) });
  const chosen = h("button", { ...on("click", "a.0", ["chosen"]) });
  const doc = makeDocument(call, chosen, text("a.1", ["save"]), "|", text("a.1", ["chosen"]), "|", text("a.2", ["panel"]), comment('ts# panel 1 [[0,"i","0"]]'), comment("/ts#"));
  const { signals } = start(doc, table, { fetch });
  call.dispatch("click");
  chosen.dispatch("click");
  signals.get("0").set(1n);
  await settle();
  await settle();
  assert.equal(doc.textContent, "stale page|status 412|stale page");
});
