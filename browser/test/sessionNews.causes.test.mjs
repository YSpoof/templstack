// What counts as caused by the news of a session change: an application that
// starts a session on every request puts the header on every answer, and the
// tabs must go quiet all the same. Each test counts the news on the channel.
import { test } from "node:test";
import assert from "node:assert/strict";
import { joinLive } from "../live.js";
import { createOwner } from "../reactive.js";
import { bindingBy, news, serverAnswered } from "../stale.js";
import { comment, h } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { flush, shard, withClock } from "./liveFake.mjs";
import { button, page0, table, text } from "./resourceFake.mjs";
import { answer, listen, open, serve } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

const started = { "X-Templstack-Live": "reconnect" };
const nameOf = (r) => new URL(r.url).pathname.split("/").at(-1);
const inner = (gen) => shard("tool.inner", "1.1", [`live=${gen}`], [], h("p", {}, "inner"));

// twoTabs opens two tabs of nodes(), whose shard name is answered with the
// fragment content[name], and "<p>new</p>" without one; gens are the
// server's generations.
const twoTabs = async (nodes, content, gens, options = {}) => {
  const browser = fakeBrowser();
  const answers = (r) => (String(r.url).includes("/resource/") ? [200, "application/json", '[["t","one"]]', "", started] : [200, "text/html", nameOf(r) in content ? `<${nameOf(r)}>` : "<p>new</p>", "", started]);
  const pages = [];
  for (let i = 0; i < 2; i++) {
    const page = await open(browser, { nodes: nodes(), table, answer: answers, ...options });
    for (const [name, build] of Object.entries(content)) page.doc.fragments.set(`<${name}>`, build);
    pages.push(Object.assign(page, { gens }));
  }
  await serve(pages, 1_000, started);
  return { pages, sent: listen(browser) };
};

// The new content brings a live shard a moment after the one it replaced
// left: the page changes the names of its connection, twice per round.
test("an update of the live names that news caused sends none", async (t) => {
  withClock(t);
  const outer = () => shard("tool.mid", "1.2", ["defer"], [], h("p", {}, "wait"));
  // The body comes later than its header: the connection is open by then.
  const wrap = (through) => (fetch) => {
    const send = through(fetch);
    return async (url, init) => {
      const response = await send(url, init);
      if (!String(url).endsWith("tool.mid")) return response;
      return { ...response, text: async () => {
        const { promise, resolve } = Promise.withResolvers();
        setTimeout(resolve, 600);
        await promise;
        return response.text();
      } };
    };
  };
  const { pages, sent } = await twoTabs(() => [shard("tool.outer", "1", ["live=4"], [], ...outer())], { "tool.outer": outer, "tool.mid": () => inner(7) }, { "tool.outer": 4, "tool.inner": 7 }, { through: wrap });
  await serve(pages, 3_000, started);
  sent.length = 0;
  const updates = pages[1].names.length;
  serverAnswered(pages[0].view, answer());
  await serve(pages, 180_000, started);
  assert.ok(pages[1].names.length > updates, "the names were updated");
  assert.equal(sent.length, 1, "the sign-in's");
});

// The shard answers come from a replica with other generations than the one
// that holds the connection.
test("a live shard in a re-asked shard's answer asks for its generation without news", async (t) => {
  withClock(t);
  const { pages, sent } = await twoTabs(() => [shard("tool.outer", "1", ["live=4"], [], ...inner(7))], { "tool.outer": () => inner(99) }, { "tool.outer": 4, "tool.inner": 7 });
  serverAnswered(pages[0].view, answer());
  await serve(pages, 180_000, started);
  assert.ok(pages[1].asked().includes("tool.inner"));
  assert.equal(sent.length, 1, "the sign-in's");
  // The server's own frame later is no news': its answer is.
  pages[1].live.at(-1).send('["refresh","tool.inner",8]\n');
  await flush();
  assert.equal(sent.length, 2);
});

