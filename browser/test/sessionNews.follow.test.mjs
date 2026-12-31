// Which asks of a tab nobody touched navigate it, when a guard answers them
// with a redirect to the login page: what a tab asks because of another tab's
// session change never does; what it asked before that feature existed does
// as it did. One test for each row of that rule.
import { test } from "node:test";
import assert from "node:assert/strict";
import { serverAnswered } from "../stale.js";
import { offline } from "./fakeNet.mjs";
import { down, goes, name, none, part, start, stays } from "./followFake.mjs";
import { connId, flush, line, setVisibility, shard, tick } from "./liveFake.mjs";
import { answer, listen } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

// A server restart.
test("restart, the first attempt fails: every part asks, and is followed", async (t) => {
  const page = await start(t);
  await page.lose();
  await page.again();
  await page.fail();
  assert.deepEqual(page.came(), goes);
});

test("restart, the names are kept (G2): the frame of the new generation is followed", async (t) => {
  const page = await start(t);
  await page.lose();
  await page.again();
  assert.deepEqual(page.live.at(-1).body.shards, { [name]: 7 });
  await page.keep();
  assert.deepEqual(page.came(), none);
  await page.frame(99);
  assert.deepEqual(page.came(), goes);
});

test("a part that failed asks at the open after a loss, and is followed", async (t) => {
  const page = await start(t, { first: [down] });
  await page.frame(8);
  page.came();
  await page.lose();
  await page.again();
  await page.keep();
  assert.deepEqual(page.came(), goes);
});

// A sign-out in another tab, on the same process, without news.
test("the server's reconnect without news, the name refused (G1): nothing asks", async (t) => {
  const page = await start(t);
  await page.send("reconnect");
  await page.refuse();
  await tick(60_000);
  assert.deepEqual([page.state(), page.came()], ["refused", none]);
});

test("the server's reconnect without news, another generation (G2): followed", async (t) => {
  const page = await start(t);
  await page.send("reconnect");
  await page.keep();
  await page.frame(99);
  assert.deepEqual(page.came(), goes);
});

// News of another tab, the connection open.
test("news, the name refused (G1): every part asks, not followed", async (t) => {
  for (const refuse of [(page) => page.refuse(), (page) => page.keep([])]) {
    const page = await start(t);
    await page.news();
    await refuse(page);
    assert.deepEqual([page.state(), page.came()], ["refused", stays]);
  }
});

test("news cuts an open connection: its frame is not followed, a later one is", async (t) => {
  for (const gen of [7, 99]) {
    const page = await start(t);
    await page.news();
    await page.keep();
    await page.frame(gen);
    assert.deepEqual(page.came(), stays, `generation ${gen}`);
    await page.frame(100);
    assert.deepEqual(page.came(), goes, "the server's own frame");
  }
});

test("news cuts an open connection, the server is full: neither its asks nor those at the open are followed", async (t) => {
  const page = await start(t, { first: [down] });
  await page.news();
  page.live.at(-1).respond(503, "text/plain");
  await flush();
  assert.deepEqual(page.came(), stays);
  await page.again();
  await page.keep();
  assert.deepEqual(page.came(), stays, "the part that failed");
  await page.frame(99);
  assert.deepEqual(page.came(), stays, "the frame of the name listed as 0");
});

test("news cut the connection, which was then lost or hidden: the frame of a new generation is followed", async (t) => {
  const ends = {
    lost: async (page) => (await page.fail(), await page.again()),
    hidden: async (page) => (await setVisibility(page, "hidden"), await setVisibility(page, "visible")),
  };
  for (const [end, happen] of Object.entries(ends)) {
    for (const [gen, want] of [[7, stays], [99, goes]]) {
      const page = await start(t);
      await page.news();
      await happen(page);
      await page.keep();
      await page.frame(gen);
      assert.deepEqual(page.came(), want, `${end}, generation ${gen}`);
    }
  }
});

// News while the connection was lost already.
test("news during a loss: what the next attempt's failure asks is followed", async (t) => {
  for (const when of ["the wait", "the attempt"]) {
    const page = await start(t);
    await page.lose();
    if (when === "the attempt") await page.again();
    await page.news();
    if (when === "the wait") await page.again();
    await page.fail();
    assert.deepEqual(page.came(), goes, when);
  }
});

test("news during a loss: a moved generation is followed, one listed as 0 alone is not", async (t) => {
  for (const [gen, want] of [[7, stays], [99, goes]]) {
    const page = await start(t);
    await page.lose();
    await page.news();
    await page.again();
    assert.deepEqual(page.live.at(-1).body.shards, { [name]: 0 });
    await page.keep();
    await page.frame(gen);
    assert.deepEqual(page.came(), want, `generation ${gen}`);
  }
});

