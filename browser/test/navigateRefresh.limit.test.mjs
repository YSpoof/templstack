// The time limit of a refresh of the page in place (navigateRefresh.js):
// its fetch and the parse of the page (its view, its code modules) take at
// most navigation's own limit (navigatePending.js prepareLimit); past it
// the page loads as a document, as a navigation's does. A later refresh or
// navigation aborts it silently.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { createRefresh } from "../navigateRefresh.js";
import { prepareLimit } from "../navigatePending.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // the scrolling element
import { flush } from "./liveFake.mjs";
import { clock } from "./taskEnd.mjs";
import { abortListeners, timers } from "./limitFake.mjs";

/**
 * refresher returns createRefresh's refresh of a fake page whose fetch
 * (fetchPage) and parse wait as the test says: hang, a promise that ends
 * only when the refresh's signal aborts; reloads records the document
 * loads it falls back to.
 */
const refresher = (t, { fetchPage, parse = async () => ({}) }) => {
  const doc = makeDocument(h("html", {}, h("body", {})));
  withWindow(doc, "http://localhost/list");
  const reloads = [];
  const shown = [];
  const warned = [];
  t.mock.method(console, "warn", (...args) => warned.push(args));
  const steps = {
    busy: () => false,
    active: () => true,
    begin() {},
    end() {},
    fetchPage,
    parse,
    show: (page) => shown.push(page),
    announce() {},
    reload: (options) => {
      reloads.push(options);
      return true;
    },
  };
  return { ...createRefresh(doc, steps), reloads, shown, warned };
};

const hang = (signal) => {
  const { promise, reject } = Promise.withResolvers();
  signal.addEventListener("abort", () => reject(signal.reason));
  return promise;
};

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

test("a refresh whose fetch hangs loads the page as a document at navigation's limit", async (t) => {
  const clockOf = timers(t);
  const r = refresher(t, { fetchPage: (url, signal) => hang(signal) });
  r.refresh();
  await flush();
  assert.equal(clockOf.live(prepareLimit), 1);
  await tick(prepareLimit - 1);
  assert.deepEqual(r.reloads, []);
  await tick(1);
  assert.deepEqual(r.reloads, [{ ask: true }], "the document loads, after the leave guard's question");
  assert.equal(clockOf.live(prepareLimit), 0);
});

test("a refresh whose parse hangs (its code, its view) loads as a document too", async (t) => {
  timers(t);
  const r = refresher(t, { fetchPage: async () => ({}), parse: () => Promise.withResolvers().promise });
  r.refresh();
  await flush();
  await tick(prepareLimit);
  assert.deepEqual([r.reloads, r.shown], [[{ ask: true }], []]);
});

test("a page fetched and parsed just before the limit is shown and leaves no timer", async (t) => {
  const clockOf = timers(t);
  const page = Promise.withResolvers();
  const r = refresher(t, { fetchPage: () => page.promise });
  r.refresh();
  await flush();
  await tick(prepareLimit - 100);
  page.resolve({});
  await flush();
  assert.equal(r.shown.length, 1);
  assert.equal(clockOf.live(prepareLimit), 0);
  await tick(prepareLimit);
  assert.deepEqual(r.reloads, []);
});

test("a refresh aborted by a later one or a navigation is silent at its limit", async (t) => {
  const clockOf = timers(t);
  const r = refresher(t, { fetchPage: (url, signal) => hang(signal) });
  r.refresh();
  await flush();
  r.abort();
  await flush();
  assert.equal(clockOf.live(prepareLimit), 0);
  await tick(prepareLimit);
  assert.deepEqual([r.reloads, r.warned], [[], []]);
});

test("no abort listener is left after 50 refreshes", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] }); // the brake reads the time
  const spy = abortListeners(t);
  const r = refresher(t, { fetchPage: async () => ({}) });
  r.refresh();
  await flush();
  const after = spy.total();
  for (let i = 0; i < 50; i++) {
    await tick(2000); // past the brake's gap
    r.refresh();
    await flush();
  }
  assert.equal(r.shown.length, 51);
  assert.equal(spy.total(), after);
});
