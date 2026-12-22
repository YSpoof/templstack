// The words of direct uploads (member u of a page's table, signalTable.js)
// follow the page shown: a navigation in place and a view navigation
// replace every form's words with those of the destination's table, none
// when it has none, once the destination is shown.
import { test } from "node:test";
import assert from "node:assert/strict";
import { uploadTexts } from "../signalTable.js";
import { comment } from "./fakeDom.mjs";
import { settle, setup as setupRegion } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";

const worded = [["post.nav", "Cover", "falhou"]];

/** words returns the words the page keeps for the form post.nav, as pairs. */
const words = () => [...(uploadTexts("post.nav") ?? [])];

test("a navigation in place to a page without words clears them; back to one with words sets them", async (t) => {
  const extra = (path) => ({ layout: path === "/a" ? [comment(`ts= ${JSON.stringify({ u: worded })}`)] : [] });
  const s = await setupRegion(t, { extra });
  assert.deepEqual(words(), [["Cover", "falhou"]], "the document's");
  s.click("to/b");
  await settle();
  assert.deepEqual(words(), []);
  s.click("to/a");
  await settle();
  assert.deepEqual(words(), [["Cover", "falhou"]]);
});

test("a view navigation to a page without words clears them", async (t) => {
  const s = await setupView(t, { words: (path) => (path === "/b" ? worded : null) });
  assert.deepEqual(words(), [["Cover", "falhou"]], "/b's, shown by the server");
  s.click("to/a");
  await settle();
  assert.deepEqual([s.renders, words()], [["browser"], []]);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.renders, words()], [["browser", "browser"], [["Cover", "falhou"]]]);
});
