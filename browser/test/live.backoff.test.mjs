// The wait after a lost live connection (add-live-shards): it goes back to
// its first only after a connection stayed open 30 s, so a proxy that cuts
// each connection right after its open frame does not bring an attempt a
// second; a planned reconnect and a page shown again connect at once.
import { test } from "node:test";
import assert from "node:assert/strict";
import { cards, flush, livePage, nextWait, opened, setVisibility, tick, withTimers } from "./liveFake.mjs";

/**
 * cutAfterOpen opens the page's last connection and cuts it at once, as a
 * proxy would, after open more milliseconds.
 */
const cutAfterOpen = async (page, open = 0) => {
  await opened(page.live.at(-1), ["tool.cards"]);
  if (open > 0) await tick(open);
  page.live.at(-1).failRead(new TypeError("network"));
  await flush();
};

// Scenario "Cut after the open frame".
test("a connection cut after its open frame, ten times, waits doubling to 30 s", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  const waits = [];
  for (let i = 0; i < 10; i++) {
    await cutAfterOpen(page);
    assert.equal(page.state(), "lost");
    waits.push(await nextWait(page));
  }
  assert.deepEqual(waits, [1000, 2000, 4000, 8000, 16_000, 30_000, 30_000, 30_000, 30_000, 30_000]);
});

// Scenario "A lasting connection resets the wait".
test("a connection open 30 s brings the wait back to 1 s; one open less keeps doubling", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  for (const want of [1000, 2000, 4000]) {
    await cutAfterOpen(page);
    assert.equal(await nextWait(page), want);
  }
  await cutAfterOpen(page, 29_999);
  assert.equal(await nextWait(page), 8000);
  await cutAfterOpen(page, 30_000);
  assert.equal(await nextWait(page), 1000);
  await cutAfterOpen(page);
  assert.equal(await nextWait(page), 2000);
});

// A planned reconnect is no failure: at once, also after cuts.
test("a planned reconnect connects at once after cuts", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  for (let i = 0; i < 4; i++) {
    await cutAfterOpen(page);
    await nextWait(page);
  }
  await opened(page.live.at(-1), ["tool.cards"]);
  const before = page.live.length;
  page.live.at(-1).send('["reconnect"]\n');
  await flush();
  assert.equal(page.live.length, before + 1);
  assert.equal(page.state(), "connecting");
});

// A page shown again connects at once, also during a long wait.
test("a page hidden and shown during a wait connects at once", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  for (let i = 0; i < 4; i++) {
    await cutAfterOpen(page);
    await nextWait(page);
  }
  await cutAfterOpen(page); // the next wait would be 16 s
  const before = page.live.length;
  await setVisibility(page, "hidden");
  await setVisibility(page, "visible");
  assert.equal(page.live.length, before + 1);
});
