// The tabs end with one value (tabState.js) whatever each of them missed in
// the back-forward cache, whatever order the messages come in, and at the
// last counter.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors } from "./testStart.mjs";
import { bindPage, broadcast, send, settle, showing, shown, tabsOf } from "./tabPages.mjs";
import { storedBytes } from "../storageState.js";

const set = async (page, value) => {
  page.stored().set(value);
  await settle();
};
const sets = (log) => log.filter(([kind]) => kind === "set").map(([, payload]) => payload);
const last = Number.MAX_SAFE_INTEGER;
const [lowest, greatest] = ["0".repeat(32), "f".repeat(32)];
const forged = (text, tab, counter = last) => ({ key: "theme", type: "t", text: JSON.stringify(text), counter, tab });

test("a restored tab brings its value to a tab opened while it was cached", async () => {
  const { browser, pages: [a] } = await tabsOf(1);
  await set(a, "dark");
  a.tab.pagehide();
  const b = bindPage(browser, [showing(broadcast())]);
  await settle();
  assert.deepEqual(shown([a, b]), ["dark", "light"], "nobody could answer");
  a.tab.pageshow();
  await settle();
  assert.deepEqual(shown([a, b]), ["dark", "dark"]);
  await set(b, "dim");
  assert.deepEqual(shown([a, b]), ["dim", "dim"]);
});

test("a restored tab brings its value, also one it adopted, to a tab restored while it was cached", async () => {
  const { pages: [a, b, c] } = await tabsOf(3);
  b.tab.pagehide();
  await set(c, "dark");
  c.tab.close();
  a.tab.pagehide();
  b.tab.pageshow();
  await settle();
  assert.deepEqual(shown([a, b]), ["dark", "light"]);
  a.tab.pageshow();
  await settle();
  assert.deepEqual(shown([a, b]), ["dark", "dark"]);
});

test("a set followed by one too long to send, both while cached: neither is sent on the restore", async (t) => {
  const errors = captureErrors(t);
  const { log, pages: [a, b] } = await tabsOf(2);
  a.tab.pagehide();
  await set(a, "dark");
  await set(a, "x".repeat(storedBytes));
  a.tab.pageshow();
  await settle();
  assert.deepEqual([shown([b]), sets(log)], [["light"], []]);
  await set(b, "dim");
  await set(b, "last");
  assert.deepEqual(shown([a, b]), ["last", "last"]);
  assert.equal(errors.length, 1);
});

test("a value too long to send takes no clock of another type", async (t) => {
  captureErrors(t);
  const { browser, pages: [a] } = await tabsOf(1);
  for (const value of ["1", "2", "3", "4", "5"]) await set(a, value);
  const list = broadcast("theme", "[t]", []);
  const next = a.show(showing(list));
  await set(next, ["x".repeat(storedBytes)]);
  const other = bindPage(browser, [showing(list)]);
  await settle();
  await set(other, ["short"]);
  assert.deepEqual(shown([next, other]), ["short", "short"]);
});

test("a set made before the answer with a higher counter arrives loses in every tab", async () => {
  const { browser, pages: [a] } = await tabsOf(1);
  for (const value of ["one", "two", "dark"]) await set(a, value);
  const late = bindPage(browser, [showing(broadcast())]);
  late.tab.holdMessages();
  await settle();
  await set(late, "mine");
  assert.deepEqual(shown([a, late]), ["dark", "mine"]);
  late.tab.releaseMessages();
  await settle();
  assert.deepEqual(shown([a, late]), ["dark", "dark"]);
});

test("sets of one counter delivered in opposite orders end in one value", async () => {
  const { pages: [a, b, c, d] } = await tabsOf(4);
  for (const { tab } of [c, d]) tab.holdMessages();
  a.stored().set("a");
  b.stored().set("b");
  await settle();
  c.tab.releaseMessages();
  d.tab.releaseMessages({ reverse: true });
  await settle();
  const [want] = shown([a]);
  assert.ok(want === "a" || want === "b");
  assert.deepEqual(shown([a, b, c, d]), [want, want, want, want]);
});

test("after the last counter a set wins or loses by the tab id, the same in every tab", async (t) => {
  const errors = captureErrors(t);
  const { browser, log, pages } = await tabsOf(3);
  await send(browser, forged("forged", lowest));
  assert.deepEqual(shown(pages), ["forged", "forged", "forged"]);
  await set(pages[0], "dark");
  assert.deepEqual(shown(pages), ["dark", "dark", "dark"], "a greater tab id");
  assert.equal(sets(log).at(-1).counter, last);
  // Its own clock now holds the value: a set again is not later.
  await set(pages[0], "dim");
  assert.deepEqual(shown(pages), ["dark", "dark", "dark"]);
  await send(browser, forged("pinned", greatest));
  for (const page of [...pages, pages[1]]) {
    await set(page, "lost");
    assert.deepEqual(shown(pages), ["pinned", "pinned", "pinned"], "its own tab shows what the others do");
  }
  assert.deepEqual(errors, []);
});

test("one counter before the last, a set takes the last", async () => {
  const { browser, pages } = await tabsOf(2);
  await send(browser, forged("forged", greatest, last - 1));
  await set(pages[0], "dark");
  assert.deepEqual(shown(pages), ["dark", "dark"]);
});
