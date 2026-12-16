import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { serverUrl } from "../procedure.js";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";

const json = (value) => [200, "application/json", JSON.stringify(value)];
const attribute = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });
const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];

const runs = { pending: 0 };
const table = {
  d: [
    [(p) => async () => { await p.call(); }, "p"], // d.0: call
    [(p) => (runs.pending++, p.pending()), "p"], // d.1: pending, as an attribute
    [(p) => p.failed(), "p"], // d.2: failed, as text
    [(p) => (p.pending() ? "busy" : "idle"), "p"], // d.3: pending, as text
  ],
};

// page has a button that calls procedure "save", a second button disabled
// while it is pending, and texts showing its pending and failed state.
const page = (fetch) => {
  const button = h("button", attribute("e", "click", "d.0", ["save"]));
  const other = h("button", attribute("b", "disabled", "d.1", ["save"]));
  const doc = makeDocument(button, other, reactive("d.3", ["save"], "idle"), "|", reactive("d.2", ["save"], ""));
  start(doc, table, { fetch });
  return { button, other, doc };
};

test("pending is true while a call is under way, for every binding of the procedure", async () => {
  const { fetch, requests } = fakeFetch();
  const { button, other, doc } = page(fetch);
  button.dispatch("click");
  await settle();
  assert.equal(other.getAttribute("disabled"), "");
  assert.equal(doc.textContent, "busy|");
  requests[0].respond(...json(["b", true]));
  await settle();
  assert.equal(other.getAttribute("disabled"), null);
  assert.equal(doc.textContent, "idle|");
});

test("pending stays true until the last of several calls ends, and changes only twice", async () => {
  const { fetch, requests } = fakeFetch();
  const { button, other } = page(fetch);
  runs.pending = 0;
  button.dispatch("click");
  button.dispatch("click");
  await settle();
  requests[0].respond(...json(["b", true]));
  await settle();
  assert.equal(other.getAttribute("disabled"), "");
  requests[1].respond(...json(["b", true]));
  await settle();
  assert.equal(other.getAttribute("disabled"), null);
  assert.equal(runs.pending, 2, "the binding ran for true and for false only");
});

test("failed holds a short message after a failure and is cleared by a success", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const { button, doc } = page(fetch);
  const failed = () => doc.textContent.split("|")[1];
  const answers = [
    (r) => r.respond(500, "text/plain", "500 internal server error"),
    (r) => r.fail(new TypeError("Failed to fetch")),
    (r) => r.respond(200, "application/json", "nonsense"),
    (r) => r.respond(...json(["b", true])),
  ];
  const shown = [];
  for (const answer of answers) {
    button.dispatch("click");
    await settle();
    answer(requests.at(-1));
    await settle();
    shown.push(failed());
  }
  assert.deepEqual(shown, ["status 500", "network", "malformed response", ""]);
  assert.equal(errors.length, 3, "each failure is still reported");
});

