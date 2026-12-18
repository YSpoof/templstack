// A live connection's names changed in place (live-names-in-place): a page
// whose live names change while its connection is open, a region swapped
// under kept layouts, sends one update, POST /_templstack/live/names, and
// keeps the connection and its attached streams; the names frame ends the
// update; any other answer, or none, makes the connection again.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { h } from "./fakeDom.mjs";
import { readFileSync } from "node:fs";
import { liveStreams } from "../live.js";
import { takeNames } from "../liveNames.js";
import { staleFetch } from "../stale.js";
import { cards, connId, flush, livePage, nextWait, opened, setVisibility, shard, tick, withTimers } from "./liveFake.mjs";

// ae.0 counts the events it hears in its signal.
const table = { ae: [[(n) => () => { n.set(n.get() + 1n); }, "s"]] };

// listener is an element whose window handler counts the server event
// name in signal 0.
const listener = (name) => h("div", { "data-ts-ae.0": `w ${name}/server ${JSON.stringify([[0, "i", "0"]])}` });
const live = (name, gen) => shard(name, "1", [`live=${gen}`], []);
const line = (frame) => `${JSON.stringify(frame)}\n`;
const foreign = "foreign_-update9876543";

/**
 * sent returns the body of the update request, without its token, which
 * it checks: 16 random bytes in base64url.
 */
const sent = (request) => {
  const { token, ...rest } = request.body;
  assert.match(token, /^[A-Za-z0-9_-]{22}$/);
  return rest;
};

/**
 * namesLine returns the names frame of the update request, which keeps kept
 * and events.
 */
const namesLine = (request, kept, events) => line(["names", kept, events, 30000, request.body.token]);
const bell = "app:bell";

/**
 * swapping binds the layout, nodes, and the first of regions, each a list
 * of nodes, opens the connection with the open frame of kept and events,
 * and returns the page with swap(n), which releases the region on screen
 * and binds regions[n] in one task, as a navigation does; layout and
 * region() are the owners. pageOptions are livePage's.
 */
const swapping = async (layout, regions, kept, events, pageOptions = {}) => {
  const page = livePage([h("header", {}, ...layout), ...regions.map((nodes) => h("main", {}, ...nodes))], { table, ...pageOptions });
  page.owner.dispose();
  const [header, ...mains] = page.doc.documentElement.childNodes;
  const options = { fetch: page.fetch, loadFetch: page.fetch };
  const owner = start(header, table, options);
  let region = start(mains[0], table, options);
  await flush();
  await opened(page.live.at(-1), kept, events);
  return {
    ...page,
    layout: owner,
    region: () => region,
    swap: (n) => {
      region.dispose();
      region = start(mains[n], table, options);
    },
  };
};

/**
 * attach attaches a route to the open connection of page and returns the
 * causes it ended with and the frames it was handed.
 */
const attach = async (page) => {
  const streams = liveStreams(page.doc);
  streams.want(page.fetch);
  const attached = await streams.opened(new AbortController().signal);
  const route = { ends: [], frames: [] };
  route.id = attached.attach({ ended: (cause) => route.ends.push(cause), frame: (kind, rest) => route.frames.push([kind, ...rest]) });
  return route;
};

// Scenario "Region swap with other names": one update with the connection's
// id and the whole new set, no new connection, the state stays open, an
// attached stream goes on; after the names frame, a frame of a dropped name
// is unknown.
test("a region swap with other names sends one update and keeps the connection", async (t) => {
  withTimers(t);
  const page = await swapping([listener(bell)], [[cards()], [live("tool.log", 4)]], ["tool.cards"], [bell]);
  const route = await attach(page);
  page.swap(1);
  await flush();
  assert.equal(page.live.length, 1);
  assert.equal(page.names.length, 1);
  assert.ok(page.names[0].url.endsWith("/_templstack/live/names"));
  assert.deepEqual(sent(page.names[0]), { conn: connId, shards: { "tool.log": 4 }, events: [bell] });
  assert.equal(page.state(), "open");
  page.names[0].respond(204);
  page.live[0].send(namesLine(page.names[0], ["tool.log"], [bell]));
  page.live[0].send(line(["value", route.id, "1"]));
  page.live[0].send(line(["refresh", "tool.log", 5]));
  await flush();
  assert.equal(page.state(), "open");
  assert.deepEqual(route.frames, [["value", "1"]]);
  assert.deepEqual(route.ends, []);
  assert.equal(page.requests.length, 1, "the refresh of the new name renders it");
  page.live[0].send(line(["refresh", "tool.cards", 8]));
  await flush();
  assert.equal(page.state(), "lost");
});

