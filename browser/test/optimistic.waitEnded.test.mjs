// A shard's wait that ends without a request (the change undone, covered by
// a request, the instance released) ends at once for the optimistic layers
// that waited for it (optimistic.js requestLife): a layer over such a change
// ends with its run, not after the 30 s limit.
//
// | sequence                                                    | the layer ends              |
// |-------------------------------------------------------------|-----------------------------|
// | guess and q changed, the next listener of the event undoes  | with the event (no request) |
// | the same on a shard with a 300 ms debounce, undone inside   | when the change is undone   |
// | debounced change, then a call that takes it as a ride       | when the ride's entry lands |
// | a request in flight, a change undone to its values          | when its answer lands       |
import { test } from "node:test";
import assert from "node:assert/strict";
import { reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { settle } from "./taskEnd.mjs";

const table = {
  e: [
    [(shown, q) => (e$, run$) => { shown.optimistic("guess", run$); q.set("go"); }, "ss"], // e.0: a guess and a change
    [(q) => () => { q.set("a"); }, "s"], // e.1: the change undone
    [(shown) => shown.get(), "s"], // e.2: a signal as text
    [(save) => async () => { await save.call(); }, "p"], // e.3: save.Call() with ui.Refreshes(search)
  ],
};

const q = [0, "t", "a"];
const shown = [1, "t", "base"];

/** until settles until check holds, a second at most. */
const until = async (check) => {
  for (let i = 0; i < 500 && !check(); i++) await settle();
};

/**
 * page binds button, a text of shown and the shard "search" over q with
 * words; every request is answered. Requests went out for b, then a: the
 * latest sent carries q's value.
 */
const page = async (t, words, button) => {
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", `<p>${r.body.args[0][2]}</p>`]);
  const doc = makeDocument(button, h("p", {}, ...reactive("e.2", [shown], "base")), comment(`ts# ${["search", "1", ...words].join(" ")} ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"));
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const n = owner.signals.get("0");
  n.set("b");
  await until(() => requests.length === 1);
  n.set("a");
  await until(() => requests.length === 2);
  return { requests, n, text: () => doc.querySelectorAll("p")[0].textContent };
};

test("a layer over a change the next listener of the event undoes ends with the event", async (t) => {
  const button = h("button", { ...on("click", "e.0", [shown, q]), ...on("click", "e.1", [q]) });
  const p = await page(t, [], button);
  await button.dispatchAsUser("click");
  await settle();
  await settle();
  assert.equal(p.requests.length, 2, "nothing sent");
  assert.equal(p.text(), "base");
});

test("a layer over a debounced change undone inside the debounce ends when it is undone", async (t) => {
  const button = h("button", on("click", "e.0", [shown, q]));
  const p = await page(t, ["debounce=300"], button);
  assert.equal(p.requests.length, 2);
  button.dispatch("click");
  await settle();
  assert.equal(p.text(), "guess", "the wait is under way");
  p.n.set("a");
  await settle();
  await settle();
  assert.equal(p.text(), "base");
  assert.equal(p.requests.length, 2, "nothing sent");
});

const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");
const save = ["todos.save", "overlap", ["search"]];

/**
 * waitingPage binds nodes, a text of shown and the shard "search" over q
 * with words; requests wait for the test.
 */
const waitingPage = (t, words, ...nodes) => {
  const { fetch, requests } = fakeFetch(() => null);
  const doc = makeDocument(...nodes, h("p", {}, ...reactive("e.2", [shown], "base")), comment(`ts# ${["search", "1", ...words].join(" ")} ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#"));
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  const texts = () => doc.querySelectorAll("p").map((p) => p.textContent);
  return { requests, n: owner.signals.get("0"), texts, shards: () => requests.filter(isShard) };
};

test("a layer over a debounced change a call takes as its ride ends when the ride's entry lands", async (t) => {
  const guess = h("button", on("click", "e.0", [shown, q]));
  const call = h("button", on("click", "e.3", [save]));
  const p = waitingPage(t, ["debounce=300"], guess, call);
  guess.dispatch("click");
  await settle();
  call.dispatch("click");
  await settle();
  const request = p.requests.find(isCall);
  assert.deepEqual(request.body.shards.map((r) => r.request.args[0][2]), ["go"], "the ride carries the change");
  await settle();
  assert.deepEqual(p.texts(), ["guess", "a"], "the layer waits for the ride");
  const entries = request.body.shards.map((r) => ({ name: r.name, instance: r.request.instance, html: "<p>ride go</p>", token: testToken, digest: "1".padEnd(22, "D") }));
  request.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: entries }), "", { "X-Templstack-Refresh": "search" });
  await until(() => p.texts()[1] === "ride go");
  await settle();
  assert.deepEqual(p.texts(), ["base", "ride go"]);
  assert.equal(p.shards().length, 0);
});

test("a layer over a change undone to the values of the request in flight ends when its answer lands", async (t) => {
  const button = h("button", { ...on("click", "e.0", [shown, q]), ...on("click", "e.1", [q]) });
  const p = waitingPage(t, [], button);
  p.n.set("b");
  await settle();
  p.shards()[0].respond(200, "text/html", "<p>b</p>");
  await settle();
  p.n.set("a");
  await settle();
  assert.equal(p.shards().length, 2, "a in flight");
  await button.dispatchAsUser("click");
  await settle();
  await settle();
  assert.deepEqual([p.texts()[0], p.shards().length], ["guess", 2], "nothing sent; the layer waits for a's answer");
  p.shards()[1].respond(200, "text/html", "<p>a</p>");
  await settle();
  await settle();
  assert.deepEqual(p.texts(), ["base", "a"]);
});
