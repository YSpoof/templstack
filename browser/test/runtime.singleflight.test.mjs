// Single flight for procedures (add-single-flight): a call of a procedure
// declared with ui.Refreshes carries the requests of the instances of its
// shards on the page, and its answer's entries land in them, through each
// instance's own send. The server's side is ui/singleflight_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { flush, shard, tick, withTimers } from "./liveFake.mjs";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";

const digestOf = (instance) => `${instance.replaceAll(".", "_")}`.padEnd(22, "D");

const table = {
  a: [
    [(add) => async () => { await add.call(); }, "p"], // a.0
    [(add, n) => async () => { await add.call(); n.set($.add(n.get(), 1n)); }, "ps"], // a.1
    [(s) => (s.pending() ? "busy" : "idle"), "h"], // a.2
    [(add) => add.failed(), "p"], // a.3
    [(add, big) => async () => { await add.call(big.get()); }, "ps"], // a.4
    [(list) => () => { list.refresh(); }, "h"], // a.5
    // func() { done.SetOptimistic(true); done.Set(toggle.Call()) }
    [(done, toggle) => async (e$, run$) => { done.optimistic(true, run$); done.set((await toggle.call())); }, "sp"], // a.6
    [(done) => String(done.get()), "s"], // a.7
    // func() { n.Set(n.Get() + 1); add.Call() }
    [(n, add) => async () => { n.set($.add(n.get(), 1n)); await add.call(); }, "sp"], // a.8
    [(n) => () => { n.set($.add(n.get(), 1n)); }, "s"], // a.9
    // func() { msg.Set(toggle.Call()); done.Set(true) }, inside the list
    [(msg, done, toggle) => async () => { msg.set((await toggle.call())); done.set(true); }, "ssp"], // a.10
    // func() { msg.Set(toggle.Call()); done.Set(true); log.Call(); after.Set(true) }
    [(msg, done, toggle, log, after) => async () => { msg.set((await toggle.call())); done.set(true); (await log.call()); after.set(true); }, "sspps"], // a.11
    [(v) => String(v.get()), "s"], // a.12
    // a.11 with waits for values already settled before log.Call()
    [(msg, done, toggle, log, after) => async () => { msg.set((await toggle.call())); done.set(true); for (let i = 0; i < 20; i++) await null; (await log.call()); after.set(true); }, "sspps"], // a.13
  ],
};

const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

// entry is the inline answer of the rider r: <p>NAME INSTANCE</p>.
const entry = (r, extra = {}) => ({ name: r.name, instance: r.request.instance, html: `<p>${r.name} ${r.request.instance}</p>`, token: testToken, digest: digestOf(r.request.instance), ...extra });

// envelope answers a call with its result and an entry per rider, which
// pick filters and changes; refresh names the refreshed shards.
const envelope = (request, { pick = (r) => entry(r), refresh = "todos.list" } = {}) => {
  const riders = Array.isArray(request.body) ? [] : request.body.shards;
  const headers = refresh === "" ? {} : { "X-Templstack-Refresh": refresh };
  if (riders.length === 0) return [200, "application/json", '["t",""]', "", headers];
  return [200, "application/json", JSON.stringify({ result: ["t", ""], shards: riders.map(pick).filter((e) => e !== null) }), "", headers];
};

// page binds a button calling add, declared with shards, a reactive text of
// the list's pending state, and the nodes; every request waits for the test.
const page = (t, { policy = "overlap", shards = ["todos.list"], nodes, handler = "a.0", payload = null } = {}) => {
  const entry = shards.length > 0 ? ["todos.add", policy, shards] : "todos.add";
  const button = h("button", on("click", handler, payload ?? [entry]));
  const { fetch, requests } = fakeFetch(() => null);
  const doc = makeDocument(button, reactive("a.2", ["todos.list"], "idle"), reactive("a.3", [entry], ""), ...(nodes ?? [...shard("todos.list", "1", [], [], h("p", {}, "old")), ...shard("todos.list", "2", [], [], h("p", {}, "old"))]));
  for (const instance of ["1", "2", "3", "1.1"]) doc.fragments.set(`<p>todos.list ${instance}</p>`, () => [h("p", {}, `new ${instance}`)]);
  doc.fragments.set("<p>fresh</p>", () => [h("p", {}, "fresh")]);
  const log = [];
  doc.addEventListener("templstack:beforeshard", (e) => log.push(["before", e.detail.instance]));
  doc.addEventListener("templstack:shard", (e) => log.push(["shard", e.detail.instance]));
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const click = async () => {
    button.dispatch("click");
    await flush();
  };
  const text = () => doc.textContent;
  return { doc, owner, requests, log, click, text, button };
};

