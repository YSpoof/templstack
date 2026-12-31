// Several causes of one request (stale.js, sessionNews.causes.test.mjs): what
// each has stands for all, whatever their order, so it is muted (byNews of its
// init) only when every one is. Any other makes its answer news.
import { test } from "node:test";
import assert from "node:assert/strict";
import { frameRequests } from "../liveFrames.js";
import { joinLive, renewLive } from "../live.js";
import { createOwner, effect } from "../reactive.js";
import { liveRefresh, resource, resourceCache } from "../resource.js";
import { led, news, retold, serverAnswered, unled } from "../stale.js";
import { comment, fakeFetch, h, makeDocument, testToken } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { offline } from "./fakeNet.mjs";
import { cards, connId, flush, line, livePage, shard, tick, withClock } from "./liveFake.mjs";
import { button, item, page0, respond, table, text } from "./resourceFake.mjs";
import { answer, listen, open, serve } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

const [own, told] = [led, news];
const orders = [
  [[told, told], true],
  [[told, own], false],
  [[own, told], false],
];
const flags = (requests) => requests.map((r) => r.init.byNews === true);

test("a member waiting for its turn asks for what all causes of its pushes have", () => {
  for (const [pushes, want] of [[[told, told], told], [[told, own], own], [[own, told], own], [[told, unled], unled], [[unled, own], own], [[told, retold], retold], [[unled, retold], own]]) {
    const { push } = frameRequests();
    const asked = [];
    const member = (name) => ({ name, start: null, pushed: (done, again, cause) => asked.push([name, cause, done]) });
    for (let i = 0; i < 4; i++) push(member("busy"), own);
    const waiting = member("waiting");
    for (const cause of pushes) push(waiting, cause);
    asked[0][2]();
    assert.deepEqual(asked.slice(4).map(([name, cause]) => [name, cause]), [["waiting", want]], String(pushes));
  }
});

// live opens a live page of nodes with its connection open; frame(byNews)
// sends a frame starting with frameOf, by news after connecting again for it.
const live = async (nodes, frameOf, options = {}) => {
  const page = livePage(nodes, { table, answer: () => undefined, ...options });
  await flush();
  const openLast = async () => {
    const { shards, resources } = page.live.at(-1).body;
    page.live.at(-1).respond(200);
    page.live.at(-1).send(line(["open", Object.keys(shards), [], 30_000, connId, ...(resources ? [Object.keys(resources)] : [])]));
    await flush();
  };
  await openLast();
  let gen = 100;
  const frame = async (byNews) => {
    if (byNews) {
      renewLive(page.doc);
      await flush();
      await openLast();
    }
    page.live.at(-1).send(line([...frameOf, gen++]));
    await flush();
  };
  return Object.assign(page, { frame });
};

test("the request that follows a shard's one under way is by news only when every frame meanwhile was", async (t) => {
  withClock(t);
  for (const [frames, want] of orders) {
    const page = await live([cards(7)], ["refresh", "tool.cards"]);
    await page.frame(own);
    for (const byNews of frames) await page.frame(byNews);
    page.requests[0].respond(200, "text/html", "<p>new</p>");
    await flush();
    assert.deepEqual(flags(page.requests), [false, want], String(frames));
  }
});

test("a frame of the server's own that finds the request by news not sent yet makes it the page's own", async (t) => {
  withClock(t);
  const page = await live([cards(7)], ["refresh", "tool.cards"]);
  renewLive(page.doc);
  await flush();
  page.live.at(-1).respond(200);
  page.live.at(-1).send(line(["open", ["tool.cards"], [], 30_000, connId]) + line(["refresh", "tool.cards", 8]) + line(["refresh", "tool.cards", 9]));
  await flush();
  assert.deepEqual(flags(page.requests), [false]);
});

test("a frame that replaces a shard's request waiting to be sent again keeps its cause", async (t) => {
  withClock(t);
  for (const [frames, want] of orders) {
    const page = await live([cards(7)], ["refresh", "tool.cards"]);
    await page.frame(frames[0]);
    page.requests[0].fail(offline());
    await flush();
    await page.frame(frames[1]);
    assert.deepEqual(flags(page.requests), [frames[0] === told, want], String(frames));
  }
});

const rows = "queue.rows";
const data = { r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] };
const reads = () => [text("c.0", [[rows, "live"], page0("1")], "one"), button("c.9", [["app.save", "overlap", [], [rows]]]), button("c.5", [[rows, "live"]]), comment(`ts= ${JSON.stringify(data)}`)];
const resources = (page) => page.requests.filter((r) => String(r.url).includes("/resource/"));
const press = (page, i) => page.doc.documentElement.querySelectorAll("button")[i].dispatch("click");

test("the request that follows a live resource's one under way is by news only when every frame meanwhile was", async (t) => {
  withClock(t);
  for (const [frames, want] of orders) {
    const page = await live(reads(), ["resource", rows]);
    await page.frame(own);
    for (const byNews of frames) await page.frame(byNews);
    respond(resources(page)[0], item("a"));
    await flush();
    assert.deepEqual(flags(resources(page)), [false, want], String(frames));
  }
});

test("the request a mutation held back is by news only when every frame held was", async (t) => {
  withClock(t);
  for (const [frames, want] of orders) {
    const page = await live(reads(), ["resource", rows]);
    press(page, 0);
    await flush();
    for (const byNews of frames) await page.frame(byNews);
    page.requests[0].respond(500, "text/plain", "down");
    await flush();
    assert.deepEqual(flags(resources(page)), [want], String(frames));
  }
});

