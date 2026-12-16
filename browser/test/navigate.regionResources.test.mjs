// Resources and the page region (add-resources with
// keep-layouts-on-navigation): a page swap fills the cache with the new
// region's results before its bindings run, so it asks nothing; the old
// region's reads end with it; the layout's read keeps its value and its
// refresh; a request of the old region lands in nothing it shows; a
// handler of the region waiting on a resource ends with it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, on } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { log, settle, setup, table } from "./navigateRegionFake.mjs";

const posts = "posts.list";

table.e4 = [
  [(q, n) => q.get(n), ["q", "t"]], // e4.0: { posts.Get(ctx, n) }
  [(q, n) => q.get(n.get()), ["q", "st"]], // e4.1: { posts.Get(ctx, n.Get()) }
  [(n) => () => n.set("3"), ["st"]], // e4.2: n.Set("3")
  [(q, where) => async (e$, run$) => { log.push(`read ${where} ${await q.fetch(run$, "7")}`); }, ["q", "t"]], // e4.3: a handler that reads posts at 7
];

// The page of path: the layout shows posts at 9 and a button reading posts
// at 7; the region shows posts at its own set (/a 1, /b 2), at 9 too on
// /b, posts at the signal "0:1" with a button that sets it to 3, and a
// button reading posts at 7. The page's one table carries its sets.
const pages = { "/a": "1", "/b": "2" };
const resourcePages = (path) => {
  const own = pages[path] ?? "1";
  const sets = [[posts, ["9"], "t", "L"], [posts, [own], "t", `R${own}`]];
  return {
    // The page's one table, outside the region, as the server writes it.
    layout: [h("p", { id: "layoutPost" }, ...reactive("e4.0", [posts, "9"], "L")), h("button", { id: "layoutRead", ...on("click", "e4.3", [posts, "layout"]) }), comment(`ts= ${JSON.stringify({ r: sets })}`)],
    region: [
      h("p", { id: "regionPost" }, ...reactive("e4.0", [posts, own], `R${own}`)),
      ...(path === "/b" ? [h("p", { id: "regionLayoutPost" }, ...reactive("e4.0", [posts, "9"], "L"))] : []),
      h("p", { id: "regionSignal" }, ...reactive("e4.1", [posts, ["0:1", "t", own]], `R${own}`)),
      h("button", { id: "regionSet", ...on("click", "e4.2", [["0:1", "t", own]]) }),
      h("button", { id: "regionRead", ...on("click", "e4.3", [posts, "region"]) }),
    ],
  };
};

const resources = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
const text = (s, id) => s.doc.getElementById(id).textContent;
const press = (s, id) => s.doc.getElementById(id).dispatch("click");

test("a page swap fills the new region's sets before its bindings run: no request; the layout keeps its value", async (t) => {
  const s = await setup(t, { extra: resourcePages });
  assert.deepEqual([text(s, "layoutPost"), text(s, "regionPost"), resources(s).length], ["L", "R1", 0]);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.deepEqual([text(s, "layoutPost"), text(s, "regionPost"), text(s, "regionLayoutPost"), resources(s).length], ["L", "R2", "L", 0]);
});

test("after a page swap a refresh asks for the sets shown now, not those of the old region", async (t) => {
  const s = await setup(t, { extra: resourcePages, holdCalls: true });
  s.click("to/b");
  await settle();
  press(s, "save");
  await settle();
  const call = s.requests.find((r) => String(r.url).includes("/_templstack/call/"));
  call.respond(200, "application/json", '["t",""]', "", { "X-Templstack-Resources": posts });
  await settle();
  assert.deepEqual(
    resources(s).map((r) => r.body),
    [[["9"], ["2"]]],
  );
  resources(s)[0].respond(200, "application/json", JSON.stringify([["t", "L!"], ["t", "R2!"]]));
  await settle();
  assert.deepEqual([text(s, "layoutPost"), text(s, "regionPost"), text(s, "regionLayoutPost")], ["L!", "R2!", "L!"]);
});

test("a request of the old region lands in nothing it showed; its handler's wait ends with it, the layout's goes on", async (t) => {
  const s = await setup(t, { extra: resourcePages });
  press(s, "regionSet");
  press(s, "regionRead");
  press(s, "layoutRead");
  await settle();
  assert.deepEqual(
    resources(s).map((r) => r.body),
    [[["7"], ["3"]]],
  );
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  resources(s)[0].respond(200, "application/json", JSON.stringify([["t", "seven"], ["t", "R3"]]));
  await settle();
  assert.deepEqual([text(s, "regionSignal"), text(s, "regionPost")], ["R2", "R2"]);
  assert.deepEqual(
    log.filter((entry) => entry.startsWith("read")),
    ["read layout seven"],
  );
});

test("back to a page of the same frame shows its sets from its table: no request", async (t) => {
  const s = await setup(t, { extra: resourcePages });
  s.click("to/b");
  await settle();
  s.window.history.back();
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/a", "page"]);
  assert.deepEqual([text(s, "regionPost"), resources(s).length], ["R1", 0]);
});
