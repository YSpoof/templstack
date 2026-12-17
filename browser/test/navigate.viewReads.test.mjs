// The reads of a view navigation (design-views-navigate.md 2.6): the page
// data request names the sets the view module's reads list for the page's
// parameters, each once, its arguments encoded as the resource cache keys
// them. A view whose reads are null navigates through the server; a read
// of the render that its reads did not list is the generator's defect: the
// server renders the page, and development mode says which read it was.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { h } from "./fakeDom.mjs";
import { settle, setup, items, viewRegion } from "./navigateViewFake.mjs";

const pageRequest = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).at(-1);

/** viewOf returns viewRegion with reads. */
const viewOf = (reads) => ({ ...viewRegion, reads });

/** intView returns viewRegion of an int parameter, written as its text, with reads. */
const intView = (reads) => ({ ...viewRegion, default: [(c0, c1, c2) => viewRegion.default[0]($.itoa(c0), c1, c2), ["i", "q", "p"]], reads });

/** errors records console.error's lines while the test runs. */
const errors = (t) => {
  const lines = [];
  const quiet = console.error;
  console.error = (...args) => lines.push(args.map(String).join(" "));
  t.after(() => (console.error = quiet));
  return lines;
};

test("the request names each set the reads list, once, its arguments encoded as the cache's", async (t) => {
  // The page takes an int: /5 gives 5n to the reads, encoded "5".
  const module = intView((c0) => [[1, [c0]], [1, [c0]], [1, [$.add(c0, 1n), "x"]], [1, [c0]]]);
  const extra = () => ({ layout: [h("a", { href: "/5", id: "to/5" })] });
  const s = await setup(t, { module, extra });
  s.click("to/5");
  await settle();
  assert.deepEqual([s.methods(), pageRequest(s).body, s.renders], [["POST /5"], [["posts.list", ["5"]], ["posts.list", ["6", "x"]]], ["browser"]]);
});

test("a view that reads nothing sends an empty list", async (t) => {
  const s = await setup(t, { module: viewOf(() => []), reads: () => [] });
  const lines = errors(t);
  // Its render reads posts.list: not listed, so the page is the server's;
  // the request still named no set.
  s.click("to/a");
  await settle();
  assert.deepEqual(s.requests.filter((r) => r.init.method === "POST").at(-1).body, []);
  assert.equal(lines.filter((line) => line.includes("did not list")).length, 0, "reported in development only");
});

test("a view whose reads are null: one server navigation, the route marked", async (t) => {
  const s = await setup(t, { module: viewOf(null) });
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["GET /a", "GET /b"], ["server", "server"]]);
});

test("reads that name no resource of the view: one server navigation, the route marked", async (t) => {
  for (const reads of [() => [[2, []]], () => [[0, []]], () => [[3, []]], () => [["1", []]]]) {
    const s = await setup(t, { module: viewOf(reads) });
    s.click("to/a");
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual(s.methods(), ["GET /a", "GET /b"], String(reads));
  }
});

test("a read its reads did not list: one server navigation of the same URL, the route marked, one report in development", async (t) => {
  const s = await setup(t, { module: viewOf(() => []), dev: true });
  const lines = errors(t);
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "GET /a", "GET /b"], ["server", "server"]]);
  assert.deepEqual(
    lines.filter((line) => line.includes("did not list")),
    ['templstack: page /{} has a view that read posts.list("a"), which its reads did not list; the server renders it '],
  );
  // The unlisted read asked the server for nothing.
  assert.deepEqual(s.requests.filter((r) => String(r.url).includes("/_templstack/resource/")), []);
});

test("a read its reads did not list, of a set the page's cache holds: the server renders the page", async (t) => {
  let calls = 0;
  const s = await setup(t, { module: viewOf((c0) => (calls++ < 2 ? [[1, [c0]]] : [])) });
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  s.click("to/a"); // posts.list("a") is in the cache, unlisted now
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /b", "POST /a", "GET /a"], ["browser", "browser", "server"]]);
});
