// Flash and failure handlers (add-framework-event-handlers): the triggers
// flash and failure, which the runtime calls itself after the document's
// event, each with its own copy of the value, never through the DOM. The
// rule against loops is in frameworkEvents.loop.test.mjs, forms and kept
// elements in frameworkEvents.page.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { announceFailure, announceFlash } from "../appEvents.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";
import { withTimers } from "./liveFake.mjs";
import { noAnswer } from "./rereadFake.mjs";

// seen records what handlers and listeners got, in order; probe holds the
// object translated code uses for a procedure, for a listener to use.
const seen = [];
const probe = {};
const table = {
  c: [
    [() => (f) => { seen.push(["a", f]); }, ""], // c.0
    [() => (f) => { seen.push(["b", f]); }, ""], // c.1
    [() => (f) => { f.Text = "changed"; seen.push(["changes", f.Text]); }, ""], // c.2
    [() => () => { throw new Error("the handler's own"); }, ""], // c.3
    [(p) => async () => { await p.call(); }, "p"], // c.4: a click calls p
    [(p) => (f) => { seen.push(["pending", p.pending()]); }, "p"], // c.5
    [(p) => async () => { await p.call(); seen.push(["resumed"]); }, "p"], // c.6
    [(q) => (f) => { seen.push(["a", f]); }, "s"], // c.7: as c.0, under a shard's signal
    [(p) => ((probe.call = p), ""), "p"], // c.8: the procedure's object, for a script
  ],
};

// page binds content on a document with real events and a window; its fetch
// waits for each answer.
const page = (t, ...content) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const doc = realEvents(makeDocument(...content));
  const view = withWindow(doc);
  const owner = start(doc, table, { fetch });
  const listen = (type, record) => doc.addEventListener(type, record);
  return { doc, view, errors, requests, owner, listen };
};

const saved = { kind: "info", text: "Saved" };
const flashed = (r, flash = "info%3ASaved", headers = {}) => r.respond(200, "application/json", JSON.stringify(["i", "5"]), "", { "X-Templstack-Flash": flash, ...headers });

// Scenarios "Value of a flash" and "Value of a failure" (browser-runtime),
// "Procedure answered 500" (client-reactivity).
test("the handlers get the values: Kind and Text; Kind, Name, Status as an integer and Reason", async (t) => {
  const button = h("button", on("click", "c.4", ["posts.remove"]));
  const { requests } = page(t, h("ol", trigger("flash", "c.0")), h("ol", trigger("failure", "c.1")), button);
  button.dispatch("click");
  await flush();
  flashed(requests[0]);
  await flush();
  button.dispatch("click");
  await flush();
  requests[1].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(seen, [
    ["a", { Kind: "info", Text: "Saved" }],
    ["b", { Kind: "procedure", Name: "posts.remove", Status: 500n, Reason: "status 500" }],
  ]);
  assert.ok(seen.every(([, value]) => !Object.isFrozen(value)), "each copy is the handler's to change");
});

// Scenario "No answer".
test("a shard request without an answer gives Kind shard, Status 0 and Reason network", async (t) => {
  withTimers(t);
  const { owner, requests } = page(t, h("ol", trigger("failure", "c.1")), ...shard("search", "1", [[0, "t", ""]], "old"));
  owner.signals.get("0").set("go");
  await flush();
  await noAnswer(() => requests);
  assert.deepEqual(seen, [["b", { Kind: "shard", Name: "search", Status: 0n, Reason: "network" }]]);
});

// Scenario "Forged flash".
test("a script's own templstack:flash runs no handler; script listeners get it", async (t) => {
  const { doc, listen } = page(t, h("ol", trigger("flash", "c.0")));
  listen("templstack:flash", (e) => seen.push(["script", e.detail]));
  doc.dispatchEvent(new CustomEvent("templstack:flash", { detail: { kind: "success", text: "<b>x</b>" } }));
  assert.deepEqual(seen, [["script", { kind: "success", text: "<b>x</b>" }]]);
});

// Scenario "Replayed event".
test("a runtime event a script keeps and dispatches again runs no handler", async (t) => {
  const { doc, listen } = page(t, h("ol", trigger("failure", "c.1")));
  let kept = null;
  listen("templstack:error", (e) => {
    kept ??= e;
    seen.push(["script", e.detail.name]);
  });
  announceFailure(doc, "procedure", "posts.remove", 500, "status 500");
  doc.dispatchEvent(kept);
  assert.deepEqual(seen, [
    ["script", "posts.remove"],
    ["b", { Kind: "procedure", Name: "posts.remove", Status: 500n, Reason: "status 500" }],
    ["script", "posts.remove"],
  ]);
});

// Scenario "Detail changed by a script".
test("a script listener that changes the detail and stops the event changes nothing for the handlers", async (t) => {
  const { doc, listen } = page(t, h("ol", trigger("flash", "c.0")), h("ol", trigger("flash", "c.1")));
  listen("templstack:flash", (e) => {
    e.detail.text = "forged";
    e.detail.kind = "danger";
    e.stopImmediatePropagation();
  });
  listen("templstack:flash", () => seen.push(["stopped listener"]));
  announceFlash(doc, { ...saved });
  assert.deepEqual(seen, [
    ["a", { Kind: "info", Text: "Saved" }],
    ["b", { Kind: "info", Text: "Saved" }],
  ]);
});

