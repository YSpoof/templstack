// The time limit of a shard's ride (shardSend.js, docs/timelimits.md): a
// shard's request carried by a procedure call has no timer of its own; the
// call's limit is its limit, none under ui.NoLimit. The code modules its
// answer names are still bounded by codeLimit (code.js).
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { timeLimit } from "../policy.js";
import { codeLimit, installCode } from "../code.js";
import { reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, testToken } from "./fakeDom.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { timers } from "./limitFake.mjs";

const code = `code-${"c".repeat(24)}.js`;
const html = `<p>new</p><!--ts= {"m":["${code}"]}-->`;

const table = {
  a: [
    [(add) => async () => { await add.call(); }, "p"], // a.0
    [(s) => `${s.pending()}|${s.failed()}`, "h"], // a.1
  ],
};

test("a ride under a call without a limit sets no timer; the code module its answer names is still bounded", async (t) => {
  const clockOf = timers(t);
  const entry = ["todos.add", "overlap", ["todos.list"], 0]; // 0: no limit, as it travels
  const button = h("button", on("click", "a.0", [entry]));
  const { fetch, requests } = fakeFetch(() => null);
  const doc = realEvents(makeDocument(button, reactive("a.1", ["todos.list"], "false|"), ...shard("todos.list", "1", [], [], h("p", {}, "old"))));
  doc.fragments.set(html, () => [h("p", {}, "new"), comment(`ts= {"m":["${code}"]}`)]);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(`${e.detail.kind} ${e.detail.reason}`));
  installCode(doc, {}, () => Promise.withResolvers().promise); // the module never loads
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  button.dispatch("click");
  await flush();
  assert.equal(requests.length, 1, "one request: the call carries the ride");
  assert.equal(clockOf.live(timeLimit), 0, "neither the call nor its ride has a time limit");
  mock.timers.tick(2 ** 31 - 1);
  await flush();
  assert.deepEqual(events, []);
  const [call] = requests;
  const ride = call.body.shards[0];
  const answer = { result: ["t", ""], shards: [{ name: ride.name, instance: ride.request.instance, html, token: testToken, digest: "todos_list_1".padEnd(22, "D") }] };
  call.respond(200, "application/json", JSON.stringify(answer), "", { "X-Templstack-Refresh": "todos.list" });
  await flush();
  assert.equal(clockOf.live(codeLimit), 1, "the code module's wait has its limit");
  mock.timers.tick(codeLimit);
  await flush();
  assert.deepEqual(events, ["shard timeout"]);
  assert.equal(clockOf.all(), 0);
  assert.equal(codeLimit, timeLimit);
});