// Scenarios "Call with two instances", "One round trip" and "Call body".
test("a call carries both instances and its answer shows them: one request", async (t) => {
  const p = page(t);
  await p.click();
  assert.equal(p.requests.length, 1);
  assert.deepEqual(p.requests[0].body, {
    args: [],
    shards: [
      { name: "todos.list", request: { instance: "1", args: [], signals: {} } },
      { name: "todos.list", request: { instance: "2", args: [], signals: {} } },
    ],
  });
  assert.match(p.text(), /^busy/, "pending from the send");
  p.requests[0].respond(...envelope(p.requests[0]));
  await flush();
  assert.equal(p.requests.length, 1, "no shard request");
  assert.equal(p.text(), "idlenew 1new 2");
  assert.deepEqual(p.log, [["before", "1"], ["shard", "1"], ["before", "2"], ["shard", "2"]]);
});

// Scenario "No instance on the page", and a procedure that declares none.
test("without an instance or a declaration the body is the plain array", async (t) => {
  for (const options of [{ nodes: [] }, { shards: [] }]) {
    const p = page(t, options);
    await p.click();
    assert.equal(p.requests[0].init.body, "[]");
    p.requests[0].respond(...envelope(p.requests[0]));
    await flush();
    assert.equal(p.requests.length, options.shards ? 3 : 1, "an undeclared shard is refreshed as before");
  }
});

// An entry whose digest is the one sent: the content stays, the digest too.
test("an unchanged entry leaves the content and its digest", async (t) => {
  const p = page(t, { nodes: shard("todos.list", "1", [], [], h("p", {}, "old")) });
  await p.click();
  const digest = "Q".repeat(22);
  p.requests[0].respond(...envelope(p.requests[0], { pick: (r) => entry(r, { html: "<p>fresh</p>", digest }) }));
  await flush();
  assert.equal(p.text(), "idlefresh");
  await p.click();
  assert.equal(p.requests[1].body.shards[0].digest, digest, "the instance sends the digest it applied");
  p.requests[1].respond(...envelope(p.requests[1], { pick: (r) => ({ name: r.name, instance: r.request.instance, digest }) }));
  await flush();
  assert.equal(p.text(), "idlefresh");
  assert.equal(p.requests.length, 2);
  await p.click();
  assert.equal(p.requests[2].body.shards[0].digest, digest, "kept");
});

// Scenario "Entry missing", and an instance bound during the call.
test("a refreshed instance without an entry asks after the answer", async (t) => {
  const p = page(t);
  await p.click();
  p.requests[0].respond(...envelope(p.requests[0], { pick: (r) => (r.request.instance === "1" ? entry(r) : null) }));
  await flush();
  assert.equal(p.requests.length, 2);
  assert.ok(isShard(p.requests[1]) && p.requests[1].body.instance === "2");
  p.requests[1].respond(200, "text/html", "<p>todos.list 2</p>");
  await flush();
  assert.equal(p.text(), "idlenew 1new 2");
});

// An instance sent but not refreshed ends without a request, unchanged.
test("a declared instance the answer does not refresh ends unchanged", async (t) => {
  const p = page(t);
  await p.click();
  assert.match(p.text(), /^busy/);
  p.requests[0].respond(...envelope(p.requests[0], { refresh: "" }));
  await flush();
  assert.equal(p.requests.length, 1);
  assert.equal(p.text(), "idleoldold");
});

