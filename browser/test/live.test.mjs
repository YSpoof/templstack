// The live connection of a page (add-live-shards): what it lists, its
// frames, the causes of its ends, its waits, refusals, visibility and the
// console, with a fake streamed fetch, the fake DOM and mock timers.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { start } from "./testStart.mjs";
import { liveFrames } from "../live.js";
import { liveLimits } from "../liveFrames.js";
import { staleFetch } from "../stale.js";
import { h } from "./fakeDom.mjs";
import { cards, connId, consoleOf, flush, livePage, nextWait, openFrame, opened, setVisibility, shard, tick, withTimers } from "./liveFake.mjs";

const shards = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));

test("the live limits are the shared table's", () => {
  const { liveNames, liveLineBytes, liveRequests } = shards.limits;
  assert.deepEqual(liveLimits, { liveNames, liveLineBytes, liveRequests });
});

// Scenario "No live shard".
test("a page without live shards opens no connection", async () => {
  const page = livePage(shard("hello.results", "1", [], [], "r"));
  await flush();
  assert.equal(page.live.length, 0);
  assert.equal(page.state(), null);
});

// The connection request, and the state of html while it opens.
test("a page with live shards connects listing each name with its generation, 0 for instances that differ", async (t) => {
  withTimers(t);
  const page = livePage([cards(9), cards(7, "2"), shard("tool.log", "3", ["live=4"], [])]);
  await flush();
  assert.equal(page.live.length, 1);
  const [request] = page.live;
  assert.ok(request.url.endsWith("/_templstack/live"), request.url);
  assert.equal(request.init.method, "POST");
  assert.equal(request.init.headers["X-Templstack-Request"], "1");
  assert.deepEqual(request.body, { shards: { "tool.cards": 0, "tool.log": 4 } });
  assert.equal(page.state(), "connecting");
  await opened(request, ["tool.cards", "tool.log"]);
  assert.equal(page.state(), "open");
});

// Scenario "Shown after a change" (the browser's side), and the generation
// raised by a frame.
test("a refresh frame renders the named shard once and raises its generation", async (t) => {
  withTimers(t);
  const page = livePage([cards(7), shard("tool.log", "2", ["live=4"], [])]);
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  page.live[0].send('["refresh","tool.cards",9]\n');
  await flush();
  assert.deepEqual(page.requests.map((r) => new URL(r.url).pathname), ["/_templstack/shard/tool.cards"]);
  page.live[0].send('["ping"]\n');
  await flush();
  assert.equal(page.requests.length, 1, "a ping renders nothing");
  page.live[0].send('["reconnect"]\n');
  await flush();
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 9, "tool.log": 4 } });
});

// Scenario "Shown with nothing changed".
test("an open frame without refresh frames sends no shard request", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await tick(30_000);
  assert.equal(page.requests.length, 0);
});

// Scenario "Unknown frame", and every other line that ends a connection as
// lost: nothing is rendered from it.
test("a malformed line ends the connection as lost and renders nothing", async (t) => {
  for (const line of ['["content","<p>x</p>"]', "{", '["refresh","other.name",9]', '["refresh","tool.cards",-1]', '["refresh","tool.cards",1.5]', '["refresh","tool.cards",9007199254740992]', '["ping",1]', `["ping"]${" ".repeat(liveLimits.liveLineBytes)}`]) {
    withTimers(t);
    const page = livePage([cards()]);
    await flush();
    await opened(page.live[0], ["tool.cards"]);
    page.live[0].send(`${line}\n`);
    await flush();
    assert.equal(page.state(), "lost", line.slice(0, 40));
    assert.equal(page.live[0].aborted, true);
    assert.equal(page.requests.length, 0, line.slice(0, 40));
    mock.timers.reset();
  }
});

