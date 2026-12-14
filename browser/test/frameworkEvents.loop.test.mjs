// Flash and failure handlers do not feed themselves (add-framework-event-
// handlers): a flash or failure of a call that such a handler made, also
// after it awaited, runs no such handler; scripts still get the event. What
// the rule does not cover runs them again.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";
import { streamFetch } from "./fakeStream.mjs";

const seen = [];
const probe = {};
const table = {
  c: [
    [(p) => async () => { await p.call(); }, "p"], // c.0: a click calls p
    [(p) => async (f) => { seen.push(["calls", f.Name ?? f.Text]); await p.call(); }, "p"], // c.1: a handler calls p
    [(p) => ((probe.call = p), ""), "p"], // c.2
    [(n) => (f) => { seen.push(["writes", f.Name]); n.set($.add(n.get(), 1n)); }, "s"], // c.3
    [(n) => n.get(), "s"], // c.4: an effect's value
    [(p) => async (v) => { await p.call(); }, "p"], // c.5: its function calls p
    [(p) => async () => { seen.push(["retries", p.pending()]); await p.call(); }, "p"], // c.6
    [(p, q) => async (f) => { seen.push(["awaits", f.Name]); await p.call(); await q.call(); }, "pp"], // c.7
    [(s) => async () => { await s.each(() => {}); }, "p"], // c.8: a click reads stream s
    [(s) => async (f) => { seen.push(["reads", f.Name]); await s.each(() => {}); }, "p"], // c.9: a handler reads s
    [(q) => (f) => { seen.push(["logs", f.Reason]); q.set(q.get() + "!"); }, "s"], // c.10: writes the shard's argument
    // c.11: a failure handler calling a shared function that calls p, as
    // `report := func() { p.Call() }` translates.
    [(p) => async (f) => { const report = async () => { (await p.call()); }; seen.push(["shares", f.Name]); (await report()); }, "p"],
  ],
};

const page = (t, ...content) => pageWith(t, fakeFetch(null, { ignoreAbort: true }), ...content);

const pageWith = (t, { fetch, requests }, ...content) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const doc = realEvents(makeDocument(...content));
  withWindow(doc);
  const owner = start(doc, table, { fetch });
  const failures = [];
  const details = [];
  doc.addEventListener("templstack:error", (e) => {
    failures.push(e.detail.name);
    details.push([e.detail, e.bubbles, e.cancelable]);
  });
  const flashes = [];
  doc.addEventListener("templstack:flash", (e) => flashes.push(e.detail.text));
  return { doc, errors, requests, owner, failures, details, flashes };
};

const click = (entry) => h("button", on("click", "c.0", [entry]));
const fail = (r) => r.respond(500, "text/plain", "boom");
const answer = (r, headers = {}) => r.respond(200, "application/json", JSON.stringify(["i", "5"]), "", headers);
const byName = (r) => decodeURIComponent(new URL(r.url).pathname.split("/").pop());

// Scenario "Failure handler whose call fails".
test("a failure handler whose call fails runs once; Failed() is set and scripts get the event", async (t) => {
  const button = click("posts.remove");
  const { requests, failures, details } = page(t, h("ol", trigger("failure", "c.1", ["app.logError"])), button, ...reactive("c.2", ["app.logError"], ""));
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  assert.equal(byName(requests[1]), "app.logError");
  fail(requests[1]);
  await flush();
  assert.deepEqual(seen, [["calls", "posts.remove"]]);
  assert.equal(probe.call.failed(), "status 500");
  assert.deepEqual(failures, ["posts.remove", "app.logError"]);
  // Scenario "Script listener unchanged".
  assert.deepEqual(details[1], [{ kind: "procedure", name: "app.logError", status: 500, reason: "status 500" }, false, false]);
  assert.equal(requests.length, 2);
});

// The mark travels with the handler's calls across an await: its second
// call, made after the first one's answer, runs no handler either.
test("a failure handler's call after an await runs no failure handler", async (t) => {
  const button = click("posts.remove");
  const { requests, failures } = page(t, h("ol", trigger("failure", "c.7", ["app.markSeen", "app.logError"])), button);
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  answer(requests[1]);
  await flush();
  assert.equal(byName(requests[2]), "app.logError");
  fail(requests[2]);
  await flush();
  assert.deepEqual(seen, [["awaits", "posts.remove"]]);
  assert.deepEqual(failures, ["posts.remove", "app.logError"]);
});

// The mark holds through a shared function the handler calls: the call's
// owner is the handler's.
test("a failure handler whose shared function's call fails runs once", async (t) => {
  const button = click("posts.remove");
  const { requests, failures } = page(t, h("ol", trigger("failure", "c.11", ["app.logError"])), button);
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  assert.equal(byName(requests[1]), "app.logError");
  fail(requests[1]);
  await flush();
  assert.deepEqual(seen, [["shares", "posts.remove"]]);
  assert.deepEqual(failures, ["posts.remove", "app.logError"]);
});

