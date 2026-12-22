// Call policies of procedures (add-proc-policy): overlap, drop, latest and
// queue, what a dropped or replaced call does to its handler, Pending() and
// Failed(), and the checks of the payload entry.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { isPolicy, procedureEntry } from "../policy.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

const json = (value) => [200, "application/json", JSON.stringify(value)];

// The translated form of `n.Set(p.Call(n.Get())); done.Set(done.Get() + 1)`,
// and texts of p.Pending() and p.Failed().
const table = {
  c: [
    [(n, done, p) => async () => { n.set((await p.call(n.get()))); done.set($.add(done.get(), 1n)); }, "ssp"],
    [(p) => String(p.pending()), "p"],
    [(p) => p.failed(), "p"],
  ],
};

// page binds a button that calls the procedure of entry, and the texts of
// its state; n is signal 0 and done signal 1.
const page = (t, entry, options = {}) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, options);
  const button = h("button", { ...on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], entry]) });
  const pending = h("span", {}, reactive("c.1", [entry], "false"));
  const failed = h("span", {}, reactive("c.2", [entry], ""));
  const doc = makeDocument(button, pending, failed);
  const owner = start(doc, table, { fetch });
  const n = owner.signals.get("0");
  const done = owner.signals.get("1");
  const click = () => button.dispatch("click");
  return { errors, requests, owner, n, done, click, pending, failed };
};

// Scenario "Overlap by default".
test("calls of a procedure without a policy overlap", async (t) => {
  const { errors, requests, n, done, click } = page(t, "p");
  click();
  click();
  await settle();
  assert.equal(requests.length, 2);
  requests[1].respond(...json(["i", "2"]));
  requests[0].respond(...json(["i", "1"]));
  await settle();
  assert.equal(done.get(), 2n);
  assert.equal(n.get(), 1n); // the later answer's handler set it last
  assert.deepEqual(errors, []);
});

// Scenarios "Dropped double click" and "Statement after a dropped call".
test("drop: a call while one is under way is not sent and stops quietly", async (t) => {
  const { errors, requests, n, done, click, pending } = page(t, ["p", "drop"]);
  click();
  await settle();
  assert.equal(pending.textContent, "true");
  click();
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(pending.textContent, "true");
  requests[0].respond(...json(["i", "7"]));
  await settle();
  assert.equal(n.get(), 7n);
  assert.equal(done.get(), 1n);
  assert.equal(pending.textContent, "false");
  assert.deepEqual(errors, []);
  // Once it ended, the next call is sent.
  click();
  await settle();
  assert.equal(requests.length, 2);
});

// The policy is per procedure, not per argument: two tabs clicked in a row
// call one procedure with two arguments. Drop sends only the first, so the
// page ends on the first tab; latest ends on the last (docs/server.md).
test("drop sends the first of two calls with different arguments, latest the last", async (t) => {
  for (const [policy, sent, shown] of [["drop", [2n], 2n], ["latest", [2n, 3n], 3n]]) {
    const errors = captureErrors(t);
    const { fetch, requests } = fakeFetch();
    const entry = ["p", policy];
    const tabs = { c: [[(n, p) => async () => { n.set(await p.call(2n)); }, "sp"], [(n, p) => async () => { n.set(await p.call(3n)); }, "sp"]] };
    const doc = makeDocument(h("button", { ...on("click", "c.0", [[0, "i", "0"], entry]) }), h("button", { ...on("click", "c.1", [[0, "i", "0"], entry]) }));
    const n = start(doc, tabs, { fetch }).signals.get("0");
    doc.childNodes[0].dispatch("click");
    doc.childNodes[1].dispatch("click");
    await settle();
    assert.deepEqual(requests.map((r) => BigInt(r.body.at(-1).at(-1))), sent, policy);
    requests.at(-1).respond(...json(["i", String(sent.at(-1))]));
    await settle();
    assert.equal(n.get(), shown, policy);
    assert.deepEqual(errors, []);
  }
});