// A shard request under way when the call is sent is superseded by the
// ride; one started during the call supersedes the ride, and the answer's
// entry is ignored for it: it is refreshed once more after the answer.
test("rides supersede earlier requests and newer requests supersede rides", async (t) => {
  const refresh = h("button", on("click", "a.5", ["todos.list"]));
  const p = page(t, { nodes: [refresh, ...shard("todos.list", "1", [], [], h("p", {}, "old"))] });
  refresh.dispatch("click");
  await flush();
  assert.ok(isShard(p.requests[0]));
  await p.click();
  assert.equal(p.requests[0].aborted, true, "the earlier request is superseded");
  refresh.dispatch("click");
  await flush();
  assert.equal(p.requests.length, 3);
  p.requests[1].respond(...envelope(p.requests[1]));
  await flush();
  assert.match(p.text(), /old$/, "the ride's entry is not shown");
  assert.equal(p.requests.length, 4, "one refresh after the answer");
  assert.equal(p.requests[2].aborted, true, "the refresh supersedes the newer request");
  p.requests[3].respond(200, "text/html", "<p>todos.list 1</p>");
  await flush();
  assert.equal(p.text(), "idlenew 1");
});

// A handler that writes a signal argument of the shard after the call: the
// shard asks again with the new value.
test("a signal written after the call asks once more with the latest value", async (t) => {
  const n = [0, "i", "0"];
  const p = page(t, { handler: "a.1", payload: [["todos.add", "overlap", ["todos.list"]], n], nodes: shard("todos.list", "1", [], [n], h("p", {}, "old")) });
  await p.click();
  assert.deepEqual(p.requests[0].body.shards[0].request.args, [[0, "i", "0"]]);
  p.requests[0].respond(...envelope(p.requests[0]));
  await flush();
  assert.equal(p.requests.length, 2);
  assert.deepEqual(p.requests[1].body.args, [[0, "i", "1"]]);
});

// Scenario "Failed call": a failure, a redirect, a page refresh and a
// network error leave the instances as they were, without a request.
test("a call that fails, redirects or refreshes the page releases its rides", async (t) => {
  captureErrors(t);
  $.navigateWith({ go: async () => {}, back: () => {}, refresh: () => {} });
  t.after(() => $.navigateWith(null));
  for (const answer of [
    (r) => r.respond(500, "text/plain", "500 internal server error", "", { "X-Templstack-Refresh": "todos.list" }),
    (r) => r.respond(204, "", "", "", { "X-Templstack-Redirect": "/done" }),
    (r) => r.fail(new TypeError("network")),
    (r) => r.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: "x" })),
  ]) {
    const p = page(t);
    await p.click();
    answer(p.requests[0]);
    await flush();
    assert.equal(p.requests.length, 1);
    assert.match(p.text(), /^idle.*oldold$/);
  }
});

// Scenario "Malformed entries": the call fails with malformed response.
test("a malformed envelope fails the call", async (t) => {
  captureErrors(t);
  const malformed = [
    { result: ["t", ""] },
    { result: ["t", ""], shards: [], more: 1 },
    { result: ["t", ""], shards: [{ name: "todos.list", instance: "1", digest: "short" }] },
    { result: ["t", ""], shards: [{ name: "todos.list", instance: 1, digest: "D".repeat(22) }] },
    { result: ["t", ""], shards: [{ name: "todos.list", instance: "1", digest: "D".repeat(22), html: 1 }] },
    { result: ["t", ""], shards: [{ name: "todos.list", instance: "1", digest: "D".repeat(22), poll: 1.5 }] },
    { result: ["t", ""], shards: [{ name: "todos.list", instance: "1", digest: "D".repeat(22), x: 1 }] },
  ];
  for (const body of malformed) {
    const p = page(t);
    await p.click();
    p.requests[0].respond(200, "application/json", JSON.stringify(body), "", { "X-Templstack-Refresh": "todos.list" });
    await flush();
    assert.match(p.text(), /^idlemalformed responseoldold$/, JSON.stringify(body));
    assert.equal(p.requests.length, 1);
  }
});

// Policies: Drop sends nothing, so no ride; Latest's replaced call's rides
// do nothing; Queue rides when the call is sent.
test("the policies decide when a call rides", async (t) => {
  captureErrors(t);
  const drop = page(t, { policy: "drop" });
  await drop.click();
  await drop.click();
  assert.equal(drop.requests.length, 1);

  const latest = page(t, { policy: "latest" });
  await latest.click();
  await latest.click();
  assert.equal(latest.requests[0].aborted, true);
  latest.requests[1].respond(...envelope(latest.requests[1]));
  await flush();
  assert.equal(latest.text(), "idlenew 1new 2");
  assert.equal(latest.requests.length, 2);

  const queue = page(t, { policy: "queue" });
  await queue.click();
  await queue.click();
  assert.equal(queue.requests.length, 1, "the second call waits");
  queue.requests[0].respond(...envelope(queue.requests[0]));
  await flush();
  assert.equal(queue.requests.length, 2);
  assert.equal(queue.requests[1].body.shards.length, 2, "it rides when it is sent");
  queue.requests[1].respond(...envelope(queue.requests[1]));
  await flush();
  assert.equal(queue.text(), "idlenew 1new 2");
});