// Scenario "Rapid changes": one update under way; the names wanted meanwhile
// go in one more update once its names frame came, the last of them.
test("changes while an update is under way coalesce into one more, with the last names", async (t) => {
  withTimers(t);
  const page = await swapping([listener(bell)], [[cards()], [live("tool.log", 4)], [live("tool.feed", 2)], [live("tool.map", 3)]], ["tool.cards"], [bell]);
  page.swap(1);
  await flush();
  page.swap(2);
  await flush();
  page.swap(3);
  await flush();
  assert.equal(page.names.length, 1);
  page.names[0].respond(204);
  await flush();
  assert.equal(page.names.length, 1, "the answer alone sends nothing");
  page.live[0].send(namesLine(page.names[0], ["tool.log"], [bell]));
  await flush();
  assert.equal(page.names.length, 2);
  assert.deepEqual(sent(page.names[1]), { conn: connId, shards: { "tool.map": 3 }, events: [bell] });
  assert.notEqual(page.names[1].body.token, page.names[0].body.token, "each update has its own token");
  assert.equal(page.live.length, 1);
});

// The connection may bring the names frame before the update's answer
// arrives: the answer then changes nothing.
test("a names frame before the update's answer ends the update", async (t) => {
  withTimers(t);
  const page = await swapping([], [[cards()], [live("tool.log", 4)]], ["tool.cards"], []);
  page.swap(1);
  await flush();
  page.live[0].send(namesLine(page.names[0], ["tool.log"], []));
  await flush();
  page.names[0].respond(204);
  await flush();
  assert.equal(page.live.length, 1);
  assert.equal(page.names.length, 1);
  assert.equal(page.state(), "open");
});

// Scenario "Update refused": 409, another status or no answer make the
// connection again with the names of the moment; its attached streams end
// as at any planned end.
for (const answer of [409, 404, 500, "network"]) {
  test(`an update answered ${answer} makes the connection again`, async (t) => {
    withTimers(t);
    const page = await swapping([listener(bell)], [[cards()], [live("tool.log", 4)]], ["tool.cards"], [bell]);
    const route = await attach(page);
    page.swap(1);
    await flush();
    if (answer === "network") page.names[0].fail();
    else page.names[0].respond(answer, "text/plain");
    await flush();
    assert.equal(page.live.length, 2);
    assert.equal(page.live[0].aborted, true);
    assert.deepEqual(page.live[1].body, { shards: { "tool.log": 4 }, events: [bell] });
    assert.deepEqual(route.ends, ["reconnect"]);
    assert.equal(page.names.length, 1);
  });
}

// Scenario "Update without an answer": the update is given up after 15 s,
// above the server's 10 s for its body, and the connection made anew with
// the names of the moment.
test("an update without an answer for 15 s makes the connection anew", async (t) => {
  withTimers(t);
  const page = await swapping([], [[cards()], [live("tool.log", 4)]], ["tool.cards"], []);
  page.swap(1);
  await flush();
  await tick(14_999);
  assert.equal(page.names[0].aborted, false);
  assert.equal(page.live.length, 1);
  await tick(1);
  assert.equal(page.names[0].aborted, true);
  assert.equal(page.live[0].aborted, true);
  assert.deepEqual(page.live[1].body, { shards: { "tool.log": 4 } });
  await opened(page.live[1], ["tool.log"]);
  assert.equal(page.state(), "open");
});

// A page of another build that the visitor keeps: the update's 412 ends the
// connection for good, as the connection's own 412 does, without one more
// request.
test("an update answered 412 for a kept stale page shows refused", async (t) => {
  withTimers(t);
  const view = { addEventListener: () => {}, sessionStorage: { getItem: () => null, setItem: () => {} } };
  const page = await swapping([], [[cards()], [live("tool.log", 4)]], ["tool.cards"], [], { wrap: (f) => staleFetch(f, "b1", view, async () => false) });
  page.swap(1);
  await flush();
  page.names[0].respond(412, "text/plain", { "X-Templstack-Page": "b2" });
  await flush();
  assert.equal(page.state(), "refused");
  assert.equal(page.live.length, 1);
  assert.equal(page.live[0].aborted, true);
  await tick(600_000);
  assert.equal(page.live.length, 1);
});

// Scenario "Frame not asked for": a names frame without the token of the
// page's update under way, none under way, or of another update of the
// connection (whoever holds its id may send one), makes the connection
// anew with the page's own names; with the token, one that keeps a name not
// listed ends it as lost, one that keeps none of them refuses.
test("a names frame without the token of the page's update makes the connection anew", async (t) => {
  withTimers(t);
  const unasked = await swapping([], [[cards()]], ["tool.cards"], []);
  unasked.live[0].send(line(["names", ["tool.cards"], [], 30000, foreign]));
  await flush();
  assert.equal(unasked.live[0].aborted, true);
  assert.deepEqual(unasked.live[1].body, { shards: { "tool.cards": 7 } });
  for (const frame of [
    ["names", [], [], 30000, foreign],
    ["names", ["tool.log"], [], 30000, foreign],
    ["names", ["tool.log"], [], 30000],
  ]) {
    const page = await swapping([], [[cards()], [live("tool.log", 4)]], ["tool.cards"], []);
    page.swap(1);
    await flush();
    page.live[0].send(line(frame));
    await flush();
    assert.equal(page.live[0].aborted, true, JSON.stringify(frame));
    assert.deepEqual(page.live[1].body, { shards: { "tool.log": 4 } });
    await opened(page.live[1], ["tool.log"]);
    assert.equal(page.state(), "open", JSON.stringify(frame));
  }
  for (const [kept, state] of [
    [["tool.cards"], "lost"],
    [[], "refused"],
  ]) {
    const page = await swapping([], [[cards()], [live("tool.log", 4)]], ["tool.cards"], []);
    page.swap(1);
    await flush();
    page.live[0].send(namesLine(page.names[0], kept, []));
    await flush();
    assert.equal(page.state(), state, JSON.stringify(kept));
  }
});

