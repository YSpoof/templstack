// A ride that is sent while the shard's own request is under way aborts that
// request and takes it over (shardSend.js ride: owed, rideCovered): the
// values the request carried are covered by the ride.
//
// | sequence                                          | requests              | shown         |
// |---------------------------------------------------|-----------------------|---------------|
// | request for x under way; save.Call(), entry lands | x (aborted), the call | the ride's    |
// | the same, the answer carries no entry             | x (aborted), the call, x | x's answer |
// | the same, the call fails                          | x (aborted), the call, x | x's answer |
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { settle } from "./taskEnd.mjs";

const table = { e: [[(save) => async () => { await save.call(); }, "p"]] };
const q = [0, "t", "a"];
const save = ["todos.save", "overlap", ["search"]];
const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const isCall = (r) => new URL(r.url).pathname.startsWith("/_templstack/call/");

/** page binds the button and the shard "search" over q; requests wait for the test. */
const page = (t) => {
  const { fetch, requests } = fakeFetch(() => null);
  const button = h("button", on("click", "e.0", [save]));
  const doc = makeDocument(h("html", {}, button, comment(`ts# search 1 ${JSON.stringify([q])}`), h("p", {}, "a"), comment("/ts#")));
  doc.fragments.get = (html) => () => [h("p", {}, html.slice(3, -4))];
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  return {
    button,
    n: owner.signals.get("0"),
    requests,
    shards: () => requests.filter(isShard),
    call: () => requests.find(isCall),
    text: () => doc.querySelector("p").textContent,
  };
};

const settled = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

/** underWay changes q to x and lets its request leave; the button's call rides over it. */
const underWay = async (p) => {
  p.n.set("x");
  await settled();
  assert.deepEqual(p.shards().map((r) => r.body.args[0][2]), ["x"]);
  p.button.dispatch("click");
  await settled();
  assert.equal(p.shards()[0].aborted, true, "the ride aborts the request under way");
  assert.deepEqual(p.call().body.shards.map((r) => r.request.args[0][2]), ["x"]);
};

test("a ride that takes over a request under way shows its entry and sends nothing more", async (t) => {
  const p = page(t);
  await underWay(p);
  const call = p.call();
  const entries = call.body.shards.map((r) => ({ name: r.name, instance: r.request.instance, html: "<p>ride</p>", token: testToken, digest: "1".padEnd(22, "D") }));
  call.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: entries }), "", { "X-Templstack-Refresh": "search" });
  await settled();
  assert.deepEqual([p.shards().length, p.text()], [1, "ride"]);
});

for (const [how, end] of [
  ["shows nothing", (r) => r.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards: [] }), "", { "X-Templstack-Refresh": "search" })],
  ["fails", (r) => r.respond(500, "text/plain", "500")],
]) {
  test(`a ride that took over a request under way and ${how} sends the values once`, async (t) => {
    captureErrors(t);
    const p = page(t);
    await underWay(p);
    end(p.call());
    await settled();
    assert.deepEqual(p.shards().map((r) => r.body.args[0][2]), ["x", "x"]);
    p.shards()[1].respond(200, "text/html", "<p>x</p>");
    await settled();
    assert.deepEqual([p.shards().length, p.text()], [2, "x"]);
  });
}
