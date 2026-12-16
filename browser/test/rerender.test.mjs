// rerender.js: the region's new owner is its owner even when binding the
// new content throws, so the next render again disposes what the failed
// bind had set up.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { rerender } from "../rerender.js";
import { createOwner, effect, liveEffects, signal } from "../reactive.js";

test("a bind that throws leaves its owner to the next render again", () => {
  const start = comment("start");
  const end = comment("end");
  makeDocument(h("main", {}, start, end));
  const signals = new Map();
  const ctx = { signals, owner: createOwner(signals) };
  const s = signal(0);
  const before = liveEffects();
  let content = createOwner(signals, ctx.owner);
  const render = (bind) => {
    try {
      rerender({ start, end, nodes: [], fresh: () => [], content, ctx, label: "test", options: {}, adopt: (owner) => (content = owner), bind });
    } catch {
      // The bind's failure is the caller's to report.
    }
  };
  render((owner) => {
    const stop = effect(() => s.get());
    owner.onDispose(stop);
    throw new Error("bind failed");
  });
  assert.equal(liveEffects(), before + 1);
  render(() => {});
  assert.equal(liveEffects(), before, "the failed bind's effect was disposed");
  ctx.owner.dispose();
});
