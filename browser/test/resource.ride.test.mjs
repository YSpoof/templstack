// Resources riding in a mutation (single flight): a procedure or form that
// declares a resource with ui.Refreshes sends the sets of it the page
// shows with its call or submission, and the items its answer carries land
// in the page's cache instead of a request per name. The server's side is
// ui/resourceride_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { maxSets } from "../resource.js";
import { takeLive } from "../resourceRides.js";
import { envelopeOf } from "../shardRefresh.js";
import { comment, h, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent } from "./formFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, calls, click, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
const save = ["app.save", "overlap", [], [posts]];
const sets = (p) => p.resources().map((r) => r.body);
const refreshed = { "X-Templstack-Resources": posts };

// answer answers the call request with the result and items, the
// resources' member of the envelope.
const answer = (request, items, headers = refreshed) =>
  request.respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: items }), "", headers);

// savePage shows posts at page 1, its Pending and Failed, and a button that
// calls app.save, declared with posts, through the handler ref.
const savePage = (t, ref = "c.9", payload = [save]) =>
  resourcePage(t, () => [text("c.0", [posts, page0()], "one"), text("c.1", [posts], "idle"), text("c.2", [posts], ""), button(ref, payload)], { r: [[posts, ["1"], "t", "one"]] });

// Scenarios "The call sends the shown sets" and "The answer fills the
// cache": one request, the call's.
test("a call sends the shown sets and its answer fills the cache: no resource request", async (t) => {
  const p = savePage(t);
  click(p);
  await flush();
  assert.deepEqual(calls(p)[0].body, { args: [], resources: [[posts, ["1"]]] });
  answer(calls(p)[0], [item("fresh")]);
  await flush();
  assert.deepEqual([sets(p), p.texts(), p.errors, p.failures], [[], ["fresh", "idle", ""], [], []]);
});

// Scenario "The handler's continuation": the value the call carried, at
// once.
test("the code after the call reads the carried value without a request", async (t) => {
  const p = savePage(t, "c.14", [save, posts, page0()]);
  click(p);
  await flush();
  answer(calls(p)[0], [item("fresh")]);
  await flush();
  assert.deepEqual([seen, sets(p), p.errors], [["fresh"], [], []]);
});

// Scenario "What did not ride is asked for": a null item, a plain answer.
test("a set the answer does not carry is asked for after it", async (t) => {
  const p = savePage(t);
  click(p);
  await flush();
  answer(calls(p)[0], [null]);
  await flush();
  assert.deepEqual(sets(p), [[["1"]]]);
  respond(p.resources()[0], item("asked"));
  await flush();
  assert.deepEqual([p.texts()[0], p.errors], ["asked", []]);
  click(p);
  await flush();
  calls(p)[1].respond(200, "application/json", '["t",""]', "", refreshed);
  await flush();
  assert.deepEqual(sets(p), [[["1"]], [["1"]]], "the plain answer: the refresh of before");
});

// Scenario "Failed": a failing item fails the set as a failed refresh
// does, and asks nothing.
test("a failing item sets Failed and keeps the value", async (t) => {
  const p = savePage(t);
  click(p);
  await flush();
  answer(calls(p)[0], [[500]]);
  await flush();
  assert.deepEqual([sets(p), p.texts(), p.failures.map((f) => [f.kind, f.name, f.status])], [[], ["one", "idle", "status 500"], [["resource", posts, 500]]]);
});

// Scenario "Not refreshed": a call that names nothing keeps what it
// carried out.
test("an item of a resource the answer does not name lands nothing", async (t) => {
  const p = savePage(t);
  click(p);
  await flush();
  answer(calls(p)[0], [item("fresh")], {});
  await flush();
  assert.deepEqual([sets(p), p.texts()[0]], [[], "one"]);
});

// Scenario "Redirect, failure": nothing lands, nothing is asked.
test("a failed call lands nothing and asks nothing", async (t) => {
  const p = savePage(t);
  click(p);
  await flush();
  calls(p)[0].respond(409, "text/plain", "conflict");
  await flush();
  assert.deepEqual([sets(p), p.texts()[0]], [[], "one"]);
});

// Scenario "Bound": at most maxSets sets ride; the others are asked for.
test("sets beyond the bound are asked for after the answer", async (t) => {
  const ids = Array.from({ length: maxSets + 1 }, (_, i) => String(i + 1));
  const r = ids.map((id) => [posts, [id], "t", `v${id}`]);
  const p = resourcePage(t, () => [...ids.map((id) => text("c.3", [posts, id], `v${id}`)), button("c.9", [save])], { r });
  click(p);
  await flush();
  const reads = calls(p)[0].body.resources;
  assert.equal(reads.length, maxSets);
  answer(calls(p)[0], reads.map(([, [id]]) => item(`new ${id}`)));
  await flush();
  assert.deepEqual(sets(p), [[[String(maxSets + 1)]]]);
  assert.equal(p.texts()[0], "new 1");
});

