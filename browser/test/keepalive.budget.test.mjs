// One keepalive budget for every keepalive request of the runtime
// (procedure.js keepaliveTake): a leave handler's call sent while a detach
// of the live connection (live.js) is under way goes without keepalive when
// the two do not fit 64 KiB together. The runtime's modules are one per
// document, so the two test pages here stand for one page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { connId, flush, openFrame, withClock } from "./liveFake.mjs";
import { drivers, leaving, settle } from "./leaveFake.mjs";

// The translated form of `feed.Each(q.Get(), func(r string) { rows.Set(r) })`.
const table = { c: [[(q, rows, s) => async () => { await s.each(q.get(), (r) => { rows.set(r); }); }, "ssp"]] };

// detaching binds a page whose restarting stream attaches to the live
// connection, then releases it: its detach stays under way.
const detaching = async (t) => {
  captureErrors(t);
  const live = streamFetch();
  const streams = streamFetch();
  const detaches = [];
  const fetch = (url, init) => {
    const path = new URL(String(url)).pathname;
    if (path === "/_templstack/live") return live.fetch(url, init);
    if (path === "/_templstack/live/detach") {
      detaches.push(init);
      return Promise.withResolvers().promise;
    }
    return streams.fetch(url, init);
  };
  const button = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], ["feed", "latest", "restart"]]) });
  const doc = makeDocument(h("html", {}, h("body", {}, button)));
  withWindow(doc);
  doc.visibilityState = "visible";
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  button.dispatch("click");
  await flush();
  live.requests[0].respond(200);
  live.requests[0].send(`${JSON.stringify(openFrame([]))}\n`);
  await flush();
  streams.requests[0].respond(200, "text/plain", { "X-Templstack-Attach": "attached" });
  await flush();
  owner.dispose();
  await flush();
  assert.equal(detaches.length, 1);
  assert.equal(detaches[0].keepalive, true);
  return new TextEncoder().encode(detaches[0].body).length;
};

const [[, setup, clickB]] = drivers;

test("a leave call that fits alone but not beside a detach under way goes without keepalive", async (t) => {
  withClock(t);
  const detach = await detaching(t);
  let page;
  const s = await setup(t, { start: () => page.owner.dispose() });
  page = leaving(s.doc, [], { type: "t", value: "x".repeat(64 * 1024 - 20) });
  clickB(s);
  await settle();
  const [call] = page.calls;
  const bytes = new TextEncoder().encode(call.init.body).length;
  assert.ok(bytes <= 64 * 1024 && bytes + detach > 64 * 1024, `${bytes} bytes beside ${detach}`);
  assert.equal(call.init.keepalive, false);
});
