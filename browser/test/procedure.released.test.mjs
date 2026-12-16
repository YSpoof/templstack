// A procedure call whose handler's part of the page was released before the
// answer: a render of the shard the handler is in (a live frame, a poll, a
// refresh) releases its owner. The handler goes on (handler-runs-to-its-end),
// after the answer's flash and emitted events, which are the page's:
// announced while the page stays, never once the page itself was released
// (a navigation in place), which stops the handler too.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";

const seen = [];
const table = {
  c: [
    [(n, p) => async () => { n.set(await p.call()); seen.push(["resumed"]); }, "sp"], // c.0: in the shard
    [() => (f) => { seen.push(["flash handler", f]); }, ""], // c.1
    [() => (f) => { seen.push(["failure handler", f]); }, ""], // c.2
    [(n) => String(n.get()), "s"], // c.3: the signal the handler sets
    [(p) => `${p.pending()}|${p.failed()}`, "p"], // c.4: the call's state
  ],
};

const signal = [1, "i", "0"];
const button = () => h("button", on("click", "c.0", [signal, "app.save"]));

// page binds a page whose shard holds the calling button, with flash and
// failure handlers and the call's state outside it, and records the
// document's and the window's events.
const page = (t) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const value = h("p", {}, ...reactive("c.3", [signal], "0"));
  const state = h("p", {}, ...reactive("c.4", ["app.save"], "false|"));
  const inShard = button();
  const doc = realEvents(
    makeDocument(h("ol", trigger("flash", "c.1")), h("ol", trigger("failure", "c.2")), value, state, ...shard("search", "1", [[0, "t", ""]], inShard)),
  );
  const view = withWindow(doc);
  doc.fragments.set("<again>", () => [button()]);
  doc.addEventListener("templstack:flash", (e) => seen.push(["templstack:flash", e.detail]));
  doc.addEventListener("templstack:error", (e) => seen.push(["templstack:error", e.detail]));
  view.addEventListener("app:toast", (e) => seen.push(["app:toast", e.detail]));
  const owner = start(doc, table, { fetch });
  return { errors, requests, owner, inShard, value, state };
};

// call clicks the button in the shard, then renders the shard again before
// the call's answer: the handler's owner is released. It returns the call's
// request.
const callThenRender = async (p) => {
  p.inShard.dispatch("click");
  await flush();
  const call = p.requests.at(-1);
  assert.equal(p.state.textContent, "true|", "the call is pending");
  p.owner.signals.get("0").set("go");
  await flush();
  p.requests.at(-1).respond(200, "text/html; charset=utf-8", "<again>");
  await flush();
  assert.notEqual(p.requests.at(-1), call, "the shard was requested");
  return call;
};

const flashed = { "X-Templstack-Flash": "success%3ASaved", "X-Templstack-Emit": '[["app:toast","x"]]' };

test("a call whose handler's part was released announces its flash and events, then the handler goes on", async (t) => {
  const p = page(t);
  const call = await callThenRender(p);
  call.respond(200, "application/json", JSON.stringify(["i", "5"]), "", flashed);
  await flush();
  assert.deepEqual(seen, [
    ["templstack:flash", { kind: "success", text: "Saved" }],
    ["flash handler", { Kind: "success", Text: "Saved" }],
    ["app:toast", "x"],
    ["resumed"],
  ]);
  assert.equal(p.value.textContent, "5", "the handler's signal is set");
  assert.equal(p.state.textContent, "false|", "the call no longer pends");
  assert.deepEqual(p.errors, []);
});

test("a failed call whose handler's part was released announces its failure, and the handler fails as any", async (t) => {
  const p = page(t);
  const call = await callThenRender(p);
  call.respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(seen, [
    ["templstack:error", { kind: "procedure", name: "app.save", status: 500, reason: "status 500" }],
    ["failure handler", { Kind: "procedure", Name: "app.save", Status: 500n, Reason: "status 500" }],
  ]);
  assert.equal(p.state.textContent, "false|status 500", "Failed() is the page's");
  assert.equal(p.errors.length, 1);
  assert.equal(p.errors[0][0], "templstack: handler c.0 failed");
});

test("a call whose page was released announces nothing", async (t) => {
  for (const answer of [
    (call) => call.respond(200, "application/json", JSON.stringify(["i", "5"]), "", flashed),
    (call) => call.respond(500, "text/plain", "boom"),
  ]) {
    const p = page(t);
    const call = await callThenRender(p);
    p.owner.dispose(); // a navigation in place released the page
    answer(call);
    await flush();
    assert.deepEqual(seen, []);
    assert.equal(p.value.textContent, "0");
    assert.deepEqual(p.errors, []);
  }
});
