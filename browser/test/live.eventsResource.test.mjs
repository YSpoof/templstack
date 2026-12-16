// A server event's handler is an ordinary handler (add-server-events with
// add-resources): its read of a resource waits for the server when the page
// holds no value, and goes on with the answer.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { flush, livePage, opened, withTimers } from "./liveFake.mjs";

// af.0: on.Window(on.Event(toast, func(e Event) { msg.Set(posts.Get(ctx, e.Detail())) }))
const table = {
  af: [[(q, msg) => async (e, run$) => { msg.set((await q.fetch(run$, e.detail()))); }, "qs"]],
};

test("a server event's handler reads a resource: one request, then it goes on", async (t) => {
  withTimers(t);
  const listener = h("div", { "data-ts-af.0": `w player:toast/server ${JSON.stringify(["posts.list", [0, "t", ""]])}` });
  const page = livePage([listener], { table, answer: () => undefined });
  await flush();
  await opened(page.live[0], [], ["player:toast"]);
  page.live[0].send('["event","player:toast","7"]\n');
  await flush();
  const resources = page.requests.filter((r) => String(r.url).includes("/_templstack/resource/posts.list"));
  assert.deepEqual(
    resources.map((r) => r.body),
    [[["7"]]],
  );
  resources[0].respond(200, "application/json", JSON.stringify([["t", "seven"]]));
  await flush();
  assert.equal(page.owner.signals.get("0").get(), "seven");
});
