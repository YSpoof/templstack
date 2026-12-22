// Reads that wait for a resource outside a binding (add-resources): a leave
// guard keeps its last value, a handler and a ui.After function that read
// a derived value still waiting are stopped with one warning and ask for
// the value, an Effect counts a wait after its own write as a change, and
// an Effect's first value is its start value whether it came from the page
// or from an answer.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import { guardMessage } from "../guard.js";
import { comment, h } from "./fakeDom.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, click, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const stats = "site.stats";

// captureWarnings replaces console.warn for the rest of the test.
const captureWarnings = (t) => {
  const calls = [];
  const original = console.warn;
  console.warn = (...args) => calls.push(args);
  t.after(() => {
    console.warn = original;
  });
  return calls;
};

test("a leave guard whose condition waits for a resource keeps its last value", async (t) => {
  const p0 = page0();
  const form = h("form", { "data-ts-c.16": `g leave ${JSON.stringify([posts, p0, "Leave?"])}` });
  const p = resourcePage(t, () => [form, button("c.13", [p0])], { r: [[posts, ["1"], "t", "dirty"]] });
  await flush();
  assert.equal(guardMessage(p.doc), "Leave?");
  click(p);
  await flush();
  assert.equal(guardMessage(p.doc), "Leave?", "waiting: the guard stays on");
  respond(p.resources()[0], item("clean"));
  await flush();
  assert.equal(guardMessage(p.doc), null);
  assert.deepEqual(p.errors, []);
});

test("a leave guard that never had a value guards nothing", async (t) => {
  const form = h("form", { "data-ts-c.16": `g leave ${JSON.stringify([posts, page0(), "Leave?"])}` });
  const p = resourcePage(t, () => [form]);
  await flush();
  assert.equal(guardMessage(p.doc), null);
});

test("a handler that reads a derived value still waiting is stopped with one warning, and asks for the value", async (t) => {
  const warnings = captureWarnings(t);
  const derived = [1, "=", "c.8", [posts, page0()]];
  const p = resourcePage(t, () => [button("c.10", [derived])]);
  click(p);
  await flush();
  click(p);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"]]], "asked for although nothing shows it");
  assert.equal(warnings.length, 1);
  assert.match(warnings[0][0], /handler c\.10 stopped: a value it read is still waiting for a resource/);
  respond(p.resources()[0], item("one"));
  await flush();
  click(p);
  await flush();
  assert.deepEqual([seen, p.errors], [["one!"], []]);
});

test("a ui.After function that reads a derived value still waiting warns, not fails, and asks for it", async (t) => {
  clock(t, { apis: ["setTimeout"] });
  const warnings = captureWarnings(t);
  const derived = [1, "=", "c.8", [posts, page0()]];
  const p = resourcePage(t, () => [button("c.17", [derived])]);
  click(p);
  mock.timers.tick(100);
  await flush();
  assert.deepEqual([p.errors, warnings.length, p.resources().length], [[], 1, 1]);
  assert.match(warnings[0][0], /the function of ui\.After stopped/);
});

test("an Effect whose own write makes its value wait counts it as its own change, and is slowed", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const p0 = page0();
  const p = resourcePage(t, () => [comment(`ts! c.0 c.13 ${JSON.stringify([[posts, p0], [p0]])}`), button("c.13", [p0])], { r: [[posts, ["1"], "t", "v1"]] });
  click(p);
  await flush();
  for (let i = 0; i < 110 && p.resources().length > i; i++) {
    respond(p.resources()[i], item(`v${i + 2}`));
    await flush();
  }
  assert.ok(p.errors.some(([message]) => /keeps changing the value it watches/.test(message)), "the brake engaged");
  assert.ok(p.resources().length < 110, `${p.resources().length} requests: slowed to one per second`);
});

// effectPage binds an Effect on stats, whose function records each value,
// and a button that refreshes stats.
const effectPage = (t, data) => resourcePage(t, () => [comment(`ts! c.11 c.12 ${JSON.stringify([[stats], []])}`), button("c.5", [stats])], data);

test("an Effect's first value from the page is its start value: no call", async (t) => {
  const p = effectPage(t, { r: [[stats, [], "t", "a"]] });
  await flush();
  assert.deepEqual([seen, p.resources().length], [[], 0]);
  click(p);
  await flush();
  respond(p.resources()[0], item("b"));
  await flush();
  assert.deepEqual(seen, [["applied", "b"]]);
});

test("an Effect's first value from an answer is its start value too: no call", async (t) => {
  const p = effectPage(t);
  await flush();
  respond(p.resources()[0], item("a"));
  await flush();
  assert.deepEqual(seen, [], "no call for the first value");
  click(p);
  await flush();
  respond(p.resources()[1], item("b"));
  await flush();
  assert.deepEqual([seen, p.errors], [[["applied", "b"]], []]);
});

test("a text still shows its value while the derived value it reads waits", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.7", [[1, "=", "c.8", [posts, p0]]], "one!"), button("c.13", [p0])], { r: [[posts, ["1"], "t", "one"]] });
  click(p);
  await flush();
  assert.deepEqual([p.texts(), p.errors], [["one!"], []]);
});
