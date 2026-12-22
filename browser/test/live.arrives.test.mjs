// A live shard that arrives and leaves with the answers of a plain shard (an
// application's dialog, shown while a URL flag is present): it joins the
// page's live registry under the answer's new owner, opens the connection
// when none is open, is added by a names update when one is, and leaves when
// the plain shard renders without it; the connection closes when nothing
// live is left. A page that shows no live shard opens no connection.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h, on } from "./fakeDom.mjs";
import { cards, flush, livePage, opened, shard, tick, withTimers } from "./liveFake.mjs";

// a.0 renders tool.dialog again, from the button outside it.
const table = { a: [[(s) => () => { s.refresh(); }, "h"]] };
const line = (frame) => `${JSON.stringify(frame)}\n`;
const log = () => shard("tool.log", "1.1", ["live=3"], [], h("p", {}, "log"));
const withLog = "<i>with</i>";
const without = "<i>without</i>";

/**
 * arriving binds a page of a plain, empty shard tool.dialog, a button that
 * renders it again and nodes; its answer is withLog, the live shard tool.log
 * inside, or without it.
 */
const arriving = (t, nodes = []) => {
  withTimers(t);
  let html = withLog;
  const page = livePage([h("button", { id: "again", ...on("click", "a.0", ["tool.dialog"]) }), ...nodes, ...shard("tool.dialog", "1", [], [])], {
    table,
    answer: (r) => [200, "text/html", r.url.endsWith("/tool.dialog") ? html : "<p>new</p>"],
  });
  page.doc.fragments.set(withLog, log);
  page.doc.fragments.set(without, () => [h("p", {}, "none")]);
  // answer clicks the button and returns once the page showed what html says.
  page.answer = async (content) => {
    html = content;
    page.doc.getElementById("again").dispatch("click");
    await flush();
  };
  return page;
};

/**
 * updated answers the names update of page, nth, and sends its names frame.
 */
const updated = async (page, nth, kept) => {
  page.names[nth].respond(204);
  page.live[0].send(line(["names", kept, [], 30000, page.names[nth].body.token]));
  await flush();
};

const livePaths = (page) => [...page.live, ...page.names].map((r) => new URL(r.url).pathname);

test("a page whose only shard is a plain one opens no live connection", async (t) => {
  const page = arriving(t);
  await flush();
  await tick(60_000);
  assert.deepEqual(livePaths(page), []);
  assert.equal(page.state(), null);
});

test("an answer that brings a live shard opens the connection once, listing it", async (t) => {
  const page = arriving(t);
  await flush();
  await page.answer(withLog);
  assert.equal(page.requests.length, 1, "the dialog's request");
  assert.equal(page.live.length, 1);
  assert.deepEqual(page.live[0].body, { shards: { "tool.log": 3 } });
  assert.equal(page.state(), "connecting");
  await opened(page.live[0], ["tool.log"]);
  assert.equal(page.state(), "open");
  await tick(25_000);
  assert.deepEqual(livePaths(page), ["/_templstack/live"], "once, and no update");
});

test("the next answer without the live shard closes the connection and leaves nothing pending", async (t) => {
  const page = arriving(t);
  await flush();
  await page.answer(withLog);
  await opened(page.live[0], ["tool.log"]);
  await page.answer(without);
  assert.equal(page.state(), null);
  assert.equal(page.live[0].aborted, true, "closed");
  assert.deepEqual(livePaths(page), ["/_templstack/live"], "no update of zero names");
  await tick(120_000);
  await tick(120_000);
  assert.deepEqual(livePaths(page), ["/_templstack/live"], "no reconnect");
  assert.equal(page.state(), null);
});

test("an answer that brings it again opens a connection again, once", async (t) => {
  const page = arriving(t);
  await flush();
  await page.answer(withLog);
  await opened(page.live[0], ["tool.log"]);
  await page.answer(without);
  await page.answer(withLog);
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, { shards: { "tool.log": 3 } });
  await opened(page.live[1], ["tool.log"]);
  await tick(25_000);
  assert.deepEqual(livePaths(page), ["/_templstack/live", "/_templstack/live"]);
  assert.equal(page.state(), "open");
});

test("with another live shard on the page the arrival and the leaving are names updates", async (t) => {
  const page = arriving(t, cards(7));
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await page.answer(withLog);
  assert.equal(page.live.length, 1, "not reopened");
  assert.equal(page.names.length, 1);
  assert.ok(page.names[0].url.endsWith("/_templstack/live/names"));
  assert.deepEqual(page.names[0].body.shards, { "tool.cards": 7, "tool.log": 3 });
  await updated(page, 0, ["tool.cards", "tool.log"]);
  await page.answer(without);
  assert.equal(page.names.length, 2);
  assert.deepEqual(page.names[1].body.shards, { "tool.cards": 7 });
  await updated(page, 1, ["tool.cards"]);
  assert.equal(page.live.length, 1, "the connection stays");
  assert.equal(page.live[0].aborted, false);
  assert.equal(page.state(), "open");
});

test("a frame of the arrived shard asks again; a frame after it left is ignored", async (t) => {
  const page = arriving(t, cards(7));
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await page.answer(withLog);
  await updated(page, 0, ["tool.cards", "tool.log"]);
  page.live[0].send(line(["refresh", "tool.log", 4]));
  await flush();
  assert.deepEqual(
    page.requests.map((r) => new URL(r.url).pathname),
    ["/_templstack/shard/tool.dialog", "/_templstack/shard/tool.log"],
  );
  assert.equal(page.requests[1].body.instance, "1.1");
  await page.answer(without);
  const before = page.requests.length;
  // the update that drops the name is under way: the connection still holds it.
  page.live[0].send(line(["refresh", "tool.log", 5]));
  await flush();
  assert.equal(page.requests.length, before, "no request");
  assert.equal(page.state(), "open", "no error");
});

// A live shard that renders nothing is still a bound instance: it holds the
// connection, so content that should exist only while shown belongs inside a
// plain shard.
test("a live shard with empty content holds the connection open", async (t) => {
  withTimers(t);
  const page = livePage(shard("tool.log", "1", ["live=3"], []));
  await flush();
  assert.equal(page.live.length, 1);
  assert.deepEqual(page.live[0].body, { shards: { "tool.log": 3 } });
  await opened(page.live[0], ["tool.log"]);
  await tick(25_000);
  assert.equal(page.live.length, 1);
  assert.equal(page.state(), "open");
});
