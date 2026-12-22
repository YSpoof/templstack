// A handler runs to its end while its page is shown (handler-runs-to-its-end):
// a render of the shard it is in while it waits for a call does not stop
// it. An Effect function and the restarting triggers, which the new content
// runs again, stop at the call; leaving the page stops everything.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";
import { after } from "../device.js";
import { install, intersect } from "./fakeObservers.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const seen = [];
const table = {
  c9: [
    [(msg, p) => async () => { msg.set(await p.call()); seen.push("after"); }, "sp"], // c9.0
    [(n) => String(n.get()), "s"], // c9.1: a signal as text
    [(msg, p, q) => async () => { msg.set(await p.call()); msg.set(await q.call()); seen.push("second"); }, "spp"], // c9.2
    [(n) => n.get(), "s"], // c9.3: an effect's value
    [(p, out) => async (v) => { out.set(await p.call(v)); seen.push("effect after"); }, "ps"], // c9.4
    [(flag, p) => async (e$, run$) => { flag.set(await p.call()); after(run$, 1, 1000, () => flag.set("")); }, "sp"], // c9.5
    [(flag) => (e$, run$) => { after(run$, 1, 1000, () => flag.set("fired")); }, "s"], // c9.6
    [(flag) => (v, run$) => { after(run$, 1, 1000, () => flag.set("fired")); }, "s"], // c9.7
    [(p) => async () => { await p.call(); throw new Error("boom"); }, "p"], // c9.8
    [(p) => String(p.pending()), "p"], // c9.9
    [(msg, p) => async () => { msg.set(await p.call()); seen.push("trigger after"); }, "sp"], // c9.10
    [(p, q) => async () => { await p.call(); await q.call(); seen.push("second"); }, "pp"], // c9.11
    [(p) => async () => { await p.call(); seen.push("after"); }, "p"], // c9.12
  ],
};

const arg = [0, "t", ""]; // the shard's argument: setting it renders the shard again
const json = (type, value) => JSON.stringify([type, value]);

/**
 * page binds a document whose shard "s" (instance 1) holds content(), with
 * outside before it. render() renders the shard again: the answer's content
 * is content() anew. calls() are the procedure requests.
 */
const page = (t, content, outside = []) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const doc = realEvents(makeDocument(...outside, ...shard("s", "1", [arg], ...content())));
  withWindow(doc);
  doc.fragments.set("<again>", content);
  const owner = start(doc, table, { fetch });
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  const shardRequests = () => requests.filter((r) => String(r.url).includes("/_templstack/shard/"));
  let renders = 0;
  const askAgain = async () => {
    owner.signals.get("0").set(`render ${++renders}`);
    await flush();
    return shardRequests().at(-1);
  };
  const render = async () => {
    (await askAgain()).respond(200, "text/html; charset=utf-8", "<again>");
    await flush();
  };
  return { errors, requests, owner, doc, calls, shardRequests, askAgain, render };
};

const text = (doc, cls) => doc.querySelector(`span[class=${cls}]`).textContent;

// Test 1, scenario "Shard replaced during a call".
test("a handler goes on after its shard rendered again, and the new content shows its write", async (t) => {
  const msg = ["1:0", "t", ""];
  const p = page(t, () => [h("button", on("click", "c9.0", [msg, "app.save"])), h("span", { class: "msg" }, ...reactive("c9.1", [msg], ""))]);
  const before = p.owner.signals.get('"1:0"');
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  assert.equal(p.owner.signals.get('"1:0"'), before, "the shard's state keeps its signal");
  p.calls()[0].respond(200, "application/json", json("t", "saved"));
  await flush();
  assert.deepEqual(seen, ["after"]);
  assert.equal(text(p.doc, "msg"), "saved");
  assert.deepEqual(p.errors, []);
});

