// An abandoned request covers nothing (shardSend.js sentArgs): after a page
// swap cancels a layout shard's request and puts the destination's content
// in place (cancel, forget), and after a body swap releases the instance and
// binds a new one at the same place, a debounced change back to the values
// that request was sent with sends; the abandoned request's late answer is
// not shown. The shard app.list (instance 2, debounce=300) stands in the
// layout over its counter (signal 0). A cancelled request's own end clears
// what it covered too; forget alone does once its answer was shown. Times
// in milliseconds (fake clock).
//
// | before the swap                  | swap          | after it                      | requests        |
// |----------------------------------|---------------|-------------------------------|-----------------|
// | 1 sent, in flight                | region (cancel) | 2, then 1 within the wait   | 1 (aborted), 1  |
// | 1 sent, shown                    | region (forget) | 2, then 1 within the wait   | 1, 1            |
// | 1 sent, in flight                | body (release)  | the new instance: 2, then 1 | 1 (aborted), 1  |
import { test } from "node:test";
import assert from "node:assert/strict";
import { h, withToken } from "./fakeDom.mjs";
import { setup, settle, text } from "./navigateRegionFake.mjs";
import { shard, tick, withTimers } from "./liveFake.mjs";

const token = "SHARDTOKENSHARDTOKENSHARD2";
const list = () => shard("app.list", "2", ["debounce=300"], [[0, "i", "0"]], h("span", { id: "list" }, "rendered"));

// page shows /a with app.list in the layout; shard requests wait for the
// test (holdShard).
const page = async (t) => {
  withTimers(t);
  const s = await setup(t, { holdShard: true, extra: () => ({ layout: list() }) });
  const shardRequests = () => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/app.list"));
  return {
    s,
    set: async (n) => {
      s.current.owner.signals.get("0").set(n);
      await settle();
    },
    wait: async () => {
      await tick(300);
      await settle();
    },
    values: () => shardRequests().map((r) => r.body.args[0][2]),
    request: (i) => shardRequests()[i],
    answer: async (i, words) => {
      s.doc.fragments.set(words, () => [withToken(h("span", { id: "list" }, words), token)]);
      shardRequests()[i].respond(200, "text/html", words, "", { "X-Templstack-Token": token });
      await settle();
    },
    go: async (id) => {
      s.click(id);
      await settle();
    },
    shown: () => text(s.doc, "list"),
  };
};

test("after a page swap cancels the request in flight, a change back to its values sends", async (t) => {
  const p = await page(t);
  await p.set(1n);
  await p.wait();
  assert.deepEqual(p.values(), ["1"]);
  await p.go("to/b");
  assert.equal(p.s.doc.querySelector("h1").textContent, "/b", "a region swap");
  assert.deepEqual([p.request(0).aborted, p.shown()], [true, "rendered"], "cancelled; the destination's content");
  await p.set(2n);
  await p.set(1n);
  await p.wait();
  assert.deepEqual(p.values(), ["1", "1"], "1 asked again");
  await p.answer(0, "late");
  assert.equal(p.shown(), "rendered", "the cancelled request's answer is not shown");
  await p.answer(1, "list 1");
  assert.equal(p.shown(), "list 1");
});

test("after a page swap puts the destination's content in place, a change back to the values shown sends", async (t) => {
  const p = await page(t);
  await p.set(1n);
  await p.wait();
  await p.answer(0, "list 1");
  assert.equal(p.shown(), "list 1");
  await p.go("to/b");
  assert.deepEqual([p.s.doc.querySelector("h1").textContent, p.shown()], ["/b", "rendered"], "the destination's content in place");
  await p.set(2n);
  await p.set(1n);
  await p.wait();
  assert.deepEqual(p.values(), ["1", "1"], "1 asked again");
  await p.answer(1, "list 1 again");
  assert.equal(p.shown(), "list 1 again");
});

test("after a body swap releases the instance, the new one at its place sends a change to the values sent", async (t) => {
  const p = await page(t);
  await p.set(1n);
  await p.wait();
  await p.go("to/c");
  assert.deepEqual([p.s.doc.body.getAttribute("class"), p.request(0).aborted, p.shown()], ["other", true, "rendered"], "a body swap");
  await p.set(2n);
  await p.set(1n);
  await p.wait();
  assert.deepEqual(p.values(), ["1", "1"], "1 asked again");
  await p.answer(0, "late");
  assert.equal(p.shown(), "rendered", "the released instance's answer is not shown");
  await p.answer(1, "list 1");
  assert.equal(p.shown(), "list 1");
});
