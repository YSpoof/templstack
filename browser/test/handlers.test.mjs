// listenOwned (browser/handlers.js) with an owner whose registrations can be
// counted.
import { test } from "node:test";
import assert from "node:assert/strict";
import { listenOwned } from "../handlers.js";
import { h } from "./fakeDom.mjs";

// countingOwner keeps its cleanups in a set, as createOwner does, and
// returns the function that takes one back.
const countingOwner = () => {
  const cleanups = new Set();
  return {
    disposed: false,
    cleanups,
    onDispose(fn) {
      cleanups.add(fn);
      return () => cleanups.delete(fn);
    },
  };
};

// once removes its listener early: the owner no longer holds its remover,
// which would otherwise stay until the part of the page goes.
test("removing a listener early takes its cleanup back from the owner", () => {
  const owner = countingOwner();
  const el = h("button");
  const remove = listenOwned(el, ["click"], () => {}, owner);
  assert.equal(owner.cleanups.size, 1);
  remove();
  assert.equal(owner.cleanups.size, 0);
  assert.equal(el.listenerCount("click"), 0);
});
