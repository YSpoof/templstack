// URL state, storage signals and snapshots in a view (design-pages-islands.md
// section 3). $.query and $.queryFlag start from the destination URL by the
// server's rule (testdata/query.json); the view's reads take the URL's query
// last; the view navigation's request goes to the URL with its query; once
// bound, the view's URL state is the page's, so a navigation that changes
// only it fetches nothing. A storage signal renders its initial value, as
// the server does, and the bind reads storage and renders its readers again
// in the swap's task. The forms the generator emits:
//
//   const v_page = $.query(b, KEY, TYPE, INITIAL);
//   const v_add = $.queryFlag(b, KEY);
//   const v_fav = b.stored(KIND, KEY, TYPE, INITIAL); // KIND l or t
//   const v_draft = b.snapshot(KEY, TYPE, INITIAL);
//   export const reads = (c0, ..., cN, $q) => ...;
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import * as $ from "../expr.js";
import { renderContext } from "../blockRender.js";
import { viewSlots } from "../blockIsland.js";
import { decodeValue, parseValueType } from "../wireValues.js";
import { stateSignals } from "../urlState.js";
import { valueText } from "../urlQuery.js";
import { settle, setup, table, text } from "./navigateViewFake.mjs";
import * as viewState from "./viewState.mjs";

// urlKeys returns the keys of the URL state of the page on screen.
const urlKeys = (doc) => [...stateSignals(doc, "q").keys()];

const { parse, flag } = JSON.parse(readFileSync(new URL("../testdata/query.json", import.meta.url), "utf8"));

const favSeen = [];
table.e7 = [
  [(n) => n.get(), ["si"]], // e7.0: the page
  [(add) => add.get(), ["sb"]], // e7.1: the flag
  [(fav) => (favSeen.push(fav.get()), fav.get()), ["st"]], // e7.2: the stored text, each value noted
  [(fav) => () => fav.set("z"), ["st"]], // e7.3: set the stored text
  [(draft) => draft.get(), ["st"]], // e7.4: the draft
];

const render = (url, view) => {
  const ctx = { table, token: "T", signals: new Map() };
  return view(renderContext(ctx, viewSlots(ctx, url), true));
};

const scalar = (row) => ["t", "i", "f", "b"].includes(row.type);

const initialOf = (typeText, text) => (typeText === "b" ? text === "true" : decodeValue(parseValueType(typeText), text));
const at = (query) => new URL(`https://site.test/a?${query}`);

test("$.query and $.queryFlag read the destination URL's query by the server's rule (query.json)", () => {
  for (const row of parse.filter(scalar)) {
    const s = render(at(row.query), (b) => $.query(b, row.key, row.type, initialOf(row.type, row.initial)));
    assert.equal(valueText(row.type, s.value()), row.value, `${row.why}: ${row.query.slice(0, 40)}`);
  }
  for (const row of flag) assert.equal(render(at(row.query), (b) => $.queryFlag(b, row.key)).value(), row.value, row.why);
  assert.equal(render(null, (b) => $.query(b, "page", "i", 7n)).value(), 7n); // no URL: an empty query
});

const withStorage = (s, items = {}) => {
  const map = new Map(Object.entries(items));
  s.window.localStorage = { getItem: (k) => map.get(k) ?? null, setItem: (k, v) => map.set(k, String(v)), removeItem: (k) => map.delete(k) };
  return map;
};

test("a view navigation to a URL with a query: the request keeps it, the reads get it, URL state renders from it and is the page's once bound", async (t) => {
  const s = await setup(t, { module: viewState });
  withStorage(s);
  viewState.queries.length = 0;
  const from = s.requests.length;
  await $.follow("/a?page=3&add");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  const posts = s.requests.slice(from).filter((r) => !String(r.url).includes("/_templstack/"));
  assert.deepEqual(posts.map((r) => [r.init.method, new URL(String(r.url)).pathname + new URL(String(r.url)).search]), [["POST", "/a?page=3&add"]]);
  assert.deepEqual(viewState.queries, ["page=3&add"]);
  assert.deepEqual([text(s.doc, "viewPage"), text(s.doc, "viewAdd")], ["3", "true"]);
  assert.deepEqual(urlKeys(s.doc).filter((key) => key !== "tab").sort(), ["add", "page"]); // tab: the layout's
  // Only URL state changes: no request, the signal follows the address.
  const before = s.requests.length;
  await $.follow("/a?page=4&add");
  await settle();
  assert.equal(s.requests.slice(before).filter((r) => !String(r.url).includes("/_templstack/")).length, 0);
  assert.equal(text(s.doc, "viewPage"), "4");
});

test("a storage signal renders its initial value; the bind reads storage and renders its readers again in the swap's task", async (t) => {
  const s = await setup(t, { module: viewState });
  const stored = withStorage(s, { fav: '"y"' });
  const atSwap = [];
  s.doc.addEventListener("templstack:navigate", () => atSwap.push(text(s.doc, "viewFav")));
  favSeen.length = 0;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(favSeen[0], "x"); // the view's render: the initial value, as the server's
  assert.deepEqual(atSwap, ["y"]);
  assert.equal(text(s.doc, "viewFav"), "y");
  // A change is written back to storage.
  s.doc.getElementById("viewSetFav").dispatch("click");
  await settle();
  assert.deepEqual([text(s.doc, "viewFav"), stored.get("fav")], ["z", '"z"']);
});

test("an island's storage signal argument carries the stored value", async (t) => {
  const s = await setup(t, { module: viewState });
  withStorage(s, { fav: '"y"' });
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  const [request] = s.requests.slice(from).filter((r) => String(r.url).includes("/_templstack/shard/"));
  assert.deepEqual(request.body.args, [["0:2", "t", "y"], ["0:0", "i", "1"]]);
  // The island's entry declared no other signal: the registry's 0:2 is the
  // one the view's markers read.
  s.current.owner.signals.get('"0:2"').set("w");
  await settle();
  assert.equal(text(s.doc, "viewFav"), "w");
});
