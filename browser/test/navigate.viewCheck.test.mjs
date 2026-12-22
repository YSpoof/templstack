// The development check after a view navigation (design-views-navigate.md
// commit 9, navigateCheck.js): the first view navigation to a route of the
// document is compared, once the browser is idle, with the server's render
// of the same URL, fetched as a prefetch of it and shown nowhere; one report
// where the two differ, nothing otherwise. Never in production.
import { test } from "node:test";
import { setTimeout as wait } from "node:timers/promises";
import assert from "node:assert/strict";
import { pendingAttribute } from "../navigatePage.js";
import { settle, setup, viewRegion } from "./navigateViewFake.mjs";

/** plain is a view that renders one paragraph and reads nothing. */
const plain = { ...viewRegion, default: [() => () => '<p id="plain">same</p>', ["t", "q", "p"]], reads: () => [] };

/**
 * open sets up the view fake in development mode (unless dev is false),
 * with the browser's idle callbacks held in idles until the test runs
 * them, and console.error's lines in errors.
 */
const open = async (t, { dev = true, ...options } = {}) => {
  const errors = [];
  const quiet = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = quiet));
  const s = await setup(t, { dev, ...options });
  const idles = [];
  s.window.requestIdleCallback = (run, options) => idles.push([run, options]);
  const idle = async () => {
    for (const [run] of idles.splice(0)) run();
    await settle();
  };
  return { ...s, errors, idles, idle, reports: () => errors.filter((line) => line.includes("differently")) };
};

/** checks returns the check's requests: the GETs of pages after the first view navigation. */
const checks = (s) => s.requests.filter((r) => r.init.headers?.["X-Templstack-Prefetch"] === "1");

test("after the first view navigation to a route: once idle, one GET of the URL as a prefetch, one report of the first difference", async (t) => {
  const s = await open(t);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.idles.map(([, options]) => options)], [["POST /a"], [{ timeout: 2000 }]]);
  const [swaps, entries] = [s.swaps.length, s.window.history.length];
  await s.idle();
  assert.deepEqual(s.methods(), ["POST /a", "GET /a"]);
  assert.deepEqual(checks(s)[0].init.headers, { Accept: "text/html", "X-Templstack-Navigate": "1", "X-Templstack-Prefetch": "1" });
  // The server's region of /a is the fake's, not the view's.
  assert.equal(s.reports().length, 1);
  assert.match(s.reports()[0], /^templstack: page \/a, rendered by its view on a navigation: the browser renders it differently from the server: /);
  // No navigation: no event, no entry, no pending mark, the page unchanged.
  assert.deepEqual([s.swaps.length, s.window.history.length, s.doc.documentElement.hasAttribute(pendingAttribute), s.doc.getElementById("viewHeading").textContent], [swaps, entries, false, "a"]);
});

test("a server render equal to the view's: no report", async (t) => {
  const s = await open(t, { module: plain, reads: () => [], answer: () => [200, "text/html", `region ${JSON.stringify(["/a", '<p id="plain">same</p>'])}`] });
  s.click("to/a");
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.reports()], [["POST /a", "GET /a"], []]);
});

test("one check per route per document", async (t) => {
  const s = await open(t);
  s.click("to/a");
  await settle();
  await s.idle();
  s.click("to/b"); // the same route
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.renders, s.idles.length], [["POST /a", "GET /a", "POST /b"], ["browser", "browser"], 0]);
});

test("skipped when the page was left before the browser was idle", async (t) => {
  const s = await open(t);
  s.click("to/a");
  await settle();
  s.click("to/c"); // another page, of another layout
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.reports()], [["POST /a", "POST /c"], []]);
});

test("skipped when a handler changed the region since the render", async (t) => {
  const s = await open(t);
  s.click("to/a");
  await settle();
  s.doc.getElementById("viewInc").dispatch("click");
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.reports()], [["POST /a"], []]);
});

test("skipped when the region changed while the server's render was on its way", async (t) => {
  let s;
  const answer = (path, r) => {
    if (r.init.headers?.["X-Templstack-Prefetch"] !== "1") return undefined;
    s.doc.getElementById("viewInc").dispatch("click"); // a handler runs meanwhile
    return [200, "text/html", path];
  };
  s = await open(t, { answer });
  s.click("to/a");
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.reports()], [["POST /a", "GET /a"], []]);
});

test("an answer that is no page of this build, or declined: nothing reported, nothing loaded", async (t) => {
  for (const answer of [[500, "text/plain", "failed", "", { "X-Templstack-Page": null }], [204, "", ""], [204, "", "", "", { "X-Templstack-Redirect": "/b" }]]) {
    const s = await open(t, { answer: (path, r) => (r.init.headers?.["X-Templstack-Prefetch"] === "1" ? answer : undefined) });
    s.click("to/a");
    await settle();
    await s.idle();
    assert.deepEqual([s.methods(), s.reports(), s.window.loads], [["POST /a", "GET /a"], [], []], JSON.stringify(answer));
  }
});

test("without requestIdleCallback the check runs in a task", async (t) => {
  const s = await open(t);
  delete s.window.requestIdleCallback;
  s.click("to/a");
  await settle();
  await wait(5);
  await settle();
  assert.deepEqual([s.methods(), s.reports().length], [["POST /a", "GET /a"], 1]);
});

test("in production no check: no idle callback, no request", async (t) => {
  const s = await open(t, { dev: false });
  s.click("to/a");
  await settle();
  await s.idle();
  assert.deepEqual([s.methods(), s.idles.length], [["POST /a"], 0]);
});
