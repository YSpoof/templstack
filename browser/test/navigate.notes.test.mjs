// The History driver's notes on the application's entries
// (navigateHistory.js notes): one per entry, by its address's text without
// the fragment, holding the page on screen when the entry was made and that
// page's URL-state keys. Two entries whose pairs differ only in order are
// two notes: each keeps its own page, so a back to the first, made on a
// page with followed keys, shows that page in place, from any page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, settle, setup } from "./navigateHistoryFake.mjs";

test("history: two application entries whose pairs differ only in order keep their own notes", async (t) => {
  const s = await setup(t, "/a", { answer: (r) => [200, "text/html", new URL(r.url).pathname] });
  // Page /a follows x and y.
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "0", ["q", "x", "0"]]])));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "i", "0", ["q", "y", "0"]]])));
  start(s.doc.body, { a: [[(v) => String(v.get()), "s"]] });
  s.history.pushState({ app: 1 }, "", "/a?x=1&y=2"); // the application, on /a
  s.click("to/b");
  await settle();
  s.history.pushState({ app: 2 }, "", "/a?y=2&x=1"); // the application, on /b
  s.history.go(-2); // to /a?x=1&y=2, /a's entry, from /b
  await settle();
  assert.deepEqual([s.window.location.href, s.window.loads, s.doc.body.getAttribute("class")], [`${origin}/a?x=1&y=2`, [], "/a"]);
});
