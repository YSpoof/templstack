// A navigation that changes a render key and stays on the page keeps the
// page region's State (docs/urlstate.md, "Render keys"), under both
// drivers, on a page the server rendered: a pager link keeps the counter
// and the open bool, and their bindings show the kept values; a link that
// changes q starts the draft, seeded from q, again; back and forward keep
// and start again by the same rule; a navigation to another page and back
// starts fresh; when the region's States moved (a State under a condition)
// every State from the first that differs starts again, said once in
// development; no effect runs for a kept or a started-again value.
import { test } from "node:test";
import assert from "node:assert/strict";
import { queryWriteDelay } from "../urlState.js";
import { settle } from "./navigateRegionFake.mjs";
import { api, effects, history, region, shown } from "./keepStatePages.mjs";

/** errorsOf collects console.error's calls for the test. */
const errorsOf = (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = original));
  return errors;
};

for (const [name, open] of [
  ["History", (t) => history(t, region)],
  ["Navigation API", (t) => api(t, region)],
]) {
  test(`${name}: a render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`, async (t) => {
    const errors = errorsOf(t);
    const s = await open(t);
    const step = async (act) => {
      await act();
      await settle();
      return shown(s.doc);
    };
    assert.equal(shown(s.doc), "0 false  1");
    assert.equal(await step(() => s.doc.getElementById("stInc").dispatch("click")), "1 false  1");
    assert.equal(await step(() => s.doc.getElementById("stToggle").dispatch("click")), "1 true  1");
    assert.deepEqual(effects(), ["effect count 1"]);
    assert.equal(await step(() => s.go("p2")), "1 true  2", "a pager link keeps both");
    assert.equal(await step(() => s.go("p3")), "1 true  3");
    assert.equal(await step(() => s.go("qe")), "1 true e 1", "q changed: the draft starts again from it");
    assert.equal(await step(() => s.back()), "1 true  3", "back: q changed again");
    assert.equal(await step(() => s.forward()), "1 true e 1");
    assert.deepEqual(effects(), ["effect count 1"], "no effect for a kept or a started-again value");
    assert.equal(await step(() => s.doc.getElementById("stInc").dispatch("click")), "2 true e 1");
    assert.deepEqual(effects(), ["effect count 1", "effect count 2"], "the effects of the new region run on a change");
    assert.equal(await step(() => s.go("other")), "0 false  2", "another page: fresh");
    assert.equal(await step(() => s.back()), "0 false e 1", "and back: fresh");
    assert.deepEqual(errors, []);
  });

  test(`${name}: when the region's States moved every State from the first that differs starts again, said once in development`, async (t) => {
    const errors = errorsOf(t);
    const s = await open(t);
    const step = async (act) => {
      await act();
      await settle();
      return shown(s.doc);
    };
    await step(() => s.doc.getElementById("stInc").dispatch("click"));
    assert.equal(await step(() => s.go("p5")), "0 false  5", "a State came before the others: every State from it starts again");
    await step(() => s.doc.getElementById("stInc").dispatch("click"));
    assert.equal(await step(() => s.go("p6")), "0 false  6", "and went");
    assert.equal(errors.length, 1, errors.join("\n"));
    assert.match(errors[0], /templstack: the State 0:\d+ of the page \/a is the first that differs .*a State declared under a condition/);
    await step(() => s.doc.getElementById("stInc").dispatch("click"));
    assert.equal(await step(() => s.go("p2")), "1 false  2", "the same States again: kept");
  });

  test(`${name}: a State seeded from a peeked render key starts again when that key changes, and is kept when another does`, async (t) => {
    const s = await open(t);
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

  test(`${name}: after a write of a render key to the address, a link back to the rendered value is a render-key navigation`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const s = await open(t);
    const step = async (act) => {
      await act();
      await settle();
      t.mock.timers.tick(queryWriteDelay + 1000);
      await settle();
      return shown(s.doc);
    };
    assert.equal(await step(() => s.doc.getElementById("stInc").dispatch("click")), "1 false  1");
    assert.equal(await step(() => s.doc.getElementById("stSetPage").dispatch("click")), "1 false  2", "page.Set(2): the address is written, nothing rendered");
    assert.equal(new URL(s.window.location.href).searchParams.get("page"), "2");
    assert.equal(await step(() => s.go("p1")), "1 false  1", "page changed from the written 2: the counter is kept");
  });
}