test("a live resource a re-asked shard's answer fills asks for its generation without news", async (t) => {
  withClock(t);
  const data = (gen) => comment(`ts= ${JSON.stringify({ r: [["queue.rows", ["1"], "t", "one"]], l: [["queue.rows", gen]] })}`);
  const nodes = () => [shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer")), text("c.0", [["queue.rows", "live"], page0("1")], "one"), data(5)];
  const { pages, sent } = await twoTabs(nodes, { "tool.outer": () => [h("p", {}, "outer"), data(99)] }, { "tool.outer": 4, "queue.rows": 5 });
  serverAnswered(pages[0].view, answer());
  await serve(pages, 180_000, started);
  assert.ok(pages[1].asked().includes("queue.rows"));
  assert.equal(sent.length, 1, "the sign-in's");
});

test("a live resource that failed and that a re-asked shard's answer fills asks again without news", async (t) => {
  withClock(t);
  const data = comment(`ts= ${JSON.stringify({ r: [["queue.rows", ["2"], "t", "two"]], l: [["queue.rows", 5]] })}`);
  const nodes = () => [shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer")), text("c.0", [["queue.rows", "live"], page0("1")], "one"), comment(`ts= ${JSON.stringify({ r: [["queue.rows", ["1"], "t", "one"]], l: [["queue.rows", 5]] })}`)];
  const refused = (r) => (String(r.url).includes("/resource/") ? [403, "text/plain", "no", "", started] : [200, "text/html", "<tool.outer>", "", started]);
  const { pages, sent } = await twoTabs(nodes, { "tool.outer": () => [h("p", {}, "outer"), data] }, { "tool.outer": 4, "queue.rows": 5 }, { answer: refused });
  serverAnswered(pages[0].view, answer());
  await serve(pages, 180_000, started);
  assert.ok(pages[1].asked().includes("queue.rows"));
  assert.equal(sent.length, 1, "the sign-in's");
});

test("an update of the live names that the page's own change shares with news is news", async (t) => {
  withClock(t);
  const { pages } = await twoTabs(() => [shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer"))], {}, { "tool.outer": 4 });
  const { doc, owner, fetch, live, names } = pages[0];
  const ctx = { owner: createOwner(owner.signals), loadFetch: fetch, dev: false, shards: new Map() };
  const join = (name) => joinLive(ctx, doc.documentElement, name, 1, () => {});
  const byNews = async (...changes) => {
    for (const change of changes) change();
    await flush();
    const update = names.at(-1);
    update.respond(204, "");
    live.at(-1).send(`${JSON.stringify(["names", Object.keys(update.body.shards), [], 30_000, update.body.token])}\n`);
    await flush();
    assert.equal(update.init.unled === true, update.init.byNews === true);
    return update.init.byNews === true;
  };
  assert.equal(await byNews(() => join("tool.own")), false);
  assert.equal(await byNews(() => bindingBy(doc, news, () => join("tool.told"))), true);
  assert.equal(await byNews(() => join("tool.own2"), () => bindingBy(doc, news, () => join("tool.told2"))), false);
  ctx.owner.dispose();
});

test("a frame that comes later for a live shard news brought is the server's own: its answer is news", async (t) => {
  withClock(t);
  const { pages, sent } = await twoTabs(() => [shard("tool.outer", "1", ["live=4"], [], ...inner(7))], { "tool.outer": () => inner(7) }, { "tool.outer": 4, "tool.inner": 7 });
  serverAnswered(pages[0].view, answer());
  await serve(pages, 60_000, started);
  assert.equal(sent.length, 1);
  pages[1].live.at(-1).send('["refresh","tool.inner",8]\n');
  await flush();
  assert.equal(sent.length, 2);
});

// Each render of the shard reads a set the answer does not carry: with new
// arguments, or one that fails, which leaves the cache and is read anew.
test("a resource the content of a re-asked shard reads anew is asked without news", async (t) => {
  withClock(t);
  let renders = 0;
  for (const [args, item] of [[() => String(++renders), '["t","one"]'], [() => "same", "[500]"]]) {
    const outer = () => [h("p", {}, "outer"), text("c.20", ["stats.at", args()], "")];
    const answers = (r) => (String(r.url).includes("/resource/") ? [200, "application/json", `[${item}]`, "", started] : [200, "text/html", "<tool.outer>", "", started]);
    const { pages, sent } = await twoTabs(() => [shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer"))], { "tool.outer": outer }, { "tool.outer": 4 }, { answer: answers });
    serverAnswered(pages[0].view, answer());
    await serve(pages, 180_000, started);
    assert.ok(pages[1].asked().includes("stats.at"));
    assert.equal(sent.length, 1, "the sign-in's");
  }
});

// The value of a live resource, another at each ask, is what another
// resource is asked for with.
test("a resource read with what a re-asked one brought is asked without news", async (t) => {
  withClock(t);
  let asks = 0;
  const chained = { c: [...table.c, [(q, at) => at.get(q.get(1n)), ["q", "q"]]] };
  const answers = (r) => [200, "application/json", `[["t","${++asks}"]]`, "", started];
  const data = () => comment(`ts= ${JSON.stringify({ r: [["queue.rows", ["1"], "t", "one"], ["stats.at", ["one"], "t", "x"]], l: [["queue.rows", 5]] })}`);
  const { pages, sent } = await twoTabs(() => [text(`c.${table.c.length}`, [["queue.rows", "live"], "stats.at"], "x"), data()], {}, { "queue.rows": 5 }, { answer: answers, table: chained });
  serverAnswered(pages[0].view, answer());
  await serve(pages, 180_000, started);
  assert.ok(pages[1].asked().includes("stats.at"));
  assert.equal(sent.length, 1, "the sign-in's");
});

// Each attach's answer ends the connection it rides, so the stream attaches
// again for good; the first attach of each tab is the visitor's.
test("a restarting stream that its own attach cuts off sends no news for attaching again", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const streaming = { c: [...table.c, [(s) => async () => { await s.each(() => {}); }, "p"]] };
  const answers = (r) => (String(r.url).includes("/shard/") ? [200, "text/html", "<p>new</p>", "", started] : [200, "text/plain", "", "", { ...started, "X-Templstack-Attach": "attached" }]);
  const nodes = () => [shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer")), button(`c.${table.c.length}`, [["feed", "latest", "restart"]])];
  const pages = [];
  for (let i = 0; i < 2; i++) pages.push(await open(browser, { nodes: nodes(), table: streaming, answer: answers }));
  await serve(pages, 1_000, started);
  const sent = listen(browser);
  const attaches = (page) => page.requests.filter((r) => r.init.headers["X-Templstack-Attach"] !== undefined);
  for (const page of pages) page.doc.documentElement.querySelector("button").dispatch("click");
  await serve(pages, 60_000, started);
  const before = pages.map((page) => [attaches(page).length, page.asked().filter((name) => name === "tool.outer").length]);
  assert.equal(sent.length, 2, "the visitor's");
  await serve(pages, 180_000, started);
  assert.equal(sent.length, 2);
  pages.forEach((page, i) => {
    assert.ok(attaches(page).length > before[i][0], "the stream attaches again");
    assert.equal(page.asked().filter((name) => name === "tool.outer").length, before[i][1], "the live parts rest");
  });
});