test("a line over 4 KiB without its end, a bad first frame or 45 s of silence end the connection as lost", async (t) => {
  for (const feed of [(r) => r.send("x".repeat(liveLimits.liveLineBytes + 1)), (r) => r.send('["ping"]\n'), () => tick(45_000), (r) => r.close()]) {
    withTimers(t);
    const page = livePage([cards()]);
    await flush();
    const [request] = page.live;
    request.respond(200);
    if (feed.length === 0) request.send(`${JSON.stringify(openFrame(["tool.cards"]))}\n`);
    await flush();
    await feed(request);
    await flush();
    assert.equal(page.state(), "lost");
    mock.timers.reset();
  }
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await tick(44_999);
  page.live[0].send('["ping"]\n');
  await flush();
  await tick(44_999);
  assert.equal(page.state(), "open", "a line restarts the wait");
  await tick(1);
  assert.equal(page.state(), "lost");
});

// Scenario "Shard behind a middleware that needs a body", and an open
// frame that keeps nothing.
test("names left out are reported once in development; a frame that keeps none refuses", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const page = livePage([cards(), shard("admin.stats", "2", ["live=1"], [])], { dev: true });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["reconnect"]\n');
  await flush();
  await opened(page.live[1], ["tool.cards"]);
  assert.deepEqual(calls.filter(([, text]) => text.includes("admin.stats")).length, 1);
  assert.equal(calls.length, 1);

  const none = livePage([shard("admin.stats", "1", ["live=1"], [])]);
  await flush();
  await opened(none.live[0], []);
  assert.equal(none.state(), "refused");
  await setVisibility(none, "hidden");
  await setVisibility(none, "visible");
  await tick(600_000);
  assert.equal(none.live.length, 1, "refused for good");
});

// Scenario "Maximum age reached".
test("a planned reconnect connects at once, writes nothing, and renders what moved", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const page = livePage([cards(7), shard("tool.log", "2", ["live=4"], [])]);
  await flush();
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  page.live[0].send('["reconnect"]\n');
  await flush();
  assert.equal(page.live.length, 2);
  assert.equal(page.state(), "connecting");
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  page.live[1].send('["refresh","tool.log",5]\n');
  await flush();
  assert.deepEqual(page.requests.map((r) => new URL(r.url).pathname), ["/_templstack/shard/tool.log"]);
  assert.deepEqual(calls, []);
});

// Scenario "Server shutting down" (the page's side), and "Restart": the
// first wait after a shutdown is uniform over 5 s.
test("a shutdown frame shows shutdown until a connection opens; the first wait is spread over 5 s", async (t) => {
  withTimers(t, 0.5);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["shutdown"]\n');
  await flush();
  assert.equal(page.state(), "shutdown");
  await tick(2499);
  assert.equal(page.live.length, 1);
  await tick(1);
  assert.equal(page.live.length, 2);
  assert.equal(page.state(), "connecting");
  await opened(page.live[1], ["tool.cards"]);
  assert.equal(page.state(), "open");
});

// Scenario "Refused by a proxy rule", for every refusal status; a page
// whose live names change connects again.
test("a refusal by the checks is final for the page and reported once", async (t) => {
  for (const status of [400, 403, 404, 405, 413, 415]) {
    withTimers(t);
    const calls = consoleOf(t);
    const page = livePage([cards()]);
    await flush();
    page.live[0].respond(status, "text/plain");
    await flush();
    assert.equal(page.state(), "refused");
    await setVisibility(page, "hidden");
    await setVisibility(page, "visible");
    await tick(3_600_000);
    assert.equal(page.live.length, 1, `retried after ${status}`);
    assert.equal(calls.length, 1);
    assert.match(calls[0][1], new RegExp(`status ${status}`));
    mock.timers.reset();
  }
});

