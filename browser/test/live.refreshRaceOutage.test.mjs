// A render made while the live connection was lost (live-frames): the
// server rendered S1 and the state became S2 meanwhile; no frame of either
// reached the page. An instance of that render that joins before the
// connection is made again is listed with S1's generation, which the
// server compares and frames; one that joins after it asks once, as its
// generation is not the one the connection knows current.
import { test } from "node:test";
import assert from "node:assert/strict";
import { cards, consoleOf, flush, livePage, opened, swap, tick, withTimers } from "./liveFake.mjs";

const lost = async (page) => {
  page.live.at(-1).failRead(new TypeError("network"));
  await flush();
};

test("a render of the outage that joins before the connection is made again is listed with its generation", async (t) => {
  withTimers(t);
  consoleOf(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await lost(page);
  swap(page, [cards(8)]); // rendered during the outage
  await flush();
  assert.equal(page.requests.length, 0, "no connection: nothing asked");
  await tick(1000);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 8 } }, "the server compares it");
  await opened(page.live[1], ["tool.cards"]);
  page.live[1].send('["refresh","tool.cards",9]\n'); // the state moved meanwhile
  await flush();
  assert.equal(page.requests.length, 1);
});

test("a render of the outage that joins after the connection was made again asks once", async (t) => {
  withTimers(t);
  consoleOf(t);
  const page = livePage([cards(7)], { answer: () => undefined });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await lost(page);
  await tick(1000);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 7 } });
  await opened(page.live[1], ["tool.cards"]);
  page.live[1].send('["refresh","tool.cards",9]\n'); // moved during the outage
  await flush();
  assert.equal(page.requests.length, 1, "the old instance's request");
  swap(page, [cards(8)]); // rendered during the outage, shown now
  await flush();
  assert.equal(page.requests.length, 2, "the new instance asks");
  page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(page.requests.length, 2, "once");
});
