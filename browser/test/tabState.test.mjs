// Signals shared by the open tabs of the origin (rx.Broadcast, binding kind
// b): a set in one tab shows in the others, a tab opened later or shown
// again from the back-forward cache asks, concurrent sets end in one value,
// and in one tab it is what a Memory signal is.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { captureErrors } from "./testStart.mjs";
import { h, on } from "./fakeDom.mjs";
import { bindPage, broadcast, memory, send, settle, showing, shown, tabsOf } from "./tabPages.mjs";
import { createRun, endRun } from "../reactive.js";
import { scopedSignals } from "../shardRequest.js";
import { storedBytes } from "../storageState.js";

const set = async (page, value) => {
  page.stored().set(value);
  await settle();
};
const sets = (log) => log.filter(([kind]) => kind === "set").map(([, payload]) => payload);
const asks = (log) => log.filter(([kind]) => kind === "ask").map(([, payload]) => payload);

test("a set in one tab shows in the others, sent once", async (t) => {
  const errors = captureErrors(t);
  const { log, pages } = await tabsOf(3);
  await set(pages[0], "dark");
  assert.deepEqual(shown(pages), ["dark", "dark", "dark"]);
  const [sent, ...more] = sets(log);
  assert.deepEqual(more, [], "nobody sends it on");
  assert.match(sent.tab, /^[0-9a-f]{32}$/);
  assert.deepEqual(sent, { key: "theme", type: "t", text: '"dark"', counter: 1, tab: sent.tab });
  await set(pages[1], "dim");
  assert.deepEqual(shown(pages), ["dim", "dim", "dim"]);
  assert.equal(sets(log)[1].counter, 2);
  assert.notEqual(sets(log)[1].tab, sent.tab);
  assert.deepEqual(errors, []);
});

test("a tab opened later asks once and shows the value, whoever answers", async () => {
  const { browser, log, pages } = await tabsOf(2);
  await set(pages[0], "dark");
  log.length = 0;
  const late = bindPage(browser, [showing(broadcast()), showing(broadcast("theme", "t", "light", 1)), showing(broadcast("size", "i", "3", 2))]);
  assert.deepEqual(late.values(), ["light", "light", "3"], "as the server rendered it");
  await settle();
  assert.deepEqual(asks(log), [{ keys: ["theme", "size"] }]);
  assert.deepEqual(sets(log).map(({ text, counter }) => [text, counter]), [['"dark"', 1], ['"dark"', 1]], "both tabs that hold it answer");
  assert.equal(sets(log)[0].tab, sets(log)[1].tab, "with the clock of the tab that set it");
  assert.deepEqual(late.values(), ["dark", "dark", "3"]);
});

test("a tab opened later keeps its initial value, and nobody answers, where nobody set one", async () => {
  const { browser, log, pages } = await tabsOf(2);
  const late = bindPage(browser, [showing(broadcast("theme", "t", "blue"))]);
  await settle();
  assert.deepEqual(shown([...pages, late]), ["light", "light", "blue"]);
  assert.deepEqual(sets(log), []);
});

test("sets made at once in two tabs end in one value in every tab, whichever message comes first", async () => {
  const { browser, log, pages } = await tabsOf(3);
  pages[0].stored().set("a");
  pages[1].stored().set("b");
  await settle();
  const both = sets(log);
  assert.deepEqual(both.map(({ counter }) => counter), [1, 1]);
  const [lower, winner] = both.toSorted((x, y) => (x.tab < y.tab ? -1 : 1));
  const want = JSON.parse(winner.text);
  assert.deepEqual(shown(pages), [want, want, want]);
  for (const order of [[lower, winner], [winner, lower]]) {
    const other = fakeBrowser();
    const page = bindPage(other, [showing(broadcast())]);
    for (const payload of order) await send(other, payload);
    assert.deepEqual(shown([page]), [want]);
  }
  // The next set outranks both.
  await set(pages[2], "c");
  assert.deepEqual(shown(pages), ["c", "c", "c"]);
  const late = bindPage(browser, [showing(broadcast())]);
  await settle();
  assert.deepEqual(shown([late]), ["c"]);
});

