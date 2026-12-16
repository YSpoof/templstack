// Live shards with an audience (add-live-audience): the generation a page
// lists for a name, and the connection made again when an answer of the
// server says the session changed (X-Templstack-Live: reconnect).
import { test } from "node:test";
import assert from "node:assert/strict";
import { onServerAnswer, serverAnswered, staleFetch } from "../stale.js";
import { cards, flush, livePage, openFrame, opened, setVisibility, shard, tick, withTimers } from "./liveFake.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { swapPage } from "../navigatePage.js";
import { h, makeDocument } from "./fakeDom.mjs";

const changed = { status: 204, ok: true, headers: new Headers({ "X-Templstack-Live": "reconnect" }) };
const unchanged = { status: 200, ok: true, headers: new Headers() };

// Scenario "Instances that differ": 0, which the server answers with a
// refresh frame; instances that agree send theirs.
test("a name is listed with the generation its instances share, else 0", async (t) => {
  withTimers(t);
  const differ = livePage([cards(9), cards(7, "2"), shard("tool.log", "3", ["live=4"], [])]);
  await flush();
  assert.deepEqual(differ.live[0].body, { shards: { "tool.cards": 0, "tool.log": 4 } });
  const agree = livePage([cards(9), cards(9, "2")]);
  await flush();
  assert.deepEqual(agree.live[0].body, { shards: { "tool.cards": 9 } });
});

test("a refresh frame makes the instances agree again", async (t) => {
  withTimers(t);
  const page = livePage([cards(9), cards(7, "2")]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["refresh","tool.cards",123456789]\n');
  page.live[0].send('["reconnect"]\n');
  await flush();
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 123456789 } });
});

// Scenario "Sign-in by a form in place" (the browser's side): the open
// connection is closed and made again once, with the same names.
test("an answer saying the session changed makes the connection again, once", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live[0].aborted, true);
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, page.live[0].body);
  await opened(page.live[1], ["tool.cards"]);
  serverAnswered(page.view, unchanged);
  await tick(10_000);
  assert.equal(page.live.length, 2, "one connection made again");
  assert.equal(page.live[1].aborted, false);
});

test("an answer saying the session changed while the page connects makes it again", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live[0].aborted, true);
  assert.equal(page.live.length, 2);
});

test("names refused before are tried again after the session changed", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], []);
  assert.equal(page.state(), "refused");
  serverAnswered(page.view, unchanged);
  await flush();
  assert.equal(page.live.length, 1);
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live.length, 2);
});

test("a hidden page, or one waiting after a loss, makes no connection for the header", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await setVisibility(page, "hidden");
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live.length, 1);
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2);
  page.live[1].respond(502, "text/plain");
  await flush();
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live.length, 2, "the wait after a loss stands");
});

// The connection's own answer carries the header when its checks ended the
// session: its audience is already the new one, and acting on it would
// loop where the browser keeps the cookie.
test("the header on the live connection's own answer is not acted on", async (t) => {
  withTimers(t);
  let page = null;
  page = livePage([cards(7)], { wrap: (f) => (url, init) => staleFetch(f, "b1", page.view, async () => true)(url, init) });
  await flush();
  page.live[0].respond(200, "application/x-ndjson", { "X-Templstack-Live": "reconnect" });
  page.live[0].send(`${JSON.stringify(openFrame(["tool.cards"]))}\n`);
  await flush();
  assert.equal(page.live.length, 1);
  assert.equal(page.live[0].aborted, false);
  assert.equal(page.state(), "open");
});

test("staleFetch hands every answer to the window's listener, saying whether it is a success", async () => {
  const view = {};
  const told = [];
  onServerAnswer(view, (response, ok) => told.push([response, ok]));
  const runtime = { headers: { "X-Templstack-Request": "1" } };
  const failed = { status: 500, ok: false, headers: new Headers({ "X-Templstack-Live": "reconnect" }) };
  await staleFetch(async () => changed, "b1", view, async () => true)("/x", runtime);
  await staleFetch(async () => failed, "b1", view, async () => true)("/x", runtime);
  assert.deepEqual(told, [
    [changed, true],
    [failed, false],
  ]);
});

// A sign-out that failed after it ended the session still says so.
test("a failed answer saying the session changed makes the connection again, without hurrying", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  serverAnswered(page.view, { status: 500, ok: false, headers: new Headers({ "X-Templstack-Live": "reconnect" }) }, false);
  await flush();
  assert.equal(page.live.length, 2);
  page.live[1].fail(new TypeError("network"));
  await flush();
  serverAnswered(page.view, unchanged, false);
  await flush();
  assert.equal(page.live.length, 2, "a failure is no hint that the server answers");
});

// A page fetched by navigation in place hands its answer over: a sign-out
// link redirected to a page with the same live names.
test("a navigation in place hands the page's answer to the window's listener", async (t) => {
  const told = [];
  const { click } = await setupHistory(t, "/a", {
    answer: (r) => [200, "text/html", new URL(r.url).pathname, "", { "X-Templstack-Live": "reconnect" }],
    before: (window) => onServerAnswer(window, (response, ok) => told.push([response?.headers.get("X-Templstack-Live"), ok])),
  });
  click("to/b");
  for (let i = 0; i < 6; i++) await flush();
  assert.deepEqual(told, [["reconnect", true]]);
});

// A navigation in place that keeps the connection keeps its state on the
// html element: the next page's html does not carry it.
test("a navigation's swap keeps data-templstack-live and does not copy one", () => {
  const page = (attributes = {}) => makeDocument(h("html", attributes, h("head"), h("body", {}, "x")));
  const shown = page({ lang: "en", "data-templstack-live": "open" });
  swapPage(shown, page({ lang: "pt" }));
  assert.deepEqual([shown.documentElement.getAttribute("lang"), shown.documentElement.getAttribute("data-templstack-live")], ["pt", "open"]);
  const idle = page();
  swapPage(idle, page({ "data-templstack-live": "open" }));
  assert.equal(idle.documentElement.hasAttribute("data-templstack-live"), false, "not copied");
});
