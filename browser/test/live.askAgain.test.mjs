// Which failed live members ask again: a connection that dropped and came
// back, and the browser's online event, ask those that got no answer or a
// status that is not final (nothing about the visitor changed); a
// connection remade because the session changed asks every failed member
// on its first open, final statuses included (the visitor is someone else).
import { test } from "node:test";
import assert from "node:assert/strict";
import { serverAnswered } from "../stale.js";
import { cards, consoleOf, flush, livePage, nextWait, opened, shard, tick, withTimers } from "./liveFake.mjs";

const offline = () => new TypeError("Failed to fetch");
/** waits are those before each retry, with Math.random at 0, and none after the last. */
const waits = [100, 200, 400, 800, 1600, 0];
const changed = { status: 204, ok: true, headers: new Headers({ "X-Templstack-Live": "reconnect" }) };
const names = ["tool.cards", "tool.log"];

// failed opens a page with two live shards: tool.log refused with 403,
// tool.cards failed by the network after its retries. asked returns the
// paths of the shard requests sent since.
const failed = async (t) => {
  withTimers(t);
  consoleOf(t);
  const page = livePage([cards(7), shard("tool.log", "2", ["live=4"], [])], { answer: () => undefined });
  await flush();
  await opened(page.live[0], names);
  page.live[0].send('["refresh","tool.cards",9]\n');
  page.live[0].send('["refresh","tool.log",5]\n');
  await flush();
  const of = (name) => page.requests.filter((r) => String(r.url).endsWith(`/shard/${name}`));
  of("tool.log")[0].respond(403, "text/plain", "signed out");
  for (const wait of waits) {
    of("tool.cards").at(-1).fail(offline());
    await flush();
    await tick(wait);
  }
  const before = page.requests.length;
  const asked = () => page.requests.slice(before).map((r) => new URL(r.url).pathname).sort();
  return { page, asked };
};

test("a connection remade because the session changed asks every failed member again, a final status too", async (t) => {
  const { page, asked } = await failed(t);
  serverAnswered(page.view, changed);
  await flush();
  assert.equal(page.live.length, 2);
  await opened(page.live[1], names);
  assert.deepEqual(asked(), ["/_templstack/shard/tool.cards", "/_templstack/shard/tool.log"]);
});

test("a connection that dropped and came back asks again only the member that got no answer", async (t) => {
  const { page, asked } = await failed(t);
  page.live[0].close();
  await flush();
  await nextWait(page);
  await opened(page.live[1], names);
  assert.deepEqual(asked(), ["/_templstack/shard/tool.cards"]);
});

// The first open after a remake takes the flag: a later drop asks by the
// rule of a drop again.
test("after the remade connection opened, a drop and reopen does not ask a final status again", async (t) => {
  const { page, asked } = await failed(t);
  serverAnswered(page.view, changed);
  await flush();
  await opened(page.live[1], names);
  const [log, cardsAgain] = page.requests.slice(-2).sort((a, b) => String(b.url).localeCompare(String(a.url)));
  log.respond(403, "text/plain", "not yours");
  cardsAgain.respond(200, "text/html", "<p>new</p>");
  await flush();
  page.live[1].close();
  await flush();
  await nextWait(page);
  await opened(page.live[2], names);
  assert.deepEqual(asked(), ["/_templstack/shard/tool.cards", "/_templstack/shard/tool.log"]);
});

test("online asks again only the member that got no answer", async (t) => {
  const { page, asked } = await failed(t);
  page.view.dispatch("online");
  await flush();
  assert.deepEqual(asked(), ["/_templstack/shard/tool.cards"]);
});
