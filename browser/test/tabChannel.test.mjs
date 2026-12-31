// Messages between the tabs of the origin (tabChannel.js): who gets them,
// what is dropped, what post refuses, and the back-forward cache.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { settle } from "./taskEnd.mjs";
import { captureErrors } from "./testStart.mjs";
import { openTabChannel } from "../tabChannel.js";

/** join opens a tab of browser on the channel "cart" and records what it gets. */
const join = (browser) => {
  const tab = browser.open();
  const got = [];
  const restored = [];
  const channel = openTabChannel(tab.window, "cart", { onMessage: (...message) => got.push(message), onRestore: () => restored.push(channel.post("ask")) });
  return { tab, got, restored, channel };
};

test("a message reaches the other tabs of the channel, as a copy, and not the sender", async () => {
  const browser = fakeBrowser();
  const [a, b, c] = [join(browser), join(browser), join(browser)];
  const other = [];
  openTabChannel(browser.open().window, "other", { onMessage: (...message) => other.push(message), onRestore: () => {} });
  const payload = { items: [1] };
  assert.equal(a.channel.post("set", payload), true);
  payload.items.push(2);
  assert.deepEqual(b.got, [], "delivered in a later task");
  await settle();
  assert.deepEqual([a.got, b.got, c.got, other], [[], [["set", { items: [1] }]], [["set", { items: [1] }]], []]);
  assert.equal(b.channel.post("ask"), true, "a kind without a payload");
  await settle();
  assert.deepEqual(a.got, [["ask", undefined]]);
});

test("the fake holds a tab's messages back and delivers them in either order", async () => {
  for (const reverse of [false, true]) {
    const browser = fakeBrowser();
    const [a, b, c] = [join(browser), join(browser), join(browser)];
    a.channel.post("set", 1); // under way as b begins to hold
    b.tab.holdMessages();
    c.channel.post("set", 2);
    await settle();
    assert.deepEqual([b.got, c.got], [[], [["set", 1]]], "only b waits");
    b.tab.releaseMessages({ reverse });
    assert.deepEqual(b.got, [], "delivered in a later task");
    await settle();
    assert.deepEqual(b.got.map(([, value]) => value), reverse ? [2, 1] : [1, 2]);
    a.channel.post("set", 3);
    await settle();
    assert.equal(b.got.length, 3, "nothing is held any more");
    b.tab.holdMessages();
    a.channel.post("set", 4);
    await settle();
    b.tab.pagehide();
    b.tab.pageshow();
    b.tab.releaseMessages();
    await settle();
    assert.equal(b.got.length, 3, "held for a channel closed meanwhile: lost");
  }
});

test("what is not a message of this format is dropped without a report", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser({ dev: true });
  const { got } = join(browser);
  for (const data of [null, undefined, "set", 1, {}, [], [1], [1, "set"], [1, "set", 0, 0], [2, "set", 0], ["1", "set", 0], [1, 7, 0], [1, null, 0], { 0: 1, 1: "set", 2: 0, length: 3 }]) browser.deliver("templstack:cart", data);
  browser.deliver("templstack:cart", [1, "set", "unread"], "messageerror");
  browser.deliver("cart", [1, "set", "another channel"]);
  await settle();
  assert.deepEqual(got, []);
  browser.deliver("templstack:cart", [1, "set", "x"]);
  await settle();
  assert.deepEqual(got, [["set", "x"]], "one of the format still arrives");
  assert.deepEqual(errors, []);
});

test("post returns false for a payload that cannot be cloned and after close", async () => {
  const browser = fakeBrowser();
  const [a, b] = [join(browser), join(browser)];
  assert.equal(a.channel.post("set", () => {}), false);
  assert.equal(a.channel.post("set", 1), true, "the channel still works");
  await settle();
  assert.deepEqual(b.got, [["set", 1]]);
  a.channel.close();
  a.channel.close();
  assert.equal(a.channel.post("set", 2), false);
  b.channel.post("set", 3);
  await settle();
  assert.deepEqual([a.got, b.got], [[], [["set", 1]]]);
  a.tab.pagehide();
  a.tab.pageshow();
  assert.deepEqual([a.tab.holdsBack(), a.restored], [0, []], "a closed channel stays closed");
});

test("a hidden page closes its channel; shown from the cache it opens it again and asks once", async () => {
  const browser = fakeBrowser();
  const [a, b] = [join(browser), join(browser)];
  assert.equal(a.tab.holdsBack(), 1);
  a.tab.pagehide();
  assert.equal(a.tab.holdsBack(), 0, "nothing keeps the page from the cache");
  assert.equal(a.channel.post("set", 0), false);
  b.channel.post("set", 1);
  await settle();
  a.tab.pageshow();
  await settle();
  assert.deepEqual(a.got, [], "what was sent meanwhile is lost");
  assert.deepEqual(a.restored, [true], "onRestore once, with the channel open");
  assert.deepEqual(b.got, [["ask", undefined]]);
  b.channel.post("set", 2);
  await settle();
  assert.deepEqual(a.got, [["set", 2]], "heard once");
});

test("a channel that cannot open again after the cache asks nothing, until it can", () => {
  const { tab, restored } = join(fakeBrowser());
  const { BroadcastChannel } = tab.window;
  tab.pagehide();
  tab.window.BroadcastChannel = undefined;
  tab.pageshow();
  assert.deepEqual(restored, []);
  tab.pagehide();
  tab.window.BroadcastChannel = BroadcastChannel;
  tab.pageshow();
  assert.deepEqual(restored, [true]);
});

test("a page that goes for good closes its channel, and a plain show restores nothing", () => {
  const { tab, restored } = join(fakeBrowser());
  tab.pageshow(false);
  assert.deepEqual([restored, tab.holdsBack()], [[], 1]);
  tab.pagehide(false);
  assert.equal(tab.holdsBack(), 0);
});

for (const [channel, said] of [
  ["absent", /^templstack: tabs: this browser has no BroadcastChannel: .* stays in this tab$/],
  ["throws", /^templstack: tabs: the browser refused a BroadcastChannel: .* stays in this tab$/],
]) {
  test(`a BroadcastChannel that is ${channel}: the channel is inert, said once in development`, (t) => {
    const errors = captureErrors(t);
    const use = (browser) => {
      const tab = browser.open();
      const restored = [];
      for (const name of ["cart", "other"]) {
        const inert = openTabChannel(tab.window, name, { onMessage: () => {}, onRestore: () => restored.push(name) });
        assert.equal(inert.post("set", 1), false);
        tab.pagehide();
        tab.pageshow();
        inert.close();
      }
      assert.deepEqual(restored, []);
    };
    use(fakeBrowser({ channel }));
    assert.deepEqual(errors, [], "nothing outside development");
    use(fakeBrowser({ channel, dev: true }));
    assert.equal(errors.length, 1);
    assert.match(errors[0][0], said);
  });
}