// Scenario "Proxy answers 503 during a deploy", and Retry-After.
test("429 and 503 are retried slowly", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const page = livePage([cards()]);
  await flush();
  const times = [];
  let clock = 0;
  for (let i = 0; i < 3; i++) {
    page.live.at(-1).respond(503, "text/plain");
    await flush();
    assert.equal(page.state(), "capped");
    const before = page.live.length;
    while (page.live.length === before) {
      await tick(1000);
      clock += 1000;
    }
    times.push(clock);
  }
  assert.deepEqual(times, [60_000, 180_000, 420_000]);
  await opened(page.live.at(-1), ["tool.cards"]);
  assert.equal(page.state(), "open");
  assert.deepEqual(calls.map(([level]) => level), ["warn", "info"]);
  for (const [header, wait] of [["5", 5000], ["0", 1000], ["100000", 600_000], ["Wed, 21 Oct 2026 07:28:00 GMT", 60_000]]) {
    page.live.at(-1).send('["reconnect"]\n');
    await flush();
    page.live.at(-1).respond(429, "text/plain", { "Retry-After": header });
    await flush();
    const before = page.live.length;
    await tick(wait - 1);
    assert.equal(page.live.length, before, header);
    await tick(1);
    assert.equal(page.live.length, before + 1, header);
    await opened(page.live.at(-1), ["tool.cards"]);
  }
});

// Scenarios "Tab hidden and shown" and the back-forward cache events.
test("a hidden page holds no connection, connects when shown and renders what moved once", async (t) => {
  withTimers(t);
  const page = livePage([cards(7)]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await setVisibility(page, "hidden");
  assert.equal(page.live[0].aborted, true);
  assert.equal(page.state(), "hidden");
  await tick(60_000);
  assert.equal(page.live.length, 1, "no connection while hidden");
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 7 } });
  await opened(page.live[1], ["tool.cards"]);
  page.live[1].send('["refresh","tool.cards",9]\n');
  await flush();
  assert.equal(page.requests.length, 1);

  page.view.dispatch("pagehide", { persisted: true });
  await flush();
  assert.equal(page.live[1].aborted, true);
  assert.equal(page.state(), "hidden");
  page.view.dispatch("pageshow", { persisted: true });
  await flush();
  assert.equal(page.live.length, 3, "a restored page connects");
  assert.deepEqual(page.live[2].body, { shards: { "tool.cards": 9 } });
});

// Scenario "Opened in a background tab", and a wait cut short by hiding.
test("a page opened hidden connects when first shown", async (t) => {
  withTimers(t);
  const page = livePage([cards()], { visible: false });
  await tick(60_000);
  assert.equal(page.live.length, 0);
  assert.equal(page.state(), null);
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 1);
  page.live[0].fail(new TypeError("network"));
  await flush();
  await setVisibility(page, "hidden");
  await tick(60_000);
  assert.equal(page.live.length, 1, "no attempt while hidden");
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2, "connects at once when shown");
});

// Scenario "Deploy while hidden".
test("a page hidden through a deploy reloads only when shown", async (t) => {
  withTimers(t);
  const reloads = [];
  const view = { addEventListener: () => {}, sessionStorage: new Map([["x", "y"]]) };
  view.sessionStorage.getItem = () => null;
  view.sessionStorage.setItem = () => {};
  const page = livePage([cards()], { wrap: (f) => staleFetch(f, "b1", view, async () => (reloads.push(1), true)) });
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  await setVisibility(page, "hidden");
  await tick(600_000);
  assert.equal(page.live.length, 1);
  assert.deepEqual(reloads, []);
  await setVisibility(page, "visible");
  page.live[1].respond(412, "text/plain", { "X-Templstack-Page": "b2" });
  await flush();
  assert.deepEqual(reloads, [1]);
});

// Scenario "New name after navigation": the open connection changes to the
// new page's names in place (live.names.test.mjs).
test("a page replaced in place lists its own names on the connection", async (t) => {
  withTimers(t);
  const page = livePage([h("main", {}, cards()), h("aside", {}, shard("tool.log", "1", ["live=4"], []))]);
  page.owner.dispose();
  const [main, aside] = page.doc.documentElement.childNodes;
  const first = start(main, {}, { fetch: page.fetch, loadFetch: page.fetch });
  await flush();
  await opened(page.live.at(-1), ["tool.cards"]);
  const old = page.live.at(-1);
  first.dispose(); // navigation in place: the old page released, the new one bound
  start(aside, {}, { fetch: page.fetch, loadFetch: page.fetch });
  await flush();
  assert.equal(old.aborted, false);
  assert.equal(page.live.at(-1), old);
  const { token, ...body } = page.names.at(-1).body;
  assert.equal(token.length, 22);
  assert.deepEqual(body, { conn: connId, shards: { "tool.log": 4 } });
});

