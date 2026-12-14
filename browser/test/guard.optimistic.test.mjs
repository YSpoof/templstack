// The leave guard reads what a signal shows (add-optimistic): a guess makes
// it ask, and it stops asking when the guess is taken back.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { guardMessage } from "../guard.js";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";

const answer = Promise.withResolvers();
const table = {
  a: [
    [(dirty) => dirty.get(), "s"], // ConfirmLeave(dirty.Get(), "Leave?")
    // func() { dirty.SetOptimistic(true); dirty.Set(save.Call()) }, awaiting answer
    [(dirty) => async (e$, run$) => { dirty.optimistic(true, run$); dirty.set(await answer.promise); }, "s"],
  ],
};

test("a guess makes the leave guard ask, and taking it back stops it", async () => {
  const dirty = [0, "b", false];
  const button = h("button", on("click", "a.1", [dirty]));
  const form = h("form", { "data-ts-a.0": `g leave ${JSON.stringify([dirty, "Leave?"])}` }, button);
  const doc = makeDocument(h("html", {}, h("body", {}, form)));
  const window = withWindow(doc, "https://site.test/a");
  const owner = start(doc, table);
  assert.equal(guardMessage(doc), null);
  button.dispatch("click");
  await settle();
  assert.equal(guardMessage(doc), "Leave?");
  assert.equal(window.listenerCount("beforeunload"), 1);
  answer.reject(new Error("status 500"));
  await settle();
  await settle();
  assert.equal(guardMessage(doc), null);
  assert.equal(window.listenerCount("beforeunload"), 0);
  owner.dispose();
});
