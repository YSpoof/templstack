// A render key that no marker reads (a key read in statements alone) reaches
// a page the server rendered through its signal table alone: its entry
// carries the binding with "render" (rx/ref RenderKey). The runtime binds it
// before the walk, so the page's registry holds it as a view's does: the
// default-value link is current on the bare address, and a link that
// changes the key is an ordinary navigation, never a change of URL state
// alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { stateKeys, stateSignals } from "../urlState.js";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";

const table = () => comment(`ts= ${JSON.stringify({ s: [[0, "i", "1", ["q", "page", "1", "render"]]] })}`);
const pager = () => [1, 2].map((n) => h("a", { href: `/items?page=${n}`, id: `p${n}` }));
const marked = (doc) => doc.querySelectorAll("a[aria-current]").filter((a) => a.getAttribute("aria-current") === "page").map((a) => a.getAttribute("id"));

test("a render key only the signal table holds is bound before the walk: the default-value link is current on the bare address", () => {
  const doc = makeDocument(h("html", {}, h("body", {}, ...pager(), table())));
  withWindow(doc, `${origin}/items`);
  start(doc, {});
  assert.deepEqual([[...stateSignals(doc, "q").keys()], stateKeys(doc)], [["page"], []]);
  assert.deepEqual(marked(doc), ["p1"]);
});

test("history: a link that changes a render key only the signal table holds is an ordinary navigation", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  let owner = null;
  const s = await setupHistory(t, "/a", { answer: (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search], start: () => owner?.dispose() });
  s.doc.body.appendChild(h("a", { href: "/a?page=2", id: "p2" }));
  s.doc.body.appendChild(table());
  owner = start(s.doc.body, {});
  assert.deepEqual([[...stateSignals(s.doc, "q").keys()], stateKeys(s.doc)], [["page"], []]);
  await s.click("p2");
  await settle();
  assert.deepEqual([s.window.location.href, s.requests.map((r) => new URL(r.url).search), s.doc.body.getAttribute("class")], [`${origin}/a?page=2`, ["?page=2"], "/a?page=2"]);
});
