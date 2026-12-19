// A navigation in place that starts while a debounced field of the page
// region holds a write back: the write is made when the navigation begins,
// so the region's effect that saves it is called before the region leaves
// (no blur: ui.Go from a timer, back or forward).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { comment, h } from "./fakeDom.mjs";
import { settle, setup, table } from "./navigateRegionFake.mjs";

const saved = [];
table.e5 = [
  [(s) => s.get(), "s"], // e5.0
  [() => (v) => saved.push(v), ""], // e5.1
];

const effectComment = (compute, apply, computeCaptures, applyCaptures) =>
  comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);

// extra puts into the region a field bound to "0:2" with a debounce and an
// effect that saves it.
const extra = () => {
  const name = ["0:2", "t", "old"];
  return {
    region: [h("input", { id: "name", "data-ts-model": `${JSON.stringify([name])} debounce:400` }), effectComment("e5.0", "e5.1", [name], [])],
  };
};

test("a navigation in place inside the debounce: the region's effect is called once with the typed text", async (t) => {
  saved.length = 0;
  const s = await setup(t, { extra });
  const field = s.doc.getElementById("name");
  s.doc.activeElement = field;
  field.typeInto("new", 3);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual(saved, ["new"]);
  await sleep(450);
  assert.deepEqual(saved, ["new"], "once");
});
