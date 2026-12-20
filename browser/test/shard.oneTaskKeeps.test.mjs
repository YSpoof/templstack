// What the send at the end of the task (shard.oneTask.test.mjs) leaves as
// it was: a handler reads what it wrote, a listener of rx.Dispatch writes
// before the statement after Dispatch, Pending() shows in the update of the
// change, an optimistic layer waits for the request the change caused, a
// change undone in one handler sends nothing, and a Refresh() beside a
// change in one handler sends one request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate, setTimeout as delay } from "node:timers/promises";
import * as $ from "../expr.js";
import { reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

const seen = [];

const table = {
  e: [
    [(page, d) => () => { page.set(1n); seen.push([page.get(), d.get()]); }, "ss"], // e.0: set, then read
    [(page) => page.get() * 10n, "s"], // e.1: a derived value of page
    [(after, heard) => (e) => { $.dispatch(e, "app:x", ""); after.set(heard.get()); }, "ss"], // e.2: rx.Dispatch, then read
    [(heard) => () => { heard.set("heard"); }, "s"], // e.3: the window's listener of app:x
    [(s) => (s.pending() ? "busy" : "idle"), "h"], // e.4: search.Pending()
    [(shown, q) => (e$, run$) => { shown.optimistic("guess", run$); q.set("go"); }, "ss"], // e.5: a guess and a change
    [(q) => () => { q.set("x"); q.set("a"); }, "s"], // e.6: a change undone
    [(q, s) => () => { q.set("go"); s.refresh(); }, "sh"], // e.7: a change, then Refresh()
    [(q, s) => () => { s.refresh(); q.set("go"); }, "sh"], // e.8: Refresh(), then a change
    [(shown) => shown.get(), "s"], // e.9: a signal as text
  ],
};

const q = [0, "t", "a"];
const page = [1, "i", "3"];
const shown = [3, "t", "base"];

const settle = async () => {
  await delay(5);
  for (let i = 0; i < 10; i++) await setImmediate();
};

/** microtasks runs the microtasks queued so far, as the end of a task does. */
const microtasks = async () => {
  for (let i = 0; i < 100; i++) await null;
};

/**
 * shardPage binds nodes and the shard "search" over q and page; answer
 * answers its requests (null: the test does).
 */
const shardPage = (t, nodes, answer = (r) => [200, "text/html", `<p>${r.body.args.map((a) => a[2]).join(" ")}</p>`]) => {
  seen.length = 0;
  const { fetch, requests } = fakeFetch(answer);
  const doc = makeDocument(...nodes, comment(`ts# search 1 ${JSON.stringify([q, page])}`), h("p", {}, "old"), comment("/ts#"));
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  return { doc, owner, requests, sent: () => requests.map((r) => r.body.args.map((a) => a[2])) };
};

test("a handler reads the signal and the derived value it changed in the next statement", async (t) => {
  const button = h("button", on("click", "e.0", [page, [5, "=", "e.1", [page]]]));
  const p = shardPage(t, [button]);
  button.dispatch("click");
  assert.deepEqual(seen, [[1n, 10n]]);
  await settle();
  assert.deepEqual(p.sent(), [["a", "1"]]);
});

test("the statement after rx.Dispatch reads what a listener of the event wrote", async (t) => {
  const button = h("button", { ...on("click", "e.2", [[2, "t", ""], [4, "t", ""]]), "data-ts-e.3": `e app:x ${JSON.stringify([[4, "t", ""]])}` });
  const owner = start(makeDocument(button), table, { fetch: fakeFetch().fetch });
  t.after(() => owner.dispose());
  button.dispatch("click");
  assert.equal(owner.signals.get("2").get(), "heard");
});

test("Pending() shows in the update of the change", async (t) => {
  const p = shardPage(t, [h("p", {}, ...reactive("e.4", ["search"], "idle"))], null);
  const text = () => p.doc.querySelectorAll("p")[0].textContent;
  p.owner.signals.get("0").set("go");
  await microtasks();
  assert.equal(text(), "busy");
  await settle();
  assert.deepEqual(p.sent(), [["go", "3"]]);
  assert.equal(text(), "busy");
  p.requests[0].respond(200, "text/html", "<p>go 3</p>");
  await settle();
  assert.equal(text(), "idle");
});

test("an optimistic layer ends after the request its run's change caused", async (t) => {
  const button = h("button", on("click", "e.5", [shown, q]));
  const p = shardPage(t, [button, h("p", {}, ...reactive("e.9", [shown], "base"))], null);
  const text = () => p.doc.querySelectorAll("p")[0].textContent;
  button.dispatch("click");
  await microtasks();
  assert.equal(text(), "guess");
  await settle();
  assert.deepEqual(p.sent(), [["go", "3"]], "sent");
  assert.equal(text(), "guess", "the layer waits for the answer");
  p.requests[0].respond(200, "text/html", "<p>go</p>");
  await settle();
  assert.equal(text(), "base");
});

test("a change undone in one handler sends nothing", async (t) => {
  const button = h("button", on("click", "e.6", [q]));
  const p = shardPage(t, [button]);
  p.owner.signals.get("0").set("b");
  await settle();
  p.owner.signals.get("0").set("a");
  await settle();
  button.dispatch("click");
  await settle();
  assert.deepEqual(p.sent(), [
    ["b", "3"],
    ["a", "3"],
  ]);
});

for (const [order, ref] of [
  ["a change, then Refresh()", "e.7"],
  ["Refresh(), then a change", "e.8"],
]) {
  test(`a handler's ${order} sends one request`, async (t) => {
    const button = h("button", on("click", ref, [q, "search"]));
    const p = shardPage(t, [button]);
    button.dispatch("click");
    await settle();
    assert.deepEqual(p.sent(), [["go", "3"]]);
  });
}