// Scenario "Over the room": 17 instances, 16 ride, the last is refreshed
// after; a call whose arguments leave no room carries none.
test("instances over the bound or the room are refreshed after the answer", async (t) => {
  const nodes = [];
  for (let i = 1; i <= 17; i++) nodes.push(...shard("todos.list", String(i), [], [], h("p", {}, "old")));
  const p = page(t, { nodes });
  await p.click();
  assert.equal(p.requests[0].body.shards.length, 16);
  p.requests[0].respond(...envelope(p.requests[0], { pick: () => null }));
  await flush();
  assert.deepEqual(p.requests.slice(1).map((r) => r.body.instance), ["1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17"]);

  const big = [0, "t", "x".repeat((1 << 20) - 300)];
  const q = page(t, { handler: "a.4", payload: [["todos.add", "overlap", ["todos.list"]], big] });
  await q.click();
  assert.ok(Array.isArray(q.requests[0].body), "no room: the plain array");
  q.requests[0].respond(...envelope(q.requests[0]));
  await flush();
  assert.equal(q.requests.filter(isShard).length, 2, "both refreshed after");
});

// A debounced instance's wait is cancelled and it rides; a lazy instance
// not seen yet does not ride.
test("a debounced instance rides at once; a lazy unseen one does not", async (t) => {
  withTimers(t);
  const n = [0, "i", "0"];
  const original = globalThis.IntersectionObserver;
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => {
    globalThis.IntersectionObserver = original;
  });
  const nodes = [...shard("todos.list", "1", ["debounce=300"], [n], h("p", {}, "old")), ...shard("todos.list", "2", ["lazy"], [], h("p", {}, "old"))];
  const p = page(t, { nodes });
  // A change of n waits 300 ms.
  p.owner.signals.get("0").set(1n);
  await flush();
  assert.equal(p.requests.length, 0);
  await p.click();
  assert.deepEqual(p.requests.map((r) => (isCall(r) ? r.body.shards.map((s) => s.request.instance) : "shard")), [["1"]]);
  await tick(400);
  assert.equal(p.requests.length, 1, "the wait was cancelled");
});

// The common paths make one request: add (above), a toggle inside the list.
test("a call from inside the list it refreshes makes one request", async (t) => {
  const entryOf = ["todos.toggle", "overlap", ["todos.list"]];
  const toggle = h("button", on("click", "a.0", [entryOf]));
  const p = page(t, { nodes: shard("todos.list", "1", [], [], toggle) });
  toggle.dispatch("click");
  await flush();
  assert.equal(p.requests.length, 1);
  p.requests[0].respond(...envelope(p.requests[0]));
  await flush();
  assert.equal(p.requests.length, 1);
  assert.match(p.text(), /new 1$/);
});

// Scenario "Optimistic layer": the layer ends once the inline content is
// shown, so the old value never shows between the answer and the content.
test("an optimistic layer ends when the inline content is shown", async (t) => {
  const done = [0, "b", false];
  const toggle = ["todos.toggle", "overlap", ["todos.list"]];
  const p = page(t, { handler: "a.6", payload: [done, toggle], nodes: [...reactive("a.7", [done], "false"), ...shard("todos.list", "1", [], [], h("p", {}, "old"))] });
  const seen = [];
  p.doc.addEventListener("templstack:shard", () => seen.push(p.text()));
  await p.click();
  assert.match(p.text(), /trueold$/);
  const rider = p.requests[0].body.shards[0];
  p.requests[0].respond(200, "application/json", JSON.stringify({ result: ["b", false], shards: [entry(rider)] }), "", { "X-Templstack-Refresh": "todos.list" });
  await flush();
  assert.equal(seen.length, 1);
  assert.match(seen[0], /truenew 1$/, "the layer still shows when the content lands");
  assert.match(p.text(), /falsenew 1$/);
  assert.equal(p.requests.length, 1);
});

