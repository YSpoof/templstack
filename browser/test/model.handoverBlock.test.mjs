// A debounced field inside a block that renders again in the browser while
// the field's write waits: the field's new binding takes the write over,
// and the block's new effect is called once with what was typed.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected
import { parsing } from "./blockFake.mjs";

const saved = [];
const table = {
  b: [
    // b.0: a field bound to text with a debounce, a label that reads other
    // (the block renders again when it changes), and an effect that saves
    // text.
    [(text, other) => (b) => `<input${b.bind("value", text, null, "debounce:400")}><span>${b.esc(other.get())}</span>${b.effect("b.1", "b.2", [text], [])}`, ["st", "st"]],
    [(text) => text.get(), ["st"]], // b.1
    [() => (v) => saved.push(v), []], // b.2
  ],
};

test("a block rendered again inside the debounce: the effect is called once, with the typed text", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const main = h("main", {}, comment('ts% b.0 [[1,"t","old"],[2,"t","x"]]'), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("2").set("y"); // the block renders its content in the browser
  await settle();
  const el = doc.querySelector("input");
  doc.activeElement = el;
  el.typeInto("new", 3);
  t.mock.timers.tick(100);
  owner.signals.get("2").set("z"); // rendered again inside the wait
  await settle();
  assert.equal(doc.querySelector("input"), el, "the morph keeps the field");
  assert.equal(el.value, "new");
  assert.deepEqual(saved, []);
  t.mock.timers.tick(300);
  await settle();
  assert.deepEqual(saved, ["new"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["new"]);
});
