// The leader signal (rx.Leader, binding kind e): true in one tab per name,
// handed over when that tab closes, is cached or shows no page that declares
// the name, one request per name and window, and read-only for the page's
// code.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { captureErrors } from "./testStart.mjs";
import { comment, h, on } from "./fakeDom.mjs";
import { bindPage, broadcast, leader, settle, showing, shown, table, tabsOf } from "./tabPages.mjs";
import { createRun } from "../reactive.js";
import { scopedSignals } from "../shardRequest.js";

const read = []; // the values the Effect computed
const ran = []; // what its function was called with
table.e = [
  [(leads) => (read.push(leads.get()), leads.get()), "s"], // e.0: whether the tab leads
  [() => (leads) => ran.push(leads), ""], // e.1: the Effect's function
];
const watching = () => comment(`ts! e.0 e.1 ${JSON.stringify([[leader()], []])}`);

test("one of three tabs leads; the next one after it closes, or is cached", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const pages = [1, 2, 3].map(() => bindPage(browser, [showing(leader())]));
  assert.deepEqual(shown(pages), ["false", "false", "false"], "as the server rendered it");
  await settle();
  assert.deepEqual(shown(pages), ["true", "false", "false"]);
  pages[0].tab.close();
  await settle();
  assert.deepEqual(shown(pages), ["false", "true", "false"]);
  pages[1].tab.pagehide();
  await settle();
  assert.deepEqual(shown(pages), ["false", "false", "true"]);
  assert.equal(pages[1].tab.holdsBack(), 0, "nothing keeps the page from the cache");
  pages[1].tab.pageshow();
  await settle();
  assert.deepEqual(shown(pages), ["false", "false", "true"], "it asks again, behind the leader");
  pages[2].tab.close();
  await settle();
  assert.deepEqual(shown(pages), ["false", "true", "false"]);
  assert.deepEqual(errors, []);
});

test("without locks every tab leads, said once per tab in development", async (t) => {
  const errors = captureErrors(t);
  for (const locks of ["absent", "refused"]) {
    errors.length = 0;
    const { pages } = await tabsOf(3, leader(), { locks, dev: true });
    assert.deepEqual(shown(pages), ["true", "true", "true"]);
    assert.equal(errors.length, 3);
  }
});

test("a write is refused, reported once, and the value stays", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const first = bindPage(browser, [showing(leader())]);
  const page = bindPage(browser, [showing(leader()), h("button", { ...on("click", "a.1", [leader()]) })]);
  await settle();
  page.doc.querySelectorAll("button")[0].dispatch("click");
  await settle();
  assert.deepEqual(shown([first, page]), ["true", "false"]);
  page.stored().set(true);
  page.stored().optimistic(true, createRun());
  await settle();
  assert.deepEqual(shown([first, page]), ["true", "false"]);
  assert.deepEqual(errors, [['templstack: the leader signal "poll" is read-only']]);
  first.tab.close();
  await settle();
  assert.deepEqual(shown([page]), ["true"], "it still follows the lock");
});

test("the declarations of a name in a window share one request, across a navigation in place too", async () => {
  const browser = fakeBrowser();
  const page = bindPage(browser, [showing(leader()), showing(leader("poll", 1)), showing(leader("mail", 2))]);
  const other = bindPage(browser, [showing(leader())]);
  await settle();
  assert.equal(page.stored(0), page.stored(1));
  assert.notEqual(page.stored(0), page.stored(2));
  assert.deepEqual(page.values(), ["true", "true", "true"]);
  assert.equal(page.tab.holdsBack(), 2, "one per name");
  const next = page.show(showing(leader()));
  assert.deepEqual(next.values(), ["true"], "at the bind: the tab leads still");
  await settle();
  assert.deepEqual(shown([next, other]), ["true", "false"], "never given up between the two pages");
  assert.equal(next.tab.holdsBack(), 1, "the name of the page before is given up");
});

