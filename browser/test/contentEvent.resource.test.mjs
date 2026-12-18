// templstack:content of cause block over a resource: each answer that
// changes the rows makes one event listing them, as a live resource's
// frames do (each frame asks again; its answer renders the block); an
// answer of equal rows makes none.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, on, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, page0, posts, resourcePage, respond } from "./resourceFake.mjs";

const postType = "[{ID:t,Title:t}]";
const picked = () => [1, "t", ""];
const postsOf = (titles) => titles.map((title, i) => ({ ID: `p${i}`, Title: title }));

test("three answers that change rows make three events; an equal answer none", async (t) => {
  const list = postsOf(["a", "b"]);
  const row = (p) => h("li", { "data-templstack-key": p.ID }, p.Title, h("button", on("click", "c.22", [picked(), p]), "p"));
  const block = [comment(`ts% c.21 ${JSON.stringify([posts, page0(), picked()])}`), comment(`ts%r ${testToken} `), ...list.map(row), comment(`/ts%r ${testToken}`), comment("/ts%")];
  const p = resourcePage(t, () => [h("ul", {}, ...block), button("c.13", [page0()]), button("c.5", [posts])], { r: [[posts, ["1"], postType, list]] });
  parsing(p.doc);
  const heard = [];
  p.doc.addEventListener("templstack:content", (e) => heard.push([e.detail.cause, e.detail.elements.map((el) => el.textContent)]));
  await flush();
  const refresh = () => p.html.querySelectorAll("button").at(-1).dispatch("click");
  for (const titles of [["A", "b"], ["A", "B"], ["A", "B", "c"], ["A", "B", "c"]]) {
    refresh();
    await flush();
    respond(p.resources().at(-1), [postType, postsOf(titles)]);
    await flush();
  }
  assert.deepEqual(heard, [
    ["block", ["Ap"]],
    ["block", ["Bp"]],
    ["block", ["cp"]],
  ]);
  assert.deepEqual([p.errors, p.failures], [[], []]);
});
