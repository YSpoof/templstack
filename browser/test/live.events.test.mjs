// Server events on the live connection (add-server-events): a window
// handler with the option server lists its event, the connection's event
// frames are dispatched on the window, and a frame of another form ends
// the connection as lost.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { cards, flush, livePage, opened, setVisibility, shard, withTimers } from "./liveFake.mjs";

// ae.0 keeps the detail it hears, ae.1 counts.
const table = {
  ae: [
    [(msg) => (e) => { msg.set(e.detail()); }, "s"],
    [(n) => () => { n.set(n.get() + 1n); }, "s"],
  ],
};
const msg = [0, "t", ""];
const count = [1, "i", "0"];

// listener is an element whose window handler listens to the server event
// name with ref, payload and options.
const listener = (name, ref = "ae.0", payload = [msg], options = "server") => h("div", { [`data-ts-${ref}`]: `w ${name}/${options} ${JSON.stringify(payload)}` });

const detailOf = (page) => page.owner.signals.get("0").get();

// Scenario "Toast handler" (the browser's side): the body lists the event
// without a live shard, and each event frame runs the handler once.
test("a server event handler connects listing its event and hears each frame", async (t) => {
  withTimers(t);
  const page = livePage([listener("player:toast")], { table });
  await flush();
  assert.equal(page.live.length, 1);
  assert.deepEqual(page.live[0].body, { shards: {}, events: ["player:toast"] });
  await opened(page.live[0], [], ["player:toast"]);
  assert.equal(page.state(), "open");
  page.live[0].send('["event","player:toast","Saved"]\n');
  await flush();
  assert.equal(detailOf(page), "Saved");
  page.live[0].send('["event","player:toast","<b>again</b>"]\n');
  await flush();
  assert.equal(detailOf(page), "<b>again</b>", "text, never markup");
  assert.equal(page.requests.length, 0);
});

test("one frame runs every handler of the event once, and only its own", async (t) => {
  withTimers(t);
  const page = livePage([listener("player:toast", "ae.1", [count]), listener("player:toast", "ae.1", [count]), listener("room:join", "ae.0", [msg]), cards()], { table });
  await flush();
  assert.deepEqual(page.live[0].body, { shards: { "tool.cards": 7 }, events: ["player:toast", "room:join"] });
  await opened(page.live[0], ["tool.cards"], ["player:toast", "room:join"]);
  page.live[0].send('["event","player:toast",""]\n');
  await flush();
  assert.equal(page.owner.signals.get("1").get(), 2n);
  assert.equal(detailOf(page), "");
});

// A handler of a constant custom name listens on the window as before and
// opens no connection.
test("a window handler without the option server opens no connection", async () => {
  const page = livePage([listener("app:saved", "ae.0", [msg], "once")], { table });
  await flush();
  assert.equal(page.live.length, 0);
});

// An event frame the open frame did not keep, of a name that is no
// application event, or whose detail is no text of at most 256 bytes ends
// the connection as lost, and runs nothing.
test("an event frame of another form ends the connection as lost", async (t) => {
  for (const line of ['["event","room:join","x"]', '["event","click","x"]', `["event","player:toast","${"x".repeat(257)}"]`, '["event","player:toast",1]', '["event","player:toast"]', '["event","player:toast","x",1]']) {
    withTimers(t);
    const page = livePage([listener("player:toast"), listener("room:join")], { table });
    await flush();
    await opened(page.live[0], [], ["player:toast"]);
    page.live[0].send(`${line}\n`);
    await flush();
    assert.equal(page.state(), "lost", line);
    assert.equal(detailOf(page), "", line);
    mock.timers.reset();
  }
});

// An open frame that keeps an event the page did not list is no open frame;
// one that keeps none of its names refuses.
test("an open frame's events are among those listed", async (t) => {
  withTimers(t);
  const page = livePage([listener("player:toast")], { table });
  await flush();
  await opened(page.live[0], [], ["room:join"]);
  assert.equal(page.state(), "lost");
  mock.timers.reset();
  withTimers(t);
  const refused = livePage([listener("player:toast")], { table });
  await flush();
  await opened(refused.live[0], [], []);
  assert.equal(refused.state(), "refused");
});

// Leaving the last listener closes the connection; a hidden page holds
// none and hears nothing.
test("the connection lasts while a handler listens and the page is visible", async (t) => {
  withTimers(t);
  const page = livePage([shard("hello.box", "1", [], [], listener("player:toast"))], { table });
  await flush();
  await opened(page.live[0], [], ["player:toast"]);
  await setVisibility(page, "hidden");
  assert.equal(page.live[0].aborted, true);
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2);
  await opened(page.live[1], [], ["player:toast"]);
  page.owner.dispose();
  await flush();
  assert.equal(page.live[1].aborted, true);
  assert.equal(page.state(), null);
});