// The shared table's update: its frame ends an update of its token only.
test("the names frame of the shared table ends the update of its token", () => {
  const { liveUpdate } = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));
  const update = { key: "tool.cards\n", listed: { shards: ["tool.cards"], events: [] }, token: liveUpdate.token };
  const frame = JSON.parse(liveUpdate.frame);
  assert.equal(takeNames({ pending: { ...update, token: foreign } }, frame), null);
  const mine = { pending: update };
  assert.equal(takeNames(mine, frame), update);
  assert.equal(mine.pending, null);
});

// With live resources listed, the names frame names them last: six
// elements, and a frame of five is not the update's.
test("the names frame of an update that lists resources has six elements", () => {
  const { liveUpdate } = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));
  const update = { key: "tool.cards\n\nqueue.rows\n", listed: { shards: ["tool.cards"], resources: ["queue.rows"], events: [] }, token: liveUpdate.token };
  assert.equal(takeNames({ pending: update }, JSON.parse(liveUpdate.frame)), null);
  const mine = { pending: update };
  assert.equal(takeNames(mine, JSON.parse(liveUpdate.resourcesFrame)), update);
  assert.equal(takeNames({ pending: { ...update, listed: { shards: ["tool.cards"], events: [] } } }, JSON.parse(liveUpdate.resourcesFrame)), null);
});

// Scenario "Events across the swap": the old region's handlers are released
// before the update goes out, so its events reach none; the layout's
// handler hears its event during the update once, and after it.
test("the old region's events reach no handler after the swap; the layout's are delivered once", async (t) => {
  withTimers(t);
  const page = await swapping([listener(bell)], [[listener("room:a")], [listener("room:b")]], [], [bell, "room:a"]);
  const old = page.region();
  page.swap(1);
  await flush();
  assert.deepEqual(sent(page.names[0]), { conn: connId, shards: {}, events: [bell, "room:b"] });
  page.live[0].send(line(["event", "room:a", ""]));
  page.live[0].send(line(["event", bell, ""]));
  await flush();
  assert.equal(old.signals.get("0").get(), 0n);
  assert.equal(page.layout.signals.get("0").get(), 1n);
  page.live[0].send(namesLine(page.names[0], [], [bell, "room:b"]));
  page.live[0].send(line(["event", "room:b", ""]));
  page.live[0].send(line(["event", bell, ""]));
  await flush();
  assert.equal(page.region().signals.get("0").get(), 1n);
  assert.equal(page.layout.signals.get("0").get(), 2n);
  assert.equal(page.state(), "open");
});

// A page hidden during an update closes the connection, and the update with
// it; shown, it connects once with the names of the moment.
test("a page hidden during an update connects with its new names when shown", async (t) => {
  withTimers(t);
  const page = await swapping([listener(bell)], [[cards()], [live("tool.log", 4)]], ["tool.cards"], [bell]);
  page.swap(1);
  await flush();
  await setVisibility(page, "hidden");
  assert.equal(page.live[0].aborted, true);
  assert.equal(page.names[0].aborted, true);
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, { shards: { "tool.log": 4 }, events: [bell] });
  assert.equal(page.names.length, 1);
});

// While the page waits after a loss, a change sends nothing; the next
// attempt lists the new names. A connection not open yet is made again.
test("a change while waiting after a loss or while connecting sends no update", async (t) => {
  withTimers(t);
  const page = await swapping([listener(bell)], [[cards()], [live("tool.log", 4)], [live("tool.feed", 2)]], ["tool.cards"], [bell]);
  page.live[0].failRead();
  await flush();
  page.swap(1);
  await flush();
  assert.equal(page.names.length, 0);
  await nextWait(page);
  assert.deepEqual(page.live[1].body, { shards: { "tool.log": 4 }, events: [bell] });
  page.swap(2);
  await flush();
  assert.equal(page.names.length, 0);
  assert.equal(page.live[1].aborted, true);
  assert.deepEqual(page.live[2].body, { shards: { "tool.feed": 2 }, events: [bell] });
});
