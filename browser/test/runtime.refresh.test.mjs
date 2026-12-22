// Rendering shards again on request (add-shard-refresh): x.refresh() in a
// handler, the X-Templstack-Refresh header of a procedure's answer, and the
// page's registry of live instances.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

const table = {
  a: [
    [(list) => () => { list.refresh(); }, "h"], // a.0
    [(n, list) => () => { n.set($.add(n.get(), 1n)); list.refresh(); }, "sh"], // a.1
    [(add) => async () => { await add.call(); }, "p"], // a.2
    [(list, n) => () => { list.refresh(); n.set($.add(n.get(), 1n)); }, "hs"], // a.3
    [(add, n) => async () => { await add.call(); n.set($.add(n.get(), 1n)); }, "ps"], // a.4
  ],
};

const isShardRequest = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const shardRequests = (requests) => requests.filter(isShardRequest);

// page builds a document with the given nodes and binds it; shard requests
// answer with "<p>new</p>", calls with the given answer.
const page = (nodes, call = () => [200, "application/json", '["t",""]']) => {
  const { fetch, requests } = fakeFetch((r) => (isShardRequest(r) ? [200, "text/html", "<p>new</p>"] : call(r)));
  const doc = makeDocument(...nodes);
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const owner = start(doc, table, { fetch });
  return { doc, owner, requests };
};

const button = (ref, payload) => h("button", { ...on("click", ref, payload) });

// Scenarios "Two instances" and "Handler refreshes a list".
test("a handler's refresh renders every instance of the shard once", async () => {
  const click = button("a.0", ["todos.list"]);
  const { requests, doc } = page([click, shard("todos.list", "1", [], h("p", {}, "old")), shard("todos.list", "2", [], h("p", {}, "old")), shard("other", "3", [])]);
  click.dispatch("click");
  await settle();
  assert.deepEqual(
    shardRequests(requests).map((r) => [new URL(r.url).pathname, r.body.instance]),
    [
      ["/_templstack/shard/todos.list", "1"],
      ["/_templstack/shard/todos.list", "2"],
    ],
  );
  assert.equal(doc.textContent, "newnew");
});

// Scenario "Refresh with a signal change".
test("a refresh and a signal change made together send one request", async () => {
  const click = button("a.1", [[0, "i", "0"], "todos.list"]);
  const { requests } = page([click, shard("todos.list", "1", [[0, "i", "0"]])]);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "i", "1"]]);
});

// A refresh before the signal change in the same handler: still one request,
// with the new value.
test("a refresh and then a signal change in one handler send one request", async () => {
  const click = button("a.3", ["todos.list", [0, "i", "0"]]);
  const { requests } = page([click, shard("todos.list", "1", [[0, "i", "0"]])]);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "i", "1"]]);
});

// Scenario "Procedure refreshes the list".
test("a call's refresh header renders the named shards again after a 200", async () => {
  const click = button("a.2", ["todos.add"]);
  const answer = () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "todos.list,todos.summary,missing" }];
  const { requests, doc } = page([click, shard("todos.list", "1", [], "a"), shard("todos.summary", "2", [], "b"), shard("other", "3", [], "c")], answer);
  click.dispatch("click");
  await settle();
  await settle();
  assert.deepEqual(
    shardRequests(requests).map((r) => new URL(r.url).pathname),
    ["/_templstack/shard/todos.list", "/_templstack/shard/todos.summary"],
  );
  assert.equal(doc.textContent, "newnewc");
});

// A header joined from two fields (", "), repeated names and names that are
// not shard names.
test("tampered refresh headers refresh each named instance once and nothing else", async () => {
  for (const [header, want] of [
    ["todos.list, todos.summary", ["todos.list", "todos.summary"]],
    ["todos.list,todos.list", ["todos.list"]],
    [" todos.list", ["todos.list"]],
    ["../x,,todos.list/..", []],
  ]) {
    const click = button("a.2", ["todos.add"]);
    const answer = () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": header }];
    const { requests } = page([click, shard("todos.list", "1", []), shard("todos.summary", "2", []), shard("x", "3", [])], answer);
    click.dispatch("click");
    await settle();
    await settle();
    assert.deepEqual(shardRequests(requests).map((r) => new URL(r.url).pathname.slice("/_templstack/shard/".length)), want, header);
  }
});

// A redirect answer carries no refresh, whatever its headers say.
test("a redirect answer that carries the header refreshes nothing", async (t) => {
  const $ = await import("../expr.js");
  $.navigateWith({ go: async () => {}, back: () => {} });
  t.after(() => $.navigateWith(null));
  captureErrors(t);
  const click = button("a.2", ["todos.add"]);
  const answer = () => [204, "", "", "", { "X-Templstack-Redirect": "/done", "X-Templstack-Refresh": "todos.list" }];
  const { requests } = page([click, shard("todos.list", "1", [])], answer);
  click.dispatch("click");
  await settle();
  await settle();
  assert.equal(requests.length, 1, "the call only");
});

