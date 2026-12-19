// What a frame of the live connection does to the shards of a page
// (add-live-shards, design decision 6): the instances it renders again,
// a request under way, a lazy shard not seen, the bound of four requests,
// a server that does not come back, polled live shards.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { shardTiming } from "../shardTiming.js";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";
import { consoleOf, flush, livePage, opened, shard, tick, withTimers } from "./liveFake.mjs";
import { outlast } from "./rereadFake.mjs";

const path = (request) => new URL(request.url).pathname;

// Scenario "Two instances".
test("a frame renders every instance of the shard, each with its own arguments", async (t) => {
  withTimers(t);
  const page = livePage([shard("tool.cards", "1", ["live=7"], ["a"]), shard("tool.cards", "2", ["live=7"], ["b"]), shard("tool.log", "3", ["live=7"], [])]);
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  page.live[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.deepEqual(
    page.requests.map((r) => [path(r), r.body.instance, r.body.args]),
    [
      ["/_templstack/shard/tool.cards", "1", ["a"]],
      ["/_templstack/shard/tool.cards", "2", ["b"]],
    ],
  );
});

// Scenario "Frame during a request".
test("frames during a request do not abort it, and exactly one more follows", async (t) => {
  withTimers(t);
  const page = livePage([shard("tool.cards", "1", ["live=7"], [[0, "i", "0"]])], { answer: () => null });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.owner.signals.get("0").set(1n); // a request under way
  await flush();
  assert.equal(page.requests.length, 1);
  for (const gen of [8, 9, 10]) page.live[0].send(`["refresh","tool.cards",${gen}]\n`);
  await flush();
  assert.equal(page.requests.length, 1);
  assert.equal(page.requests[0].aborted, false);
  page.requests[0].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(page.requests.length, 2);
  page.requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(page.requests.length, 2, "one more, whatever the number of frames");
});

// A frame while a request is queued, or a debounced change waits, sends
// nothing more: that request carries the latest values. A frame while
// idle sends one, quietly.
test("a frame while a request is queued sends nothing more", () => {
  const owner = { disposed: false, onDispose: () => {} };
  const doc = makeDocument(comment("start"), comment("end"));
  const [start, end] = doc.childNodes;
  for (const [what, idle, underWay, wanted] of [
    ["queued", false, false, 0],
    ["idle", true, false, 1],
  ]) {
    let quiet = 0;
    const timing = shardTiming({ ctx: { owner, dev: false }, label: "shard x", start, end, words: new Map(), queue: () => {}, quiet: () => quiet++, wait: () => {}, idle: () => idle, underWay: () => underWay });
    let done = 0;
    timing.pushed(() => done++);
    assert.equal(quiet, wanted, what);
    assert.equal(done, 1 - wanted, `${what}: done at once when nothing is sent`);
  }
});

// Scenario "Lazy shard not seen".
test("a frame sends nothing for a lazy shard not seen", async (t) => {
  withTimers(t);
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  FakeIntersectionObserver.instances = [];
  const page = livePage([shard("tool.cards", "1", ["lazy", "live=7"], [], h("div", {}, "..."))]);
  await flush();
  assert.deepEqual(page.live[0].body, { shards: { "tool.cards": 7 } }, "a lazy shard not seen is listed");
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.equal(page.requests.length, 0);
  FakeIntersectionObserver.instances[0].intersect();
  await flush();
  assert.equal(page.requests.length, 1, "its load once seen");
});

// Scenario "Restart with many shards".
test("at most four frame-caused requests are under way; the others wait in document order", async (t) => {
  withTimers(t);
  const nodes = [];
  for (let i = 1; i <= 10; i++) nodes.push(shard(`x.s${String(i).padStart(2, "0")}`, String(i), ["live=7"], []));
  const page = livePage(nodes, { answer: () => null });
  await flush();
  const names = Object.keys(page.live[0].body.shards);
  await opened(page.live[0], names);
  for (const name of names.toReversed()) page.live[0].send(`${JSON.stringify(["refresh", name, 8])}\n`);
  await flush();
  let most = 0;
  let answered = 0;
  while (answered < page.requests.length || answered < 10) {
    const open = page.requests.length - answered;
    most = Math.max(most, open);
    if (open === 0) break;
    page.requests[answered++].respond(200, "text/html", "<p>new</p>");
    await flush();
  }
  assert.equal(most, 4);
  assert.equal(page.requests.length, 10);
  // The first four go at once; the six that waited go in document order.
  assert.deepEqual(
    page.requests.slice(4).map((r) => r.body.instance),
    ["1", "2", "3", "4", "5", "6"],
    "in document order",
  );
});

// Scenario "Tool stopped": the first attempt after a loss fails, each live
// shard asks once, fails with network and dispatches templstack:error.
test("a server that does not come back shows each live shard's failure once", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const table = { a: [[(s) => () => s.failed(), "h"]] };
  let up = true;
  const page = livePage([shard("tool.cards", "1", ["live=7"], []), shard("tool.log", "2", ["live=7"], [])], {
    answer: (r) => (up ? [200, "text/html", "<p>new</p>"] : r.fail(new TypeError("network"))),
    table,
  });
  const errors = [];
  page.doc.addEventListener("templstack:error", (e) => errors.push([e.detail.name, e.detail.reason]));
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  up = false;
  page.live[0].failRead(new TypeError("network"));
  await flush();
  assert.equal(page.requests.length, 0, "a loss alone renders nothing");
  await tick(1000);
  page.live[1].fail(new TypeError("network"));
  await flush();
  assert.deepEqual(page.requests.map(path), ["/_templstack/shard/tool.cards", "/_templstack/shard/tool.log"]);
  assert.deepEqual(errors, [], "while their retries wait");
  // The next attempt goes out 2 s after, during the retries.
  await outlast();
  assert.equal(page.live.length, 3);
  assert.equal(page.requests.length, 12, "each sent again five times");
  assert.deepEqual(errors, [
    ["tool.cards", "network"],
    ["tool.log", "network"],
  ]);
  page.live[2].fail(new TypeError("network"));
  await flush();
  assert.equal(page.requests.length, 12, "once");
  assert.equal(calls.filter(([level]) => level === "warn").length, 1);
});