// More than 64 names: the first 64 in sorted order, reported once.
test("a page with more than 64 live names lists the first 64, sorted", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const nodes = [];
  for (let i = 0; i < 70; i++) nodes.push(shard(`x.n${String(i).padStart(2, "0")}`, String(i + 1), ["live=1"], []));
  const page = livePage(nodes);
  await flush();
  const names = Object.keys(page.live[0].body.shards);
  assert.equal(names.length, 64);
  assert.equal(names[0], "x.n00");
  assert.equal(names[63], "x.n63");
  assert.equal(calls.length, 1);
});

// Scenarios "Server down" and "Ten failed attempts", and the message when
// a connection opens after a warning.
test("a lost connection is tried after 1, 2, 4, 8, 16, 30, 30 s, with one warning", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].failRead(new TypeError("network"));
  await flush();
  assert.equal(page.state(), "lost");
  const waits = [];
  for (let i = 0; i < 10; i++) {
    waits.push(await nextWait(page));
    page.live.at(-1).fail(new TypeError("network"));
    await flush();
  }
  assert.deepEqual(waits.slice(0, 7), [1000, 2000, 4000, 8000, 16_000, 30_000, 30_000]);
  assert.deepEqual(calls.map(([level]) => level), ["warn"]);
  await tick(30_000);
  await opened(page.live.at(-1), ["tool.cards"]);
  assert.deepEqual(calls.map(([level]) => level), ["warn", "info"]);
});

// An open frame that keeps a name the page did not list is no open frame.
test("an open frame naming a name not listed ends the connection as lost", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards", "admin.stats"]);
  assert.equal(page.state(), "lost");
});

// The open frame's shape (add-server-events): ["open", SHARDS, EVENTS,
// BOUND, CONN], CONN 22 characters of base64url; the former shape, a
// missing bound or a bad id is no open frame.
test("an open frame of another shape ends the connection as lost", async (t) => {
  for (const frame of [["open", ["tool.cards"]], ["open", ["tool.cards"], 5000], ["open", ["tool.cards"], [], 30_000], openFrame(["tool.cards"], 30_000, [], "short"), openFrame(["tool.cards"], 30_000, [], "k3J9aZ_-0123456789abc+"), openFrame(["tool.cards"], 30_000, ["x:y"]), [...openFrame(["tool.cards"]), 1]]) {
    withTimers(t);
    const page = livePage([cards()]);
    await flush();
    page.live[0].respond(200);
    page.live[0].send(`${JSON.stringify(frame)}\n`);
    await flush();
    assert.equal(page.state(), "lost", JSON.stringify(frame));
    mock.timers.reset();
  }
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  assert.equal(page.state(), "open");
});

// A page of another build that the visitor keeps (its reload declined at a
// leave guard): its 412 ends the connection for good, shown as refused.
test("a kept stale page shows refused and connects no more", async (t) => {
  withTimers(t);
  const calls = consoleOf(t);
  const view = { addEventListener: () => {}, sessionStorage: { getItem: () => null, setItem: () => {} } };
  const page = livePage([cards()], { wrap: (f) => staleFetch(f, "b1", view, async () => false) });
  await flush();
  page.live[0].respond(412, "text/plain", { "X-Templstack-Page": "b2" });
  await flush();
  assert.equal(page.state(), "refused");
  await setVisibility(page, "hidden");
  await setVisibility(page, "visible");
  await tick(600_000);
  assert.equal(page.live.length, 1);
  assert.deepEqual(calls, []);
});

test("the live frames are the shared table's, ping and shutdown spelled as a stream's", () => {
  assert.deepEqual(liveFrames, shards.liveFrames);
  const { streamFrames } = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  for (const kind of ["ping", "shutdown"]) assert.ok(liveFrames.includes(kind) && streamFrames.includes(kind), kind);
});
