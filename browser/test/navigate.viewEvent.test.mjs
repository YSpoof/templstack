// A server event's handler in a view (internal/templgen serverevent.go): a
// navigation the browser renders writes the handler's marker with the
// option server, as the server writes it for on.Window(on.Event(handle,
// ...)), and binding it lists the event on the page's live connection by
// the path a server-rendered region takes: one names update, no new
// connection, and the event arrives in the view's handler.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { connId, opened } from "./liveFake.mjs";
import { settle, setup, table } from "./navigateViewFake.mjs";
import * as viewEvent from "./viewEvent.mjs";

table.e9 = [
  [(n) => () => n.set(n.get() + 1n), ["si"]], // e9.0: the event's handler counts in n
  [(n) => n.get(), ["si"]], // e9.1: the count
];

// listener is what the server writes for a page that listens to app:one.
const listener = () => ({ region: [h("div", { id: "listener", "data-ts-e9.0": `w app:one/server ${JSON.stringify([["0:7", "i", "0"]])}` })] });

const line = (frame) => `${JSON.stringify(frame)}\n`;

test("a view navigation to a page that listens to another server event: one names update, the event arrives in the view", async (t) => {
  const s = await setup(t, { module: viewEvent, extra: listener, reads: () => [] });
  assert.equal(s.live.length, 1);
  await opened(s.live[0], [], ["app:one"]);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.swaps.at(-1), s.renders], [["/a", "page"], ["browser"]]);
  assert.equal(s.live.length, 1, "no new connection");
  assert.equal(s.names.length, 1, "one names update");
  const { token, ...update } = s.names[0].body;
  assert.deepEqual(update, { conn: connId, shards: {}, events: ["app:two"] });
  s.names[0].respond(204);
  s.live[0].send(line(["names", [], ["app:two"], 30000, token]));
  await settle();
  s.live[0].send(line(["event", "app:two", ""]));
  await settle();
  assert.equal(s.doc.getElementById("heard").textContent, "1", "the view's handler heard the event");
  assert.equal(s.live.length, 1);
});
