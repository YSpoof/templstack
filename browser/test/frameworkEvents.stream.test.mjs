// Failure handlers and a stream declared with ui.Restart
// (add-framework-event-handlers, add-lasting-streams): a failure handler
// runs when, and only when, templstack:error is dispatched: once per run of
// failures, none for the quiet restart after a ["shutdown"] frame.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { trigger } from "./frameworkEventsFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

let handled = [];
const table = {
  c: [
    [(s) => async () => { await s.each((r) => {}); }, "p"], // c.0: a click reads the stream
    [() => (f) => { handled.push(f.Reason); }, ""], // c.1: a failure handler
  ],
};

// page binds a button that reads the restarting stream feed, and a
// failure handler; events are the reasons of templstack:error.
const page = (t) => {
  mock.timers.enable({ apis: ["setTimeout", "Date"] });
  t.mock.method(Math, "random", () => 0);
  t.after(() => mock.timers.reset());
  captureErrors(t);
  handled = [];
  const { fetch, requests } = streamFetch();
  const entry = ["feed", "latest", "restart"];
  const button = h("button", on("click", "c.0", [entry]));
  const doc = makeDocument(h("html", {}, h("body", {}, button, h("ol", trigger("failure", "c.1")))));
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail.reason));
  start(doc, table, { fetch });
  button.dispatch("click");
  return { requests, events };
};

const fail = async (p, status) => {
  p.requests.at(-1).respond(status, "text/plain");
  await flush();
};

const open = async (p) => {
  p.requests.at(-1).respond(200);
  p.requests.at(-1).send(`${JSON.stringify(["value", "t", "x"])}\n`);
  await flush();
};

test("a restarting stream runs the failure handlers once per run of failures", async (t) => {
  const p = page(t);
  await flush();
  await fail(p, 503);
  await tick(1000);
  await fail(p, 503);
  await tick(2000);
  assert.deepEqual(handled, ["status 503"], "one run of failures");
  await open(p);
  p.requests.at(-1).send('["fail"]\n');
  await flush();
  assert.deepEqual(handled, ["status 503", "stream failed"], "a new run after the answer opened");
  assert.deepEqual(handled, p.events, "exactly when the event is dispatched");
});

test("the quiet restart after a shutdown frame runs no failure handler", async (t) => {
  const p = page(t);
  await flush();
  await open(p);
  p.requests.at(-1).send('["shutdown"]\n');
  await flush();
  await tick(5000);
  assert.equal(p.requests.length, 2, "restarted");
  assert.deepEqual([handled, p.events], [[], []]);
});
