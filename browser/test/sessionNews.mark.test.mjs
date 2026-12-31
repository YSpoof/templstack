// The mark a plain net/http handler leaves in a cookie when it changed the
// session (sessionMark.js): the next document that starts tells the other
// tabs of it, as an answer's header would (sessionNews.js).
import { test } from "node:test";
import assert from "node:assert/strict";
import { takeSessionMark } from "../sessionMark.js";
import { h } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { none, start, stays } from "./followFake.mjs";
import { flush, opened, tick, withClock } from "./liveFake.mjs";
import { ann, bob, connected, deliver, listen, news, open } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

const plain = "templstack-news";
const host = `__Host-${plain}`;
const names = [host, plain];
const still = [h("p", {}, "x")];
const tags = (sent) => sent.map(([, , { tag }]) => tag);

// marked opens a document of browser after a handler marked a change.
const marked = (browser, options = {}, name = host) => {
  browser.cookies.set(name, "1");
  return open(browser, { nodes: still, ...options });
};

test("the mark is taken under each of its names, and nothing else is", () => {
  const lines = { [host]: `${host}=; Path=/; Max-Age=0; Secure`, [plain]: `${plain}=; Path=/; Max-Age=0` };
  for (const found of [[host], [plain], names]) {
    const browser = fakeBrowser();
    browser.cookies.set("theme", "dark");
    for (const name of found) browser.cookies.set(name, "1");
    browser.cookies.set("last", "2");
    const { document } = browser.open();
    assert.equal(takeSessionMark(document), true);
    assert.deepEqual([[...browser.cookies.keys()], browser.cookies.written], [["theme", "last"], found.map((name) => lines[name])]);
    assert.equal(takeSessionMark(document), false, "taken");
  }
});

test("a cookie that only looks like the mark is none", () => {
  const browser = fakeBrowser();
  for (const [name, value] of [[`x${plain}`, "1"], [`${plain}-x`, "1"], [`__Secure-${plain}`, "1"], ["note", `${plain}=1`]]) browser.cookies.set(name, value);
  assert.equal(takeSessionMark(browser.open().document), false);
  assert.deepEqual([browser.cookies.size, browser.cookies.written], [4, []]);
});

test("the mark counts by its presence, whatever its value", () => {
  for (const value of ["", "0", "2", "a=b"]) {
    const browser = fakeBrowser();
    browser.cookies.set(host, value);
    assert.deepEqual([takeSessionMark(browser.open().document), browser.cookies.size], [true, 0], value);
  }
});

test("an element of the page named cookie does not hide the mark", () => {
  const browser = fakeBrowser();
  browser.cookies.set(host, "1");
  const { document } = browser.open();
  Object.defineProperty(document, "cookie", { value: h("img", { name: "cookie" }) });
  assert.deepEqual([takeSessionMark(document), browser.cookies.size], [true, 0]);
});

test("a document that finds the mark posts one message without a tag, in place of its own tag's", async () => {
  for (const name of names) {
    for (const tag of [ann, "", "?", null]) {
      const browser = fakeBrowser();
      const sent = listen(browser);
      await marked(browser, { tag }, name);
      assert.deepEqual([tags(sent), browser.cookies.size], [[null], 0], `${name} ${tag}`);
      assert.match(sent[0][2].id, /^[0-9a-f]{32}$/);
      await open(browser, { nodes: still, tag: ann });
      assert.deepEqual(tags(sent), [null, ann], "the next document finds none");
    }
  }
});

// A page asked for before a change that keeps the session's id, as one of what
// the session may see, took the mark: the page the change led to tells of the
// tag both have. The page of the change itself cannot tell that it is no such
// one: it asks once for nothing.
test("the document that found the mark asks its live parts again for the first page of its own tag, once", async (t) => {
  withClock(t);
  for (const name of names) {
    const browser = fakeBrowser();
    browser.cookies.set(name, "1");
    const page = await connected(browser, { tag: ann });
    await open(browser, { nodes: still, tag: ann });
    assert.deepEqual([page.forgets(), page.live[0].aborted, page.live.length], [1, true, 2], name);
    assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 0, "tool.log": 0 } });
    await opened(page.live[1], ["tool.cards", "tool.log"]);
    await tick(20_000);
    const asked = page.asked().length;
    await open(browser, { nodes: still, tag: ann });
    await tick(20_000);
    assert.deepEqual([page.forgets(), page.live.length, page.asked().length], [1, 2, asked], `${name}, a third page`);
    await open(browser, { nodes: still, tag: bob });
    assert.deepEqual([page.forgets(), page.live.length], [2, 3], `${name}, another visitor's`);
    await open(browser, { nodes: still, tag: bob });
    assert.equal(page.forgets(), 2, `${name}, another visitor's again`);
  }
});

test("a document that found the mark and names no visitor knows no tag: the next such document is news to it", async (t) => {
  withClock(t);
  for (const tag of ["", "?", null]) {
    const browser = fakeBrowser();
    browser.cookies.set(host, "1");
    const page = await connected(browser, { tag });
    await open(browser, { nodes: still, tag: "" });
    assert.deepEqual([page.forgets(), page.live.length], [1, 2], `${tag}`);
  }
});

