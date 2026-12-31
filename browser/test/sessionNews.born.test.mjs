// What another tab's session change leads to later, in a tab nobody touched: a
// connection made again for a stale attach or for an answer to what news asked,
// and a failure of such an ask. None of it navigates the tab either.
import { test } from "node:test";
import assert from "node:assert/strict";
import { joinLiveEvent, liveStreams } from "../live.js";
import { serverAnswered } from "../stale.js";
import { comment, h, on } from "./fakeDom.mjs";
import { offline } from "./fakeNet.mjs";
import { down, goes, name, none, part, start, stays, toLogin } from "./followFake.mjs";
import { connId, flush, line, nextWait, shard, tick } from "./liveFake.mjs";
import { page0, table, text } from "./resourceFake.mjs";
import { answer, listen } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

// A stale attach of a connection before (liveStreams.js) remakes the one that
// news is making.
test("a connection made again for a stale attach is still news'", async (t) => {
  for (const [news, want] of [[true, stays], [false, goes]]) {
    const page = await start(t);
    if (news) await page.news();
    liveStreams(page.doc).remake();
    await flush();
    await page.keep();
    await page.frame(99);
    assert.deepEqual(page.came(), want, `news ${news}`);
  }
});

test("a stale attach without news has every failed part ask, followed", async (t) => {
  const page = await start(t, { first: [[403, "text/plain", "no"]] });
  await page.frame(8);
  page.came();
  liveStreams(page.doc).remake();
  await flush();
  await page.keep();
  assert.deepEqual(page.came(), goes);
});

// A guard that starts an anonymous session at its first redirect.
const changed = [204, "", "", "", { "X-Templstack-Redirect": "/login", "X-Templstack-Live": "reconnect" }];

test("the answer to what news asked tells of a change: the connection made again for it is news'", async (t) => {
  const page = await start(t, { first: [changed] });
  await page.news();
  await page.keep();
  const made = page.live.length;
  await page.frame(7);
  assert.deepEqual([page.came(), page.live.length], [stays, made + 1]);
  await page.keep();
  await page.frame(99);
  assert.deepEqual(page.came(), stays);
});

test("such an answer while the connection is refused: what it revives is not followed", async (t) => {
  const nexts = {
    "a moved generation": async (page) => (await page.keep(), await page.frame(99)),
    "the attempt fails": (page) => page.fail(),
  };
  for (const [next, happen] of Object.entries(nexts)) {
    const page = await start(t, { first: [changed] });
    await page.lose();
    await page.again();
    await page.news();
    const made = page.live.length;
    await page.refuse();
    assert.deepEqual([page.came(), page.live.length], [stays, made + 1], "every part asked, and the answer had it connect again");
    await happen(page);
    assert.deepEqual(page.came(), stays, next);
  }
});

test("after the first frame, or a ping, the server's own frames are followed again", async (t) => {
  for (const ping of [false, true]) {
    const page = await start(t, { first: [changed] });
    await page.news();
    await page.keep();
    await page.frame(7);
    await page.keep();
    if (ping) await page.send("ping");
    else await page.frame(98);
    page.came();
    await page.frame(99);
    assert.deepEqual(page.came(), goes, `ping ${ping}`);
  }
});

// An Effect's call, whose answer is told to the other tabs, but was not led.
test("an answer that is news itself, to what another tab's news led to, makes the connection again as news'", async (t) => {
  const page = await start(t);
  const sent = listen(page.browser);
  serverAnswered(page.view, answer(), true, false, true);
  await flush();
  await page.keep();
  await page.frame(99);
  assert.deepEqual([page.came(), sent.length], [stays, 1]);
});

test("an answer to what the visitor's own change asked is followed as before, however often it tells of a change", async (t) => {
  const page = await start(t, { first: [[200, "text/html", "<p>new</p>", "", { "X-Templstack-Live": "reconnect" }]] });
  page.owner.signals.get("5").set(1n);
  await flush();
  await tick(0);
  page.came();
  await page.keep();
  await page.frame(99);
  assert.deepEqual(page.came(), goes);
});

