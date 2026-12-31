// The page of the tests of what navigates a tab nobody touched
// (sessionNews.follow.test.mjs, sessionNews.born.test.mjs): a live shard in a
// tab of a browser, whose guard answers with a redirect to the login page.
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { h } from "./fakeDom.mjs";
import { offline } from "./fakeNet.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { connId, flush, line, opened, shard, tick, withClock } from "./liveFake.mjs";
import { deliver, news, open } from "./sessionNewsFake.mjs";
import { captureErrors } from "./testStart.mjs";

export const name = "tool.stats";
export const toLogin = [204, "", "", "", { "X-Templstack-Redirect": "/login" }];
export const part = (...words) => shard(name, "1", [...words, "live=7"], [[5, "i", "0"]], h("p", {}, "stats"));

const prepared = new WeakSet(); // tests

// start opens a tab whose live shard is open; its answers are first, one by
// one (null: none yet), then the guard's redirect. came() is how often it
// asked and where it was taken since the last call. browser is the tab's, tag
// its page's visitor (sessionNewsFake.mjs open).
export const start = async (t, { nodes = part(), first = [], table, tag = null, browser = fakeBrowser() } = {}) => {
  if (!prepared.has(t)) {
    prepared.add(t);
    withClock(t);
    captureErrors(t);
  }
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const page = await open(browser, { nodes, tag, table, answer: () => (first.length > 0 ? (first.shift() ?? undefined) : toLogin) });
  const { shards, resources } = page.live[0].body;
  page.live[0].respond(200);
  page.live[0].send(line(["open", Object.keys(shards), [], 30_000, connId, ...(resources ? [Object.keys(resources)] : [])]));
  await flush();
  let seen = 0;
  const came = () => {
    const now = [page.requests.length - seen, went.splice(0)];
    seen = page.requests.length;
    return now;
  };
  const send = async (...frame) => {
    page.live.at(-1).send(line(frame));
    await flush();
  };
  return Object.assign(page, {
    browser,
    came,
    send,
    frame: (gen) => send("refresh", name, gen),
    news: () => deliver(browser, news()),
    keep: (kept = [name]) => opened(page.live.at(-1), kept),
    lose: async () => {
      page.live.at(-1).failRead(new TypeError("network"));
      await flush();
    },
    refuse: async () => {
      page.live.at(-1).respond(403, "text/plain");
      await flush();
    },
    fail: async () => {
      page.live.at(-1).fail(offline());
      await flush();
    },
    // again ticks until the next attempt.
    again: async () => {
      const before = page.live.length;
      for (let i = 0; i < 200 && page.live.length === before; i++) await tick(500);
      assert.equal(page.live.length, before + 1, "the next attempt");
    },
  });
};
export const none = [0, []];
export const stays = [1, []];
export const goes = [1, ["/login"]];
export const down = [503, "text/plain", "down"];