// Test 2: a write of the shard's argument after the render asks once more.
test("a handler that writes the shard's argument after the render queues one shard request", async (t) => {
  const p = page(t, () => [h("button", on("click", "c9.0", [arg, "app.save"]))]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  const asked = p.shardRequests().length;
  p.calls()[0].respond(200, "application/json", json("t", "new"));
  await flush();
  assert.equal(p.shardRequests().length, asked + 1);
  assert.deepEqual(p.shardRequests().at(-1).body.args, [[0, "t", "new"]]);
  assert.deepEqual(p.errors, []);
});

// Test 3 and 13, scenario "Second call after the render": the second call is
// the page's, its Pending() shows in the new content, and a failure is
// announced as any.
test("a second call after the render is sent, pends in the new content, and its continuation runs", async (t) => {
  const msg = ["1:0", "t", ""];
  const content = () => [
    h("button", on("click", "c9.2", [msg, "app.a", "app.b"])),
    h("span", { class: "msg" }, ...reactive("c9.1", [msg], "")),
    h("span", { class: "pending" }, ...reactive("c9.9", ["app.b"], "false")),
  ];
  const p = page(t, content);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", "one"));
  await flush();
  assert.equal(p.calls().length, 2, "the second call is sent");
  assert.equal(p.calls()[1].init.signal.aborted, false);
  assert.equal(text(p.doc, "msg"), "one");
  assert.equal(text(p.doc, "pending"), "true", "the new content shows the call pending");
  p.calls()[1].respond(200, "application/json", json("t", "two"));
  await flush();
  assert.deepEqual([seen, text(p.doc, "msg"), text(p.doc, "pending")], [["second"], "two", "false"]);
  assert.deepEqual(p.errors, []);
});

test("a call that fails after the render is told, and the handler stops there as any", async (t) => {
  const failures = [];
  const msg = ["1:0", "t", ""];
  const p = page(t, () => [h("button", on("click", "c9.2", [msg, "app.a", "app.b"]))]);
  p.doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.calls()[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(failures, [{ kind: "procedure", name: "app.a", status: 500, reason: "status 500" }]);
  assert.equal(p.calls().length, 1);
  assert.deepEqual(seen, []);
  assert.equal(p.errors.length, 1);
  assert.match(p.errors[0][0], /handler c9\.2 failed/);
});

// Test 4, scenario "Page left during a call": nothing written, sent or
// fired for the left page.
test("a handler whose page was left stops at the call: nothing written, sent or fired", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const flag = ["1:0", "t", ""];
  const p = page(t, () => [h("button", on("click", "c9.5", [flag, "app.save"])), h("i", on("click", "c9.11", ["app.a", "app.b"]))]);
  p.doc.querySelector("button").dispatch("click");
  p.doc.querySelector("i").dispatch("click");
  await flush();
  await p.render();
  const sent = p.requests.length;
  p.owner.dispose(); // a navigation in place released the page
  for (const call of p.calls()) call.respond(200, "application/json", json("t", "yes"));
  await flush();
  mock.timers.tick(5000);
  assert.equal(p.owner.signals.get('"1:0"').get(), "");
  assert.equal(p.requests.length, sent);
  assert.deepEqual(seen, []);
  assert.deepEqual(p.errors, []);
});

// Test 5: an Effect stops; the new content's effect makes its own call.
test("an effect awaiting a call stops when its shard renders again; the new effect calls once", async (t) => {
  const n = [5, "i", "0"];
  const out = ["1:0", "t", ""];
  const effect = () => comment(`ts! c9.3 c9.4 ${JSON.stringify([[n], ["app.save", out]])}`);
  const p = page(t, () => [effect(), h("span", { class: "out" }, ...reactive("c9.1", [out], ""))]);
  p.owner.signals.get("5").set(1n);
  await flush();
  assert.equal(p.calls().length, 1);
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", "old"));
  await flush();
  assert.deepEqual([seen, text(p.doc, "out")], [[], ""]);
  p.owner.signals.get("5").set(2n);
  await flush();
  assert.equal(p.calls().length, 2);
  p.calls()[1].respond(200, "application/json", json("t", "new"));
  await flush();
  assert.deepEqual([seen, text(p.doc, "out")], [["effect after"], "new"]);
  assert.deepEqual(p.errors, []);
});

// Test 6: the restarting triggers stop, mount and flash go on.
test("visible and interval runs stop at the call when their shard renders again", async (t) => {
  install(t);
  clock(t, { apis: ["setTimeout", "Date"] });
  const msg = ["1:0", "t", ""];
  const p = page(t, () => [h("div", trigger("visible", "c9.10", [msg, "app.save"])), h("p", trigger("interval/every:100", "c9.10", [msg, "app.save"]))]);
  intersect(p.doc.querySelector("div"), true);
  mock.timers.tick(100);
  await flush();
  assert.equal(p.calls().length, 2);
  await p.render();
  for (const call of p.calls()) call.respond(200, "application/json", json("t", "late"));
  await flush();
  assert.deepEqual([seen, p.owner.signals.get('"1:0"').get()], [[], ""]);
  assert.deepEqual(p.errors, []);
});

test("mount and flash runs go on after their shard rendered again", async (t) => {
  const msg = ["1:0", "t", ""];
  const content = () => [h("p", trigger("mount", "c9.10", [msg, "app.mount"])), h("ol", trigger("flash", "c9.10", [msg, "app.flash"]))];
  const p = page(t, content, [h("button", on("click", "c9.12", ["app.save"]))]);
  await flush();
  assert.equal(p.calls().length, 1, "the mount ran");
  p.doc.querySelector("button").dispatch("click");
  await flush();
  p.calls()[1].respond(200, "application/json", json("t", ""), "", { "X-Templstack-Flash": "success%3ASaved" });
  await flush();
  assert.equal(p.calls().length, 3, "the flash handler called");
  await p.render();
  assert.equal(p.calls().length, 3, "the kept element mounts no more");
  p.calls()[0].respond(200, "application/json", json("t", "mounted"));
  await flush();
  p.calls()[2].respond(200, "application/json", json("t", "flashed"));
  await flush();
  assert.deepEqual(seen, ["after", "trigger after", "trigger after"]);
  assert.equal(p.owner.signals.get('"1:0"').get(), "flashed");
  assert.deepEqual(p.errors, []);
});

// Test 7, requirement "Timers of ui.After belong to their part of the page".
test("a handler's ui.After survives a render of its shard, after the await or before it", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const flag = ["1:0", "t", ""];
  const early = ["1:1", "t", ""];
  const p = page(t, () => [h("button", on("click", "c9.5", [flag, "app.save"])), h("i", on("click", "c9.6", [early]))]);
  p.doc.querySelector("button").dispatch("click");
  p.doc.querySelector("i").dispatch("click");
  await flush();
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", "saved"));
  await flush();
  assert.equal(p.owner.signals.get('"1:0"').get(), "saved");
  mock.timers.tick(1000);
  assert.equal(p.owner.signals.get('"1:1"').get(), "fired", "the timer started before the render fired");
  assert.equal(p.owner.signals.get('"1:0"').get(), "", "the timer started after the await fired");
  assert.deepEqual(p.errors, []);
});

