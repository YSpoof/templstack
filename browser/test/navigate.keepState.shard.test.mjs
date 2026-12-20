// A shard placed in the page region whose argument is a State the region
// keeps across a render-key navigation: the server rendered the shard for
// the seed, so the instance asks once for the kept value; one whose
// argument was not kept, or kept at the value the server rendered, asks
// nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { settle } from "./navigateRegionFake.mjs";
import { api, history, region } from "./keepStatePages.mjs";

/**
 * extra is region's page with two instances of the shard app.menu in the
 * region: 0.1 given the counter ("0:1"), 0.2 the draft ("0:3").
 */
const extra = (path) => {
  const own = region(path);
  const shard = (instance, id) => [comment(`ts# app.menu ${instance} ${JSON.stringify([[id]])}`), h("span", {}, "menu"), comment("/ts#")];
  return { ...own, region: [...own.region, ...shard("0.1", "0:1"), ...shard("0.2", "0:3")] };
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
  test(`${name}: a shard whose argument is a kept State asks once for its value`, async (t) => {
    const s = await open(t);
    s.doc.getElementById("stInc").dispatch("click");
    await settle();
    let from = s.requests.length;
    s.go("p2");
    await settle();
    assert.deepEqual(asked(s, from), [JSON.stringify([["0:1", "i", "1"]])], "one request, for the kept counter");
    from = s.requests.length;
    s.go("qe");
    await settle();
    assert.equal(asked(s, from).length, 1, "the draft started again: its shard asks nothing; the counter's asks");
    from = s.requests.length;
    s.go("other");
    await settle();
    assert.deepEqual(asked(s, from), [], "another page: nothing kept, nothing asked");
  });
}
