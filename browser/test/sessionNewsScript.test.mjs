// The script of pages without the runtime (sessionNewsScript.js,
// ui.SessionNewsScript): it tells the other tabs of a session change whose
// mark a plain net/http handler left, as a page with the runtime does.
import { test } from "node:test";
import assert from "node:assert/strict";
import { runtimeUrl } from "../ownScript.js";
import { Document, h, makeDocument } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { withClock } from "./liveFake.mjs";
import { ann, connected, listen } from "./sessionNewsFake.mjs";
import { settle } from "./taskEnd.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

const names = ["__Host-templstack-news", "templstack-news"];
let copies = 0;

// load runs the script in a new tab of browser, on a page whose body holds
// nodes, and returns the tab.
const load = async (t, browser, ...nodes) => {
  const tab = browser.open(makeDocument(h("html", {}, h("head", {}), h("body", {}, ...nodes))));
  const { document, BroadcastChannel } = tab.window;
  const addEventListener = tab.window.addEventListener.bind(tab.window);
  for (const [name, value] of Object.entries({ document, Document, BroadcastChannel, addEventListener })) {
    const before = Object.getOwnPropertyDescriptor(globalThis, name);
    Object.defineProperty(globalThis, name, { value, configurable: true, writable: true });
    t.after(() => (before === undefined ? delete globalThis[name] : Object.defineProperty(globalThis, name, before)));
  }
  await import(`../sessionNewsScript.js?copy=${++copies}`);
  return tab;
};

test("a page that finds the mark deletes it, posts one message without a tag and keeps no channel open", async (t) => {
  for (const name of names) {
    const browser = fakeBrowser();
    browser.cookies.set(name, "1").set("theme", "dark");
    const sent = listen(browser);
    const tab = await load(t, browser);
    await settle();
    assert.equal(sent.length, 1, name);
    const [format, kind, { id, ...rest }] = sent[0];
    assert.deepEqual([format, kind, rest], [1, "session", { tag: null }]);
    assert.match(id, /^[0-9a-f]{32}$/);
    assert.deepEqual([[...browser.cookies.keys()], tab.holdsBack()], [["theme"], 0]);
  }
});

test("a tab with the runtime takes the message as news", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  browser.cookies.set(names[0], "1");
  await load(t, browser);
  await settle();
  assert.deepEqual([page.forgets(), page.live[0].aborted, page.live.length], [1, true, 2]);
});

test("a page without the mark posts nothing", async (t) => {
  const browser = fakeBrowser();
  browser.cookies.set("theme", "dark");
  const sent = listen(browser);
  await load(t, browser);
  await settle();
  assert.deepEqual([sent, browser.cookies.written], [[], []]);
});

test("a page that loads the runtime leaves the mark to it", async (t) => {
  const browser = fakeBrowser();
  browser.cookies.set(names[0], "1");
  const sent = listen(browser);
  await load(t, browser, h("script", { src: new URL(runtimeUrl).pathname }));
  await settle();
  assert.deepEqual([sent, browser.cookies.written], [[], []]);
});

test("without a BroadcastChannel, or where the browser refuses it or the cookies, nothing is sent and nothing throws", async (t) => {
  for (const refusal of [{ channel: "absent" }, { channel: "throws" }, { cookies: "refused" }]) {
    const browser = fakeBrowser(refusal);
    browser.cookies.set(names[0], "1");
    const sent = refusal.channel === "absent" ? [] : listen(fakeBrowser()); // none can be opened in this browser
    await assert.doesNotReject(load(t, browser), JSON.stringify(refusal));
    await settle();
    assert.deepEqual(sent, [], JSON.stringify(refusal));
  }
});

test("a page shown from the back-forward cache looks again: the handler left the mark while it was away", async (t) => {
  const browser = fakeBrowser();
  const sent = listen(browser);
  const tab = await load(t, browser);
  tab.pagehide();
  browser.cookies.set(names[0], "1");
  tab.pageshow(false);
  await settle();
  assert.deepEqual([sent.length, browser.cookies.size], [0, 1], "a page shown first is none");
  tab.pageshow();
  await settle();
  assert.deepEqual([sent.map(([, , { tag }]) => tag), browser.cookies.size, tab.holdsBack()], [[null], 0, 0]);
});
