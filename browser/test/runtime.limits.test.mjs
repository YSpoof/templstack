// A shard request the server would refuse for its size is not sent, and
// says why once.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, makeDocument } from "./fakeDom.mjs";
import { elementCount } from "../procedure.js";

const table = { b: [[(v) => String(v.get().length ?? v.get()), "s"]] };

// page is a shard "big", instance 1, whose argument is signal 0 and whose
// content declares the scoped signals of entries ([id, TYPE, value]).
const page = (entries, answer = () => [200, "text/html", "again"]) => {
  const { fetch, requests } = fakeFetch(answer);
  const markers = entries.flatMap((entry) => [comment(`ts$ b.0 ${JSON.stringify([entry])}`), "x", comment("/ts$")]);
  const doc = makeDocument(comment('ts# big 1 [[0,"t","a"]]'), ...markers, comment("/ts#"));
  doc.fragments.set("again", () => markers);
  const { signals } = start(doc, table, { fetch });
  let n = 0;
  // change makes the shard render again.
  const change = async () => {
    signals.get("0").set(`v${n++}`);
    await settle();
  };
  return { requests, signals, change };
};

const messages = (errors) => errors.map(([message]) => message);

test("the element counting rule is the server's", () => {
  assert.equal(elementCount("x"), 0);
  assert.equal(elementCount(["1", "2"]), 2);
  assert.equal(elementCount({ A: "1", B: ["1", "2"] }), 4, "two fields and two elements");
  assert.equal(elementCount([[], ["1"]]), 3);
});

test("a value of more than 100000 elements is not sent; said once, without values", async (t) => {
  const errors = captureErrors(t);
  const { requests, signals, change } = page([["1:0", "[i]", []]]);
  signals.get('"1:0"').set(Object.freeze(Array(100_001).fill(7n)));
  await change();
  await change();
  assert.equal(requests.length, 0);
  assert.deepEqual(messages(errors), [
    "templstack: shard big (instance 1) not rendered again: signal 1:0 holds 100001 slice elements and struct fields, over the server's limit of 100000 in one value",
  ]);
  signals.get('"1:0"').set(Object.freeze(Array(100_000).fill(7n)));
  await change();
  assert.equal(requests.length, 1, "at the limit it is sent");
});

test("more than 4096 signals in the scope are not sent; said once", async (t) => {
  const errors = captureErrors(t);
  const entries = Array.from({ length: 4097 }, (_, i) => [`1:${i}`, "t", i === 7 ? "longest" : ""]);
  const { requests, change } = page(entries);
  await change();
  await change();
  assert.equal(requests.length, 0);
  assert.deepEqual(messages(errors), [
    "templstack: shard big (instance 1) not rendered again: its scope holds 4097 signals, over the server's limit of 4096; the largest is 1:7",
  ]);
});

test("a body over 1 MiB in UTF-8 is not sent; said once, without values", async (t) => {
  const errors = captureErrors(t);
  const { requests, signals, change } = page([["1:0", "t", ""], ["1:1", "t", ""]]);
  // 600000 characters, 1200000 bytes: measured in bytes, not characters.
  const text = "é".repeat(600_000);
  signals.get('"1:1"').set(text);
  await change();
  await change();
  assert.equal(requests.length, 0);
  assert.equal(errors.length, 1);
  assert.match(errors[0][0], /^templstack: shard big \(instance 1\) not rendered again: its request would be 12000\d\d bytes, over the server's limit of 1048576; the largest signal is 1:1$/);
  assert.ok(!errors[0][0].includes("é"), "no values");
});

test("requests resume under the limits, and a later excess is said again", async (t) => {
  const errors = captureErrors(t);
  const { requests, signals, change } = page([["1:0", "t", ""]]);
  signals.get('"1:0"').set("x".repeat(1_100_000));
  await change();
  assert.equal(requests.length, 0);
  signals.get('"1:0"').set("small");
  await change();
  assert.equal(requests.length, 1, "resumed");
  assert.equal(requests[0].body.signals["1:0"][1], "small");
  signals.get('"1:0"').set("x".repeat(1_100_000));
  await change();
  assert.equal(requests.length, 1);
  assert.equal(errors.length, 2, "said again after a request that fit");
});

test("a 400 or 413 answer is said once per shard instance, with its status", async (t) => {
  const errors = captureErrors(t);
  const statuses = [413, 400, 413];
  const { requests, change } = page([["1:0", "t", ""]], () => [statuses.shift(), "text/plain", "too large"]);
  for (let i = 0; i < 3; i++) await change();
  assert.equal(requests.length, 3);
  assert.deepEqual(messages(errors), [
    "templstack: shard big (instance 1) refused by the server with status 413; its content stays as it is (its state may exceed a server limit)",
  ]);
});

test("at exactly 4096 signals the request is sent", async () => {
  const entries = Array.from({ length: 4096 }, (_, i) => [`1:${i}`, "t", ""]);
  const { requests, change } = page(entries);
  await change();
  assert.equal(requests.length, 1);
});

test("at exactly 1048576 bytes the request is sent; one more is refused", async (t) => {
  const errors = captureErrors(t);
  const { requests, signals, change } = page([["1:0", "t", ""]]);
  await change();
  const base = new TextEncoder().encode(requests[0].init.body).length; // with an empty text
  signals.get('"1:0"').set("x".repeat(1_048_576 - base));
  await change();
  assert.equal(requests.length, 2);
  assert.equal(new TextEncoder().encode(requests[1].init.body).length, 1_048_576);
  signals.get('"1:0"').set("x".repeat(1_048_576 - base + 1));
  await change();
  assert.equal(requests.length, 2, "1048577 bytes: refused");
  assert.match(errors[0][0], /its request would be 1048577 bytes/);
});