test("each page has its own procedure state, shared with its shards", async () => {
  const { fetch, requests } = fakeFetch();
  const first = page(fetch);
  const second = page(fetch);
  first.button.dispatch("click");
  await settle();
  assert.equal(first.other.getAttribute("disabled"), "");
  assert.equal(second.other.getAttribute("disabled"), null);
  requests[0].respond(...json(["b", true]));
  await settle();

  const inside = h("button", attribute("b", "disabled", "d.1", ["save"]));
  const button = h("button", attribute("e", "click", "d.0", ["save"]));
  const doc = makeDocument(button, comment('ts# part 1 [[0,"t",""]]'), inside, comment("/ts#"));
  start(doc, table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(inside.getAttribute("disabled"), "", "the shard's binding sees the page's call");
});

test("disposal aborts a call under way; the handler stops there and nothing is logged", async (t) => {
  const errors = captureErrors(t);
  for (const ignoreAbort of [false, true]) {
    const after = [];
    const t2 = { d: [[(p) => async () => { await p.call(); after.push("ran"); }, "p"], table.d[1]] };
    const { fetch, requests } = fakeFetch(undefined, { ignoreAbort });
    const button = h("button", attribute("e", "click", "d.0", ["save"]));
    const other = h("button", attribute("b", "disabled", "d.1", ["save"]));
    const owner = start(makeDocument(button, other), t2, { fetch });
    button.dispatch("click");
    await settle();
    owner.dispose();
    assert.equal(requests[0].aborted, true);
    // With ignoreAbort the response still arrives, as when it was on its way.
    requests[0].respond(...json(["b", true]));
    await settle();
    assert.deepEqual(after, [], `ignoreAbort ${ignoreAbort}: the statement after the call did not run`);
  }
  assert.deepEqual(errors, []);
});

test("disposal while an effect's apply awaits a call stops it without a report", async (t) => {
  const errors = captureErrors(t);
  const after = [];
  const t2 = {
    d: [
      [(n) => n.get(), "s"],
      [(p) => async (v) => { await p.call(v); after.push(v); }, "p"],
    ],
  };
  const { fetch, requests } = fakeFetch(undefined, { ignoreAbort: true });
  const doc = makeDocument(comment(`ts! d.0 d.1 ${JSON.stringify([[[0, "i", "0"]], ["save"]])}`));
  const owner = start(doc, t2, { fetch });
  owner.signals.get("0").set(1n);
  await settle();
  assert.equal(requests.length, 1);
  owner.dispose();
  requests[0].respond(...json(["b", true]));
  await settle();
  assert.deepEqual(after, []);
  assert.deepEqual(errors, []);
});

test("a shard replaced while its handler awaits a call does not stop the handler", async (t) => {
  const errors = captureErrors(t);
  const after = [];
  const t2 = {
    d: [
      [(p, tag) => async () => { await p.call(); after.push(tag); }, "pt"],
      [(q) => q.get(), "s"],
    ],
  };
  const { fetch, requests } = fakeFetch((r) => (r.url.startsWith(serverUrl("/_templstack/shard/")) ? [200, "text/html", "new"] : null));
  const inside = h("button", attribute("e", "click", "d.0", ["save", "inside"]));
  const outside = h("button", attribute("e", "click", "d.0", ["save", "outside"]));
  const doc = makeDocument(outside, comment('ts# part 1 [[0,"t",""]]'), inside, comment("/ts#"));
  doc.fragments.set("new", () => [h("i", {}, "new")]);
  const { signals } = start(doc, t2, { fetch });
  inside.dispatch("click");
  outside.dispatch("click");
  await settle();
  signals.get("0").set("x"); // the shard renders again and drops its old content
  await settle();
  const calls = requests.filter((r) => r.url.startsWith(serverUrl("/_templstack/call/")));
  // Both calls go on, and so do both handlers: a handler's run belongs to
  // its page (handler-runs-to-its-end).
  assert.deepEqual(calls.map((r) => r.aborted), [false, false]);
  calls[0].respond(...json(["b", true]));
  calls[1].respond(...json(["b", true]));
  await settle();
  assert.deepEqual(after, ["inside", "outside"]);
  assert.deepEqual(errors, []);
});

test("code after a call does not run for a disposal before the answer is delivered", async (t) => {
  const errors = captureErrors(t);
  const late = [];
  // Dispose k microtasks after the response arrives. The runtime checks the
  // owner when it delivers the answer; resuming after await takes one more
  // microtask, so a disposal in exactly that one can still let the code run
  // (JavaScript has no way to check inside the resumption). Every earlier
  // disposal stops it, and later ones find the code already run.
  const ticks = [];
  for (let k = 0; k < 16; k++) {
    let owner;
    const t2 = { d: [[(p) => async () => { await p.call(); late.push([k, owner.disposed]); }, "p"]] };
    const { fetch, requests } = fakeFetch();
    const button = h("button", attribute("e", "click", "d.0", ["save"]));
    owner = start(makeDocument(button), t2, { fetch });
    button.dispatch("click");
    await settle();
    requests[0].respond(...json(["b", true]));
    for (let i = 0; i < k; i++) await Promise.resolve();
    owner.dispose();
    await settle();
    ticks.push(late.some(([at]) => at === k) ? (late.find(([at]) => at === k)[1] ? "slipped" : "ran before") : "stopped");
  }
  const firstRan = ticks.findIndex((tick) => tick !== "stopped");
  assert.ok(ticks.slice(0, firstRan).every((tick) => tick === "stopped"));
  assert.ok(ticks.slice(firstRan + 1).every((tick) => tick === "ran before"), "at most the one microtask before resumption slips");
  assert.deepEqual(errors, []);
});

test("disposal between two awaited calls stops before the second", async (t) => {
  const errors = captureErrors(t);
  const steps = [];
  let owner;
  const t2 = {
    d: [[(p) => async () => { await p.call(); steps.push("first"); owner.dispose(); await p.call(); steps.push("second"); }, "p"]],
  };
  const { fetch, requests } = fakeFetch(() => json(["b", true]));
  const button = h("button", attribute("e", "click", "d.0", ["save"]));
  owner = start(makeDocument(button), t2, { fetch });
  button.dispatch("click");
  await settle();
  assert.deepEqual(steps, ["first"]);
  assert.equal(requests.length, 1, "the second call was not sent");
  assert.deepEqual(errors, []);
});

test("a handler whose part is replaced in the tick its answer lands runs its statements once; its next call is sent", async (t) => {
  // A handler's run belongs to its page (handler-runs-to-its-end); the
  // refusal in procedure.js run is left to the page's release.
  const errors = captureErrors(t);
  const steps = [];
  const t2 = {
    d: [[(p) => async () => { await p.call(); steps.push("after"); await p.call(); steps.push("second"); }, "p"]],
  };
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(comment('ts# part 1 [[5,"t","a"]]'), h("button", attribute("e", "click", "d.0", ["save"])), comment("/ts#"));
  doc.fragments.set("again", () => [h("i", {}, "new")]);
  const { signals } = start(doc, t2, { fetch });
  doc.childNodes[1].dispatch("click");
  signals.get("5").set("b"); // the shard renders again
  await settle();
  const call = requests.find((r) => r.url.startsWith(serverUrl("/_templstack/call/")));
  const shard = requests.find((r) => r.url.startsWith(serverUrl("/_templstack/shard/")));
  // Both answers land in the same tick.
  shard.respond(200, "text/html", "again");
  call.respond(...json(["b", true]));
  await settle();
  assert.deepEqual(steps, ["after"]);
  assert.equal(requests.filter((r) => r.url.startsWith(serverUrl("/_templstack/call/"))).length, 2, "the next call was sent");
  assert.deepEqual(errors, []);
});

// Requirement "Pending state per procedure": a shard rendered again while a
// call is under way. The server renders its new content with the procedure
// at rest; its bindings show the page's state from their first run.
test("a shard rendered again during a call shows the call's pending and failed state", async () => {
  const shardUrl = serverUrl("/_templstack/shard/");
  const { fetch, requests } = fakeFetch((r) => (r.url.startsWith(shardUrl) ? [200, "text/html", "new"] : null));
  const content = () => [h("i", attribute("b", "aria-busy", "d.1", ["save"])), reactive("d.3", ["save"], "idle"), "|", reactive("d.2", ["save"], "")];
  const button = h("button", attribute("e", "click", "d.0", ["save"]));
  const doc = makeDocument(button, comment('ts# part 1 [[0,"i","0"]]'), ...content(), comment("/ts#"));
  doc.fragments.set("new", content);
  const { signals } = start(doc, table, { fetch });
  const shown = () => [doc.childNodes[2].getAttribute("aria-busy"), doc.textContent];
  const rerender = async (n) => {
    signals.get("0").set(n);
    await settle();
    await settle();
  };
  const call = () => requests.filter((r) => r.url.startsWith(serverUrl("/_templstack/call/"))).at(-1);
  button.dispatch("click");
  await settle();
  await rerender(1n);
  assert.deepEqual(shown(), ["", "busy|"], "pending in the new content");
  call().respond(500, "text/plain", "500 internal server error");
  await settle();
  assert.deepEqual(shown(), [null, "idle|status 500"]);
  await rerender(2n);
  assert.deepEqual(shown(), [null, "idle|status 500"], "the failure stays in the new content");
});

// The same for a shard's own state, read in another shard rendered again
// while the first one's request is under way.
test("a shard rendered again while another shard's request is under way shows its pending state", async () => {
  const shardUrl = serverUrl("/_templstack/shard/");
  const { fetch, requests } = fakeFetch();
  const t2 = { d: [[(x) => (x.pending() ? "busy" : "idle"), "h"]] };
  const content = () => [reactive("d.0", ["slow"], "idle")];
  const doc = makeDocument(comment('ts# slow 1 [[0,"i","0"]]'), comment("/ts#"), comment('ts# part 2 [[1,"i","0"]]'), ...content(), comment("/ts#"));
  doc.fragments.set("new", content);
  const { signals } = start(doc, t2, { fetch });
  signals.get("0").set(1n); // slow's request stays under way
  await settle();
  assert.equal(doc.textContent, "busy");
  signals.get("1").set(1n);
  await settle();
  requests.filter((r) => r.url.startsWith(shardUrl)).at(-1).respond(200, "text/html", "new");
  await settle();
  await settle();
  assert.equal(doc.textContent, "busy", "pending in the new content");
});
