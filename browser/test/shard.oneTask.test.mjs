// A changed argument of a shard or of a resource sends once the task that
// changed it is over (shardTiming.js changed, resource.js want): every
// listener of one event, also on the ancestors, makes one request, though a
// user agent runs the microtasks queued by one listener (the update it
// caused) before the next listener runs (dispatchAsUser in fakeNode.mjs).
//
// | one change event of a field                         | before                     | now          |
// |-----------------------------------------------------|----------------------------|--------------|
// | Bind(q) and on.Change(page.Set(1)), one shard       | two, the first aborted     | one, q and 1 |
// | the same with Bind(q, Debounce(d))                  | two, the first aborted     | one          |
// | and an ancestor's on.Change setting a third argument | three                      | one          |
// | the same over one resource                          | two sets asked             | one set      |
// | a change, then its undoing by the next listener     | two (the second as before) | none         |
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate, setTimeout as delay } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

const table = {
  e: [
    [(page) => () => { page.set(1n); }, "s"], // e.0: on.Change(page.Set(1))
    [(sort) => () => { sort.set("date"); }, "s"], // e.1: an ancestor's on.Change(sort.Set("date"))
    [(r, q, page) => r.get(q.get(), page.get()), "qss"], // e.2: { posts.Get(ctx, q.Get(), page.Get()) }
    [(q) => () => { q.set("x"); }, "s"], // e.3: on.Change(q.Set("x"))
    [(q) => () => { q.set("a"); }, "s"], // e.4: on.Change(q.Set("a"))
  ],
};

const q = [0, "t", "a"];
const page = [1, "i", "3"];
const sort = [2, "t", "name"];

/** settle waits for the requests of a change: a 0 ms timer, then its update. */
const settle = async () => {
  await delay(5);
  for (let i = 0; i < 10; i++) await setImmediate();
};

const shardOf = (name, payload) => [comment(`ts# ${name} 1 ${JSON.stringify(payload)}`), h("p", {}, "old"), comment("/ts#")];

/**
 * field is an input bound to q with the model's options, whose change sets
 * page to 1; inside, with ancestor, a div whose change listener sets sort.
 */
const field = (options = "", ancestor = false) => {
  const input = h("input", { "data-ts-model": `${JSON.stringify([q])}${options}`, ...on("change", "e.0", [page]) });
  return { input, node: ancestor ? h("div", on("change", "e.1", [sort]), input) : input };
};

/** shardPage binds node and the shard "search" over q, page and sort; every request is answered. */
const shardPage = (node) => {
  const { fetch, requests } = fakeFetch((r) => [200, "text/html", `<p>${r.body.args.map((a) => a[2]).join(" ")}</p>`]);
  const doc = makeDocument(node, ...shardOf("search", [q, page, sort]));
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  return { owner, sent: () => requests.map((r) => r.body.args.map((a) => a[2])) };
};

for (const [name, options, ancestor, expected] of [
  ["Bind(q) and on.Change(page.Set(1))", "", false, ["go", "1", "name"]],
  ["Bind(q, Debounce(d)) and on.Change(page.Set(1))", " debounce:300", false, ["go", "1", "name"]],
  ["Bind(q), on.Change(page.Set(1)) and an ancestor's on.Change", "", true, ["go", "1", "date"]],
]) {
  test(`one change event of a field with ${name} sends one shard request`, async (t) => {
    const { input, node } = field(options, ancestor);
    const p = shardPage(node);
    t.after(() => p.owner.dispose());
    input.value = "go";
    if (options !== "") input.dispatch("input");
    await input.dispatchAsUser("change");
    await settle();
    assert.deepEqual(p.sent(), [expected]);
  });
}

test("a change undone by the next listener of the event sends nothing", async (t) => {
  const input = h("input", { ...on("change", "e.3", [q]), ...on("change", "e.4", [q]) });
  const p = shardPage(h("div", {}, input));
  t.after(() => p.owner.dispose());
  p.owner.signals.get("0").set("b");
  await settle();
  p.owner.signals.get("0").set("a");
  await settle();
  assert.equal(p.sent().length, 2);
  await input.dispatchAsUser("change");
  await settle();
  assert.deepEqual(p.sent(), [
    ["b", "3", "name"],
    ["a", "3", "name"],
  ]);
});

test("one change event of a field with Bind(q) and on.Change(page.Set(1)) asks a resource for one set", async (t) => {
  const { fetch, requests } = fakeFetch((r) => [200, "application/json", JSON.stringify(r.body.map(() => ["t", "x"]))]);
  const { input, node } = field();
  const doc = makeDocument(node, h("p", {}, comment(`ts$ e.2 ${JSON.stringify(["posts.list", q, page])}`), comment("/ts$")));
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  t.after(() => owner.dispose());
  await settle();
  const first = requests.length;
  input.value = "go";
  await input.dispatchAsUser("change");
  await settle();
  assert.deepEqual(
    requests.slice(first).map((r) => r.body),
    [[["go", "1"]]],
  );
});