// A released ride gives the instance back the work it took: a change
// queued in the same handler, a debounced change waiting, or a request
// under way. Whatever ends the call without the list's entry (no refresh,
// a failure, a redirect, a network error), the list asks for the new value.
test("a released ride sends the instance's own pending request", async (t) => {
  captureErrors(t);
  $.navigateWith({ go: async () => {}, back: () => {}, refresh: () => {} });
  t.after(() => $.navigateWith(null));
  const n = [0, "i", "0"];
  const entryOf = ["todos.add", "overlap", ["todos.list"]];
  const endings = {
    "no refresh": (r) => r.respond(...envelope(r, { refresh: "" })),
    failure: (r) => r.respond(500, "text/plain", "500"),
    redirect: (r) => r.respond(204, "", "", "", { "X-Templstack-Redirect": "/done" }),
    network: (r) => r.fail(new TypeError("network")),
  };
  const kinds = {
    // n.Set and add.Call in one handler.
    queued: async () => {
      const p = page(t, { handler: "a.8", payload: [n, entryOf], nodes: shard("todos.list", "1", [], [n], h("p", {}, "old")) });
      await p.click();
      return p;
    },
    // A request of the list under way when the call is sent.
    "in flight": async () => {
      const write = h("button", on("click", "a.9", [n]));
      const p = page(t, { nodes: [write, ...shard("todos.list", "1", [], [n], h("p", {}, "old"))] });
      write.dispatch("click");
      await flush();
      await p.click();
      return p;
    },
    // A debounced change waiting when the call is sent.
    debounced: async () => {
      const p = page(t, { nodes: shard("todos.list", "1", ["debounce=300"], [n], h("p", {}, "old")) });
      p.owner.signals.get("0").set(1n);
      await flush();
      await p.click();
      return p;
    },
  };
  for (const [kind, make] of Object.entries(kinds)) {
    for (const [reason, end] of Object.entries(endings)) {
      const p = await make();
      const call = p.requests.find(isCall);
      end(call);
      await flush();
      const after = p.requests.slice(p.requests.indexOf(call) + 1).filter((r) => isShard(r) && !r.aborted);
      assert.deepEqual(after.map((r) => r.body.args), [[[0, "i", "1"]]], `${kind}, ${reason}`);
    }
  }
});

// A handler inside the shard it refreshes: its statements after the Call,
// up to the next wait, run before the shard's new content lands; those
// after a second wait are abandoned, since the shard rendered again.
test("a handler inside the refreshed shard runs up to its next wait before the content lands", async (t) => {
  captureErrors(t);
  const msg = [0, "t", ""];
  const done = [1, "b", false];
  const after = [2, "b", false];
  const toggle = ["todos.toggle", "overlap", ["todos.list"]];
  for (const [ref, payload, want] of [
    ["a.10", [msg, done, toggle], "ok|true|false"],
    ["a.11", [msg, done, toggle, "todos.log", after], "ok|true|false"],
    ["a.13", [msg, done, toggle, "todos.log", after], "ok|true|false"],
  ]) {
    const button = h("button", on("click", ref, payload));
    const texts = [...reactive("a.12", [msg], ""), "|", ...reactive("a.12", [done], "false"), "|", ...reactive("a.12", [after], "false")];
    const p = page(t, { nodes: [h("div", {}, ...texts), ...shard("todos.list", "1", [], [], button)] });
    button.dispatch("click");
    await flush();
    const call = p.requests[0];
    call.respond(200, "application/json", JSON.stringify({ result: ["t", "ok"], shards: [entry(call.body.shards[0])] }), "", { "X-Templstack-Refresh": "todos.list" });
    await flush();
    const log = p.requests.find((r) => isCall(r) && r.url.includes("todos.log"));
    log?.respond(200, "application/json", '["b",true]');
    await flush();
    assert.equal(p.doc.querySelector("div").textContent, want, ref);
    assert.match(p.text(), /new 1$/, ref);
    assert.equal(ref !== "a.10", log !== undefined, `${ref}: the second call was sent`);
  }
});
