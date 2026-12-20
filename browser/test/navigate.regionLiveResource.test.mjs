// A kept layout's live resource across a region swap (design-live-resources
// §4): the swap fills the cache from the destination's table, its member l
// too; a destination that holds another generation of the resource than
// the one the live connection knows current makes the page ask again,
// quietly, once, for every set it shows: generations are random, so the
// destination's sets may be older than the latest frame (live-frames);
// the same generation asks nothing. The server's side is ui/resourcelivecut_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { connId } from "./liveFake.mjs";
import { reactive } from "./testStart.mjs";
import { settle, setup, table } from "./navigateRegionFake.mjs";

const rows = "queue.rows";
const q = [rows, "live"];

table.e5 = [[(r, n) => r.get(n), ["q", "t"]]]; // e5.0: { rows.Get(ctx, n) }

// gens is the generation of queue.rows each page's table holds.
const gens = { "/a": 5, "/b": 5 };

// The page of path: the layout shows queue.rows at 9; the region at its
// own set (/a 1, /b 2). The server's render of /b reads the layout's set
// at 8 (the browser's layout shows 9): its table does not bring 9.
const livePages = (path) => {
  const own = path === "/b" ? "2" : "1";
  const layoutSet = path === "/b" ? "8" : "9";
  const data = { r: [[rows, [layoutSet], "t", "L"], [rows, [own], "t", `R${own}`]], l: [[rows, gens[path]]] };
  return {
    layout: [h("p", { id: "layoutRows" }, ...reactive("e5.0", [q, "9"], "L")), comment(`ts= ${JSON.stringify(data)}`)],
    region: [h("p", { id: "regionRows" }, ...reactive("e5.0", [q, own], `R${own}`))],
  };
};

const resources = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
const text = (s, id) => s.doc.getElementById(id).textContent;

for (const moved of [false, true]) {
  test(`a region swap whose destination holds ${moved ? "another" : "the same"} generation of a kept layout's live resource asks ${moved ? "once, quietly, for every set it shows" : "nothing"}`, async (t) => {
    gens["/b"] = moved ? 9 : 5;
    const s = await setup(t, { visitor: "v1", extra: livePages });
    assert.deepEqual(s.live[0].body, { shards: {}, resources: { [rows]: 5 } });
    s.live[0].respond(200);
    s.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
    assert.deepEqual([text(s, "layoutRows"), text(s, "regionRows")], ["L", "R2"], "the layout keeps its value");
    assert.deepEqual(
      resources(s).map((r) => r.body),
      moved ? [[["9"], ["2"]]] : [],
    );
    if (moved) {
      resources(s)[0].respond(200, "application/json", JSON.stringify([["t", "L!"], ["t", "R2"]]));
      await settle();
      assert.equal(text(s, "layoutRows"), "L!");
    }
  });
}