test("news during a loss: a failed part is followed, kept or not; one not kept that did not fail is not", async (t) => {
  const other = shard("tool.other", "2", ["live=1"], []);
  for (const [first, kept, want] of [[[down], true, goes], [[down], false, goes], [[[200, "text/html", "<p>new</p>"]], false, stays]]) {
    const page = await start(t, { nodes: [...part(), ...other], first });
    await page.frame(8);
    page.came();
    await page.lose();
    await page.news();
    await page.again();
    await page.keep(kept ? [name, "tool.other"] : ["tool.other"]);
    if (kept) await page.frame(8);
    assert.deepEqual(page.came(), want, `kept ${kept}, first ${first[0]?.[0]}`);
  }
});

test("news during a loss, the name refused: every part asks, not followed", async (t) => {
  const page = await start(t);
  await page.lose();
  await page.news();
  await page.again();
  await page.refuse();
  assert.deepEqual(page.came(), stays);
});

// News revives a refused connection: before it, the page asked no more.
test("news revives a refused connection: nothing it asks is followed", async (t) => {
  const nexts = {
    "refused again": (page) => page.refuse(),
    "the attempt fails": (page) => page.fail(),
    "a moved generation": async (page) => (await page.keep(), await page.frame(99)),
    // The answer to an ask shows that the server is there: it connects again.
    "a failed attempt, then a moved generation": async (page) => (await page.fail(), page.came(), await page.keep(), await page.frame(99)),
  };
  for (const [next, happen] of Object.entries(nexts)) {
    const page = await start(t);
    // Refused after a loss: its first failed attempt would have all ask.
    await page.lose();
    await page.again();
    await page.refuse();
    assert.deepEqual(page.came(), none);
    await page.news();
    await happen(page);
    assert.deepEqual(page.came(), stays, next);
  }
});

test("a page from the back-forward cache: a moved generation is followed, one listed as 0 alone is not", async (t) => {
  for (const [gen, want] of [[7, stays], [99, goes]]) {
    const page = await start(t);
    page.tab.pagehide();
    await flush();
    page.tab.pageshow();
    await flush();
    await page.keep();
    await page.frame(gen);
    assert.deepEqual(page.came(), want, `generation ${gen}`);
  }
});

// This tab's own session change: its asks are followed, but tell nobody.
test("this tab's own session change: the failed part is followed, and its answer is no news", async (t) => {
  const changed = [204, "", "", "", { "X-Templstack-Redirect": "/login", "X-Templstack-Live": "reconnect" }];
  const own = async (page) => {
    serverAnswered(page.view, answer());
    await flush();
  };
  const orders = {
    alone: own,
    "then news": async (page) => (await own(page), await page.news()),
    "after news": async (page) => (await page.news(), await own(page)),
  };
  for (const [order, happen] of Object.entries(orders)) {
    const page = await start(t, { nodes: [...part(), ...shard("tool.other", "2", ["live=1"], [])], first: [[403, "text/plain", "no"], changed] });
    await page.frame(8);
    page.came();
    await happen(page);
    const sent = listen(page.browser);
    await page.keep(["tool.other"]);
    assert.deepEqual([page.came(), sent.length], [goes, 0], order);
  }
});

test("this tab's own session change, told by an answer that was no news: the part without an answer is followed", async (t) => {
  const page = await start(t, { first: [null, null, null, null, null, null] });
  await page.frame(8);
  for (let i = 0; i < 6; i++) {
    page.requests.at(-1).fail(offline());
    await flush();
    await tick(2_000);
  }
  page.came();
  serverAnswered(page.view, answer(), true, true);
  await flush();
  await page.keep();
  assert.deepEqual([page.came(), page.requests.at(-1).init.byNews], [goes, true]);
});

// What never was news'.
test("back online: the failed part is followed", async (t) => {
  const page = await start(t, { first: [down] });
  await page.frame(8);
  page.came();
  page.view.dispatchEvent({ type: "online" });
  await flush();
  assert.deepEqual(page.came(), goes);
});

test("a poll is followed, also after news whose redirect was not", async (t) => {
  const page = await start(t, { nodes: part("every=5000") });
  await page.news();
  await page.keep();
  await page.frame(7);
  assert.deepEqual(page.came(), stays);
  await tick(10_000); // twice the interval, after an answer that landed nothing
  assert.deepEqual(page.came(), goes);
});

test("a frame is followed", async (t) => {
  const page = await start(t);
  await page.frame(8);
  assert.deepEqual(page.came(), goes);
});

test("mixed causes are followed: a frame, or the visitor's change, that joins an ask by news", async (t) => {
  const page = await start(t);
  await page.news();
  page.live.at(-1).respond(200);
  page.live.at(-1).send(line(["open", [name], [], 30_000, connId]) + line(["refresh", name, 7]) + line(["refresh", name, 8]));
  await flush();
  assert.deepEqual(page.came(), goes);
  const other = await start(t);
  await other.news();
  other.live.at(-1).respond(200);
  other.live.at(-1).send(line(["open", [name], [], 30_000, connId]) + line(["refresh", name, 7]));
  other.owner.signals.get("5").set(1n);
  await flush();
  await tick(0);
  assert.deepEqual(other.came()[1], ["/login"]);
});
