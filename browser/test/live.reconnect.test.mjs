// The bounded wait after a lost live connection and the early attempts
// (add-live-reconnect): the bound an open frame names (ui.Reconnect), no
// wait above it, an attempt at once on online, shown or a successful answer
// of the server (only after an attempt that got no answer at all), at most
// once a second, never for capped or shutdown.
import { test } from "node:test";
import assert from "node:assert/strict";
import { cards, flush, livePage, openFrame, opened, tick, withTimers } from "./liveFake.mjs";
import { onServerAnswer, serverAnswered, staleFetch } from "../stale.js";

/**
 * openAndCut opens the page's last connection with frame and cuts it, as a
 * lost network would.
 */
const openAndCut = async (page, frame = openFrame(["tool.cards"])) => {
  const request = page.live.at(-1);
  request.respond(200);
  request.send(`${JSON.stringify(frame)}\n`);
  await flush();
  request.failRead(new TypeError("network"));
  await flush();
};

/**
 * waitOf ticks 100 ms at a time until the page sends its next live request
 * and returns the wait; during runs before each tick.
 */
const waitOf = async (page, during = () => {}) => {
  const before = page.live.length;
  let waited = 0;
  while (page.live.length === before) {
    during();
    await tick(100);
    waited += 100;
  }
  return waited;
};

/**
 * waitsAfterCuts returns the waits of count connections opened with frame
 * and cut right away.
 */
const waitsAfterCuts = async (page, count, frame) => {
  const waits = [];
  for (let i = 0; i < count; i++) {
    await openAndCut(page, frame);
    waits.push(await waitOf(page));
  }
  return waits;
};

/**
 * failLast fails the page's last live request, as an unreachable server.
 */
const failLast = async (page) => {
  page.live.at(-1).fail(new TypeError("network"));
  await flush();
};

// Scenario "Default bound": the largest random part takes no wait past 30 s.
test("without a bound no wait passes 30 s, the random part included", async (t) => {
  withTimers(t, 0.99);
  const page = livePage([cards()]);
  await flush();
  const waits = await waitsAfterCuts(page, 8);
  assert.deepEqual(waits, [1100, 2200, 4400, 8800, 17_600, 27_100, 27_100, 27_100]);
});

// Scenario "Bound of five seconds".
test("an open frame naming 5000 keeps every wait at or under 5 s", async (t) => {
  withTimers(t, 0.99);
  const page = livePage([cards()]);
  await flush();
  const waits = await waitsAfterCuts(page, 6, openFrame(["tool.cards"], 5000));
  assert.deepEqual(waits, [1100, 2200, 4400, 4600, 4600, 4600]);
});

test("the last open frame's bound counts: one of 30000 brings back 30 s", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  assert.deepEqual(await waitsAfterCuts(page, 5, openFrame(["tool.cards"], 2000)), [1000, 2000, 2000, 2000, 2000]);
  assert.deepEqual(await waitsAfterCuts(page, 1), [30_000]);
});

test("an open frame with a bound outside 1000 to 30000 or not a whole number ends the connection as lost", async (t) => {
  withTimers(t);
  for (const bound of [999, 30_001, "5000", 1500.5, null, -1]) {
    const page = livePage([cards()]);
    await flush();
    await opened(page.live[0], ["tool.cards"]);
    assert.equal(page.state(), "open");
    page.live.at(-1).send('["reconnect"]\n');
    await flush();
    page.live.at(-1).respond(200);
    page.live.at(-1).send(`${JSON.stringify(openFrame(["tool.cards"], bound))}\n`);
    await flush();
    assert.equal(page.state(), "lost", JSON.stringify(bound));
  }
});

// Scenarios "Back online" and "Two online events".
test("online during a wait after a loss connects at once, once a second", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await waitsAfterCuts(page, 4); // the next wait would be 16 s
  await openAndCut(page);
  const before = page.live.length;
  page.view.dispatch("online");
  await flush();
  assert.equal(page.live.length, before + 1, "at once");
  await failLast(page);
  page.view.dispatch("online");
  await flush();
  assert.equal(page.live.length, before + 1, "not twice within a second");
  await tick(1000);
  page.view.dispatch("online");
  await flush();
  assert.equal(page.live.length, before + 2, "again after a second");
});

// Scenario "Early attempt fails": the backoff goes on where it was.
test("a failed early attempt continues the backoff", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await openAndCut(page);
  for (const want of [1000, 2000]) {
    assert.equal(await waitOf(page), want);
    await failLast(page);
  }
  await tick(1000); // within the 4 s wait
  page.view.dispatch("online");
  await flush();
  await failLast(page);
  assert.equal(await waitOf(page), 8000);
});