test("a set back to the initial value reaches the others, now and later", async () => {
  const { browser, pages } = await tabsOf(2);
  await set(pages[0], "dark");
  await set(pages[1], "light");
  assert.deepEqual(shown(pages), ["light", "light"]);
  const late = bindPage(browser, [showing(broadcast("theme", "t", "blue"))]);
  await settle();
  assert.deepEqual(shown([late]), ["light"], "set, though it is the others' initial value");
});

test("an optimistic value is not sent; another tab's set lands under it", async () => {
  const { log, pages } = await tabsOf(2);
  const run = createRun();
  pages[0].stored().optimistic("guess", run);
  await settle();
  assert.deepEqual([shown(pages), sets(log)], [["guess", "light"], []]);
  await set(pages[1], "dark");
  assert.deepEqual(shown(pages), ["guess", "dark"]);
  endRun(run);
  await settle();
  assert.deepEqual(shown(pages), ["dark", "dark"]);
});

test("a tab shown again from the back-forward cache asks for what it missed", async () => {
  const { log, pages } = await tabsOf(2);
  pages[0].tab.pagehide();
  await set(pages[1], "dark");
  assert.deepEqual(shown(pages), ["light", "dark"]);
  log.length = 0;
  pages[0].tab.pageshow();
  await settle();
  assert.deepEqual(asks(log), [{ keys: ["theme"] }]);
  assert.deepEqual(shown(pages), ["dark", "dark"]);
});

test("a value set as the page was hidden is sent when it is shown again, unless a later one came", async () => {
  for (const [others, want] of [[[], "last"], [["x", "y"], "y"]]) {
    const { pages } = await tabsOf(2);
    pages[0].tab.pagehide();
    await set(pages[0], "last");
    for (const value of others) await set(pages[1], value);
    pages[0].tab.pageshow();
    await settle();
    assert.deepEqual(shown(pages), [want, want]);
  }
});

test("the keys of a page are asked for at most 64 in a message", async () => {
  const browser = fakeBrowser();
  const other = bindPage(browser, [showing(broadcast("k149"))]);
  await settle();
  await set(other, "dark");
  const entries = Array.from({ length: 150 }, (_, i) => broadcast(`k${i}`, "t", "light", i));
  const heard = [];
  const spy = browser.open();
  new spy.window.BroadcastChannel("templstack:state").addEventListener("message", ({ data }) => heard.push(data));
  const late = bindPage(browser, entries.map(showing));
  await settle();
  assert.deepEqual(heard.filter(([, kind]) => kind === "ask").map(([, , { keys }]) => keys.length), [64, 64, 22]);
  assert.equal(late.values()[149], "dark");
});

test("a value too long to send stays in its tab, said once, and the next set is shared again", async (t) => {
  const errors = captureErrors(t);
  const { browser, log, pages } = await tabsOf(2);
  await set(pages[1], "dark");
  await set(pages[0], "x".repeat(storedBytes));
  await set(pages[0], "y".repeat(storedBytes));
  assert.deepEqual(shown(pages), ["y".repeat(storedBytes), "dark"]);
  assert.equal(sets(log).length, 1);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /"theme".*longer than 65536/);
  const late = bindPage(browser, [showing(broadcast())]);
  await settle();
  assert.deepEqual(shown([late]), ["dark"], "answered by the tab that can");
  assert.deepEqual(sets(log).map(({ text }) => text), ['"dark"', '"dark"'], "the long value is no answer");
  const next = pages[0].show(showing(broadcast()));
  assert.equal(next.values()[0].length, storedBytes, "kept in its tab across a navigation");
  await set(next, "dim");
  assert.deepEqual(shown([next, pages[1], late]), ["dim", "dim", "dim"]);
});

