// A shard's answer that changes the page waits while a pointer is held on
// something inside or after the shard, without a listener of
// templstack:beforeshard (shardHold.js, press.js). What a press is: press.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { flush, shard, tick, withClock } from "./liveFake.mjs";
import { holdLimit } from "../shardHold.js";

const probe = {};
const table = {
  a: [
    [(s) => ((probe.shard = s), s.pending() ? "busy" : "idle"), "h"], // a.0: the shard's state
    [(q) => () => q.set("clicked"), "s"], // a.1: a click that writes the shard's argument
  ],
};

// pressPage binds shard "list" of signal 0, which holds a button and an inner
// shard "inner" with one of its own, a button before it and one after it; every request
// waits for its answer. log records the framework's events.
const pressPage = (t) => {
  withClock(t);
  const { fetch, requests } = fakeFetch(() => null);
  const inside = h("button", { id: "in", ...on("click", "a.1", [[0, "t", ""]]) });
  const nested = h("button", { id: "nested" });
  const [before, after] = [h("button", { id: "before" }), h("button", { id: "after" })];
  const doc = makeDocument(
    ...reactive("a.0", ["list"], "idle"),
    before,
    ...shard("list", "1", [], [[0, "t", ""]], h("p", {}, "old"), inside, ...shard("inner", "2", [], [[1, "t", ""]], nested)),
    after,
  );
  for (const text of ["new", "newer"]) doc.fragments.set(`<${text}>`, () => [h("p", {}, text)]);
  const log = [];
  for (const type of ["beforeshard", "shard"]) doc.addEventListener(`templstack:${type}`, (e) => log.push(`${type} ${e.detail.name}`));
  const owner = start(doc, table, { fetch });
  const send = (type, target, more = {}) => doc.dispatchEvent({ type, target, pointerId: 1, pointerType: "mouse", button: 0, ...more });
  const answer = async (signal, value, text) => {
    owner.signals.get(signal).set(value);
    await flush();
    requests.at(-1).respond(200, "text/html; charset=utf-8", text);
    await flush();
  };
  return { doc, owner, requests, log, inside, nested, before, after, send, answer, shows: () => doc.querySelector("p")?.textContent };
};

test("the answer waits, pending, for the release of a press inside the shard, and comes after its click", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  await page.answer("0", "go", "<new>");
  await tick(1000);
  assert.deepEqual([page.log, page.shows(), probe.shard.pending()], [["beforeshard list"], "old", true]);
  page.send("pointerup", page.inside);
  for (let i = 0; i < 50; i++) await null;
  assert.equal(page.shows(), "old", "not in a microtask of the release");
  await flush();
  assert.deepEqual([page.log, page.shows(), probe.shard.pending()], [["beforeshard list", "shard list"], "new", false]);
});

for (const [where, signal, log] of [
  ["before", "0", ["beforeshard list", "shard list"]],
  ["inside", "1", ["beforeshard inner", "shard inner"]],
]) {
  test(`a press ${where === "before" ? "before the shard" : "in the shard around it, before it,"} holds nothing`, async (t) => {
    const page = pressPage(t);
    page.send("pointerdown", page[where]);
    await page.answer(signal, "go", "<new>");
    assert.deepEqual(page.log, log);
  });
}

test("a press in an inner shard holds the answer of the shard around it", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.nested);
  await page.answer("0", "go", "<new>");
  assert.deepEqual([page.log, page.shows()], [["beforeshard list"], "old"]);
  page.send("pointerup", page.nested);
  await flush();
  assert.equal(page.shows(), "new");
});

test("a press after the shard, which its answer would move, holds the answer", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.after);
  await page.answer("0", "go", "<new>");
  assert.deepEqual([page.log, page.shows()], [["beforeshard list"], "old"]);
  page.send("pointerup", page.after);
  await flush();
  assert.deepEqual([page.log, page.shows()], [["beforeshard list", "shard list"], "new"]);
});

test("a press never let go holds an answer for 5 seconds", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  await page.answer("0", "go", "<new>");
  await tick(holdLimit - 1);
  assert.equal(page.shows(), "old");
  await tick(1);
  assert.equal(page.shows(), "new");
});

test("a press holds no answer 10 seconds after it began", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  await tick(8000);
  await page.answer("0", "go", "<new>");
  await tick(1999);
  assert.equal(page.shows(), "old");
  await tick(1);
  assert.equal(page.shows(), "new");
});

test("a press begun while the answer waits is waited for too, within the same 5 seconds", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  await page.answer("0", "go", "<new>");
  await tick(3000);
  page.send("pointerup", page.inside);
  page.send("pointerdown", page.inside);
  await tick(1999);
  assert.equal(page.shows(), "old");
  await tick(1);
  assert.equal(page.shows(), "new");
});

test("a listener's hold and a press share the 5 seconds, and each is waited for", async (t) => {
  const page = pressPage(t);
  const wait = Promise.withResolvers();
  page.doc.addEventListener("templstack:beforeshard", (e) => e.detail.hold(wait.promise));
  await page.answer("0", "go", "<new>");
  page.send("pointerdown", page.inside);
  await tick(2000);
  wait.resolve();
  await flush();
  assert.equal(page.shows(), "old", "the press that began under the hold");
  await tick(holdLimit - 2000);
  assert.equal(page.shows(), "new");
});

test("a pressed element that left the page holds nothing", async (t) => {
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  page.inside.parentNode.removeChild(page.inside);
  await page.answer("0", "go", "<new>");
  assert.equal(page.shows(), "new");
});

test("a click that writes the argument drops the held answer for its own", async (t) => {
  const errors = captureErrors(t);
  const page = pressPage(t);
  page.send("pointerdown", page.inside);
  await page.answer("0", "go", "<new>");
  page.send("pointerup", page.inside);
  page.inside.dispatch("click");
  await flush();
  assert.deepEqual([page.log, page.shows(), page.requests.length, probe.shard.pending()], [["beforeshard list"], "old", 2, true]);
  page.requests[1].respond(200, "text/html; charset=utf-8", "<newer>");
  await flush();
  assert.deepEqual([page.log, page.shows()], [["beforeshard list", "beforeshard list", "shard list"], "newer"]);
  assert.deepEqual(errors, []);
});

test("an answer equal to the last, and one of an instance that left the page, wait for nothing", async (t) => {
  const errors = captureErrors(t);
  const page = pressPage(t);
  await page.answer("0", "go", "<new>");
  page.send("pointerdown", page.doc.querySelector("p"));
  await page.answer("0", "again", "<new>");
  assert.deepEqual(page.log, ["beforeshard list", "shard list", "shard list"]);
  await page.answer("0", "more", "<newer>");
  assert.equal(page.shows(), "new", "held");
  page.owner.dispose();
  page.send("pointerup", page.doc.querySelector("p"));
  await flush();
  assert.deepEqual([page.shows(), errors], ["new", []]);
});