// A refresh while the instance's request is under way: the newest
// arguments land last.
test("a refresh during a request supersedes it with the newest values", async () => {
  const click = button("a.0", ["todos.list"]);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(click, shard("todos.list", "1", [[0, "i", "0"]], "old"));
  doc.fragments.set("<p>0</p>", () => ["zero"]);
  doc.fragments.set("<p>1</p>", () => ["one"]);
  const { signals } = start(doc, table, { fetch });
  click.dispatch("click");
  await settle();
  signals.get("0").set(1n);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(requests[0].aborted, true);
  assert.deepEqual(requests[1].body.args, [[0, "i", "1"]]);
  requests[1].respond(200, "text/html", "<p>1</p>");
  await settle();
  assert.equal(doc.textContent, "one");
});

// Scenarios "Shard not on the page" and "Failed call".
test("a header without instances, a failed call and a call without the header send no shard request", async (t) => {
  captureErrors(t);
  for (const answer of [
    () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "hello.results" }],
    () => [500, "text/plain", "500 internal server error", "", { "X-Templstack-Refresh": "todos.list" }],
    () => [200, "application/json", '["t",""]'],
  ]) {
    const click = button("a.2", ["todos.add"]);
    const { requests } = page([click, shard("todos.list", "1", [])], answer);
    click.dispatch("click");
    await settle();
    await settle();
    assert.equal(requests.length, 1, "the call only");
  }
});

// The code after the awaited call runs before the refresh goes out: one
// request, with the value it wrote.
test("a call's refresh joins the writes of the code after the call", async () => {
  const click = button("a.4", ["todos.add", [0, "i", "0"]]);
  const answer = () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "todos.list" }];
  const { requests } = page([click, shard("todos.list", "1", [[0, "i", "0"]])], answer);
  click.dispatch("click");
  await settle();
  await settle();
  const shardBodies = shardRequests(requests).map((r) => r.body.args);
  assert.deepEqual(shardBodies, [[[0, "i", "1"]]]);
});

// The documented pattern: a checkbox inside the list calls a procedure that
// names the list; the list renders again (another item's refresh) while the
// call is under way, which releases the checkbox's owner. The call's answer
// still refreshes the list.
test("a call's refresh survives the release of its handler's owner", async () => {
  const toggle = button("a.2", ["todos.toggle"]);
  const outside = button("a.0", ["todos.list"]);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(outside, shard("todos.list", "1", [], toggle));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  start(doc, table, { fetch });
  toggle.dispatch("click");
  await settle();
  outside.dispatch("click");
  await settle();
  assert.equal(requests.length, 2, "the call, then the list");
  requests[1].respond(200, "text/html", "<p>new</p>");
  await settle();
  assert.equal(requests[0].aborted, false, "the call goes on");
  requests[0].respond(200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "todos.list" });
  await settle();
  await settle();
  assert.equal(requests.length, 3);
  assert.equal(new URL(requests[2].url).pathname, "/_templstack/shard/todos.list");
});

// Scenario "Instance of replaced content".
test("instances of replaced content leave the registry; their successors join", async () => {
  const click = button("a.0", ["inner"]);
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", r.body.instance === "1" ? "<outer>" : "<inner>"]);
  const doc = makeDocument(click, shard("outer", "1", [[0, "i", "0"]], shard("inner", "1.1", [], "old")));
  doc.fragments.set("<outer>", () => shard("inner", "1.1", [], "fresh"));
  doc.fragments.set("<inner>", () => [h("i", {}, "inner")]);
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set(1n);
  await settle();
  assert.equal(doc.textContent, "fresh");
  click.dispatch("click");
  await settle();
  assert.deepEqual(
    requests.map((r) => r.body.instance),
    ["1", "1.1"],
  );
  assert.equal(doc.textContent, "inner");
});

// Scenario "Navigation": each bound page has its own registry.
test("a page's refresh does not reach another page's instances", async () => {
  const first = page([shard("hello.results", "1", [])]);
  first.owner.dispose();
  const click = button("a.2", ["todos.add"]);
  const second = page([click], () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "hello.results" }]);
  click.dispatch("click");
  await settle();
  await settle();
  assert.equal(first.requests.length, 0);
  assert.equal(second.requests.length, 1, "the call only");
});

// Scenario "Malformed shard capture".
test("a shard capture that is not a name skips the binding", async (t) => {
  const errors = captureErrors(t);
  const click = button("a.0", [5]);
  const { requests } = page([click, shard("todos.list", "1", [])]);
  click.dispatch("click");
  await settle();
  assert.equal(requests.length, 0);
  assert.ok(errors.some(([message]) => String(message).includes("binding a.0 skipped")), JSON.stringify(errors));
});
