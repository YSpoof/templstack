// Waiting without await (add-resources): a read of a resource without a
// value throws a NotYet (reactive.js); every kind of binding stops silently,
// keeps what it shows, and runs again when the answer lands, and any other
// error is reported as before.
import { test } from "node:test";
import assert from "node:assert/strict";
import { NotYet, computed, effect, isNotYet, signal } from "../reactive.js";
import { observed } from "../reactiveReads.js";
import { comment, h } from "./fakeDom.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { captureErrors } from "./testStart.mjs";
import { button, item, page0, posts, resourcePage, respond, seen, text } from "./resourceFake.mjs";

const filled = { r: [[posts, ["1"], "t", "first"]] };

// wait throws a NotYet, as a read of a resource without a value does.
const wait = () => {
  throw new NotYet(() => {});
};

// waiter returns a read that waits until land(value).
const waiter = () => {
  const cell = signal(null);
  return { read: () => cell.get() ?? wait(), land: (v) => cell.set(v), cell };
};

test("an effect that throws a NotYet logs nothing and runs again when the value lands", async (t) => {
  const errors = captureErrors(t);
  const w = waiter();
  const runs = [];
  effect(() => runs.push(w.read()));
  assert.deepEqual(runs, []);
  w.land("x");
  await flush();
  assert.deepEqual([runs, errors], [["x"], []]);
});

test("a computed read before its first value throws its NotYet to its reader", async (t) => {
  const errors = captureErrors(t);
  const w = waiter();
  const c = computed(() => `${w.read()}!`);
  assert.throws(() => c.get(), isNotYet);
  const runs = [];
  effect(() => runs.push(c.get()));
  w.land("x");
  await flush();
  assert.deepEqual([runs, errors], [["x!"], []]);
});

test("a computed with a value keeps it while it waits", async (t) => {
  const errors = captureErrors(t);
  const key = signal("a");
  const cells = { a: signal("A"), b: signal(null) };
  const c = computed(() => cells[key.get()].get() ?? wait());
  const runs = [];
  effect(() => runs.push(c.get()));
  key.set("b");
  await flush();
  assert.deepEqual(runs, ["A"], "no run: the value stays");
  assert.equal(c.get(), "A");
  cells.b.set("B");
  await flush();
  assert.deepEqual([runs, errors], [["A", "B"], []]);
});

test("other errors are reported as before", async (t) => {
  const errors = captureErrors(t);
  effect(() => {
    throw new Error("boom");
  }, "e");
  computed(() => {
    throw new Error("bang");
  }, "c").get();
  assert.deepEqual(errors.map(([message]) => message), ["templstack: e failed", "templstack: c failed"]);
});

test("observed follows live effects, also through computeds, and not a computed nothing reads", () => {
  const s = signal(1);
  const c = computed(() => s.get());
  assert.equal(observed(s), false);
  c.get();
  assert.equal(observed(s), false, "a computed nobody reads");
  const stop = effect(() => c.get());
  assert.equal(observed(s), true);
  stop();
  assert.equal(observed(s), false);
});

// A page whose bindings of each kind read posts at page 1 (from the table),
// then page 2, which has no value until its answer lands.
const kinds = (t) => {
  const p0 = page0();
  const attribute = h("a", { "data-ts-c.0": `b title ${JSON.stringify([posts, p0])}`, title: "first" });
  const toggle = h("i", { "data-ts-c.6": `c shown ${JSON.stringify([posts, p0])}`, class: "shown" });
  const derived = [1, "=", "c.8", [posts, p0]];
  const p = resourcePage(
    t,
    () => [
      text("c.0", [posts, p0], "first"),
      text("c.7", [derived], "first!"),
      attribute,
      toggle,
      comment(`ts! c.0 c.12 ${JSON.stringify([[posts, p0], []])}`),
      button("c.13", [p0]),
    ],
    filled,
  );
  return { ...p, attribute, toggle };
};

test("every binding kind keeps what it shows while it waits, silently, and updates on landing", async (t) => {
  const p = kinds(t);
  p.html.querySelectorAll("button")[0].dispatch("click");
  await flush();
  assert.equal(p.resources().length, 1);
  assert.deepEqual(p.texts(), ["first", "first!"], "texts kept, no undefined");
  assert.deepEqual([p.attribute.getAttribute("title"), p.toggle.getAttribute("class"), seen], ["first", "shown", []]);
  respond(p.resources()[0], item("second"));
  await flush();
  assert.deepEqual(p.texts(), ["second", "second!"]);
  assert.deepEqual([p.attribute.getAttribute("title"), p.toggle.getAttribute("class"), seen], ["second", "shown", [["applied", "second"]]]);
  respond(p.resources()[0], item("")); // answered twice: ignored
  await flush();
  assert.equal(p.attribute.getAttribute("title"), "second");
  assert.deepEqual([p.errors, p.failures], [[], []]);
});

test("a class toggle reading a value that lands empty is removed", async (t) => {
  const p = kinds(t);
  p.html.querySelectorAll("button")[0].dispatch("click");
  await flush();
  respond(p.resources()[0], item(""));
  await flush();
  assert.equal((p.toggle.getAttribute("class") ?? "").includes("shown"), false);
  assert.deepEqual(p.errors, []);
});

test("a derived value with no value yet makes its text wait, not show undefined", async (t) => {
  // No table: the server's render without one; nothing is cached.
  const derived = [1, "=", "c.8", [posts, page0()]];
  const p = resourcePage(t, () => [text("c.7", [derived], "first!")]);
  await flush();
  assert.deepEqual([p.texts(), p.resources().length], [["first!"], 1]);
  respond(p.resources()[0], item("first"));
  await flush();
  assert.deepEqual([p.texts(), p.errors], [["first!"], []]);
});