// Scenario "Network back, nothing moved": the server kept running, so the
// connection that opens sends no frame; each shard that failed during the
// loss asks again and its Failed() clears. One that did not fail does not.
test("a connection that opens again renders each failed live shard again, without a frame", async (t) => {
  withTimers(t);
  consoleOf(t);
  let up = true;
  const page = livePage([shard("tool.cards", "1", ["live=7"], []), shard("tool.log", "2", ["live=7"], [])], {
    answer: (r) => (up ? [200, "text/html", "<p>new</p>"] : r.fail(new TypeError("network"))),
  });
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  up = false;
  page.live[0].failRead(new TypeError("network"));
  await flush();
  await tick(1000);
  page.live[1].fail(new TypeError("network"));
  await flush();
  assert.equal(page.requests.length, 2, "each shard showed the failure");
  up = true;
  await tick(2000);
  await opened(page.live[2], ["tool.cards", "tool.log"]);
  assert.deepEqual(page.requests.slice(2).map(path), ["/_templstack/shard/tool.cards", "/_templstack/shard/tool.log"]);
  page.live[2].failRead(new TypeError("network"));
  await flush();
  await tick(4000);
  await opened(page.live[3], ["tool.cards", "tool.log"]);
  assert.equal(page.requests.length, 4, "nothing failed: nothing more");
});

// Scenario "Frame resets the poll timer".
test("a frame-caused request counts as the last request for the poll timer", async (t) => {
  withTimers(t);
  const page = livePage([shard("tool.cards", "1", ["every=10000", "live=7"], [])]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await tick(10_000);
  assert.equal(page.requests.length, 1, "the poll");
  await tick(4000);
  page.live[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.equal(page.requests.length, 2, "the frame's request");
  await tick(9999);
  assert.equal(page.requests.length, 2);
  await tick(1);
  assert.equal(page.requests.length, 3, "the next poll 10 s after the frame's request");
});

// A poll stopped by X-Templstack-Poll: 0 starts again on a frame's answer.
test("a frame renders a stopped polled live shard", async (t) => {
  withTimers(t);
  const page = livePage([shard("tool.cards", "1", ["every=10000", "live=7"], [])], {
    answer: () => [200, "text/html", "<p>new</p>", "", { "X-Templstack-Poll": "0" }],
  });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await tick(10_000);
  await tick(30_000); // within the 45 s a connection may stay silent
  assert.equal(page.requests.length, 1, "polling stopped");
  page.live[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.equal(page.requests.length, 2);
});

// A page hidden while the server stopped learns it when shown: its first
// attempt fails and each live shard shows the failure.
test("a page shown after the server went away shows each live shard's failure", async (t) => {
  withTimers(t);
  consoleOf(t);
  let up = true;
  const page = livePage([shard("tool.cards", "1", ["live=7"], [])], {
    answer: (r) => (up ? [200, "text/html", "<p>new</p>"] : r.fail(new TypeError("network"))),
    table: { a: [[(s) => () => s.failed(), "h"]] },
  });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.doc.visibilityState = "hidden";
  page.doc.dispatch("visibilitychange");
  await flush();
  up = false;
  page.doc.visibilityState = "visible";
  page.doc.dispatch("visibilitychange");
  await flush();
  page.live[1].fail(new TypeError("network"));
  await flush();
  assert.equal(page.state(), "lost");
  assert.deepEqual(page.requests.map(path), ["/_templstack/shard/tool.cards"]);
});

// A shard request answered with a redirect that loads a document stays
// pending until the page is hidden; a frame meanwhile starts no other
// request for that instance.
test("a frame while a redirect loads a document sends nothing more", async (t) => {
  withTimers(t);
  const $ = await import("../expr.js");
  const { documentLoadStarted } = await import("../documentLoad.js");
  let n = 0;
  const page = livePage([shard("tool.cards", "1", ["live=7"], [[0, "i", "0"]])], {
    answer: () => (n++ === 0 ? [204, "", "", "", { "X-Templstack-Redirect": "/signin", "X-Templstack-Token": null }] : [200, "text/html", "<p>new</p>"]),
  });
  const followed = [];
  $.navigateWith({
    go: async (to) => {
      followed.push(to);
      documentLoadStarted(page.view);
      return true;
    },
    back: () => {},
  });
  t.after(() => $.navigateWith(null));
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.owner.signals.get("0").set(1n);
  await flush();
  assert.deepEqual(followed, ["/signin"]);
  page.live[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.equal(page.requests.length, 1, "no request while the document loads");
});