test("a page without the name gives the lead up: another tab takes over, and the return waits behind it", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const a = bindPage(browser, [showing(leader())]);
  const b = bindPage(browser, [showing(leader())]);
  await settle();
  assert.deepEqual(shown([a, b]), ["true", "false"]);
  const left = a.stored();
  const elsewhere = a.show(h("p", {}, "no leader here"));
  await settle();
  assert.deepEqual(shown([b]), ["true"]);
  assert.equal(left.get(), false, "code of the page before that still runs sees it");
  assert.equal(elsewhere.tab.holdsBack(), 0);
  elsewhere.tab.pagehide();
  elsewhere.tab.pageshow();
  await settle();
  assert.equal(elsewhere.tab.holdsBack(), 0, "a restore asks for nothing");
  const back = elsewhere.show(showing(leader()));
  await settle();
  assert.deepEqual(shown([back, b]), ["false", "true"]);
  b.tab.close();
  await settle();
  assert.deepEqual(shown([back]), ["true"]);
  assert.deepEqual(errors, []);
});

test("a tab that leaves the page while it waits gives its place up", async () => {
  const browser = fakeBrowser();
  const [a, b, c] = [1, 2, 3].map(() => bindPage(browser, [showing(leader())]));
  await settle();
  const next = b.show(h("p", {}, "no leader here"));
  await settle();
  assert.equal(next.tab.holdsBack(), 0);
  a.tab.close();
  await settle();
  assert.deepEqual(shown([c]), ["true"]);
});

test("a leader and a shared signal of one name are two signals; no channel is opened for a leader", async () => {
  const browser = fakeBrowser();
  const page = bindPage(browser, [showing(leader("x")), showing(broadcast("x", "b", false, 1))]);
  await settle();
  assert.deepEqual(page.values(), ["true", "false"]);
  const alone = bindPage(browser, [showing(leader("x"))]);
  assert.equal(alone.tab.holdsBack(), 1);
});

test("a binding that is no bool with the initial false, or of a bad name, is reported and asks for nothing", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const page = bindPage(browser, [showing([0, "t", "x", ["e", "a"]]), showing([1, "b", true, ["e", "b"]]), showing([2, "b", false, ["e", "-c"]]), showing([3, "b", false, ["e", "templstack:d"]])]);
  await settle();
  assert.deepEqual(page.values(), ["x", "true", "false", "false"]);
  assert.equal(page.tab.holdsBack(), 0);
  assert.equal(errors.length, 4);
});

test("a shard's request leaves the declarations of its scope out", async () => {
  const page = bindPage(fakeBrowser(), [showing(leader("poll", "1:0"))]);
  await settle();
  assert.deepEqual(scopedSignals(page.owner.signals, "1"), {});
});

for (const locks of ["works", "absent", "refused"]) {
  test(`locks ${locks}: the page binds with false, and an Effect runs once when the lead comes`, async () => {
    read.length = ran.length = 0;
    const page = bindPage(fakeBrowser({ locks }), [showing(leader()), watching()]);
    assert.deepEqual([page.values(), read, ran], [["false"], [false], []], "at the bind, as the server rendered it");
    await settle();
    assert.deepEqual([page.values(), read, ran], [["true"], [false, true], [true]]);
  });

  test(`locks ${locks}: an Effect of the next page in place starts from the lead the tab has, and does not run for it`, async () => {
    const page = bindPage(fakeBrowser({ locks }), [showing(leader()), watching()]);
    await settle();
    read.length = ran.length = 0;
    const next = page.show(showing(leader()), watching());
    await settle();
    assert.deepEqual([next.values(), read, ran], [["true"], [true], []], "as with every signal a navigation keeps");
    next.tab.pagehide();
    next.tab.pageshow();
    await settle();
    assert.deepEqual(ran.at(-1), true, "a lead given up and had again is a change");
  });
}
