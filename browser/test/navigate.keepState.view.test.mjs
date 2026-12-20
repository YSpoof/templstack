// A navigation that changes a render key keeps the page region's State on
// a page its view rendered as on one the server rendered
// (navigate.keepState.test.mjs): the view renders from the seeds, then the
// kept values go in before the bind; the draft, seeded from q, starts again
// when q changes; another page starts fresh; a State under a condition keeps
// nothing, said once in development; no effect runs for them.
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { log, settle, setup } from "./navigateViewFake.mjs";
import { effects, keepView, shown } from "./keepStatePages.mjs";

const arrange = async (t, dev = false) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = original));
  const s = await setup(t, { module: keepView, dev, keepState: true });
  const step = async (act) => {
    await act();
    await settle();
    return shown(s.doc);
  };
  const click = (id) => step(() => s.doc.getElementById(id).dispatch("click"));
  const go = (id) => step(() => s.click(id));
  // A first render by the view: the page shown by the server has no States.
  await step(() => follow("/a?page=1"));
  log.length = 0;
  return { ...s, errors, step, click, go };
};

test("a view's render-key navigation keeps the region's State, and starts again a State seeded from a key it changed", async (t) => {
  const s = await arrange(t);
  assert.deepEqual([s.renders, s.errors], [["browser"], []]);
  assert.equal(shown(s.doc), "0 false  1");
  assert.equal(await s.click("stInc"), "1 false  1");
  assert.equal(await s.click("stToggle"), "1 true  1");
  assert.deepEqual(effects(), ["effect count 1"]);
  assert.equal(await s.go("p2"), "1 true  2", "a pager link keeps both");
  assert.equal(await s.go("p3"), "1 true  3");
  assert.equal(await s.go("qe"), "1 true e 1", "q changed: the draft starts again from it");
  assert.equal(await s.step(() => s.window.history.back()), "1 true  3", "back: q changed again");
  assert.equal(await s.step(() => s.window.history.forward()), "1 true e 1");
  assert.deepEqual(effects(), ["effect count 1"], "no effect for a kept or a started-again value");
  assert.equal(await s.click("stInc"), "2 true e 1");
  assert.deepEqual(effects(), ["effect count 1", "effect count 2"]);
  assert.equal(await s.go("other"), "0 false  2", "another page: fresh");
  assert.equal(await s.step(() => s.window.history.back()), "0 false e 1", "and back: fresh");
  assert.deepEqual(s.renders, Array(8).fill("browser"));
  assert.deepEqual(s.errors, []);
});

test("a view's region whose States moved starts every State from the first that differs again, said once in development", async (t) => {
  const s = await arrange(t, true);
  await s.click("stInc");
  assert.equal(await s.go("p5"), "0 false  5", "a State came before the others: every State from it starts again");
  await s.click("stInc");
  assert.equal(await s.go("p6"), "0 false  6", "and went");
  // Development mode's check of the view against the server's page says
  // the fake's server renders it otherwise: not this test's.
  const notes = s.errors.filter((e) => e.includes("is the first that differs"));
  assert.equal(notes.length, 1, s.errors.join("\n"));
  assert.match(notes[0], /templstack: the State 0:\d+ of the page \/a is the first that differs .*a State declared under a condition/);
  await s.click("stInc");
  assert.equal(await s.go("p2"), "1 false  2", "the same States again: kept");
});

test("a view's State seeded from a peeked render key starts again when that key changes, and is kept when another does", async (t) => {
  const s = await arrange(t);
  const peek = async (act) => {
    await act();
    await settle();
    return s.doc.getElementById("stPeek").textContent;
  };
  assert.equal(await peek(() => s.doc.getElementById("stBump").dispatch("click")), "11");
  assert.equal(await peek(() => s.go("p2")), "20", "page changed: started again");
  assert.equal(await peek(() => s.doc.getElementById("stBump").dispatch("click")), "21");
  assert.equal(await peek(() => s.go("q2")), "21", "q alone changed: kept");
});
