// What another script of the origin, or a tab of another build, can send on
// the channel of the shared state (tabState.js): a message is as untrusted
// as a stored value, so anything but a well-formed later value of a declared
// key is dropped, without an error and without a trace.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors } from "./testStart.mjs";
import { bindPage, broadcast, channelName, send, settle, showing, shown, tabsOf } from "./tabPages.mjs";
import { storedBytes } from "../storageState.js";

const tab = "f".repeat(32);
const good = { key: "theme", type: "t", text: '"dark"', counter: 7, tab };

const dropped = [
  ["another type", { type: "i", text: '"5"' }],
  ["a type of the same letters in an array", { type: ["t"] }],
  ["text that is not JSON", { text: "dark" }],
  ["text of another type", { text: "5" }],
  ["text too long", { text: JSON.stringify("x".repeat(storedBytes)) }],
  ["no text", { text: undefined }],
  ["null text", { text: null }],
  ["text in an array", { text: ['"dark"'] }],
  ["a lower counter", { counter: 1 }],
  ["the same clock", { counter: 2, tab: "0".repeat(32) }],
  ["a counter of 0", { counter: 0 }],
  ["a negative counter", { counter: -7 }],
  ["a counter with a fraction", { counter: 7.5 }],
  ["an infinite counter", { counter: Infinity }],
  ["a counter past the safe integers", { counter: 2 ** 53 }],
  ["a counter as text", { counter: "7" }],
  ["a counter as a bigint", { counter: 7n }],
  ["no tab", { tab: undefined }],
  ["a tab id of another length", { tab: "f" }],
  ["a tab id in an array", { tab: [tab] }],
  ["a tab id of other characters", { tab: "z".repeat(32) }],
  ["an unknown key", { key: "other" }],
  ["a key in an array", { key: ["theme"] }],
  ["no key", { key: undefined }],
];

/** holding returns a tab whose value has the clock 2 of a tab with the lowest id. */
const holding = async () => {
  const s = await tabsOf(1);
  await send(s.browser, { ...good, text: '"held"', counter: 2, tab: "0".repeat(32) });
  assert.deepEqual(shown(s.pages), ["held"]);
  s.log.length = 0;
  return s;
};

test("a well-formed later value is adopted, members it does not know ignored", async () => {
  const { browser, pages, log } = await holding();
  await send(browser, { ...good, more: 1 });
  assert.deepEqual(shown(pages), ["dark"]);
  await send(browser, { ...good, counter: 8, tab: "0".repeat(32), text: '"dim"' });
  assert.deepEqual(shown(pages), ["dim"], "the counter comes first");
  await send(browser, { ...good, counter: 8, tab, text: '"last"' });
  assert.deepEqual(shown(pages), ["last"], "then the greater tab id");
  assert.deepEqual(log.filter(([, payload]) => payload.more === undefined && payload.tab !== tab && payload.tab !== "0".repeat(32)), [], "nothing sent on");
});

test("every other set is dropped without an error", async (t) => {
  const errors = captureErrors(t);
  const { browser, pages } = await holding();
  for (const [why, members] of dropped) {
    await send(browser, { ...good, ...members });
    assert.deepEqual(shown(pages), ["held"], why);
  }
  for (const payload of [null, undefined, 5, "set", [], [good], new Map([["key", "theme"]]), new Date(0)]) {
    await send(browser, payload);
    await send(browser, payload, "ask");
  }
  await send(browser, good, "other");
  assert.deepEqual(shown(pages), ["held"]);
  assert.deepEqual(errors, []);
});

test("a counter of 0 is nobody's set, also for a key nobody set", async () => {
  const { browser, pages } = await tabsOf(1);
  await send(browser, { ...good, counter: 0 });
  assert.deepEqual(shown(pages), ["light"]);
});

test("a key no page of the window declared leaves no trace", async () => {
  const { browser, pages, log } = await holding();
  await send(browser, { ...good, key: "later" });
  log.length = 0;
  await send(browser, { keys: ["later"] }, "ask");
  assert.deepEqual(log, [["ask", { keys: ["later"] }]], "nobody answers");
  const page = pages[0].show(showing(broadcast("later")));
  await settle();
  assert.deepEqual(page.values(), ["light"]);
});

test("an ask is answered once per key; one that is too long or malformed is not", async (t) => {
  const errors = captureErrors(t);
  const { browser, log } = await holding();
  const answers = async (payload) => {
    log.length = 0;
    await send(browser, payload, "ask");
    return log.filter(([kind]) => kind === "set").length;
  };
  assert.equal(await answers({ keys: ["theme", "theme", 5, null, "other", ["theme"]] }), 1);
  assert.equal(await answers({ keys: Array.from({ length: 64 }, () => "theme") }), 1);
  assert.equal(await answers({ keys: Array.from({ length: 65 }, () => "theme") }), 0);
  assert.equal(await answers({ keys: "theme" }), 0);
  assert.equal(await answers({ keys: { 0: "theme", length: 1 } }), 0);
  assert.equal(await answers({}), 0);
  assert.deepEqual(errors, []);
});

test("a message of another format or that could not be read is dropped", async (t) => {
  const errors = captureErrors(t);
  const { browser, pages } = await holding();
  browser.deliver(channelName, [2, "set", good]);
  browser.deliver(channelName, good);
  browser.deliver(channelName, [1, "set", good], "messageerror");
  await settle();
  assert.deepEqual([shown(pages), errors], [["held"], []]);
});

test("a value heard before the answer is not lost to an older answer", async () => {
  const { browser } = await holding();
  const late = bindPage(browser, [showing(broadcast())]);
  browser.deliver(channelName, [1, "set", good]);
  await settle();
  assert.deepEqual(shown([late]), ["dark"]);
});
