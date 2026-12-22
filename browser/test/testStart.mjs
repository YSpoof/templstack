// Helpers of the runtime tests.
//
// start for tests: binds root as runtime.js start does, after rewriting its
// markers into the token form the server writes (withToken), with the page's
// token testToken. A test that passes options.token itself gets the runtime's
// start unchanged: it builds its markers as it needs them.
import { afterEach } from "node:test";
import { start as startRuntime } from "../runtime.js";
import { comment, testToken, withToken } from "./fakeDom.mjs";

let started = null; // the pages started since the last test ended, with releaseEach

/**
 * releaseEach makes the calling test file release, after each of its
 * tests, every page started through start, through the runtime's own
 * release: a request a test left unanswered then keeps no timer (its time
 * limit) running once the file's tests are done.
 */
export const releaseEach = () => {
  started = [];
  afterEach(() => {
    for (const owner of started.splice(0)) owner?.dispose();
  });
};

export const start = (root, table, options = {}) => {
  const owner = startOwn(root, table, options);
  started?.push(owner);
  return owner;
};

const startOwn = (root, table, options) => {
  if (Object.hasOwn(options, "token")) return startRuntime(root, table, options);
  withToken(root);
  // Shard content parsed later for this document is rewritten too.
  const doc = root.nodeType === 9 ? root : root.ownerDocument;
  if (doc) doc.markerToken = testToken;
  return startRuntime(root, table, { ...options, token: testToken });
};

/**
 * captureErrors replaces console.error for the rest of the test and returns
 * the captured calls.
 */
export const captureErrors = (t) => {
  const calls = [];
  const original = console.error;
  console.error = (...args) => calls.push(args);
  t.after(() => {
    console.error = original;
  });
  return calls;
};

/**
 * owner is a part of the page that bindings belong to: dispose runs what they
 * registered.
 */
export const owner = () => {
  const stops = [];
  return {
    onDispose: (fn) => {
      stops.push(fn);
      return () => {};
    },
    dispose: () => stops.splice(0).forEach((fn) => fn()),
  };
};

/**
 * reactive returns the nodes of a reactive text: start comment, text, end.
 */
export const reactive = (ref, payload, ...text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), ...text, comment("/ts$")];
