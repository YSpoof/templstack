// A render key on a page the browser rendered (a view): the view declares
// it with render, so a navigation that changes it renders the page again,
// with its reads made for the new address, as on a page the server
// rendered; a key whose every read is followed changes alone, nothing
// fetched.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { stateKeys, stateSignals } from "../urlState.js";
import { settle, setup, table, text } from "./navigateViewFake.mjs";
import * as viewRenderKey from "./viewRenderKey.mjs";

// urlKeys returns the keys of the URL state of the page on screen.
const urlKeys = (doc) => [...stateSignals(doc, "q").keys()];

table.e30 = [[(sort) => sort.get(), ["st"]]]; // e30.0: the sort, followed

const pagePosts = (s, from) => s.requests.slice(from).filter((r) => !String(r.url).includes("/_templstack/"));

test("a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone", async (t) => {
  const s = await setup(t, { module: viewRenderKey });
  viewRenderKey.queries.length = 0;
  await $.follow("/a?page=2");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(text(s.doc, "viewOnce"), "2");
  assert.deepEqual([urlKeys(s.doc).includes("page"), stateKeys(s.doc).includes("page"), stateKeys(s.doc).includes("sort")], [true, false, true]);
  // The render key: rendered again, its reads made with the new query.
  let from = s.requests.length;
  await $.follow("/a?page=3");
  await settle();
  assert.deepEqual(pagePosts(s, from).map((r) => new URL(String(r.url)).search), ["?page=3"]);
  assert.deepEqual([s.renders, viewRenderKey.queries, text(s.doc, "viewOnce")], [["browser", "browser"], ["page=2", "page=3"], "3"]);
  // The followed key: the signal follows the address, nothing is fetched.
  from = s.requests.length;
  await $.follow("/a?page=3&sort=new");
  await settle();
  assert.deepEqual([pagePosts(s, from).length, text(s.doc, "viewSort"), text(s.doc, "viewOnce"), s.renders], [0, "new", "3", ["browser", "browser", "none"]]);
});
