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

test("the document that found the mark knows no tag: that of the next document is news to it", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  browser.cookies.set(host, "1");
  const page = await connected(browser, { tag: ann });
  await deliver(browser, news(ann));
  assert.deepEqual([page.forgets(), page.live.length], [1, 2]);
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
