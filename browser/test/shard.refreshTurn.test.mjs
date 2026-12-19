// A refresh covers the argument changes of its own turn (shardoptions.md):
// a debounced shard whose argument changes in the same turn as its
// Refresh() sends one request, never a trailing one for the same values.
//
// The order of events in the runtime. A Refresh() queues the request
// (shardSend.js queue), which reads its arguments when it is sent, once the
// bindings of the update are up to date (reactive.js afterBindings). A
// signal write schedules the shard's argument binding (runtime.js
// bindShard), which runs in that same update before the request leaves and
// calls timing.changed().
//
// | turn                           | before                                   | now                                 |
// |--------------------------------|------------------------------------------|-------------------------------------|
// | set, then Refresh()            | request at once (new values), and the    | one request at once (new values)    |
// |                                | debounce armed: a second, same values    |                                     |
// | Refresh(), then set            | as above: the request reads its values   | one request at once (new values)    |
// |                                | at send, the debounce sends them again   |                                     |
// | Refresh() during a pending wait| one request at once, the wait cancelled  | the same                            |
// | set alone                      | one request after the debounce           | the same                            |
// | two Refresh() in one turn      | one request at once                      | the same                            |
// | Refresh(), set in a later task | one at once (old values), one after the  | the same: the trailing one carries  |
// |                                | debounce (new values)                    | the final values                    |
// | change and change back while   | a second request for the values already  | none: the wait ends, nothing sent   |
// | waiting, after a request       | asked for                                |                                     |
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { shard, tick, withTimers } from "./liveFake.mjs";

const table = {
  e: [
    [(n) => n.get(), "s"], // e.0: the effect's value
    [(sort, list) => (v) => { sort.set(`by${v}`); list.refresh(); }, "sh"], // e.1: set, then refresh
    [(list, sort) => (v) => { list.refresh(); sort.set(`by${v}`); }, "hs"], // e.2: refresh, then set
    [(list) => () => { list.refresh(); list.refresh(); }, "h"], // e.3: two refreshes
    [(list, sort) => async () => { list.refresh(); await settle(); sort.set("late"); }, "hs"], // e.4: set in a later task
    [(list) => () => { list.refresh(); }, "h"], // e.5: a refresh
    [(sort, list) => () => { sort.set("bydate"); list.refresh(); }, "sh"], // e.6: a handler's set, then refresh
    [(list, sort) => () => { list.refresh(); sort.set("bydate"); }, "hs"], // e.7: a handler's refresh, then set
  ],
};

const debounce = 2000;
const q = [0, "t", ""]; // the search text
const sort = [1, "t", "byname"]; // the sort, another argument
const trigger = [2, "t", ""]; // what the effect watches

// page binds a document with nodes and the debounced shard "search" over q
// and sort; every request is answered at once with its argument values.
const page = (t, nodes) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", `<p>${values(r).join(" ")}</p>`]);
  const doc = makeDocument(...nodes, ...shard("search", "1", [`debounce=${debounce}`], [q, sort], h("p", {}, " byname")));
  doc.fragments.get = // any answer: a paragraph of its text
    (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch });
  return { doc, owner, requests, signal: (id) => owner.signals.get(String(id)) };
};

const values = (r) => r.body.args.map((a) => a[2]);
const effect = (apply, captures) => comment(`ts! e.0 ${apply} ${JSON.stringify([[trigger], captures])}`);
const button = (ref, captures) => h("button", { ...on("click", ref, captures) });

for (const [order, apply, captures] of [
  ["set, then Refresh()", "e.1", [sort, "search"]],
  ["Refresh(), then set", "e.2", ["search", sort]],
]) {
  test(`an effect's ${order} sends one request with the new values`, async (t) => {
    const { doc, requests, signal } = page(t, [effect(apply, captures)]);
    signal(2).set("date");
    await tick(0);
    assert.deepEqual(requests.map(values), [["", "bydate"]], "one request at once");
    await tick(debounce * 2);
    assert.deepEqual(requests.map(values), [["", "bydate"]], "no trailing request");
    assert.equal(doc.textContent, " bydate");
    // The next keystroke waits for the debounce as usual.
    signal(0).set("g");
    await tick(0);
    await tick(debounce - 1);
    assert.equal(requests.length, 1);
    await tick(1);
    assert.deepEqual(requests.map(values).at(-1), ["g", "bydate"]);
    assert.equal(requests.length, 2);
  });
}

for (const [order, ref, captures] of [
  ["set, then Refresh()", "e.6", [sort, "search"]],
  ["Refresh(), then set", "e.7", ["search", sort]],
]) {
  test(`a handler's ${order} sends one request with the new values`, async (t) => {
    const click = button(ref, captures);
    const { requests } = page(t, [click]);
    click.dispatch("click");
    await tick(0);
    await tick(debounce * 2);
    assert.deepEqual(requests.map(values), [["", "bydate"]]);
  });
}

test("a Refresh() during a pending wait sends at once and ends the wait", async (t) => {
  const click = button("e.5", ["search"]);
  const { requests, signal } = page(t, [click]);
  signal(0).set("g");
  await tick(0);
  await tick(100);
  click.dispatch("click");
  await tick(0);
  assert.deepEqual(requests.map(values), [["g", "byname"]]);
  await tick(debounce * 2);
  assert.equal(requests.length, 1);
});

test("a change alone waits for the debounce", async (t) => {
  const { requests, signal } = page(t, []);
  signal(0).set("g");
  await tick(0);
  await tick(debounce - 1);
  assert.equal(requests.length, 0);
  await tick(1);
  assert.deepEqual(requests.map(values), [["g", "byname"]]);
});

test("two Refresh() calls in one turn send one request", async (t) => {
  const click = button("e.3", ["search"]);
  const { requests } = page(t, [click]);
  click.dispatch("click");
  await tick(0);
  await tick(debounce * 2);
  assert.deepEqual(requests.map(values), [["", "byname"]]);
});

test("a set in a later task than the Refresh() is sent after the debounce", async (t) => {
  const click = button("e.4", ["search", sort]);
  const { doc, requests } = page(t, [click]);
  click.dispatch("click");
  await tick(0);
  assert.deepEqual(requests.map(values), [["", "byname"]], "the refresh carries the values of its moment");
  await tick(debounce);
  assert.deepEqual(requests.map(values), [
    ["", "byname"],
    ["", "late"],
  ]);
  assert.equal(doc.textContent, " late");
});

test("a change undone during the wait asks nothing more", async (t) => {
  const { requests, signal } = page(t, []);
  signal(0).set("g");
  await tick(0);
  await tick(debounce);
  assert.equal(requests.length, 1);
  signal(0).set("go");
  await tick(0);
  await tick(100);
  signal(0).set("g");
  await tick(0);
  await tick(debounce * 2);
  assert.deepEqual(requests.map(values), [["g", "byname"]]);
});

test("a request that failed is asked again when its values come back", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(...shard("search", "1", [`debounce=${debounce}`], [q, sort]));
  const owner = start(doc, table, { fetch });
  const text = owner.signals.get("0");
  text.set("g");
  await tick(0);
  await tick(debounce);
  requests[0].respond(500, "text/plain", "");
  await tick(0);
  text.set("go");
  await tick(0);
  await tick(100);
  text.set("g");
  await tick(0);
  await tick(debounce);
  assert.deepEqual(requests.map(values), [
    ["g", "byname"],
    ["g", "byname"],
  ]);
});