// Scenarios "Replaced search" and "Pending across a replacement".
test("latest: a new call aborts the one under way, whose handler stops quietly", async (t) => {
  const { errors, requests, n, done, click, pending, failed } = page(t, ["p", "latest"]);
  click();
  await settle();
  click();
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(requests[0].aborted, true);
  assert.equal(requests[1].aborted, false);
  assert.equal(pending.textContent, "true");
  requests[1].respond(...json(["i", "9"]));
  await settle();
  assert.equal(n.get(), 9n);
  assert.equal(done.get(), 1n);
  assert.equal(pending.textContent, "false");
  assert.equal(failed.textContent, "");
  assert.deepEqual(errors, []);
});

// Scenario "Failure of a replaced call", and an answer that arrives anyway.
test("latest: the answer of a replaced call is ignored, failure or result", async (t) => {
  const { errors, requests, n, done, click, failed } = page(t, ["p", "latest"], { ignoreAbort: true });
  click();
  await settle();
  click();
  await settle();
  requests[0].respond(500, "text/plain", "boom");
  await settle();
  assert.equal(failed.textContent, "");
  click();
  await settle();
  requests[1].respond(...json(["i", "5"])); // replaced by the third
  await settle();
  assert.equal(n.get(), 0n);
  assert.equal(done.get(), 0n);
  requests[2].respond(...json(["i", "6"]));
  await settle();
  assert.equal(n.get(), 6n);
  assert.equal(done.get(), 1n);
  assert.deepEqual(errors, []);
});

test("latest: a redirect answer of a replaced call is not followed", async (t) => {
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, click } = page(t, ["p", "latest"], { ignoreAbort: true });
  click();
  await settle();
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/elsewhere" });
  await settle();
  assert.deepEqual(followed, []);
  assert.deepEqual(errors, []);
});

// Scenario "Queued saves".
test("queue: calls are sent one after another, in order", async (t) => {
  const { errors, requests, n, done, click, pending } = page(t, ["p", "queue"]);
  click();
  click();
  click();
  await settle();
  assert.equal(requests.length, 1);
  requests[0].respond(...json(["i", "1"]));
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(pending.textContent, "true");
  // The second call read n when its handler ran, before the first answer.
  assert.deepEqual(requests[1].body, ["0"]);
  requests[1].respond(...json(["i", "2"]));
  await settle();
  assert.equal(requests.length, 3);
  requests[2].respond(...json(["i", "3"]));
  await settle();
  assert.equal(n.get(), 3n);
  assert.equal(done.get(), 3n);
  assert.equal(pending.textContent, "false");
  assert.deepEqual(errors, []);
});

// Scenario "Failure in a queue".
test("queue: a failed call does not stop the calls behind it", async (t) => {
  const { errors, requests, n, click, failed } = page(t, ["p", "queue"]);
  click();
  click();
  await settle();
  requests[0].respond(500, "text/plain", "boom");
  await settle();
  assert.equal(failed.textContent, "status 500");
  assert.equal(requests.length, 2);
  requests[1].respond(...json(["i", "4"]));
  await settle();
  assert.equal(n.get(), 4n);
  assert.equal(failed.textContent, "");
  assert.equal(errors.length, 1); // the failure, reported by its handler
});

// Scenario "Redirect in a queue".
test("queue: a redirect drops the calls waiting behind it", async (t) => {
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, done, click, pending } = page(t, ["p", "queue"]);
  click();
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/next" });
  await settle();
  assert.deepEqual(followed, ["/next"]);
  assert.equal(requests.length, 1);
  assert.equal(done.get(), 0n);
  assert.equal(pending.textContent, "false");
  assert.deepEqual(errors, []);
  // A call made after the redirect is sent.
  click();
  await settle();
  assert.equal(requests.length, 2);
});

