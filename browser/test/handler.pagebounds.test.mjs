// What bounds a handler's run that goes on after its shard rendered again
// (handler-runs-to-its-end, handler-run-page-bounds): leaving the page stops
// it at any await, a call's or a browser call's; its refs act on nothing of
// a page left; its ui.After timers are per element and call site.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import { readdirSync, readFileSync } from "node:fs";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";
import { timersOf } from "../device.js";
import { createOwner } from "../reactive.js";

const seen = [];
let kept = null; // a ref a handler expression captured
const table = {
  c7: [
    // c7.0: ok := ui.CopyText("x"); ui.Go("/next"); Dispatch("app:x"); n.Set(1); r.Focus(); ElementByID("by").Focus()
    [(n, r) => async (e$, run$) => { const ok = (await $.copyText(run$, "x")); $.go("/next"); $.dispatch(e$, "app:x"); n.set(1n); r.focus(); $.byID("by").focus(); seen.push(ok); }, "sr"],
    // c7.1: keeps its ref for the test
    [(r) => { kept = r; return () => {}; }, "r"],
    // c7.2: saved.Set(save.Call()); ui.After(1s, func() { saved.Set("") })
    [(saved, p) => async (e$, run$) => { saved.set((await p.call())); $.after(run$, 1, 1000, () => { saved.set(""); }); }, "sp"],
    // c7.3: n.Set(p.Call()), a handler or a trigger
    [(n, p) => async () => { n.set((await p.call())); seen.push("after"); }, "sp"],
    // c7.4: q.Call(); q.Call()
    [(q) => async () => { await q.call(); seen.push("first"); }, "p"],
  ],
};

const json = (type, value) => JSON.stringify([type, value]);
const focused = (el) => el.focusOptions.length;

// withNavigator makes globalThis.navigator fake for the rest of the test.
const withNavigator = (t, fake) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  Object.defineProperty(globalThis, "navigator", { value: fake, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
};

// withNavigation records what reaches the navigation.
const withNavigation = (t) => {
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => went.push("back"), refresh: () => went.push("refresh") });
  t.after(() => $.navigateWith(null));
  return went;
};

// Point 2: a page left while ui.CopyText waits: nothing navigates,
// dispatches, writes or acts on an element afterwards.
test("a page left during ui.CopyText stops the handler there", async (t) => {
  const errors = captureErrors(t);
  const went = withNavigation(t);
  const clipboard = Promise.withResolvers();
  withNavigator(t, { clipboard: { writeText: () => clipboard.promise } });
  const button = h("button", { "data-ts-ref": "3", ...on("click", "c7.0", [[0, "i", "0"], 3]) });
  const other = h("input", { id: "by" });
  const doc = realEvents(makeDocument(button, other));
  withWindow(doc);
  globalThis.document = doc;
  t.after(() => delete globalThis.document);
  const dispatched = [];
  button.addEventListener("app:x", () => dispatched.push("app:x"));
  const owner = start(doc, table);
  const n = owner.signals.get("0");
  button.dispatch("click");
  await flush();
  owner.dispose(); // a navigation in place released the page
  clipboard.resolve();
  await flush();
  assert.deepEqual([went, dispatched, n.get(), focused(button), focused(other), seen], [[], [], 0n, 0, 0, []]);
  assert.deepEqual(errors, []);
});