test("the value and the channel stay across a navigation in place", async () => {
  const { log, pages } = await tabsOf(2);
  await set(pages[0], "dark");
  const elsewhere = pages[0].show(showing(broadcast("other")));
  await set(pages[1], "dim");
  log.length = 0;
  const back = elsewhere.show(showing(broadcast()));
  assert.deepEqual(back.values(), ["dim"], "at the bind: heard while no page declared it");
  await settle();
  assert.deepEqual(log, [], "nothing asked again");
  assert.equal(back.tab.holdsBack(), 1, "one channel for the window");
});

test("a page that declares the key with another type starts from its initial, asks, and its set is of its type", async () => {
  const { browser, log, pages } = await tabsOf(2);
  await set(pages[0], "dark");
  await set(pages[0], "dim");
  const number = broadcast("theme", "i", "3");
  const next = pages[0].show(showing(number));
  await settle();
  assert.deepEqual(shown([next, pages[1]]), ["3", "dim"]);
  assert.deepEqual(asks(log).at(-1), { keys: ["theme"] });
  // A lower clock of its own type counts: the text is not its value.
  await send(browser, { key: "theme", type: "i", text: '"5"', counter: 1, tab: "0".repeat(32) });
  assert.deepEqual(shown([next, pages[1]]), ["5", "dim"]);
  const third = pages[1].show(showing(number));
  await set(third, 4n);
  assert.deepEqual(shown([next, third]), ["4", "4"]);
  assert.deepEqual(sets(log).filter(({ type, text }) => type === "i" && text !== '"5"').map(({ text, counter }) => [text, counter]), [['"4"', 3]]);
});

test("without a channel it is a Memory signal of its tab, said once in development", async (t) => {
  const errors = captureErrors(t);
  for (const channel of ["absent", "throws"]) {
    errors.length = 0;
    const { pages } = await tabsOf(2, broadcast(), { channel, dev: true });
    await set(pages[0], "dark");
    assert.deepEqual(shown(pages), ["dark", "light"]);
    assert.deepEqual(shown([pages[0].show(showing(broadcast()))]), ["dark"]);
    assert.equal(errors.length, 2, "once per tab");
  }
});

test("a key of Broadcast and one of Memory are two signals; Memory opens no channel", async () => {
  const browser = fakeBrowser();
  const page = bindPage(browser, [showing(broadcast()), showing(memory("theme", "t", "light", 1))]);
  await set(page, "dark");
  assert.deepEqual(page.values(), ["dark", "light"]);
  const alone = bindPage(browser, [showing(memory())]);
  assert.equal(alone.tab.holdsBack(), 0);
});

test("malformed bindings and a disagreeing declaration are reported once and work in memory", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const page = bindPage(browser, [
    showing(broadcast("1bad", "t", "light", 0)),
    showing(broadcast("size", "i", "3", 1)),
    showing(broadcast("size", "i", "4", 2)),
    showing(broadcast("size", "t", "x", 3)),
  ]);
  await settle();
  assert.deepEqual(page.values(), ["light", "3", "4", "x"]);
  assert.deepEqual(errors.map(([line]) => line), ['templstack: storage binding "1bad" skipped', 'templstack: storage binding "size" skipped']);
});

test("a shard's request leaves the declarations of its scope out", async () => {
  const browser = fakeBrowser();
  const page = bindPage(browser, [showing(broadcast("theme", "t", "light", "1:0")), showing(["1:1", "t", "own"])]);
  assert.deepEqual(scopedSignals(page.owner.signals, "1"), { "1:1": ["t", "own"] });
});

test("a handler's set is shared", async () => {
  const browser = fakeBrowser();
  const flag = broadcast("open", "b", false);
  const [a, b] = [bindPage(browser, [showing(flag), h("button", { ...on("click", "a.1", [flag]) })]), bindPage(browser, [showing(flag)])];
  a.doc.querySelectorAll("button")[0].dispatch("click");
  await settle();
  assert.deepEqual(shown([a, b]), ["true", "true"]);
});
