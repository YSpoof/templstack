// The "session gone" signal (sessionGone.js): a guard's word in
// X-Templstack-Session marks the html element, and has the page fetch itself
// again where that navigates nobody who did not cause it. After another tab's
// news: sessionGone.news.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { createFetch } from "../navigateFetch.js";
import { sessionBack } from "../sessionGone.js";
import { runtimeUrl } from "../ownScript.js";
import { boot } from "../runtime.js";
import { bindingBy, led, news, serverAnswered, unled } from "../stale.js";
import { swapPage } from "../navigateSwap.js";
import { h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";
import { name, part, toLogin } from "./followFake.mjs";
import { flush, line, setVisibility, shard, tick } from "./liveFake.mjs";
import { attribute, gone, goneRefresh, refused, seen, start } from "./sessionGoneFake.mjs";
import { answer } from "./sessionNewsFake.mjs";
import { releaseEach, start as bind } from "./testStart.mjs";

releaseEach();

const leave = (condition) => h("form", { "data-ts-a.0": `g leave ${JSON.stringify([[9, "b", condition], "Leave?"])}` });

// Learned.
test("gone on the live connection's answer marks the page, and refreshes nothing", async (t) => {
  const page = await start(t);
  await page.restart();
  await page.answerLive([], gone);
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("gone on a shard's answer marks the page", async (t) => {
  const page = await start(t, { first: [refused(gone)] });
  await page.frame(8);
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("a bare 401, a refused connection, news and an unknown word say nothing", async (t) => {
  const unknown = { "X-Templstack-Session": "lost" };
  const page = await start(t, { first: [refused({}), refused(unknown)] });
  await page.frame(8);
  await page.frame(9);
  await page.news();
  await page.refuse();
  assert.deepEqual([page.state(), ...seen(page)], ["refused", null, 0]);
});

// Cleared.
test("a live shard kept again clears the mark; a kept one beside a refused one does not", async (t) => {
  const page = await start(t);
  await page.restart();
  await page.answerLive([name], gone);
  assert.equal(page.mark(), "gone", "the same answer says it is gone");
  await page.restart();
  await page.answerLive([name]);
  assert.equal(page.mark(), null);
});

test("an answer that says the session changed clears the mark, by news too", async (t) => {
  for (const byNews of [false, true]) {
    const page = await start(t, { first: [refused(gone)] });
    await page.frame(8);
    serverAnswered(page.view, answer(), true, byNews);
    assert.equal(page.mark(), null, `byNews ${byNews}`);
  }
});

test("an answer that ended the session and says it is gone marks the page", async (t) => {
  const page = await start(t, { first: [refused({ ...gone, "X-Templstack-Live": "reconnect" })] });
  await page.frame(8);
  assert.equal(page.mark(), "gone");
});

test("a page shown clears the mark, one from the back-forward cache too", async (t) => {
  const page = await start(t, { first: [refused(gone), refused(gone)] });
  await page.frame(8);
  sessionBack(page.doc);
  assert.equal(page.mark(), null);
  await page.frame(9);
  assert.equal(page.mark(), "gone");
  page.tab.pagehide();
  page.tab.pageshow();
  assert.equal(page.mark(), null);
});

test("boot hears the guards, and a page a navigation shows clears the mark", async () => {
  const doc = makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })), h("body")));
  const view = withWindow(doc, "https://site.test/");
  const installed = Promise.withResolvers();
  const modules = { "exprs.js": { default: {} }, "pages.js": { default: ["/"] }, "navigate.js": { install: (_, startPage) => installed.resolve(startPage) } };
  await boot(doc, async (module) => modules[module]);
  const startPage = await installed.promise;
  const mark = () => doc.documentElement.getAttribute(attribute);
  serverAnswered(view, { status: 401, url: "https://site.test/x", headers: new Headers(gone) });
  assert.equal(mark(), "gone");
  startPage(doc.body, testToken);
  assert.equal(mark(), null);
});

test("the swap of a navigation neither removes nor copies the mark", () => {
  const page = (attributes = {}) => makeDocument(h("html", attributes, h("head"), h("body", {}, "x")));
  const marked = page({ [attribute]: "gone" });
  swapPage(marked, page());
  assert.equal(marked.documentElement.getAttribute(attribute), "gone");
  const plain = page();
  swapPage(plain, page({ [attribute]: "gone" }));
  assert.equal(plain.documentElement.hasAttribute(attribute), false);
});

// The refresh.
test("a server restart: gone refresh on the reconnect fetches the page again, once", async (t) => {
  const page = await start(t);
  await page.restart();
  await page.answerLive([], goneRefresh);
  assert.deepEqual(seen(page), ["gone", 1]);
});