// Point 2: every browser call translated code awaits goes through the run
// (browser/device.js awaitRun): the translator's awaited $ calls are pinned,
// each passes the run, and each stops once the run's page is released.
test("every awaited browser call of translated code passes the run and stops with its page", async (t) => {
  const dir = new URL("../../internal/transpile/", import.meta.url);
  const awaited = new Set();
  for (const name of readdirSync(dir).filter((f) => f.endsWith(".go") && !f.endsWith("_test.go"))) {
    const source = readFileSync(new URL(name, dir), "utf8");
    for (const m of source.matchAll(/\(await \$\.(\w+)\(/g)) {
      awaited.add(m[1]);
      assert.ok(source.slice(m.index).startsWith(`(await $.${m[1]}(" + runParam`), `$.${m[1]} is awaited without the run`);
    }
    // A resource's handler read, recv.fetch(run$, args...) (resource.js):
    // its run comes first.
    for (const m of source.matchAll(/\.fetch\("/g)) {
      assert.ok(source.slice(m.index).startsWith(`.fetch(" + runParam`), "a resource's fetch is awaited without the run");
    }
  }
  assert.deepEqual([...awaited], ["copyText"], "a new awaited browser call: make it go through awaitRun and list it here");
  withNavigator(t, { clipboard: { writeText: async () => {} } });
  const page = createOwner(new Map());
  const run = { timers: timersOf(page) };
  assert.equal(await $.copyText(run, "x"), true);
  page.dispose();
  await assert.rejects($.copyText(run, "x"), (error) => error.disposed === true);
});

// Point 1: an element a page left behind (one carried into the next page
// with data-templstack-keep stays in the document) is not reached through
// a ref of the old page.
test("a ref of a page left acts on nothing, also on an element still in the document", async (t) => {
  captureErrors(t);
  const button = h("button", { "data-ts-ref": "3", ...on("click", "c7.1", [3]) });
  const doc = makeDocument(button);
  const owner = start(doc, table);
  kept.focus();
  assert.equal(focused(button), 1);
  owner.dispose();
  kept.focus();
  assert.equal(focused(button), 1, "the old page's ref did nothing");
});

// page binds a document whose shard (instance 1, argument signal 0) holds
// content(), after outside; render() renders it again with content() anew.
const page = (t, content, outside = []) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const doc = realEvents(makeDocument(...outside, ...shard("s", "1", [[0, "t", ""]], ...content())));
  withWindow(doc);
  doc.fragments.set("<again>", content);
  const owner = start(doc, table, { fetch });
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  let renders = 0;
  const render = async () => {
    owner.signals.get("0").set(`render ${++renders}`);
    await flush();
    requests.filter((r) => String(r.url).includes("/_templstack/shard/")).at(-1).respond(200, "text/html; charset=utf-8", "<again>");
    await flush();
  };
  return { errors, doc, owner, calls, render };
};

// Point 3: Save, the shard renders and keeps the button, Save again within
// the delay: the second timer replaces the first, as within one render.
test("the same ui.After site on a kept element restarts its timer across renders", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const saved = ["1:0", "t", ""];
  const p = page(t, () => [h("button", on("click", "c7.2", [saved, "app.save"]))]);
  const signal = () => p.owner.signals.get('"1:0"');
  const button = p.doc.querySelector("button");
  button.dispatch("click");
  await flush();
  p.calls()[0].respond(200, "application/json", json("t", "saved"));
  await flush();
  mock.timers.tick(500);
  await p.render();
  assert.equal(p.doc.querySelector("button"), button, "the render kept the button");
  button.dispatch("click");
  await flush();
  p.calls()[1].respond(200, "application/json", json("t", "saved"));
  await flush();
  mock.timers.tick(500);
  assert.equal(signal().get(), "saved", "the first timer was replaced");
  mock.timers.tick(500);
  assert.equal(signal().get(), "");
  assert.deepEqual(p.errors, []);
});

// Point 4: the page left while a run's queued call waits, and under an
// on.Mount run and an on.Flash run: nothing is sent, written or run after.
test("a page left while a continuation's queued call waits sends it never", async (t) => {
  const queued = ["app.q", "queue"];
  const p = page(t, () => [h("button", on("click", "c7.4", [queued]))]);
  p.doc.querySelector("button").dispatch("click");
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.owner.dispose();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual([p.calls().length, seen], [1, []]);
  assert.deepEqual(p.errors, []);
});

test("a page left under an on.Mount run and an on.Flash run stops both", async (t) => {
  const n = ["1:0", "t", ""];
  const content = () => [h("p", trigger("mount", "c7.3", [n, "app.mount"])), h("ol", trigger("flash", "c7.3", [n, "app.flash"]))];
  const p = page(t, content, [h("button", on("click", "c7.4", ["app.save"]))]);
  await flush();
  p.doc.querySelector("button").dispatch("click");
  await flush();
  p.calls()[1].respond(200, "application/json", json("t", ""), "", { "X-Templstack-Flash": "success%3ASaved" });
  await flush();
  assert.equal(p.calls().length, 3, "the mount and the flash handler called");
  await p.render();
  p.owner.dispose();
  p.calls()[0].respond(200, "application/json", json("t", "mounted"));
  p.calls()[2].respond(200, "application/json", json("t", "flashed"));
  await flush();
  assert.deepEqual([seen, p.owner.signals.get('"1:0"').get(), p.calls().length], [["first"], "", 3]);
  assert.deepEqual(p.errors, []);
});