test("sets of a live resource queued for one request ask by news only when every cause was", async (t) => {
  withClock(t);
  for (const [causes, want] of orders) {
    const net = fakeFetch(() => undefined);
    const owner = createOwner(new Map());
    const cache = resourceCache(owner, makeDocument(h("html", {})).documentElement, net.fetch);
    const view = resource([rows, "live"], { owner, dev: false, loadFetch: null, resources: cache });
    const read = effect(() => {
      try {
        view.get("1");
      } catch {
        // Not there yet: the read asks.
      }
    });
    await flush();
    respond(net.requests[0], item("one"));
    await flush();
    for (const byNews of causes) {
      if (byNews) liveRefresh(cache.names.get(rows), () => {}, new Set(), news);
      else view.refresh();
    }
    await flush();
    assert.deepEqual(flags(net.requests), [false, want], String(causes));
    read();
    owner.dispose();
  }
});

// Requirement: a cause ends with the request it asked for.
test("a mutation's ride after a request by news is the page's own: so are its content's requests", async (t) => {
  withClock(t);
  const page = await live([cards(7), button("c.9", [["app.save", "overlap", ["tool.cards"]]])], ["refresh", "tool.cards"]);
  page.doc.fragments.set("<late>", () => shard("tool.late", "1.1", ["defer"], [], h("p", {}, "wait")));
  await page.frame(told);
  page.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  press(page, 0);
  await flush();
  const [ride] = page.requests[1].body.shards;
  const entry = { name: ride.name, instance: ride.request.instance, html: "<late>", token: testToken, digest: "1".padEnd(22, "D") };
  page.requests[1].respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: [entry] }), "", { "X-Templstack-Refresh": "tool.cards" });
  await flush();
  assert.deepEqual(page.requests.map((r) => [new URL(r.url).pathname.split("/").at(-1), r.init.byNews === true]), [["tool.cards", true], ["app.save", false], ["tool.late", false]]);
});

test("a frame a mutation's answer settled leaves nothing to the next request by news", async (t) => {
  withClock(t);
  const page = await live(reads(), ["resource", rows]);
  press(page, 0);
  await flush();
  await page.frame(own);
  page.requests[0].respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: [item("fresh")], live: [[rows, 100]] }), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.deepEqual(resources(page), [], "the answer carried it");
  await page.frame(told);
  assert.deepEqual(flags(resources(page)), [true]);
});

test("a connection refused after an answer by news leaves nothing to the next one", async (t) => {
  withClock(t);
  const page = await live([cards(7)], ["refresh", "tool.cards"], { open: (doc) => fakeBrowser().open(doc).window });
  await page.frame(own);
  page.requests[0].respond(503, "text/plain", "down");
  await flush();
  serverAnswered(page.view, answer(), true, true);
  await flush();
  page.live.at(-1).respond(403, "text/plain");
  await flush();
  assert.equal(page.state(), "refused");
  const ctx = { owner: createOwner(page.owner.signals), loadFetch: page.fetch, dev: false, shards: new Map() };
  joinLive(ctx, page.doc.documentElement, "tool.other", 1, () => {}); // other names: it connects again
  await flush();
  page.live.at(-1).respond(200);
  page.live.at(-1).send(line(["open", ["tool.cards", "tool.other"], [], 30_000, connId]));
  await flush();
  assert.deepEqual(flags(page.requests), [false, false], "what failed asks again, as at any open");
  ctx.owner.dispose();
});

// The content of a re-asked shard reads a set of a debounced resource; the
// visitor's own click makes the page read it too, before the request left.
test("a set queued by news that the page reads of its own is asked for by both", async (t) => {
  withClock(t);
  const stats = ["stats.at", "debounce=200"];
  for (const own of [false, true]) {
    const page = await live([cards(7), text("c.0", [stats, page0("1")], "one"), button("c.13", [page0("1")]), comment(`ts= ${JSON.stringify({ r: [["stats.at", ["1"], "t", "one"]] })}`)], ["refresh", "tool.cards"]);
    page.doc.fragments.set("<two>", () => [text("c.3", [stats, "2"], "")]);
    await page.frame(told);
    page.requests[0].respond(200, "text/html", "<two>");
    await flush();
    assert.deepEqual(resources(page), [], "it waits for the debounce");
    if (own) press(page, 0);
    await flush();
    await tick(200);
    assert.deepEqual(resources(page).map((r) => [r.body, r.init.byNews === true]), [[[["2"]], !own]]);
  }
});

// Each tab has a request of its own under way or queued as the news comes.
test("two tabs whose own asks merge with those by news go quiet", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const started = { "X-Templstack-Live": "reconnect" };
  const parts = ["one", "two", "three", "four", "five", "six"].map((name) => `tool.${name}`);
  const nodes = () => parts.map((name, i) => shard(name, String(i + 1), ["live=4"], [], h("p", {}, "x")));
  const pages = [];
  for (let i = 0; i < 2; i++) pages.push(await open(browser, { nodes: nodes(), answer: () => undefined }));
  const answerAll = () => {
    for (const page of pages) for (const r of page.requests.filter((q) => !q.served)) Object.assign(r, { served: true }).respond(200, "text/html", "<p>new</p>", "", started);
  };
  await serve(pages, 1_000);
  const sent = listen(browser);
  for (const page of pages) for (const name of parts) page.live.at(-1).send(line(["refresh", name, 5]));
  await flush();
  serverAnswered(pages[0].view, answer());
  await flush();
  for (let i = 0; i < 40; i++) {
    answerAll();
    await serve(pages, 1_000);
  }
  const quiet = sent.length;
  assert.ok(quiet >= 1 + 2 * 4, "the tabs' own asks are news");
  for (let i = 0; i < 180; i++) {
    answerAll();
    await serve(pages, 1_000);
  }
  assert.equal(sent.length, quiet);
});
