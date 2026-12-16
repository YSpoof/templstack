// Lists of rows over resources (block-rows-rebound-alone with add-resources):
// a refreshed set decodes new objects for every row; rows whose content is
// equal keep their elements and bindings. A run that waits for a set keeps
// the record of the rows, and the run after it compares against it.
import { counting } from "./blockRowsFake.mjs";
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, on, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { reactive } from "./testStart.mjs";
import { button, item, page0, resourcePage, respond } from "./resourceFake.mjs";

const posts = "posts.list";
const price = "shop.price";
const postType = "[{ID:t,Title:t}]";
const picked = () => [1, "t", ""];
const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const postsOf = (titles) => titles.map((title, i) => ({ ID: `p${i}`, Title: title }));

/**
 * postsPage shows the block c.21 over posts at page (signal 0) as the server
 * rendered it with the rows of titles, carried in the table at page 1 when
 * carried, then a button to the next page and one that refreshes posts.
 */
const postsPage = (t, titles, carried = true) => {
  const list = postsOf(titles);
  const row = (p) => h("li", { "data-templstack-key": p.ID }, p.Title, h("button", on("click", "c.22", [picked(), p]), "p"));
  const block = [comment(`ts% c.21 ${JSON.stringify([posts, page0(), picked()])}`), anchor(), ...list.map(row), anchorEnd(), comment("/ts%")];
  const p = resourcePage(t, () => [h("ul", {}, ...block), button("c.13", [page0()]), button("c.5", [posts])], carried ? { r: [[posts, ["1"], postType, list]] } : {});
  const parses = parsing(p.doc);
  const lis = () => p.html.querySelectorAll("li");
  const press = (i) => p.html.querySelectorAll("button")[i].dispatch("click");
  return { ...p, parses, lis, press, picked: () => p.owner.signals.get("1").get() };
};

// The buttons of postsPage after n rows.
const nextPage = (n) => n;
const refresh = (n) => n + 1;

test("a refreshed set of equal rows but one keeps the others' elements and bindings", async (t) => {
  const p = postsPage(t, ["a", "b", "c", "d", "e"]);
  await flush();
  const before = p.lis();
  const changes = counting();
  p.press(refresh(5));
  await flush();
  respond(p.resources()[0], [postType, postsOf(["a", "b", "C", "d"])]);
  await flush();
  assert.deepEqual(p.lis().map((li) => li.textContent), ["ap", "bp", "Cp", "dp"]);
  assert.deepEqual([p.parses(), changes().removed, changes().added], [1, 2, 1], "one row bound again, one removed");
  for (const i of [0, 1, 3]) assert.equal(p.lis()[i], before[i], `row ${i} kept`);
  for (const [i, title] of ["a", "b", "C", "d"].entries()) {
    p.press(i);
    assert.equal(p.picked(), title);
  }
  assert.deepEqual([p.errors, p.failures], [[], []]);
});

test("a run that waits for a set keeps the record of the rows, and the run after it renders only what changed", async (t) => {
  const p = postsPage(t, ["a", "b", "c"]);
  await flush();
  const before = p.lis();
  const changes = counting();
  p.press(nextPage(3));
  await flush();
  assert.deepEqual([p.resources().map((r) => r.body), p.parses(), changes().removed], [[[["2"]]], 0, 0], "waiting: nothing changed");
  respond(p.resources()[0], [postType, postsOf(["a", "B", "c"])]);
  await flush();
  assert.deepEqual(p.lis().map((li) => li.textContent), ["ap", "Bp", "cp"]);
  assert.deepEqual([p.parses(), changes().removed, changes().added], [1, 1, 1]);
  assert.deepEqual([p.lis()[0], p.lis()[2]], [before[0], before[2]]);
  p.press(1);
  assert.equal(p.picked(), "B");
  assert.deepEqual([p.errors, p.failures], [[], []]);
});

test("a first run that waits records no rows: the answer renders the region whole, and the next change only its row", async (t) => {
  const p = postsPage(t, ["a", "b"], false);
  await flush();
  assert.deepEqual([p.resources().map((r) => r.body), p.parses()], [[[["1"]]], 0]);
  respond(p.resources()[0], [postType, postsOf(["a", "b"])]);
  await flush();
  assert.equal(p.parses(), 1, "the whole region, once");
  const before = p.lis();
  const changes = counting();
  p.press(refresh(2));
  await flush();
  respond(p.resources().at(-1), [postType, postsOf(["a", "B"])]);
  await flush();
  assert.deepEqual(p.lis().map((li) => li.textContent), ["ap", "Bp"]);
  assert.deepEqual([p.parses(), changes().removed, changes().added, p.lis()[0]], [2, 1, 1, before[0]]);
  assert.deepEqual([p.errors, p.failures], [[], []]);
});

test("a new row whose own read waits keeps the block until the set lands, then only that row is made", async (t) => {
  const row = (id, shown) => h("li", { "data-templstack-key": id }, ...reactive("c.20", [price, id], shown));
  const block = [comment(`ts% c.23 ${JSON.stringify([[1, "[t]", ["a", "b"]], price])}`), anchor(), row("a", "A"), row("b", "B"), anchorEnd(), comment("/ts%")];
  const p = resourcePage(t, () => [h("ul", {}, ...block)], { r: [[price, ["a"], "t", "A"], [price, ["b"], "t", "B"]] });
  const parses = parsing(p.doc);
  await flush();
  const before = p.html.querySelectorAll("li");
  const texts = () => p.html.querySelectorAll("li").map((li) => li.textContent);
  p.owner.signals.get("1").set(["a", "b", "c"]);
  await flush();
  assert.deepEqual([texts(), p.resources().map((r) => r.body), parses()], [["A", "B"], [[["c"]]], 0]);
  respond(p.resources()[0], item("C"));
  await flush();
  assert.deepEqual([texts(), parses()], [["A", "B", "C"], 1]);
  assert.deepEqual(p.html.querySelectorAll("li").slice(0, 2), before);
  assert.deepEqual(p.html.querySelectorAll("li").slice(0, 2).map((li) => li.childNodes[0]), before.map((li) => li.childNodes[0]), "the rows' texts keep their markers");
  assert.deepEqual([p.errors, p.failures], [[], []]);
});
