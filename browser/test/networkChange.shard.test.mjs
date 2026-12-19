// A shard request that failed without an answer: Chrome fails every request
// still connecting with net::ERR_NETWORK_CHANGED when an interface of the
// machine gains or loses an address (also requests to 127.0.0.1). The
// runtime sends such a read again after a short wait, a bounded number of
// times, before it reports the failure. No Chrome suite can change an
// interface address, so these Node fakes are the proof.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { flush, shard, tick, withTimers } from "./liveFake.mjs";

const probe = {};
const table = { c: [[(s) => ((probe.shard = s), ""), "h"]] };

/** offline is how fetch rejects a request that got no answer. */
const offline = () => new TypeError("Failed to fetch");
const html = [200, "text/html", "<p>new</p>"];
/** waits are those before each retry, with Math.random at 0. */
const waits = [100, 200, 400, 800, 1600];

// page binds the shard "search" of signal 0 with words and content, and
// its state's object; requests wait for an answer unless answer gives one.
const page = (t, { words = [], answer, ignoreAbort = false, content = [h("p", {}, "old")] } = {}) => {
  withTimers(t);
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(answer, { ignoreAbort });
  const doc = makeDocument(shard("search", "1", words, [[0, "t", ""]], ...content), reactive("c.0", ["search"], ""));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  const shown = () => doc.querySelectorAll("p").map((p) => p.textContent);
  const state = () => [probe.shard.pending(), probe.shard.failed()];
  return { doc, owner, errors, events, requests, query: owner.signals.get("0"), shown, state };
};

test("a shard request that fails without an answer is sent again after 100 ms, with no failure shown", async (t) => {
  const s = page(t);
  s.query.set("go");
  await flush();
  s.requests[0].fail(offline());
  await flush();
  assert.deepEqual([s.requests.length, s.state()], [1, [true, ""]]);
  await tick(99);
  assert.equal(s.requests.length, 1);
  await tick(1);
  assert.equal(s.requests.length, 2);
  assert.deepEqual(s.requests[1].body, s.requests[0].body);
  assert.deepEqual(s.state(), [true, ""]);
  s.requests[1].respond(...html);
  await flush();
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["new"], [false, ""], [], []]);
});

test("a shard request that keeps failing without an answer fails as before once its retries are used up", async (t) => {
  const s = page(t);
  s.query.set("go");
  await flush();
  for (const wait of waits) {
    s.requests.at(-1).fail(offline());
    await flush();
    assert.deepEqual([s.state(), s.errors, s.events], [[true, ""], [], []]);
    const before = s.requests.length;
    await tick(wait - 1);
    assert.equal(s.requests.length, before, `before ${wait} ms`);
    await tick(1);
    assert.equal(s.requests.length, before + 1, `after ${wait} ms`);
  }
  s.requests.at(-1).fail(offline());
  await flush();
  assert.deepEqual([s.requests.length, s.state(), s.shown()], [6, [false, "network"], ["old"]]);
  assert.equal(s.errors.length, 1);
  assert.match(String(s.errors[0][0]), /shard search failed/);
  assert.deepEqual(s.events, [{ kind: "shard", name: "search", status: 0, reason: "network" }]);
  await tick(60_000);
  assert.equal(s.requests.length, 6, "nothing more is sent");
});

test("a request aborted by a release or by a newer request is not sent again", async (t) => {
  const s = page(t);
  s.query.set("g");
  await flush();
  s.query.set("go");
  await flush();
  assert.equal(s.requests[0].aborted, true);
  s.requests[1].respond(...html);
  await flush();
  s.query.set("gone");
  await flush();
  s.owner.dispose();
  await flush();
  assert.equal(s.requests[2].aborted, true);
  await tick(10_000);
  assert.deepEqual([s.requests.length, s.errors, s.events], [3, [], []]);
});

test("a release while a retry waits sends nothing more", async (t) => {
  const s = page(t);
  s.query.set("go");
  await flush();
  s.requests[0].fail(offline());
  await flush();
  s.owner.dispose();
  await tick(10_000);
  assert.deepEqual([s.requests.length, s.errors, s.events], [1, [], []]);
});

test("a newer request while a retry waits drops the retry; the newer answer shows", async (t) => {
  const s = page(t);
  s.query.set("go");
  await flush();
  s.requests[0].fail(offline());
  await flush();
  await tick(50);
  s.query.set("gone");
  await flush();
  assert.equal(s.requests.length, 2);
  assert.match(JSON.stringify(s.requests[1].body.args), /gone/);
  await tick(10_000);
  assert.equal(s.requests.length, 2, "the retry is dropped");
  s.requests[1].respond(...html);
  await flush();
  assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["new"], [false, ""], [], []]);
});

test("an HTTP answer of any status is not sent again", async (t) => {
  for (const [status, headers, reason] of [
    [500, {}, "status 500"],
    [404, {}, "status 404"],
    [412, { "X-Templstack-Page": "b2" }, "stale page"],
  ]) {
    await t.test(String(status), async (t) => {
      const s = page(t);
      s.query.set("go");
      await flush();
      s.requests[0].respond(status, "text/plain", "x", "", headers);
      await flush();
      await tick(10_000);
      assert.deepEqual([s.requests.length, s.state(), s.errors.length, s.events], [1, [false, reason], 1, [{ kind: "shard", name: "search", status, reason }]]);
    });
  }
});

for (const word of ["defer", "lazy"]) {
  test(`a ${word} shard's first load that fails without an answer loads on its retry`, async (t) => {
    const s = page(t, { words: [word], content: [h("div", {}, "...")] });
    await flush();
    assert.equal(s.requests.length, 1);
    s.requests[0].fail(offline());
    await flush();
    await tick(100);
    assert.equal(s.requests.length, 2);
    s.requests[1].respond(...html);
    await flush();
    assert.deepEqual([s.shown(), s.state(), s.errors, s.events], [["new"], [false, ""], [], []]);
  });
}

test("a poll that fails without an answer is sent again; the polls go on at their interval", async (t) => {
  const s = page(t, { words: ["every=5000"] });
  await tick(5000);
  assert.equal(s.requests.length, 1);
  s.requests[0].fail(offline());
  await flush();
  await tick(100);
  assert.equal(s.requests.length, 2);
  s.requests[1].respond(...html);
  await flush();
  await tick(4999);
  assert.equal(s.requests.length, 2, "one poll at a time");
  await tick(1);
  assert.equal(s.requests.length, 3, "the interval, not doubled");
  assert.deepEqual([s.errors, s.events], [[], []]);
});
