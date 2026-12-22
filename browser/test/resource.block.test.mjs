// Blocks that read resources (add-resources with add-reactive-structure): a
// block whose header or body reads a set with no value yet keeps the
// region as it is, reports nothing, and renders again when the answer lands.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { reactive } from "./testStart.mjs";
import { button, click, item, page0, posts, resourcePage, respond } from "./resourceFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const price = "shop.price";
const rows = (p) => p.html.querySelectorAll("li").map((li) => li.textContent);

// postsPage shows the block c.18 over posts at page (signal 0), as the
// server rendered it with rows a and b, and a button to the next page.
const postsPage = (t, data) =>
  resourcePage(t, () => [h("ul", {}, comment(`ts% c.18 ${JSON.stringify([posts, page0()])}`), h("li", {}, "a"), h("li", {}, "b"), comment("/ts%")), button("c.13", [page0()])], data);

// pricesPage shows the block c.19 over ids (signal 1), as the server
// rendered it with row a, whose text reads price a.
const pricesPage = (t) => {
  const row = h("li", { "data-templstack-key": "a" }, ...reactive("c.20", [price, "a"], "A"));
  return resourcePage(t, () => [h("ul", {}, comment(`ts% c.19 ${JSON.stringify([[1, "[t]", ["a"]], price])}`), row, comment("/ts%"))], { r: [[price, ["a"], "t", "A"]] });
};

test("a block whose header reads a set the page lacks shows the server's render, logs nothing, and renders again when the answer lands", async (t) => {
  const p = postsPage(t, {});
  const parses = parsing(p.doc);
  await flush();
  assert.deepEqual([rows(p), p.resources().map((r) => r.body), parses(), p.errors, p.failures], [["a", "b"], [[["1"]]], 0, [], []]);
  respond(p.resources()[0], ["[t]", ["c"]]);
  await flush();
  assert.deepEqual([rows(p), parses(), p.errors], [["c"], 1, []]);
});

test("a block whose header's argument changes keeps its rows until the new set lands", async (t) => {
  const p = postsPage(t, { r: [[posts, ["1"], "[t]", ["a", "b"]]] });
  const parses = parsing(p.doc);
  await flush();
  assert.deepEqual([p.resources().length, parses()], [0, 0]);
  click(p);
  await flush();
  assert.deepEqual([rows(p), p.resources().map((r) => r.body), parses(), p.errors], [["a", "b"], [[["2"]]], 0, []]);
  respond(p.resources()[0], ["[t]", ["c", "d"]]);
  await flush();
  assert.deepEqual([rows(p), parses(), p.errors], [["c", "d"], 1, []]);
});

test("a row the block makes whose text reads a set with no value keeps the block as it was until the set lands", async (t) => {
  const p = pricesPage(t);
  const parses = parsing(p.doc);
  await flush();
  p.owner.signals.get("1").set(["a", "b"]);
  await flush();
  assert.deepEqual([rows(p), p.resources().map((r) => r.body), parses(), p.errors], [["A"], [[["b"]]], 0, []]);
  respond(p.resources()[0], item("B"));
  await flush();
  assert.deepEqual([rows(p), parses(), p.errors], [["A", "B"], 1, []]);
});

test("a row the block makes whose set never answers leaves the block at its previous render, silently", async (t) => {
  const p = pricesPage(t);
  const parses = parsing(p.doc);
  await flush();
  p.owner.signals.get("1").set(["a", "b"]);
  for (let i = 0; i < 5; i++) await flush();
  assert.deepEqual([rows(p), p.resources().length, parses(), p.errors, p.failures], [["A"], 1, 0, [], []]);
});
