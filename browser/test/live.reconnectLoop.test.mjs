// A ["reconnect"] frame makes the connection again at once, as a deploy
// hands its connections over; one that ends a connection which brought no
// frame after its open one waits as after a loss (liveRetry.js backoff), so
// a faulty server, or a proxy replaying an answer, that sends it right after
// every open frame does not get a new connection per round trip. Any other
// frame in between (a ping included) makes the next one immediate again.
import { test } from "node:test";
import assert from "node:assert/strict";
import { cards, flush, livePage, nextWait, opened, withTimers } from "./liveFake.mjs";

test("reconnect frames right after each open do not make a connection per round trip", async (t) => {
  withTimers(t);
  const p = livePage(cards());
  t.after(() => p.owner.dispose());
  await flush();
  for (let i = 0; i < 10; i++) {
    if (p.live.length <= i) break; // the page waits: no timer runs in this test
    await opened(p.live[i], ["tool.cards"]);
    p.live[i].send('["reconnect"]\n');
    await flush();
  }
  assert.ok(p.live.length <= 3, `${p.live.length} connections without a wait`);
});

/** reconnectAfterOpen opens the page's last connection, sends frames, then ["reconnect"]. */
const reconnectAfterOpen = async (page, ...frames) => {
  await opened(page.live.at(-1), ["tool.cards"]);
  for (const line of [...frames, '["reconnect"]']) page.live.at(-1).send(`${line}\n`);
  await flush();
};

test("consecutive reconnect frames wait doubling to the bound, the first at once", async (t) => {
  withTimers(t);
  const page = livePage(cards());
  t.after(() => page.owner.dispose());
  await flush();
  await reconnectAfterOpen(page);
  assert.equal(page.live.length, 2, "the first at once");
  const waits = [];
  for (let i = 0; i < 7; i++) {
    await reconnectAfterOpen(page);
    assert.equal(page.state(), "reconnect");
    waits.push(await nextWait(page));
  }
  assert.deepEqual(waits, [1000, 2000, 4000, 8000, 16_000, 30_000, 30_000]);
});

test("a frame after the open one makes the next reconnect frame immediate again", async (t) => {
  withTimers(t);
  const page = livePage(cards());
  t.after(() => page.owner.dispose());
  await flush();
  await reconnectAfterOpen(page);
  await reconnectAfterOpen(page);
  assert.equal(page.live.length, 2, "the second in a row waits");
  await nextWait(page);
  for (const frame of ['["ping"]', '["refresh","tool.cards",8]']) {
    const before = page.live.length;
    await reconnectAfterOpen(page, frame);
    assert.equal(page.live.length, before + 1, frame);
  }
});