// A stream read by a failure handler, which fails, runs no handler.
test("a failure handler whose stream read fails runs once", async (t) => {
  const button = h("button", on("click", "c.8", ["feed"]));
  const { requests, failures } = pageWith(t, streamFetch(), h("ol", trigger("failure", "c.9", ["app.log"])), button);
  button.dispatch("click");
  await flush();
  requests[0].respond(500, "text/plain");
  await flush();
  assert.equal(requests.length, 2, "the handler reads its stream");
  requests[1].respond(500, "text/plain");
  await flush();
  assert.deepEqual(seen, [["reads", "feed"]]);
  assert.deepEqual(failures, ["feed", "app.log"]);
});

// Scenario "Flash handler whose call answers with a flash".
test("a flash handler whose call answers with a flash runs once", async (t) => {
  const button = click("posts.save");
  const { requests, flashes } = page(t, h("ol", trigger("flash", "c.1", ["app.markSeen"])), button);
  button.dispatch("click");
  await flush();
  answer(requests[0], { "X-Templstack-Flash": "info%3ASaved" });
  await flush();
  answer(requests[1], { "X-Templstack-Flash": "info%3ASeen" });
  await flush();
  assert.deepEqual(seen, [["calls", "Saved"]]);
  assert.deepEqual(flashes, ["Saved", "Seen"], "scripts get both");
});

// Scenario "Unrelated failure while the handler waits".
test("another request's failure while the handler awaits runs it again", async (t) => {
  const first = click("posts.remove");
  const second = click("posts.archive");
  const { requests } = page(t, h("ol", trigger("failure", "c.1", ["app.logError"])), first, second);
  first.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  second.dispatch("click"); // while the handler awaits app.logError
  await flush();
  fail(requests.find((r) => byName(r) === "posts.archive"));
  await flush();
  assert.deepEqual(seen, [
    ["calls", "posts.remove"],
    ["calls", "posts.archive"],
  ]);
});

// Scenario "Retry from the handler": a drop procedure's failure handler
// calls it again: not pending, sent once, its failure retries no more.
test("a failure handler retries a drop procedure once", async (t) => {
  const entry = ["posts.remove", "drop"];
  const button = click(entry);
  const { requests } = page(t, h("ol", trigger("failure", "c.6", [entry])), button);
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  assert.equal(requests.length, 2, "the retry is sent");
  fail(requests[1]);
  await flush();
  assert.deepEqual(seen, [["retries", false]]);
  assert.equal(requests.length, 2);
});

// Scenario "Effect chain" (not covered by the rule): the handler's write
// wakes an Effect whose call fails, and the handlers run for it.
test("an Effect woken by a failure handler whose call fails runs the handlers again", async (t) => {
  const button = click("posts.remove");
  const effect = comment(`ts! c.4 c.5 ${JSON.stringify([[[0, "i", "0"]], ["app.report"]])}`);
  const { requests } = page(t, h("ol", trigger("failure", "c.3", [[0, "i", "0"]])), button, effect);
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  assert.equal(byName(requests[1]), "app.report");
  fail(requests[1]);
  await flush();
  assert.deepEqual(seen, [
    ["writes", "posts.remove"],
    ["writes", "app.report"],
  ]);
});

// Scenario "Refresh of a handler's call" (not covered by the rule): the
// handler's call answers with a refresh of shard log, whose request fails.
test("a failed refresh of a failure handler's call runs the handlers again", async (t) => {
  const button = click("posts.remove");
  const { requests } = page(t, h("ol", trigger("failure", "c.1", ["app.logError"])), button, ...shard("log", "2", [], "entries"));
  button.dispatch("click");
  await flush();
  fail(requests[0]);
  await flush();
  answer(requests[1], { "X-Templstack-Refresh": "log" });
  await flush();
  fail(requests[2]);
  await flush();
  assert.deepEqual(seen, [
    ["calls", "posts.remove"],
    ["calls", "log"],
  ]);
});

// A shard over the server's limits is refused before any request: its
// failure is told once when it goes over, so a failure handler that writes
// its argument does not feed itself; again after it fit once more.
test("a shard over the limits runs the failure handlers once each time it goes over", async (t) => {
  const arg = [0, "t", ""];
  const { doc, owner, requests, failures } = page(t, h("ol", trigger("failure", "c.10", [arg])), ...shard("log", "1", [arg], "entries"));
  doc.fragments.set("<entries>", () => [h("p", {}, "entries")]);
  const q = owner.signals.get("0");
  q.set("x".repeat(1 << 20));
  await flush();
  assert.deepEqual(seen, [["logs", "too large"]], "once, though the handler wrote the argument");
  q.set("y".repeat(1 << 20));
  await flush();
  assert.equal(seen.length, 1, "still over: none");
  q.set("fits");
  await flush();
  assert.equal(requests.length, 1, "a request that fits is sent");
  requests[0].respond(200, "text/html; charset=utf-8", "<entries>");
  await flush();
  q.set("z".repeat(1 << 20));
  await flush();
  assert.deepEqual(seen, [["logs", "too large"], ["logs", "too large"]]);
  assert.equal(failures.length, 2, "scripts hear the same");
  assert.equal(requests.length, 1);
});
