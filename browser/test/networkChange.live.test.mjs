// A live shard's request that failed without an answer (Chrome's
// net::ERR_NETWORK_CHANGED, see networkChange.shard.test.mjs): the retry
// heals it with the live connection untouched; once the retries are used
// up, the browser's online event asks again while the connection is open.
import { test } from "node:test";
import assert from "node:assert/strict";
import { cards, consoleOf, flush, livePage, opened, shard, tick, withTimers } from "./liveFake.mjs";

const offline = () => new TypeError("Failed to fetch");
const html = [200, "text/html", "<p>new</p>"];
/** waits are those before each retry, with Math.random at 0. */
const waits = [100, 200, 400, 800, 1600];

// refreshed opens the connection of a page with one live shard and sends a
// refresh frame of it, whose request waits for an answer.
const refreshed = async (t) => {
  withTimers(t);
  const console = consoleOf(t);
  const page = livePage([cards(7)], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["refresh","tool.cards",9]\n');
  await flush();
  assert.equal(page.requests.length, 1);
  const shown = () => page.doc.querySelectorAll("p").map((p) => p.textContent);
  return { page, console, shown };
};

test("a live refresh that fails without an answer is healed by its retry; the connection stays", async (t) => {
  const { page, console, shown } = await refreshed(t);
  page.requests[0].fail(offline());
  await flush();
  await tick(100);
  assert.equal(page.requests.length, 2);
  page.requests[1].respond(...html);
  await flush();
  assert.deepEqual([shown(), page.live.length, page.live[0].aborted, page.state(), console], [["new"], 1, false, "open", []]);
});

test("after its retries a failed live shard is asked again when the browser is online again", async (t) => {
  const { page, console, shown } = await refreshed(t);
  for (const wait of waits) {
    page.requests.at(-1).fail(offline());
    await flush();
    await tick(wait);
  }
  page.requests.at(-1).fail(offline());
  await flush();
  assert.equal(page.requests.length, 6);
  assert.deepEqual(console.map(([level]) => level), ["error"], "one console line");
  page.view.dispatch("online");
  await flush();
  assert.equal(page.requests.length, 7);
  page.requests[6].respond(...html);
  await flush();
  assert.deepEqual([shown(), page.live.length], [["new"], 1]);
  page.view.dispatch("online");
  await flush();
  assert.equal(page.requests.length, 7, "nothing failed: nothing to ask");
});

// A member refused with a final status gets the same answer when asked
// again: online asks only for the one that got no answer.
test("online asks again for a live shard that got no answer, not for one refused with a final status", async (t) => {
  withTimers(t);
  consoleOf(t);
  const page = livePage([cards(7), shard("tool.log", "2", ["live=4"], [])], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  page.live[0].send('["refresh","tool.cards",9]\n');
  page.live[0].send('["refresh","tool.log",5]\n');
  await flush();
  const of = (name) => page.requests.filter((r) => String(r.url).endsWith(`/shard/${name}`));
  of("tool.log")[0].respond(403, "text/plain", "signed out");
  for (const wait of [...waits, 0]) {
    of("tool.cards").at(-1).fail(offline());
    await flush();
    await tick(wait);
  }
  const before = page.requests.length;
  page.view.dispatch("online");
  await flush();
  assert.deepEqual(page.requests.slice(before).map((r) => new URL(r.url).pathname), ["/_templstack/shard/tool.cards"]);
});
