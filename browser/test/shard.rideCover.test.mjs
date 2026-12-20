// A ride sent with the instance's current argument values covers a change to
// exactly those values while it is under way (shardSend.js riding): a
// handler's `q.Set(x); save.Call()` sends the call alone. A ride that ends
// without showing its entry (released, failed) sends the covered values
// itself; a change to other values goes out at once and supersedes it.
//
// | sequence                                    | requests                | shown         |
// |---------------------------------------------|-------------------------|---------------|
// | q.Set(x); save.Call(), the entry lands      | the call                | the ride's    |
// | the same, the call fails                    | the call, then x        | x's answer    |
// | the same, the answer carries no entry       | the call, then x        | x's answer    |
// | the same, q set to y while the call runs    | the call, y, y (refresh)| y's answer    |
// | q waits (debounce), a call takes it as its  | the call, then x        | x's answer    |
// | ride; its entry fails to show or is missing |                         |               |
// | q.Set(x); a.Call(), then b.Call(), b's      | a, b, then x            | x's answer    |
// | entry fails to show                         |                         |               |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { withTransitions } from "./transitionFake.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { settle } from "./taskEnd.mjs";

const table = {
  e: [
    [(q, save) => async () => { q.set("x"); await save.call(); }, "sp"], // e.0: q.Set(x); save.Call()
    [(save) => async () => { await save.call(); }, "p"], // e.1: save.Call()
  ],
};

const q = [0, "t", "a"];
const save = ["todos.save", "overlap", ["search"]];
const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

/**
 * page binds the buttons and the shard "search" over q with words, inside a
 * section that opts in to view transitions when transition is set; requests
 * wait for the test. An answer "<p>boom</p>" fails to show: its content
 * throws when it is built.
 */
const page = (t, { words = [], transition = false } = {}) => {
  const { fetch, requests } = fakeFetch(() => null);
  const button = h("button", on("click", "e.0", [q, save]));
  const call = h("button", on("click", "e.1", [save]));
  const around = transition ? { "data-templstack-transition": "" } : {};
  const doc = makeDocument(h("html", {}, button, call, h("section", around, comment(`ts# ${["search", "1", ...words].join(" ")} ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"))));
  if (transition) withTransitions(doc);
  doc.fragments.get = (html) => () => {
    if (html === "<p>boom</p>") throw new Error("boom");
    return [h("p", {}, html.slice(3, -4))];
  };
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  return {
    button,
    callButton: call,
    n: owner.signals.get("0"),
    requests,
    shards: () => requests.filter(isShard).map((r) => r.body.args[0][2]),
    call: () => requests.find(isCall),
    text: () => doc.querySelector("p").textContent,
  };
};

/** answer answers the call, with an entry of html for its rider unless html is null. */
const answer = (request, html = "<p>ride</p>") => {
  const entries = html === null ? [] : request.body.shards.map((r) => ({ name: r.name, instance: r.request.instance, html, token: testToken, digest: "1".padEnd(22, "D") }));
  request.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: entries }), "", { "X-Templstack-Refresh": "search" });
};

const settled = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

test("q.Set(x); save.Call() sends the call alone, and its ride's entry shows", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settled();
  assert.deepEqual(p.call().body.shards.map((r) => r.request.args[0][2]), ["x"]);
  assert.deepEqual(p.shards(), [], "the change is covered by the ride");
  answer(p.call());
  await settled();
  assert.deepEqual([p.shards(), p.text()], [[], "ride"]);
});

for (const [how, end] of [
  ["fails", (r) => r.respond(500, "text/plain", "500")],
  ["answers without an entry", (r) => answer(r, null)],
]) {
  test(`a ride covering a change that ${how} sends the covered values`, async (t) => {
    const p = page(t);
    p.button.dispatch("click");
    await settled();
    end(p.call());
    await settled();
    assert.deepEqual(p.shards(), ["x"]);
    p.requests.filter(isShard)[0].respond(200, "text/html", "<p>x</p>");
    await settled();
    assert.equal(p.text(), "x");
  });
}

test("a change to other values while the ride runs is sent, and the ride's entry does not show over it", async (t) => {
  const p = page(t);
  p.button.dispatch("click");
  await settled();
  p.n.set("y");
  await settled();
  assert.deepEqual(p.shards(), ["y"]);
  answer(p.call());
  await settled();
  assert.equal(p.text(), "a", "the superseded ride's entry is not shown");
  // The call's refresh asks again: its ride landed nothing (settleRides).
  for (const r of p.requests.filter((r) => isShard(r) && !r.aborted)) r.respond(200, "text/html", "<p>y</p>");
  await settled();
  assert.deepEqual([p.shards(), p.text()], [["y", "y"], "y"]);
});

for (const [how, transition, html] of [
  ["its entry fails to show", false, "<p>boom</p>"],
  ["its entry fails to show in a view transition", true, "<p>boom</p>"],
  ["the answer carries no entry", false, null],
]) {
  test(`a waiting change a call takes as its ride is sent when ${how}`, async (t) => {
    captureErrors(t);
    const p = page(t, { words: ["debounce=300"], transition });
    p.n.set("x");
    await settled();
    p.callButton.dispatch("click");
    await settled();
    assert.deepEqual([p.call().body.shards.map((r) => r.request.args[0][2]), p.shards()], [["x"], []], "the ride took the wait");
    answer(p.call(), html);
    for (let i = 0; i < 10 && p.shards().length === 0; i++) await settled();
    assert.deepEqual(p.shards(), ["x"]);
    p.requests.filter(isShard)[0].respond(200, "text/html", "<p>x</p>");
    await settled();
    assert.equal(p.text(), "x");
  });
}

test("a second call's ride that takes over a covering ride and fails to show sends the covered values", async (t) => {
  captureErrors(t);
  const p = page(t);
  p.button.dispatch("click");
  await settled();
  p.callButton.dispatch("click");
  await settled();
  const [a, b] = p.requests.filter(isCall);
  assert.deepEqual([b.body.shards.map((r) => r.request.args[0][2]), p.shards()], [["x"], []]);
  // a's call stays unanswered: its refresh would ask again by itself.
  assert.equal(a.aborted, false);
  answer(b, "<p>boom</p>");
  for (let i = 0; i < 10 && p.shards().length === 0; i++) await settled();
  assert.deepEqual(p.shards(), ["x"]);
  p.requests.filter(isShard)[0].respond(200, "text/html", "<p>x</p>");
  await settled();
  assert.equal(p.text(), "x");
});
