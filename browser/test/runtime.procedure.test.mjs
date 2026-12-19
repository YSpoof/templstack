import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { serverUrl } from "../procedure.js";
import { bound, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

// json answers a procedure call with status 200 and body value.
const json = (value) => [200, "application/json", JSON.stringify(value)];

// The translated form of `count.Set(double.Call(count.Get()))`, a text that
// shows count, and an independent counter.
const table = {
  c: [
    [(count, double) => async () => { count.set((await double.call(count.get()))); }, "sp"],
    [(count) => count.get(), "s"],
    [(other) => () => { other.set($.add(other.get(), 1n)); }, "s"],
    [(other) => other.get(), "s"],
  ],
};

const counterPage = () => {
  const button = h("button", { ...on("click", "c.0", [[0, "i", "21"], "math.double"]) });
  const plus = h("button", { ...on("click", "c.2", [[1, "i", "0"]]) });
  const doc = makeDocument(button, reactive("c.1", [[0, "i", "21"]], "21"), plus, "|", reactive("c.3", [[1, "i", "0"]], "0"));
  return { button, plus, doc };
};

// Scenario "Result used".
test("a procedure call sends its arguments and gives the handler its result", async () => {
  const { fetch, requests } = fakeFetch(() => json(["i", "42"]));
  const { button, doc } = counterPage();
  const { signals } = start(doc, table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  const [{ url, init, body }] = requests;
  assert.equal(url, serverUrl("/_templstack/call/math.double"));
  assert.equal(init.method, "POST");
  assert.deepEqual(init.headers, { "Content-Type": "application/json", "X-Templstack-Request": "1" });
  assert.equal(init.credentials, "same-origin");
  assert.equal(init.redirect, "error");
  assert.deepEqual(body, ["21"]);
  assert.equal(signals.get("0").get(), 42n);
  assert.equal(doc.textContent, "42|0");
});

// call runs one procedure call through a handler and returns the request and
// what the handler received.
const call = async (args, answer, name = "p") => {
  let result;
  const t = { c: [[(p) => async () => { result = await p.call(...args); }, "p"]] };
  const { fetch, requests } = fakeFetch(() => answer);
  const button = h("button", { ...on("click", "c.0", [name]) });
  start(makeDocument(button), t, { fetch });
  button.dispatch("click");
  await settle();
  return { request: requests[0], result };
};

test("arguments are encoded by their JavaScript type", async () => {
  const args = [9007199254740993n, -3n, 1.5, -0, 0, NaN, Infinity, -Infinity, 1e21, 5e-324, "x☃", true, false];
  const { request } = await call(args, json(["b", true]));
  assert.deepEqual(request.body, ["9007199254740993", "-3", "1.5", "-0", "0", "NaN", "Infinity", "-Infinity", "1e+21", "5e-324", "x☃", true, false]);
});

// A name of the server's rule needs no encoding; one outside it is no
// procedure's (runtime.policy.test.mjs), so none reaches the path.
test("the procedure name is the last segment of the path", async () => {
  const { request } = await call([], json(["b", true]), "A1.b-c_d");
  assert.equal(request.url, serverUrl("/_templstack/call/A1.b-c_d"));
});

// Scenario "Large integer", and the other codes.
test("results decode like captures", async () => {
  assert.equal((await call([], json(["i", "9007199254740993"]))).result, 9007199254740993n);
  assert.ok(Number.isNaN((await call([], json(["f", "NaN"]))).result));
  assert.ok(Object.is((await call([], json(["f", "-0"]))).result, -0));
  assert.equal((await call([], json(["t", "<b>"]))).result, "<b>");
  assert.equal((await call([], json(["b", false]))).result, false);
});

// Scenario "Panic on the server", browser side.
test("a failed call is reported, stops its handler, and other handlers work", async (t) => {
  const errors = captureErrors(t);
  const { fetch } = fakeFetch(() => [500, "text/plain", "500 internal server error"]);
  const { button, plus, doc } = counterPage();
  const { signals } = start(doc, table, { fetch });
  button.dispatch("click");
  await settle();
  assert.equal(signals.get("0").get(), 21n, "the statement after the call did not run");
  assert.equal(errors.length, 1);
  assert.equal(errors[0][0], "templstack: handler c.0 failed");
  assert.match(errors[0][1].message, /procedure math\.double failed: status 500/);
  plus.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "21|1");
});

test("network failures and malformed responses are reported", async (t) => {
  const errors = captureErrors(t);
  const cases = [
    [200, "application/json", "not json"],
    [200, "application/json", "[\"i\"]"],
    [200, "application/json", "[\"x\", \"1\"]"],
    [200, "application/json", "[\"i\", 1]"],
    [204, "application/json", ""],
  ];
  for (const answer of cases) await call([], answer);
  const { fetch } = fakeFetch((request) => void request.fail(new TypeError("Failed to fetch")));
  const t2 = { c: [[(p) => async () => { await p.call(); }, "p"]] };
  const button = h("button", { ...on("click", "c.0", ["p"]) });
  start(makeDocument(button), t2, { fetch });
  button.dispatch("click");
  await settle();
  await call([new Map()], json(["b", true]));
  const messages = errors.map(([, error]) => error.message);
  assert.equal(messages.length, 7);
  for (const message of messages.slice(0, 5)) assert.match(message, /^procedure p failed: malformed response with status 20[04]$/);
  assert.equal(messages[5], "procedure p failed: network error");
  assert.equal(messages[6], "procedure p failed: argument 1: cannot send a value of type object");
});

// Scenario "Page stays usable".
test("other handlers run while a handler waits for a procedure", async () => {
  const { fetch, requests } = fakeFetch();
  const { button, plus, doc } = counterPage();
  const { signals } = start(doc, table, { fetch });
  button.dispatch("click");
  plus.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "21|1");
  requests[0].respond(...json(["i", "42"]));
  await settle();
  assert.equal(signals.get("0").get(), 42n);
  assert.equal(doc.textContent, "42|1");
});

test("the event stays what it was while the handler awaits", async () => {
  let seen;
  const t = {
    c: [
      [(name) => name.get(), "s"],
      [(name, p) => async (e) => { name.set("rewritten"); await p.call(); seen = e.value(); }, "sp"],
    ],
  };
  const { fetch, requests } = fakeFetch();
  const input = h("input", {
    value: "",
    ...bound("value", "c.0", [[0, "t", ""]]),
    ...on("input", "c.1", [[0, "t", ""], "p"]),
  });
  start(makeDocument(input), t, { fetch });
  input.typeInto("typed", 5);
  await settle();
  assert.equal(input.value, "rewritten", "the binding rewrote the input meanwhile");
  requests[0].respond(...json(["b", true]));
  await settle();
  assert.equal(seen, "typed");
});

// null is no bad capture: the zero procedure (wire.zeroHandles.test.mjs).
test("a bad procedure capture is reported and skipped", (t) => {
  const errors = captureErrors(t);
  const t2 = { c: [[(p) => () => p, "p"]] };
  for (const name of ["", 1]) start(makeDocument(h("b", { ...on("click", "c.0", [name]) })), t2);
  assert.equal(errors.length, 2);
  for (const [message] of errors) assert.equal(message, "templstack: binding c.0 skipped");
});
