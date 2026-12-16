// Single flight for forms (add-single-flight): a submission in place of a
// form declared with ui.Refreshes carries the requests of the instances of
// its shards as the pair _shards, and a stay's entries land in them. The
// server's side is ui/singleflight_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent } from "./formFake.mjs";
import { flush, shard } from "./liveFake.mjs";

const marker = (limit = 0) => JSON.stringify(["items.add", limit, "", [], [], ["items.list"]]);

// reply is what fetch resolves to: status, headers, a text body.
const reply = (status, headers = {}, body = "") => ({
  status,
  ok: status >= 200 && status < 300,
  headers: { get: (name) => Object.entries(headers).find(([key]) => key.toLowerCase() === name.toLowerCase())?.[1] ?? null },
  text: async () => body,
  json: async () => JSON.parse(body),
});

const json = { "Content-Type": "application/json" };
const stay = { ...json, "X-Templstack-Stay": "1", "X-Templstack-Refresh": "items.list" };
const digest = "D".repeat(22);

// page binds the form items.add, with the marker of limit, a Name input of
// value, and an instance of items.list; fetch waits for each answer.
const page = (t, { limit = 0, value = "milk", args = [], instances = 1 } = {}) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const form = h("form", { method: "post", action: "/?_form=items.add", "data-ts-form": marker(limit) }, h("input", { name: "Name", value }));
  const doc = makeDocument(h("html", {}, h("body", {}, form, ...Array.from({ length: instances }, (_, i) => shard("items.list", String(i + 1), [], args, h("p", {}, "old"))).flat())));
  withWindow(doc, "http://localhost/items");
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve, reject } = Promise.withResolvers();
    requests.push({ url: String(url), init, respond: (...args) => resolve(reply(...args)), fail: reject });
    return promise;
  };
  const order = [];
  doc.addEventListener("templstack:shard", () => order.push("shard"));
  doc.addEventListener("templstack:flash", () => order.push("flash"));
  const owner = start(doc, {}, { fetch });
  t.after(() => owner.dispose());
  const submit = async () => {
    form.dispatchEvent(new SubmitEvent(null));
    await flush();
  };
  return { doc, form, owner, requests, order, submit, text: () => doc.textContent };
};

// shardsOf returns the riders of a URL-encoded body, or null.
const shardsOf = (body) => {
  const value = new URLSearchParams(body).get("_shards");
  return value === null ? null : JSON.parse(value);
};

const entry = (extra = {}) => ({ name: "items.list", instance: "1", html: "<p>new</p>", token: testToken, digest, ...extra });

// Scenario "Form stay": one request, the list shows its entry.
test("a submission carries the list and its stay shows it: one request", async (t) => {
  const p = page(t);
  await p.submit();
  assert.equal(p.requests.length, 1);
  assert.equal(new URLSearchParams(p.requests[0].init.body).get("Name"), "milk");
  assert.deepEqual(shardsOf(p.requests[0].init.body), [{ name: "items.list", request: { instance: "1", args: [], signals: {} } }]);
  p.requests[0].respond(200, { ...stay, "X-Templstack-Flash": "success%3AAdded" }, JSON.stringify({ shards: [entry()] }));
  await flush();
  assert.equal(p.requests.length, 1);
  assert.equal(p.text(), "new");
  assert.deepEqual(p.order, ["flash", "shard"], "the flash after pending ends; the content lands in its own task");
});

// Scenario "Multipart submission".
test("a multipart submission carries _shards as one more part", async (t) => {
  const p = page(t, { limit: 1_000_000 });
  await p.submit();
  const parts = [...p.requests[0].init.body];
  assert.deepEqual(parts[0], ["Name", "milk"]);
  assert.equal(parts[1][0], "_shards");
  assert.equal(JSON.parse(parts[1][1])[0].request.instance, "1");
  p.requests[0].respond(200, stay, JSON.stringify({ shards: [entry()] }));
  await flush();
  assert.equal(p.text(), "new");
});

// Scenario "Form over its limit": the body goes without _shards, and the
// list asks after the stay.
test("a body over the limit with _shards goes without it", async (t) => {
  const p = page(t, { value: "x".repeat(1048576 - 40) });
  await p.submit();
  assert.equal(shardsOf(p.requests[0].init.body), null);
  p.requests[0].respond(204, { "X-Templstack-Stay": "1", "X-Templstack-Refresh": "items.list" });
  await flush();
  assert.equal(p.requests.length, 2);
  assert.equal(new URL(p.requests[1].url).pathname, "/_templstack/shard/items.list");
});

// Field errors, a redirect's refusal and a failure leave the list as it
// is, without a request; a stay without entries asks as before.
test("a submission that does not stay with entries leaves the list to itself", async (t) => {
  captureErrors(t);
  for (const [answer, requests] of [
    [[422, json, JSON.stringify({ errors: { Name: "is taken" } })], 1],
    [[500, {}, "500"], 1],
    [[204, { "X-Templstack-Stay": "1", "X-Templstack-Refresh": "items.list" }], 2],
    [[204, { "X-Templstack-Stay": "1" }], 1],
  ]) {
    const p = page(t);
    await p.submit();
    p.requests[0].respond(...answer);
    await flush();
    assert.equal(p.requests.length, requests, JSON.stringify(answer));
    assert.equal(p.text(), "old");
  }
});

// A malformed stay envelope fails the submission.
test("a malformed stay envelope fails the submission", async (t) => {
  captureErrors(t);
  for (const body of [{ shards: [entry()], more: 1 }, { shards: [entry({ digest: "x" })] }, { shards: "x" }, []]) {
    const p = page(t);
    const failures = [];
    p.doc.addEventListener("templstack:error", (e) => failures.push(e.detail.reason));
    await p.submit();
    p.requests[0].respond(200, stay, JSON.stringify(body));
    await flush();
    assert.deepEqual(failures, ["malformed response"], JSON.stringify(body));
    assert.equal(p.requests.length, 1);
    assert.equal(p.text(), "old");
  }
});

// A 422 releases the ride: the list's request it superseded, for a new
// value of its argument, is sent after all.
test("a field error sends the list's own request the ride took", async (t) => {
  captureErrors(t);
  const p = page(t, { args: [[0, "i", "0"]] });
  p.owner.signals.get("0").set(1n);
  await flush();
  assert.equal(new URL(p.requests[0].url).pathname, "/_templstack/shard/items.list");
  await p.submit();
  assert.equal(shardsOf(p.requests[1].init.body)[0].request.args[0][2], "1");
  p.requests[1].respond(422, json, JSON.stringify({ errors: { Name: "is taken" } }));
  await flush();
  assert.equal(p.requests.length, 3);
  assert.deepEqual(JSON.parse(p.requests[2].init.body).args, [[0, "i", "1"]]);
});

// The instances that fit what the body leaves ride; the others ask after
// the stay.
test("the instances that fit the room left by the body ride", async (t) => {
  const p = page(t, { instances: 2, value: "x".repeat(1048576 - 5 - 9 - 6 - 220) });
  await p.submit();
  const riders = shardsOf(p.requests[0].init.body);
  assert.deepEqual(riders?.map((r) => r.request.instance), ["1"]);
  p.requests[0].respond(200, stay, JSON.stringify({ shards: [entry()] }));
  await flush();
  assert.equal(p.requests.length, 2);
  assert.equal(JSON.parse(p.requests[1].init.body).instance, "2");
});
