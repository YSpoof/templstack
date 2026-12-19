// Resource reads that failed without an answer (Chrome's
// net::ERR_NETWORK_CHANGED, see networkChange.shard.test.mjs) are sent
// again as a shard's request is; procedure calls and form posts are not:
// they may have reached the server.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import { tick, withTimers } from "./liveFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, calls, click, item, page0, posts, resourcePage, respond, text } from "./resourceFake.mjs";

const offline = () => new TypeError("Failed to fetch");

// listPage shows posts at page (signal 0), its pending and failed state, a
// button to the next page and one that refreshes posts.
const listPage = (t) => {
  withTimers(t);
  const p0 = page0();
  return resourcePage(t, () => [text("c.0", [posts, p0], "first"), text("c.1", [posts], "idle"), text("c.2", [posts], ""), button("c.13", [p0]), button("c.5", [posts])], { r: [[posts, ["1"], "t", "first"]] });
};

test("a resource read that fails without an answer is sent again after 100 ms, with no failure shown", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  p.resources()[0].fail(offline());
  await flush();
  assert.deepEqual(p.texts(), ["first", "busy", ""]);
  await tick(100);
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]], [["2"]]]);
  respond(p.resources()[1], item("second"));
  await flush();
  assert.deepEqual([p.texts(), p.failures, p.errors], [["second", "idle", ""], [], []]);
});

test("a batch of sets that fails without an answer is sent again as one request", async (t) => {
  withTimers(t);
  const p = resourcePage(t, () => [1, 2, 3].map((id) => text("c.3", ["price.of", String(id)], "")));
  await flush();
  p.resources()[0].fail(offline());
  await flush();
  await tick(100);
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"], ["2"], ["3"]], [["1"], ["2"], ["3"]]]);
  respond(p.resources()[1], item("a"), item("b"), item("c"));
  await flush();
  assert.deepEqual([p.texts(), p.failures, p.errors], [["a", "b", "c"], [], []]);
});

test("a resource read that keeps failing without an answer fails as before once its retries are used up", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  for (const wait of [100, 200, 400, 800, 1600]) {
    p.resources().at(-1).fail(offline());
    await flush();
    assert.deepEqual([p.texts(), p.failures], [["first", "busy", ""], []]);
    await tick(wait);
  }
  p.resources().at(-1).fail(offline());
  await flush();
  assert.equal(p.resources().length, 6);
  assert.deepEqual([p.texts(), p.failures], [["first", "idle", "network"], [{ kind: "resource", name: posts, status: 0, reason: "network" }]]);
  await tick(60_000);
  assert.equal(p.resources().length, 6);
});

test("a refresh while a resource retry waits drops the retry; the newer answer shows", async (t) => {
  const p = listPage(t);
  click(p);
  await flush();
  p.resources()[0].fail(offline());
  await flush();
  click(p, 1);
  await flush();
  assert.equal(p.resources().length, 2);
  await tick(10_000);
  assert.equal(p.resources().length, 2, "the retry is dropped");
  respond(p.resources()[1], item("second"));
  await flush();
  assert.deepEqual([p.texts(), p.failures, p.errors], [["second", "idle", ""], [], []]);
});

test("a procedure call that fails without an answer is not sent again", async (t) => {
  withTimers(t);
  const p = resourcePage(t, () => [button("c.9", ["app.save"])]);
  click(p);
  await flush();
  calls(p)[0].fail(offline());
  await flush();
  await tick(60_000);
  assert.equal(calls(p).length, 1);
  assert.deepEqual(p.failures.map((f) => [f.kind, f.reason]), [["procedure", "network"]]);
});

test("a form post that fails without an answer is not sent again", async (t) => {
  withTimers(t);
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => (globalThis.FormData = original));
  const exprs = { f: [[(signup) => signup.failed(), ["F"]]] };
  const failed = h("p", {}, comment(`ts$ f.0 ${JSON.stringify([["signup", {}]])}`), "", comment("/ts$"));
  const form = h("form", { method: "post", action: "/signup?_form=signup", "data-ts-form": '["signup"]' }, h("input", { name: "Name", value: "Ann" }), failed);
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  withWindow(doc, "http://localhost/signup");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    requests.push({ respond: (...args) => resolve(response(...args)), fail: reject });
    return promise;
  };
  start(doc, exprs, { fetch });
  form.dispatchEvent(new SubmitEvent(null));
  await flush();
  assert.equal(requests.length, 1);
  requests[0].fail(offline());
  await flush();
  await tick(60_000);
  assert.deepEqual([requests.length, failed.textContent], [1, "network"]);
});
