// Link options under both drivers (add-navigation-hooks):
// data-templstack-replace replaces the current entry, also in a fallback
// to a document load; data-templstack-noscroll keeps the scroll position.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const settle = async () => {
  for (let i = 0; i < 5; i++) await setImmediate();
};

// Scenario "Tab bar".
test("history: a link inside data-templstack-replace replaces the entry", async (t) => {
  const s = await setupHistory(t);
  s.click("to/c");
  await settle();
  s.doc.body.setAttribute("data-templstack-replace", "no"); // any value
  s.click("to/b");
  await settle();
  assert.deepEqual([s.path(), s.history.entries.length], ["/b", 2]);
  s.history.back();
  await settle();
  assert.deepEqual(s.navigated, ["/c", "/b", "/a"], "back shows the page visited before");
});

test("history: a replacing link that loads a document replaces the entry", async (t) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  const s = await setupHistory(t, "/a", { answer: (r) => [200, "text/html", new URL(r.url).pathname, "", { "X-Templstack-Page": null }] });
  s.doc.getElementById("to/b").setAttribute("data-templstack-replace", "");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.window.loads, [["replace", `${origin}/b`]]);
});

// Scenarios "Pager" and "Kept position".
test("history: a link with data-templstack-noscroll keeps the position; back restores the entry's own", async (t) => {
  const s = await setupHistory(t);
  s.window.scrollTo(0, 600);
  await settle();
  s.doc.getElementById("to/b").setAttribute("data-templstack-noscroll", "");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.window.scrolls.at(-1), [0, 600]);
  s.window.scrollTo(0, 50);
  await settle();
  s.click("to/c");
  await settle();
  assert.deepEqual(s.window.scrolls.at(-1), [0, 0], "a plain link scrolls to the top");
  s.history.back();
  await settle();
  assert.deepEqual(s.window.scrolls.at(-1), [0, 50], "back: the position the entry had");
});

test("api: a link inside data-templstack-replace replaces the entry with a navigation of its own", async (t) => {
  const s = await setupApi(t);
  s.doc.body.setAttribute("data-templstack-replace", "");
  const click = { type: "click", target: link(s.doc, "toB"), button: 0, defaultPrevented: false, preventDefault: () => (click.defaultPrevented = true) };
  s.doc.dispatchEvent(click);
  s.window.fire("click", click);
  await settle();
  assert.equal(click.defaultPrevented, true, "the browser's push does not happen");
  assert.deepEqual([s.path(), s.window.entries.length, s.doc.body.getAttribute("class")], ["/b", 1, "/b"]);
  assert.equal(s.doc.body.hasAttribute("data-templstack-pending"), false);
});

test("api: a replacing navigation that loads a document replaces the entry", async (t) => {
  for (const precommit of [true, false]) {
    const s = await setupApi(t, { precommit, answer: (r) => [200, "text/html", new URL(r.url).pathname, "", { "X-Templstack-Page": null }] });
    await s.window.go({ url: "/b", navigationType: "replace", sourceElement: link(s.doc, "toB") });
    assert.deepEqual(s.window.loads, [["replace", `${origin}/b`]], `precommit ${precommit}`);
  }
});

test("api: a link with data-templstack-noscroll is shown without the browser's scroll", async (t) => {
  const s = await setupApi(t);
  link(s.doc, "toB").setAttribute("data-templstack-noscroll", "");
  const kept = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([kept.scrolls, s.path()], [[], "/b"]);
  const plain = await s.window.go({ url: "/a", sourceElement: s.doc.querySelector("a[href]") });
  assert.equal(plain.scrolls.length, 1, "a plain link lets the browser scroll");
});