test("a connection made for news and then again for the tab's own reasons is the tab's", async (t) => {
  const reasons = {
    "its own session change": async (page) => {
      serverAnswered(page.view, answer());
      await flush();
    },
    "a server restart": async (page) => (await page.lose(), await page.again()),
  };
  for (const [reason, happen] of Object.entries(reasons)) {
    const page = await start(t);
    serverAnswered(page.view, answer(), true, true, true);
    await flush();
    await page.keep(); // no frame: its generation did not move
    await happen(page);
    await page.keep();
    await page.frame(99);
    assert.deepEqual(page.came(), goes, reason);
  }
});

// Without the news the part had not failed: nothing would ask it again.
const online = async (page) => {
  page.view.dispatchEvent({ type: "online" });
  await flush();
};
const reopen = async (page) => (await page.lose(), await page.again(), await page.keep());

test("a part that failed as news asked it is not followed when it asks again for the failure", async (t) => {
  const failures = {
    "as the news' connection opened": async (page) => (await page.news(), await page.keep(), await page.frame(7)),
    "while the server was full": async (page) => {
      await page.lose();
      await page.news();
      await page.again();
      page.live.at(-1).respond(503, "text/plain");
      await flush();
      await page.again();
    },
  };
  for (const [failure, fail] of Object.entries(failures)) {
    for (const [again, ask] of Object.entries({ online, reopen })) {
      const page = await start(t, { first: [down] });
      await fail(page);
      if (failure.startsWith("while")) {
        assert.deepEqual(page.came(), stays, failure);
        await page.keep();
        assert.deepEqual(page.came(), stays, `${failure}, at the open`);
        await page.frame(7);
        page.came();
      } else assert.deepEqual(page.came(), stays, failure);
      await ask(page);
      assert.deepEqual(page.came(), stays, `${failure}, ${again}`);
      // The server's own frame is no ask for the failure.
      await page.frame(99);
      assert.deepEqual(page.came(), goes, `${failure}, ${again}, then a frame`);
    }
  }
});

test("a part that failed as the page asked it, before or after news did, is followed when it asks again", async (t) => {
  const orders = {
    "a frame, then news": [[down, down], async (page) => (await page.frame(8), await page.news(), await page.keep(), await page.frame(8))],
    "news, then a frame": [[down, down], async (page) => (await page.news(), await page.keep(), await page.frame(7), await page.frame(8))],
    "news, a success, then a frame": [[down, [200, "text/html", "<p>new</p>"], down], async (page) => (await page.news(), await page.keep(), await page.frame(7), await page.frame(8), await page.frame(9))],
  };
  for (const [order, [first, fail]] of Object.entries(orders)) {
    const page = await start(t, { first });
    await fail(page);
    page.came();
    await online(page);
    assert.deepEqual(page.came(), goes, order);
  }
});