test("gone refresh on a part's answer: a refresh, but none beside a redirect that is followed", async (t) => {
  const page = await start(t, { first: [refused(goneRefresh)] });
  await page.frame(8);
  assert.deepEqual(seen(page), ["gone", 1]);
  const other = await start(t, { first: [[204, "", "", "", { ...toLogin[4], ...goneRefresh }]] });
  await other.frame(8);
  assert.deepEqual([...seen(other), other.went], ["gone", 0, ["/login"]]);
});

test("another tab's news: neither its connection nor its asks refresh the page", async (t) => {
  const page = await start(t, { first: [refused(goneRefresh)] });
  await page.news();
  await page.answerLive([], goneRefresh);
  assert.deepEqual([page.requests.length, ...seen(page)], [1, "gone", 0]);
});

test("a leave guard that is true: no refresh, and nobody is asked", async (t) => {
  for (const [condition, want] of [[true, 0], [false, 1]]) {
    const page = await start(t, { nodes: [...part(), leave(condition)] });
    const asked = [];
    page.view.confirm = (message) => asked.push(message);
    await page.restart();
    await page.answerLive([], goneRefresh);
    assert.deepEqual([...seen(page), asked], ["gone", want, []], `guard ${condition}`);
  }
});

test("twice within a minute: one refresh; a minute later another", async (t) => {
  const page = await start(t, { first: [refused(goneRefresh), refused(goneRefresh), refused(goneRefresh)] });
  await page.frame(8);
  await page.frame(9);
  assert.deepEqual(seen(page), ["gone", 1]);
  page.live.at(-1).send(line(["ping"]));
  await tick(30_000);
  page.live.at(-1).send(line(["ping"]));
  await tick(30_000);
  await page.frame(10);
  assert.equal(page.refreshes(), 2);
});

test("without session storage nothing stops a loop: no refresh", async (t) => {
  const page = await start(t, { first: [refused(goneRefresh)] });
  delete page.view.sessionStorage;
  await page.frame(8);
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("a hidden page refreshes when it is shown, once, unless the session came back", async (t) => {
  for (const [back, want] of [[false, 1], [true, 0]]) {
    const page = await start(t);
    page.doc.visibilityState = "hidden";
    const told = { status: 401, url: "https://site.test/x", headers: new Headers(goneRefresh) };
    serverAnswered(page.view, told, false, false, false, "part");
    serverAnswered(page.view, told, false, false, false, "part");
    await flush();
    assert.deepEqual(seen(page), ["gone", 0]);
    if (back) sessionBack(page.doc);
    await setVisibility(page, "visible");
    await setVisibility(page, "hidden");
    await setVisibility(page, "visible");
    assert.equal(page.refreshes(), want, `back ${back}`);
  }
});

test("a page's own fetch, a navigation's or one ahead, marks but does not refresh", async (t) => {
  const page = await start(t);
  serverAnswered(page.view, { status: 401, url: "https://site.test/b", headers: new Headers(goneRefresh) });
  await flush();
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("a page fetched ahead, or by the view's check, says nothing of the page on screen", async (t) => {
  for (const [priority, want] of [["low", null], ["auto", null], [null, "gone"]]) {
    const page = await start(t);
    const { readAnswer } = createFetch(page.doc, "b1");
    const headers = { "Content-Type": "text/html", "X-Templstack-Page": "b1", ...goneRefresh };
    await readAnswer(new Response("no", { status: 401, headers }), new URL("https://site.test/members"), priority);
    assert.deepEqual(seen(page), [want, 0], `priority ${priority}`);
  }
});

test("an answer of 500 or more knows nothing of the session", async (t) => {
  for (const status of [500, 503]) {
    const page = await start(t, { first: [[status, "text/plain", "down", "", goneRefresh]] });
    await page.frame(8);
    assert.deepEqual(seen(page), [null, 0], `status ${status}`);
  }
});

test("a names update's answer, 204 or 409: led it refreshes, by another tab's news it only marks", async (t) => {
  for (const status of [204, 409]) {
    for (const [cause, want] of [[led, 1], [unled, 0], [news, 0]]) {
      const page = await start(t);
      bindingBy(page.doc, cause, () => bind(page.doc.documentElement.appendChild(h("main", {}, ...shard("tool.more", "1", ["live=3"], []))), {}, { fetch: page.fetch, loadFetch: page.fetch }));
      await flush();
      assert.equal(page.names.length, 1);
      page.names[0].respond(status, "", goneRefresh);
      await flush();
      assert.deepEqual(seen(page), ["gone", want], `${status}, cause ${cause}`);
    }
  }
});