// Scenario "Order": script listeners, added before or after the page was
// bound, run before every handler, every time.
test("script listeners run before the handlers, whatever the order they were added in", async (t) => {
  const el = h("ol", trigger("flash", "c.0"));
  const doc = realEvents(makeDocument(el));
  withWindow(doc);
  captureErrors(t);
  seen.length = 0;
  doc.addEventListener("templstack:flash", () => seen.push(["before"]));
  start(doc, table, {});
  doc.addEventListener("templstack:flash", () => seen.push(["after"]));
  announceFlash(doc, { ...saved });
  announceFlash(doc, { kind: "info", text: "Again" });
  assert.deepEqual(seen.map(([who]) => who), ["before", "after", "a", "before", "after", "a"]);
});

// Scenario "Two handlers, one changes its value".
test("a handler that changes its value changes neither the next handler's nor the detail", async (t) => {
  const { doc, listen } = page(t, h("ol", trigger("flash", "c.2")), h("ol", trigger("flash", "c.1")));
  let detail = null;
  listen("templstack:flash", (e) => (detail = e.detail));
  announceFlash(doc, { ...saved });
  assert.deepEqual(seen, [
    ["changes", "changed"],
    ["b", { Kind: "info", Text: "Saved" }],
  ]);
  assert.deepEqual(detail, saved);
});

// Scenarios "A handler throws" and "Two handlers".
test("a handler that throws is reported and the next one runs; each runs once", async (t) => {
  const button = h("button", on("click", "c.4", ["posts.remove"]));
  const { errors, requests } = page(t, h("ol", trigger("failure", "c.3")), h("ol", trigger("failure", "c.1")), button);
  button.dispatch("click");
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(seen.map(([who]) => who), ["b"]);
  assert.equal(errors.filter(([message]) => message === "templstack: handler c.3 failed").length, 1);
});

// Scenario "Marker with an option" of both triggers.
test("a flash or failure marker with an option binds nothing and names the reference", async (t) => {
  const { doc, errors } = page(t, h("ol", trigger("flash/once", "c.0")), h("ol", trigger("failure/debounce:100", "c.1")));
  announceFlash(doc, { ...saved });
  announceFailure(doc, "procedure", "posts.remove", 500, "status 500");
  assert.deepEqual(seen, []);
  const named = errors.map(([message]) => message);
  assert.ok(named.some((m) => m.includes("c.0")) && named.some((m) => m.includes("c.1")), named.join("\n"));
});

// Requirement "Flash and failure handlers belong to their element's part":
// a shard rendered again three times leaves one handler; content without
// the marker none.
test("a handler in a shard rendered again is registered once, and goes with its content", async (t) => {
  const { doc, owner, requests } = page(t, ...shard("search", "1", [[0, "t", ""]], h("p", trigger("flash", "c.7", [[0, "t", ""]]))));
  doc.fragments.set("<again>", () => [h("p", trigger("flash", "c.7", [[0, "t", ""]]))]);
  doc.fragments.set("<none>", () => [h("p", {}, "none")]);
  const query = owner.signals.get("0");
  for (const word of ["a", "ab", "abc"]) {
    query.set(word);
    await flush();
    requests.at(-1).respond(200, "text/html; charset=utf-8", "<again>");
    await flush();
  }
  announceFlash(doc, { ...saved });
  assert.equal(seen.length, 1, "one handler after three renders");
  query.set("x");
  await flush();
  requests.at(-1).respond(200, "text/html; charset=utf-8", "<none>");
  await flush();
  announceFlash(doc, { ...saved });
  assert.equal(seen.length, 1, "none once its content is gone");
});

// Scenarios "Procedure no longer pending" (flash-messages), "Flash of a
// procedure's result" (client-reactivity) and "Before the handler resumes":
// a procedure's flash and events come after its bookkeeping, flash first,
// before the awaiting code resumes.
test("a procedure's flash and events come after the bookkeeping, before the awaiting code resumes", async (t) => {
  const button = h("button", on("click", "c.6", ["posts.save"]));
  const { view, requests, listen } = page(t, h("ol", trigger("flash", "c.5", ["posts.save"])), button, ...reactive("c.8", ["posts.save"], ""));
  listen("templstack:flash", () => seen.push(["script flash", probe.call.pending()]));
  view.addEventListener("app:toast", () => seen.push(["app:toast", probe.call.pending()]));
  button.dispatch("click");
  await flush();
  flashed(requests[0], "info%3ASaved", { "X-Templstack-Emit": '[["app:toast","x"]]' });
  await flush();
  assert.deepEqual(seen, [["script flash", false], ["pending", false], ["app:toast", false], ["resumed"]]);
});

// Scenario "After the bookkeeping": a window listener of an event emitted
// by a drop procedure's answer calls it again, and the call is sent.
test("a listener of an emitted event calls a drop procedure again", async (t) => {
  const entry = ["posts.save", "drop"];
  const button = h("button", on("click", "c.4", [entry]));
  const { view, requests } = page(t, button, ...reactive("c.8", [entry], ""));
  view.addEventListener("app:saved", () => seen.push(["again", probe.call.pending(), probe.call.call()]));
  button.dispatch("click");
  await flush();
  requests[0].respond(200, "application/json", JSON.stringify(["i", "5"]), "", { "X-Templstack-Emit": '[["app:saved",""]]' });
  await flush();
  assert.equal(seen[0][1], false);
  assert.equal(requests.length, 2, "the call is sent");
});
