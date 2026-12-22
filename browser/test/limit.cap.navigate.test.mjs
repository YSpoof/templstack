// A navigation in place is never capped (limit.cap.test.mjs): its own wait
// (navigatePending.js prepareLimit) is not a request limit the page sees as
// a timeout, so a destination whose code module takes longer than a test's
// cap still shows in place, and loads as a document only past its own limit.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { capLimits } from "../policy.js";
import { prepareLimit } from "../navigatePending.js";
import { installCode } from "../code.js";
import { clock } from "./taskEnd.mjs";
import { comment } from "./fakeDom.mjs";
import { quiet, setup } from "./navigateHistoryFake.mjs";
import { tokens } from "./navigateApiFake.mjs";

const flush = async () => {
  for (let i = 0; i < 20; i++) await setImmediate();
};

const moduleA = `code-${"a".repeat(24)}.js`;
const token = "BBBBBBBBBBBBBBBBBBBBBBBBBB";

// slowCode makes the page "/b" name moduleA, whose import settles when
// resolve() is called.
const slowCode = (t, doc) => {
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const next = new DOMParser().parseFromString(text);
      if (text === "/b") {
        next.querySelector("script").setAttribute("data-templstack-token", tokens[text] ?? token);
        next.body.appendChild(comment(`ts= ${tokens[text] ?? token} {"m":["${moduleA}"]}`));
      }
      return next;
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
  const held = Promise.withResolvers();
  installCode(doc, {}, () => held.promise);
  return { resolve: () => held.resolve({ default: {} }) };
};

test("a navigation slower than the cap completes in place; only its own limit loads the document", async (t) => {
  quiet(t);
  clock(t);
  capLimits(250);
  t.after(() => capLimits(null));
  const s = await setup(t, "/a", {});
  const code = slowCode(t, s.doc);
  s.click("to/b");
  await flush();
  mock.timers.tick(1000);
  await flush();
  assert.deepEqual(s.window.loads, [], "past the cap, still waiting in place");
  code.resolve();
  await flush();
  assert.equal(s.path(), "/b", "shown in place");
  mock.timers.tick(prepareLimit);
  await flush();
  assert.deepEqual(s.window.loads, []);
});

test("a navigation whose module never loads loads the document at its own limit, not the cap", async (t) => {
  quiet(t);
  clock(t);
  capLimits(250);
  t.after(() => capLimits(null));
  const s = await setup(t, "/a", {});
  slowCode(t, s.doc);
  s.click("to/b");
  await flush();
  mock.timers.tick(prepareLimit - 1);
  await flush();
  assert.deepEqual(s.window.loads, []);
  mock.timers.tick(1);
  await flush();
  assert.equal(s.window.loads.length, 1);
});