test("an effect's ui.After dies with its shard's content, a handler's with the page", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const n = [5, "i", "0"];
  const fromEffect = ["1:0", "t", ""];
  const fromHandler = ["1:1", "t", ""];
  const effect = () => comment(`ts! c9.3 c9.7 ${JSON.stringify([[n], [fromEffect]])}`);
  const p = page(t, () => [effect(), h("i", on("click", "c9.6", [fromHandler]))]);
  p.owner.signals.get("5").set(1n);
  await flush();
  await p.render();
  mock.timers.tick(1000);
  assert.equal(p.owner.signals.get('"1:0"').get(), "", "the effect's timer was cancelled");
  p.doc.querySelector("i").dispatch("click");
  p.owner.dispose();
  mock.timers.tick(1000);
  assert.equal(p.owner.signals.get('"1:1"').get(), "", "leaving the page cancelled the handler's timer");
  assert.deepEqual(p.errors, []);
});

// Test 11: the new render declares the signal with another type.
test("a write to a signal the new content declares anew throws nothing and shows nowhere", async (t) => {
  let type = ["t", ""];
  const p = page(t, () => [h("button", on("click", "c9.0", [["1:0", ...type], "app.save"])), h("span", { class: "msg" }, ...reactive("c9.1", [["1:0", ...type]], type[1]))]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  type = ["i", "0"];
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", "saved"));
  await flush();
  assert.deepEqual([seen, text(p.doc, "msg"), p.owner.signals.get('"1:0"').get()], [["after"], "0", 0n]);
  assert.deepEqual(p.errors, []);
});

// Test 12.
test("an error thrown after the render is reported once, as the handler's", async (t) => {
  const p = page(t, () => [h("button", on("click", "c9.8", ["app.save"]))]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.equal(p.errors.length, 1);
  assert.equal(p.errors[0][0], "templstack: handler c9.8 failed");
  assert.equal(p.errors[0][1].message, "boom");
});

// Test 14, scenario "Handler's part rendered again while its call waits".
test("queue: a handler's waiting call is sent after its shard rendered again, an effect's is not", async (t) => {
  const n = [5, "i", "0"];
  const out = ["1:0", "t", ""];
  const queued = ["app.q", "queue"];
  const effect = () => comment(`ts! c9.3 c9.4 ${JSON.stringify([[n], [queued, out]])}`);
  const p = page(t, () => [effect(), h("button", on("click", "c9.12", [queued]))]);
  p.doc.querySelector("button").dispatch("click"); // sent
  await flush();
  p.owner.signals.get("5").set(1n); // the effect's call waits
  await flush();
  p.doc.querySelector("button").dispatch("click"); // waits too
  await flush();
  assert.equal(p.calls().length, 1);
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.equal(p.calls().length, 2, "the handler's call is sent, the effect's is not");
  assert.deepEqual(p.calls()[1].body, []);
  p.calls()[1].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual(seen, ["after", "after"]);
  assert.deepEqual(p.errors, []);
});

// Test 15: the policy still replaces the old run's call.
test("latest: a click on the new content's button replaces the old run's call, which stops quietly", async (t) => {
  const latest = ["app.l", "latest"];
  const p = page(t, () => [h("button", on("click", "c9.12", [latest]))]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.doc.querySelector("button").dispatch("click");
  await flush();
  assert.equal(p.calls()[0].aborted, true);
  for (const call of p.calls()) call.respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual(seen, ["after"]);
  assert.deepEqual(p.errors, []);
});

// Test 16: the answer and the render land in one task.
test("an answer and a render in the same task: the continuation runs once and its next call is sent", async (t) => {
  const p = page(t, () => [h("button", on("click", "c9.11", ["app.a", "app.b"]))]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  const asked = await p.askAgain();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  asked.respond(200, "text/html; charset=utf-8", "<again>");
  await flush();
  assert.equal(p.calls().length, 2);
  p.calls()[1].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual(seen, ["second"]);
  assert.deepEqual(p.errors, []);
});
