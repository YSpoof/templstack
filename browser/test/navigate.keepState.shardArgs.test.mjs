// A shard placed in a new page region asks once when the encoded current
// values of its arguments differ from those the server rendered it with,
// and not otherwise: a kept State that differs from its seed asks; one kept
// at its seed's value, one started again and a navigation that kept
// nothing ask nothing. On a page its view rendered, the island loads once
// with the values it shows, kept or not: never a second request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import { api, history, region } from "./keepStatePages.mjs";
import * as $ from "../expr.js";
import { follow } from "../expr.js";

/**
 * extra is region's page with two instances of the shard app.menu in the
 * region: 0.1 given the counter ("0:1"), 0.2 the open bool ("0:2").
 */
const extra = (path) => {
  const own = region(path);
  const shard = (instance, id) => [comment(`ts# app.menu ${instance} ${JSON.stringify([[id]])}`), h("span", {}, "menu"), comment("/ts#")];
  return { ...own, region: [...own.region, ...shard("0.1", "0:1"), ...shard("0.2", "0:2")] };
};

/** asked returns the arguments of each shard request since from. */
const asked = (s, from) =>
  s.requests
    .slice(from)
    .filter((r) => String(r.url).includes("/_templstack/shard/"))
    .map((r) => JSON.stringify(typeof r.init.body === "string" ? JSON.parse(r.init.body).args : r.init.body));

for (const [name, open] of [
  ["History", (t) => history(t, extra)],
  ["Navigation API", (t) => api(t, extra)],
]) {
  test(`${name}: a shard asks once only for arguments that differ from those the server rendered it with`, async (t) => {
    const s = await open(t);
    const go = async (id) => {
      const from = s.requests.length;
      s.go(id);
      await settle();
      return asked(s, from);
    };
    const click = async (id) => {
      s.doc.getElementById(id).dispatch("click");
      await settle();
    };
    assert.deepEqual(await go("p2"), [], "nothing changed: nothing asked");
    await click("stToggle");
    await click("stToggle");
    assert.deepEqual(await go("p3"), [], "the open bool kept at its seed's value: nothing asked");
    await click("stInc");
    await click("stToggle");
    assert.deepEqual((await go("p2")).sort(), [JSON.stringify([["0:1", "i", "1"]]), JSON.stringify([["0:2", "b", true]])].sort(), "each kept value that differs: one request each");
    assert.equal((await go("p3")).length, 2, "still kept, still different from the seed the server rendered: each asks again");
  });
}

/**
 * islandView is a page view of /{} with URL state page, a render key, a
 * counter and a Component island of app.menu given the counter: the view
 * writes the island empty, and it loads with the values shown.
 */
const islandView = {
  default: [
    (c0) => (b) => {
      const v_page = $.query(b, "page", "i", 1n, true);
      const v_count = $.seed(b.state("i", 0n), [], "a1b2c3d4:0");
      let o = "<p id=\"stPage\">" + b.text("e31.0", [v_page]) + "</p><p id=\"stCount\">" + b.text("e31.0", [v_count]) + "</p>";
      o += "<button id=\"stInc\"" + b.on("e", "click", "e31.1", [v_count]) + "></button>";
      o += b.island("component", "app.menu", [v_count], null);
      for (const n of [2, 3]) o += `<a id="p${n}" href="/${c0}?page=${n}"></a>`;
      return o;
    },
    ["t", "q"],
  ],
  handles: ["posts.list"],
  code: null,
  reads: (c0) => [[1, [c0]]],
};

test("a view's island loads once, with the values it shows, whether its argument was kept or not", async (t) => {
  const s = await setupView(t, { module: islandView, keepState: true, answer: (path) => (path.includes("/_templstack/shard/") ? [200, "text/html", "<span>menu</span>", "", { "X-Templstack-Token": "SHARDTOKENSHARDTOKENSHARD2" }] : undefined) });
  const go = async (act) => {
    const from = s.requests.length;
    await act();
    await settle();
    return asked(s, from);
  };
  assert.deepEqual(await go(() => follow("/a?page=1")), [JSON.stringify([["0:1", "i", "0"]])]);
  assert.deepEqual(await go(() => s.click("p2")), [JSON.stringify([["0:1", "i", "0"]])], "nothing kept that differs: the load alone");
  s.doc.getElementById("stInc").dispatch("click");
  await settle();
  assert.deepEqual(await go(() => s.click("p3")), [JSON.stringify([["0:1", "i", "1"]])], "kept and different: the load alone, with the kept value");
  assert.deepEqual(s.renders, ["browser", "browser", "browser"]);
});