test("a page shown again during a wait after a loss connects at once (pageshow, visibilitychange)", async (t) => {
  withTimers(t);
  for (const show of [(page) => page.view.dispatch("pageshow", { persisted: false }), (page) => page.doc.dispatch("visibilitychange")]) {
    const page = livePage([cards()]);
    await flush();
    await waitsAfterCuts(page, 4);
    await openAndCut(page);
    const before = page.live.length;
    show(page);
    await flush();
    assert.equal(page.live.length, before + 1);
  }
});

// Scenario "A request answered during the wait".
test("a successful answer of the server during a wait after a network error connects at once", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await waitsAfterCuts(page, 4);
  await failLast(page);
  const before = page.live.length;
  serverAnswered(page.view);
  await flush();
  assert.equal(page.live.length, before + 1);
  await opened(page.live.at(-1), ["tool.cards"]);
  serverAnswered(page.view);
  await flush();
  assert.equal(page.live.length, before + 1, "an open connection stays");
});

// Scenario "Live endpoint failing while the server answers": a proxy that
// answers the live path with an error, or cuts it once open, keeps the
// backoff however many other requests succeed.
test("successful answers of the server do not hurry a live request answered with an error", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  const waits = [];
  for (let i = 0; i < 4; i++) {
    page.live.at(-1).respond(502, "text/plain");
    await flush();
    waits.push(await waitOf(page, () => serverAnswered(page.view)));
  }
  assert.deepEqual(waits, [1000, 2000, 4000, 8000]);
});

test("successful answers of the server do not hurry after a connection cut once open", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  const waits = [];
  for (let i = 0; i < 3; i++) {
    await openAndCut(page);
    waits.push(await waitOf(page, () => serverAnswered(page.view)));
  }
  assert.deepEqual(waits, [1000, 2000, 4000]);
});

test("the spread after a shutdown is not shortened by a successful answer or online", async (t) => {
  withTimers(t, 0.99);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.live[0].send('["shutdown"]\n');
  await flush();
  assert.equal(page.state(), "shutdown");
  const hints = () => {
    serverAnswered(page.view);
    page.view.dispatch("online");
  };
  assert.equal(await waitOf(page, hints), 5000);
});

// Scenario "Back online while capped".
test("a capped wait is not shortened by online, shown or a successful answer", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  page.live[0].respond(503, "text/plain", { "Retry-After": "60" });
  await flush();
  assert.equal(page.state(), "capped");
  await tick(5000);
  page.view.dispatch("online");
  page.view.dispatch("pageshow", { persisted: false });
  page.doc.dispatch("visibilitychange");
  serverAnswered(page.view);
  await flush();
  assert.equal(page.live.length, 1);
  await tick(54_999);
  assert.equal(page.live.length, 1);
  await tick(1);
  assert.equal(page.live.length, 2);
});

test("a hint while connected or hidden starts nothing", async (t) => {
  withTimers(t);
  const page = livePage([cards()]);
  await flush();
  await opened(page.live[0], ["tool.cards"]);
  page.view.dispatch("online");
  serverAnswered(page.view);
  await flush();
  assert.equal(page.live.length, 1);
  page.doc.visibilityState = "hidden";
  page.doc.dispatch("visibilitychange");
  await flush();
  page.view.dispatch("online");
  serverAnswered(page.view);
  await flush();
  assert.equal(page.live.length, 1);
});

// staleFetch tells a window's listener of each successful answer to a
// runtime request: not of a failure, an error, or a request of a page
// without a build.
test("staleFetch tells the window's listener of a 2xx answer only", async () => {
  const view = {};
  let told = 0;
  onServerAnswer(view, (_, ok) => ok && told++);
  const runtime = { headers: { "X-Templstack-Request": "1" } };
  const answer = (status) => async () => ({ status, ok: status >= 200 && status < 300, headers: new Headers() });
  await staleFetch(answer(200), "b1", view, async () => true)("/x", runtime);
  await staleFetch(answer(204), "b1", view, async () => true)("/x", runtime);
  assert.equal(told, 2);
  await staleFetch(answer(500), "b1", view, async () => true)("/x", runtime);
  await staleFetch(answer(502), "b1", view, async () => true)("/x", runtime);
  await staleFetch(answer(200), "b1", view, async () => true)("/x", {});
  await staleFetch(answer(200), null, view, async () => true)("/x", runtime);
  await assert.rejects(
    staleFetch(
      async () => {
        throw new TypeError("network");
      },
      "b1",
      view,
      async () => true,
    )("/x", runtime),
  );
  assert.equal(told, 2);
});