// Asked for before the change, started after it: its tag is the old one.
test("a document of the old session that finds the mark takes the next document's tag as news, once", async (t) => {
  withClock(t);
  for (const [was, is] of [[ann, bob], [ann, ""], ["", ann]]) {
    const browser = fakeBrowser();
    browser.cookies.set(host, "1");
    const page = await connected(browser, { tag: was });
    await open(browser, { nodes: still, tag: is });
    assert.deepEqual([page.forgets(), page.live.length], [1, 2], `${was} to ${is}`);
    if (is === "") continue; // each page of no visitor is news
    await open(browser, { nodes: still, tag: is });
    assert.equal(page.forgets(), 1, `${was} to ${is}, again`);
  }
});

test("two documents of one sign-in start at once: each asks its live parts again once", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const sent = listen(browser);
  browser.cookies.set(host, "1");
  // The second's channel is open as the first takes the mark, just before
  // the second looks for it.
  const { cookies } = browser;
  const read = cookies[Symbol.iterator];
  let first = null;
  cookies[Symbol.iterator] = function () {
    cookies[Symbol.iterator] = read;
    first = open(browser, { tag: ann });
    return read.call(this);
  };
  const second = await open(browser, { tag: ann });
  first = await first;
  await flush();
  assert.deepEqual([tags(sent), first.forgets(), second.forgets()], [[null, ann], 1, 1]);
  await open(browser, { nodes: still, tag: ann });
  assert.equal(first.forgets(), 1, "a third page");
});

test("the same account signs in again, its tag the same: the mark's news reaches the other tabs", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  await open(browser, { nodes: still, tag: ann });
  assert.deepEqual([page.forgets(), page.live.length], [0, 1], "no mark");
  const again = await marked(browser, { tag: ann });
  assert.deepEqual([page.forgets(), page.live.length, again.forgets()], [1, 2, 0]);
});

test("a tab takes the mark's news as a header's: it drops its pages, connects again and asks every live part", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  await marked(browser, { tag: ann });
  assert.deepEqual([page.forgets(), page.live[0].aborted, page.live.length], [1, true, 2]);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 0, "tool.log": 0 } });
  await opened(page.live[1], []);
  assert.deepEqual(page.asked(), ["tool.cards", "tool.log"]);
});

test("the mark's news never navigates the tab that hears it", async (t) => {
  const page = await start(t); // its guard redirects to the login page
  assert.deepEqual(page.came(), none);
  await marked(page.browser);
  await page.refuse();
  assert.deepEqual(page.came(), stays);
});

test("tabs whose pages name no visitor ignore each other's documents, and hear the mark's news", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [a, b] = [await connected(browser, { tag: "" }), await connected(browser, { tag: "" })];
  assert.deepEqual([a.live.length, b.live.length], [1, 1]);
  await marked(browser, { tag: "" });
  assert.deepEqual([a.live.length, b.live.length], [2, 2]);
});

// Both read the cookie before either deleted it.
test("two documents that both find the mark both post: a tab that hears them acts at once and once more", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  const sent = listen(browser);
  const both = [await marked(browser, { tag: bob }), await marked(browser, { tag: bob })];
  assert.deepEqual(tags(sent), [null, null]);
  assert.notEqual(sent[0][2].id, sent[1][2].id);
  assert.equal(page.live.length, 2);
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  await tick(1_000);
  assert.equal(page.live.length, 3, "the second's, after the wait");
  await opened(page.live[2], ["tool.cards", "tool.log"]);
  await tick(20_000);
  assert.deepEqual([page.live.length, sent.length, both.map((each) => each.requests.length)], [3, 2, [0, 0]], "then quiet");
});

test("a document that may not read its cookies starts as one without the mark", async () => {
  const browser = fakeBrowser({ cookies: "refused" });
  const sent = listen(browser);
  assert.equal(takeSessionMark(browser.open().document), false);
  await marked(browser, { tag: ann });
  assert.deepEqual(tags(sent), [ann]);
});

test("a page shown from the back-forward cache takes the mark: no document started since the handler left it", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  page.tab.pagehide();
  browser.cookies.set(host, "1");
  const sent = listen(browser);
  page.tab.pageshow();
  await flush();
  assert.deepEqual([tags(sent), browser.cookies.size, page.live.length], [[null], 0, 2]);
});

test("a mark that survives its deletion is none: another site's cookie of that name tells no tab at every start", async () => {
  const browser = fakeBrowser();
  browser.cookies.kept.set(plain, "1"); // set with Domain= by a sibling site, or of another path
  const sent = listen(browser);
  const { document } = browser.open();
  assert.deepEqual([takeSessionMark(document), document.cookie], [false, `${plain}=1`]);
  await open(browser, { nodes: still, tag: ann });
  assert.deepEqual(tags(sent), [ann], "the document tells its tag");
});

test("a mark beside one that survives counts, under the same name too", () => {
  for (const name of names) {
    const browser = fakeBrowser();
    browser.cookies.kept.set(plain, "1");
    browser.cookies.set(name, "1");
    const { document } = browser.open();
    assert.deepEqual([takeSessionMark(document), document.cookie], [true, `${plain}=1`], name);
    assert.equal(takeSessionMark(document), false, "taken");
  }
});