// A call made while the redirect is followed waits behind the redirecting
// call, so it is dropped too.
test("queue: a call made while a redirect is followed is dropped", async (t) => {
  const arrived = Promise.withResolvers();
  $.navigateWith({ go: () => arrived.promise, back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, done, click } = page(t, ["p", "queue"]);
  click();
  await settle();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/next" });
  await settle();
  click();
  await settle();
  arrived.resolve();
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(done.get(), 0n);
  assert.deepEqual(errors, []);
});

test("queue: a waiting call whose page part is released is not sent", async (t) => {
  const { errors, requests, owner, click } = page(t, ["p", "queue"]);
  click();
  click();
  await settle();
  owner.dispose();
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(requests[0].aborted, true);
  assert.deepEqual(errors, []);
});

// Requirement "Dropped and replaced calls stop the handler quietly", for
// effect functions: two effects call one dropping procedure.
test("drop: an effect function whose call is dropped stops quietly", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const effects = {
    c: [
      [(k) => k.get(), "s"],
      [(p, out) => async (v) => { out.set((await p.call(v))); }, "ps"],
      [(k) => () => { k.set($.add(k.get(), 1n)); }, "s"],
    ],
  };
  const k = [0, "i", "0"];
  const doc = makeDocument(
    h("button", { ...on("click", "c.2", [k]) }),
    comment(`ts! c.0 c.1 ${JSON.stringify([[k], [["p", "drop"], [1, "i", "0"]]])}`),
    comment(`ts! c.0 c.1 ${JSON.stringify([[k], [["p", "drop"], [2, "i", "0"]]])}`),
  );
  const { signals } = start(doc, effects, { fetch });
  doc.childNodes[0].dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  requests[0].respond(...json(["i", "8"]));
  await settle();
  assert.equal(signals.get("1").get(), 8n);
  assert.equal(signals.get("2").get(), 0n);
  assert.deepEqual(errors, []);
});

// Scenario "Unknown policy", and the other malformed entries. null is the
// zero procedure, below.
test("a procedure entry of another form skips its binding", async (t) => {
  for (const entry of [["p", "overlap"], ["p"], ["p", "drop", -1], ["p", "overlap", -2], ["", "drop"], [1, "drop"], ["p", "Drop"], "", 1, { name: "p" }]) {
    const { errors, click, requests } = page(t, entry);
    click();
    await settle();
    assert.equal(requests.length, 0, JSON.stringify(entry));
    assert.ok(errors.length >= 1 && String(errors[0][0]).includes("skipped"), JSON.stringify(entry));
    assert.throws(() => procedureEntry(entry), /procedure expected/);
  }
});

// A procedure left at its zero value (null, wire.zeroHandles.test.mjs):
// its state binds, at rest, and a call sends nothing and fails, naming it.
test("a zero procedure's state binds and its call fails, naming it", async (t) => {
  const { errors, click, requests, pending, failed } = page(t, null);
  assert.deepEqual(errors, []);
  click();
  await settle();
  assert.equal(requests.length, 0);
  assert.equal(pending.textContent, "false");
  assert.equal(failed.textContent, "");
  assert.ok(errors.length >= 1 && errors.flat().some((e) => String(e?.message ?? e).includes("Call of a zero ui.Proc")), JSON.stringify(errors.map(String)));
});

// The name is the last segment of the call's address: one outside the
// server's rule of names is no procedure's ("..", which the address would
// resolve to the directory above, a name with a slash or a space).
test("a procedure entry whose name is outside the rule of names skips its binding", async (t) => {
  for (const name of ["..", ".", "a/b", "a b", "-a", "a?b"]) {
    for (const entry of [name, [name, "drop"], [name, "overlap", ["todos.list"]]]) {
      const { errors, click, requests } = page(t, entry);
      click();
      await settle();
      assert.equal(requests.length, 0, JSON.stringify(entry));
      assert.ok(errors.length >= 1 && String(errors[0][0]).includes("skipped"), JSON.stringify(entry));
      assert.throws(() => procedureEntry(entry), /procedure expected/);
    }
  }
});

// Scenario "Two policies on one page".
test("an entry that gives a procedure a second policy skips its binding", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const first = h("button", { ...on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], ["p", "drop"]]) });
  const second = h("button", { ...on("click", "c.0", [[0, "i", "0"], [1, "i", "0"], ["p", "queue"]]) });
  start(makeDocument(first, second), table, { fetch });
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /policy drop on this page, not queue/);
  second.dispatch("click");
  first.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
});

// The policy names are the shared table's (the Go side: ui/policy_test.go).
test("policies follow the shared table", () => {
  const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  assert.ok(Object.keys(shared).includes("policies"));
  assert.ok(shared.policies.length >= 10);
  for (const c of shared.policies) {
    assert.deepEqual(Object.keys(c).sort(), ["valid", "value"]);
    assert.equal(isPolicy(c.value), c.valid, JSON.stringify(c.value));
  }
});