test("a live resource that failed as news asked it is not followed when it asks again for the failure", async (t) => {
  const rows = "queue.rows";
  const nodes = [text("c.0", [[rows, "live"], page0("1")], "one"), comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] })}`)];
  for (const [news, want] of [[true, stays], [false, goes]]) {
    const page = await start(t, { nodes, table, first: [down] });
    if (news) await page.news();
    const frames = news ? line(["open", [], [], 30_000, connId, [rows]]) : "";
    if (news) page.live.at(-1).respond(200);
    page.live.at(-1).send(frames + line(["resource", rows, 6]));
    await flush();
    page.came();
    await online(page);
    assert.deepEqual(page.came(), want, `news ${news}`);
  }
});

// A page of a live shard and a restarting stream, attached: the shard's and
// the stream's answers after the attach's are then.
const streaming = async (t, then) => {
  const button = h("button", on("click", "c.0", [["feed", "latest", "restart"]]));
  const table = { c: [[(s) => async () => { await s.each(() => {}); }, ["p"]]] };
  const attached = [200, "text/plain", "", "", { "X-Templstack-Attach": "attached" }];
  const page = await start(t, { nodes: [button, ...part()], table, first: [attached, ...then] });
  button.dispatch("click");
  await flush();
  assert.deepEqual(page.came(), stays, "the attach");
  return page;
};
const staleAttach = [409, "text/plain", "", "", { "X-Templstack-Attach": "stale" }];

// Another replica of the server holds the connection: it answers the attach
// stale, and the next connection finds other generations.
test("a stale attach of the stream news cut makes the connection again as news'", async (t) => {
  const cuts = {
    news: [async (page) => (await page.news(), await page.keep(), await page.frame(7)), [toLogin, staleAttach, null], stays],
    "the server's reconnect": [async (page) => (await page.send("reconnect"), await page.keep()), [staleAttach, null], goes],
  };
  for (const [cut, [happen, then, want]] of Object.entries(cuts)) {
    const page = await streaming(t, then);
    await happen(page);
    page.came();
    const made = page.live.length;
    await tick(1000);
    assert.deepEqual([page.came(), page.live.length], [stays, made + 1], `${cut}: the stale attach`);
    await page.keep();
    assert.deepEqual(page.came(), stays, `${cut}: the attach again`);
    await page.frame(99);
    assert.deepEqual(page.came(), want, cut);
    page.owner.dispose();
  }
});

// The content news brings shows another live shard: the names change, and a
// replica that does not hold the connection refuses their update.
const nested = [200, "text/html", "<nested>"];
const listing = async (t, happen, then = []) => {
  const page = await streaming(t, [nested, ...then]);
  page.doc.fragments.set("<nested>", () => [h("p", {}, "new"), ...shard("tool.other", "2", ["live=1"], [])]);
  await happen(page);
  page.came();
  assert.equal(page.names.length, 1, "the update of the names");
  return page;
};
const refused = async (page) => {
  page.names[0].respond(409, "text/plain");
  await flush();
};
// The replica that held the connection is gone, which the page's reader has
// not heard yet: without the news the page loses the connection as well.
const gone = {
  "no answer": async (page) => (page.names[0].fail(offline()), await flush()),
  "a proxy's 502": async (page) => (page.names[0].respond(502, "text/plain"), await flush()),
};
const byNews = async (page) => (await page.news(), await page.keep(), await page.frame(7));

test("a connection made again for a refused update of the names is news' when the update was", async (t) => {
  const causes = {
    news: [byNews, refused, stays],
    "a frame": [(page) => page.frame(8), refused, goes],
    ...Object.fromEntries(Object.entries(gone).map(([how, fail]) => [`news, ${how}`, [byNews, fail, goes]])),
    "news, and the page's own change meanwhile": [byNews, async (page) => {
      joinLiveEvent({ owner: page.owner, loadFetch: page.fetch }, page.doc.documentElement, "app:bell");
      await flush();
      await refused(page);
    }, goes],
  };
  for (const [cause, [happen, refuse, want]] of Object.entries(causes)) {
    const page = await listing(t, happen);
    const made = page.live.length;
    await refuse(page);
    assert.equal(page.live.length, made + 1, cause);
    await page.keep([name, "tool.other"]);
    assert.deepEqual(page.came(), none, `${cause}: the open`);
    await page.frame(99);
    assert.deepEqual(page.came(), want, cause);
    page.owner.dispose();
  }
});

test("a stream cut by a refused update of the names is followed unless the update was news'", async (t) => {
  const attached = [200, "text/plain", "", "", { "X-Templstack-Attach": "attached" }];
  const attachedByNews = async (page) => (await byNews(page), await tick(1000));
  const causes = {
    news: [attachedByNews, [attached], refused, stays],
    "a frame": [(page) => page.frame(8), [], refused, goes],
    ...Object.fromEntries(Object.entries(gone).map(([how, fail]) => [`news, ${how}`, [attachedByNews, [attached], fail, goes]])),
  };
  for (const [cause, [happen, then, refuse, want]] of Object.entries(causes)) {
    const page = await listing(t, happen, then);
    await refuse(page);
    await page.keep([name, "tool.other"]);
    page.came();
    await tick(5000);
    assert.deepEqual(page.came(), want, cause);
    page.owner.dispose();
  }
});

// A wrapper of the framework's handler sends the live request to the login.
test("an HTTP redirect of the news' connection navigates nothing, and is tried again as after a loss", async (t) => {
  const page = await start(t);
  await page.news();
  const waits = [];
  for (let i = 0; i < 4; i++) {
    page.live.at(-1).redirect();
    await flush();
    assert.equal(page.state(), "lost");
    waits.push(await nextWait(page));
  }
  assert.deepEqual([waits, page.came()], [[1000, 2000, 4000, 8000], none]);
  await page.keep();
  await page.frame(99);
  assert.deepEqual(page.came(), stays);
});
