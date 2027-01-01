// What a page with another visitor's content still sends: the requests marked
// as reads (stale.js reading), whose answers the server marks. Anything else
// counts as an act, also a kind of request that comes later without a mark.
import { test } from "node:test";
import assert from "node:assert/strict";
import { reading, staleFetch } from "../stale.js";
import { flush } from "./liveFake.mjs";
import { releaseEach } from "./testStart.mjs";
import { ann, changed, markup, page, sent } from "./visitorFake.mjs";

releaseEach();

const lock = async (p) => {
  await p.answer(await p.ask("shard"), markup(changed));
  assert.equal(await p.act("call"), 0, "locked");
};

const locked = async (t) => {
  const p = await page(t);
  await p.open();
  await lock(p);
  return p;
};

/** pathOf is where request goes; attached reports whether it attaches its stream to the live connection. */
const pathOf = (request) => new URL(request.url).pathname;
const attached = (request) => request.init.headers["X-Templstack-Attach"] !== undefined;

for (const kind of ["shard", "resource"]) {
  test(`a locked page asks for a ${kind}`, async (t) => {
    const p = await locked(t);
    assert.equal(await p.act(kind), 1);
  });
}

test("a locked page makes its live connection again", async (t) => {
  const p = await locked(t);
  await p.lose();
  assert.equal(sent(p.live.at(-1)), ann);
});

test("a locked page changes the names of its live connection", async (t) => {
  const p = await locked(t);
  assert.equal(sent(await p.rename()), ann);
});

test("a locked page attaches a restarting stream, and detaches it", async (t) => {
  const p = await locked(t);
  const before = p.requests.length;
  await p.follow();
  await p.answer(p.requests.at(-1), [200, "", "", "", { "X-Templstack-Attach": "attached" }]);
  await p.follow(); // in place of the one before
  const made = p.requests.slice(before);
  const streams = made.filter((request) => pathOf(request) === "/_templstack/stream/app.rows");
  assert.deepEqual(streams.map(attached), [true, true]);
  assert.equal(made.filter((request) => pathOf(request).endsWith("/detach")).length, 1);
});

test("a locked page reads a restarting stream directly where the connection is full", async (t) => {
  const p = await locked(t);
  await p.follow();
  const before = p.requests.length;
  await p.answer(p.requests.at(-1), [409, "", "", "", { "X-Templstack-Attach": "full" }]);
  assert.deepEqual(p.requests.slice(before).map((request) => [pathOf(request), attached(request)]), [["/_templstack/stream/app.rows", false]]);
});

test("a locked page aborts the uploads it began, and sends no other hook", async (t) => {
  const p = await page(t, { form: "direct" });
  await p.open();
  const begin = await p.ask("form");
  const begun = { token: "begun", partSize: 4, parts: 1, urls: ["https://store.test/1"], header: {}, collect: "", signs: true, failed: "no" };
  await p.answer(begin, [200, "application/json", JSON.stringify(begun)]);
  const part = p.requests.at(-1);
  assert.equal(part.init.method, "PUT");
  await lock(p);
  const before = p.requests.length;
  await p.answer(part, [200, "", "", "", { ETag: '"1"' }]);
  p.view.dispatchEvent({ type: "pagehide" });
  await flush();
  assert.deepEqual(p.requests.slice(before).map((request) => new URL(request.url).searchParams.get("_upload")), ["abort"]);
});

test("a locked page refuses a request of a kind nobody marked as a read", async (t) => {
  const p = await locked(t);
  const made = [];
  const send = staleFetch(async (url) => (made.push(url), new Response("x")), "b1", p.view, async () => false);
  const init = { method: "POST", headers: { "X-Templstack-Request": "1" } };
  const refused = await send("/_templstack/later/kind", init);
  assert.deepEqual([refused.status, refused.headers.get("X-Templstack-Session"), made], [412, "changed", []]);
  assert.equal((await reading(send)("/_templstack/later/kind", init)).status, 200);
});