// Scenario "Order against a concurrent request": a shard answer sent
// before the call, landing after it, does not replace the carried value;
// a refresh made while the call is under way wins over it.
test("a shard answer sent before the call does not replace the carried value", async (t) => {
  const declared = ["app.save", "overlap", [], [posts]];
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "one"), comment(`ts# part 1 ${JSON.stringify([[5, "t", "a"]])}`), comment("/ts#"), button("c.9", [declared])], { r: [[posts, ["1"], "t", "one"]] });
  p.doc.fragments.set("again", () => [comment(`ts= ${JSON.stringify({ r: [[posts, ["1"], "t", "before the save"]] })}`)]);
  p.owner.signals.get("5").set("b");
  await flush();
  click(p);
  await flush();
  answer(calls(p)[0], [item("after the save")]);
  await flush();
  p.requests.find((r) => String(r.url).includes("/_templstack/shard/")).respond(200, "text/html", "again");
  await flush();
  assert.deepEqual([p.texts(), sets(p), p.errors], [["after the save"], [], []]);
});

test("a refresh made while the call is under way wins over the carried value", async (t) => {
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "one"), button("c.9", [save]), button("c.5", [posts])], { r: [[posts, ["1"], "t", "one"]] });
  click(p, 0);
  await flush();
  click(p, 1); // Refresh() while the call is under way
  await flush();
  assert.deepEqual(sets(p), [[["1"]]]);
  answer(calls(p)[0], [item("from the call")]);
  await flush();
  assert.equal(p.texts()[0], "one", "the carried value does not land over the newer refresh");
  for (const request of p.resources()) respond(request, item("refreshed"));
  await flush();
  assert.deepEqual([p.texts()[0], p.errors], ["refreshed", []]);
});

// stayWith submits a form declared with posts and answers its stay with
// body; it returns the page and the body of _resources sent.
const stayWith = async (t, body) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const marker = JSON.stringify(["items.add", 0, "", [], [], [], [posts]]);
  const submissions = [];
  const through = (fetch) => (url, init) => {
    if (!String(url).includes("_form=")) return fetch(url, init);
    const { promise, resolve } = Promise.withResolvers();
    submissions.push({ init, resolve });
    return promise;
  };
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "one"), h("form", { method: "post", action: "/?_form=items.add", "data-ts-form": marker }, h("input", { name: "Name", value: "milk" }))], { r: [[posts, ["1"], "t", "one"]] }, { fetch: through });
  withWindow(p.doc, "http://localhost/items");
  p.html.querySelector("form").dispatchEvent(new SubmitEvent(null));
  await flush();
  const sent = JSON.parse(new URLSearchParams(submissions[0].init.body).get("_resources"));
  const headers = { "content-type": "application/json", "x-templstack-stay": "1", "x-templstack-resources": posts };
  submissions[0].resolve({
    status: 200,
    ok: true,
    headers: { get: (name) => headers[name.toLowerCase()] ?? null },
    json: async () => body,
  });
  await flush();
  return { p, sent };
};

// Scenario "Form stay": the pair _resources goes with the submission, the
// stay's items land, with the generations of the live ones or without.
test("a submission carries _resources and its stay fills the cache", async (t) => {
  for (const body of [{ resources: [item("stayed")] }, { resources: [item("stayed")], live: [[posts, 5]] }]) {
    const { p, sent } = await stayWith(t, body);
    assert.deepEqual([sent, p.texts(), sets(p), p.errors], [[[posts, ["1"]]], ["stayed"], [], []], JSON.stringify(body));
    p.owner.dispose();
  }
  const { p } = await stayWith(t, { resources: [item("stayed")], live: [] });
  assert.deepEqual([p.texts(), sets(p)], [["one"], []], "a malformed member live lands nothing");
});

// The answers of the shared table (procedures.json singleFlight
// liveRiders): the reader takes the valid ones' member live and refuses
// the others, as the server writes them (ui/resourceridelive_test.go).
test("the member live of a mutation's answer is the shared table's", () => {
  const { liveRiders } = shared.singleFlight;
  assert.ok(liveRiders.length >= 8);
  for (const { value, valid } of liveRiders) {
    const read = () => {
      const [body, live] = takeLive(value);
      envelopeOf(body, Object.hasOwn(body, "result") ? ["result"] : []);
      return live;
    };
    if (valid) assert.deepEqual(read(), value.live ?? [], JSON.stringify(value));
    else assert.throws(read, /malformed/, JSON.stringify(value));
  }
});
