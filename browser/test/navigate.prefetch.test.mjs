// The History driver against a fake window (navigateHistoryFake.mjs): the
// pages fetched ahead, what a click does with them and when they are
// forgotten.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { setTimeout as sleep } from "node:timers/promises";
import { forgetPages } from "../navigate.js";
import { hover, listed, origin, paths, setup } from "./navigateHistoryFake.mjs";

// Finding 6.
test("a pending hover prefetch is dropped at the swap", async (t) => {
  const { window, doc, click, history, requests } = await setup(t);
  // On the html element, which stays: the hover below asks for a prefetch.
  doc.documentElement.setAttribute("data-templstack-preload", "hover");
  click("to/b");
  await settle();
  history.back();
  doc.dispatchEvent({ type: "pointerover", target: doc.getElementById("to/c") });
  await sleep(150);
  assert.deepEqual(
    requests.map((r) => new URL(r.url).pathname),
    ["/b", "/a"],
  );
  assert.equal(window.loads.length, 0);
});

test("a hover prefetch is used by the click", async (t) => {
  const { doc, click, requests, navigated } = await setup(t);
  doc.body.setAttribute("data-templstack-preload", "hover");
  doc.dispatchEvent({ type: "pointerover", target: doc.getElementById("to/b") });
  await sleep(150);
  assert.equal(requests.length, 1);
  click("to/b");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(navigated, ["/b"]);
});

test("a prefetched answer that loads as a document is kept: the click loads the document without asking again", async (t) => {
  const original = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = original));
  const { doc, click, requests, navigated, window } = await setup(t, "/a", {
    answer: (r) => [200, "text/html", new URL(r.url).pathname, "", { "X-Templstack-Page": null }],
  });
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  assert.equal(requests.length, 1);
  click("to/b");
  await settle();
  assert.equal(requests.length, 1, "not asked again");
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(navigated, []);
});

test("a prefetch the network failed is not kept: the click asks again", async (t) => {
  let failed = false;
  const { doc, click, requests, navigated } = await setup(t, "/a", {
    answer: (r) => {
      if (failed) return [200, "text/html", new URL(r.url).pathname];
      failed = true;
      r.fail(new TypeError("Failed to fetch"));
      return null;
    },
  });
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  click("to/b");
  await settle();
  assert.equal(requests.length, 2);
  assert.deepEqual(navigated, ["/b"]);
});


test("nothing is fetched ahead without data-templstack-preload", async (t) => {
  const { doc, requests } = await setup(t, "/a", { patterns: listed });
  await hover(doc, "to/b");
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/c") });
  await settle();
  assert.deepEqual(requests, []);
});

test("the nearest data-templstack-preload of hover fetches ahead on hover and on touch start", async (t) => {
  const { doc, requests } = await setup(t, "/a", { patterns: listed });
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  assert.deepEqual(paths(requests), ["/b"]);
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/c") });
  assert.deepEqual(paths(requests), ["/b", "/c"], "a touch fetches at once");
  doc.getElementById("to/docs/b").setAttribute("data-templstack-preload", "off");
  await hover(doc, "to/docs/b");
  assert.deepEqual(paths(requests), ["/b", "/c"], "off below an enabling ancestor");
  await hover(doc, "to/other/c");
  assert.deepEqual(paths(requests), ["/b", "/c"], "a link that is not followed in place");
  doc.getElementById("to/a").setAttribute("data-templstack-reload", "");
  await hover(doc, "to/a");
  assert.deepEqual(paths(requests), ["/b", "/c"], "an excluded link");
});

test("data-templstack-preload of off on an ancestor cannot be undone by hover below it", async (t) => {
  const { doc, requests } = await setup(t, "/a", { patterns: listed });
  doc.documentElement.setAttribute("data-templstack-preload", "hover");
  doc.body.setAttribute("data-templstack-preload", "off");
  doc.getElementById("to/b").setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/b") });
  await settle();
  assert.deepEqual(requests, []);
});

test("nothing is fetched ahead when the visitor asked to save data", async (t) => {
  const { doc, requests } = await setup(t, "/a", { before: (window) => (window.navigator.connection = { saveData: true }) });
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  doc.dispatchEvent({ type: "touchstart", target: doc.getElementById("to/c") });
  await settle();
  assert.deepEqual(requests, []);
});

test("a page fetched ahead is used within its 30 seconds and fetched again after them", async (t) => {
  t.mock.timers.enable({ apis: ["Date"], now: 1_000_000 });
  const { doc, click, requests, navigated } = await setup(t, "/a");
  doc.documentElement.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  t.mock.timers.tick(30_000);
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"], "used: no second request");
  doc.body.setAttribute("data-templstack-preload", "hover"); // the new page's
  await hover(doc, "to/c");
  t.mock.timers.tick(30_001);
  click("to/c");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/c", "/c"], "too old: fetched again");
  assert.deepEqual(navigated, ["/b", "/c"]);
});

test("forgetPages drops the pages fetched ahead: the click asks again", async (t) => {
  const { doc, click, requests, navigated } = await setup(t, "/a");
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  forgetPages(doc);
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(navigated, ["/b"]);
});

test("the tab shown again forgets the pages fetched ahead: the click asks again", async (t) => {
  const { doc, click, requests, navigated } = await setup(t, "/a");
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  doc.visibilityState = "hidden";
  doc.dispatchEvent({ type: "visibilitychange", target: doc });
  doc.visibilityState = "visible";
  doc.dispatchEvent({ type: "visibilitychange", target: doc });
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(navigated, ["/b"]);
});

test("the tab hidden keeps the pages fetched ahead", async (t) => {
  const { doc, click, requests } = await setup(t, "/a");
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  doc.visibilityState = "hidden";
  doc.dispatchEvent({ type: "visibilitychange", target: doc });
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
});

// declined is the server's answer to a prefetch of a page with a flash
// waiting (ui/flash.go, declinePrefetch): 204, no-store, no page header.
const declined = [204, "", "", "", { "Cache-Control": "no-store", "X-Templstack-Page": null }];
const prefetching = (r) => r.init.headers["X-Templstack-Prefetch"] === "1";

// quiet records what the console and templstack:error report during t,
// but the fake DOM's page without the runtime's script element.
const quiet = (t, doc) => {
  const reported = [];
  const original = { error: console.error, warn: console.warn };
  console.error = (...args) => String(args[0]).includes("did not find its own script element") || reported.push(["console.error", ...args]);
  console.warn = (...args) => reported.push(["console.warn", ...args]);
  t.after(() => Object.assign(console, original));
  doc.addEventListener("templstack:error", (event) => reported.push(["templstack:error", event.detail]));
  return reported;
};

test("a prefetch the server declines is not kept: the click fetches the page, nothing is reported, and other links still prefetch", async (t) => {
  const { window, doc, click, requests, navigated } = await setup(t, "/a", {
    answer: (r) => (prefetching(r) && new URL(r.url).pathname === "/b" ? declined : [200, "text/html", new URL(r.url).pathname]),
  });
  const reported = quiet(t, doc);
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  click("to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(requests.map(prefetching), [true, false], "the click's own fetch");
  assert.deepEqual(navigated, ["/b"]);
  assert.deepEqual(window.loads, []);
  doc.body.setAttribute("data-templstack-preload", "hover"); // the new page's
  await hover(doc, "to/c");
  click("to/c");
  await settle();
  assert.deepEqual(paths(requests), ["/b", "/b", "/c"], "/c fetched ahead and used");
  assert.deepEqual(navigated, ["/b", "/c"]);
  assert.deepEqual(reported, []);
});

test("a click that takes a prefetch the server then declines fetches the page", async (t) => {
  const { window, doc, click, requests, navigated } = await setup(t, "/a", {
    answer: (r) => (prefetching(r) ? null : [200, "text/html", new URL(r.url).pathname]),
  });
  const reported = quiet(t, doc);
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  click("to/b");
  await settle();
  assert.equal(requests.length, 1, "the click waits for the prefetch");
  requests[0].respond(...declined);
  await sleep(5);
  assert.deepEqual(paths(requests), ["/b", "/b"]);
  assert.deepEqual(requests.map(prefetching), [true, false], "the click's own fetch");
  assert.deepEqual(navigated, ["/b"]);
  assert.deepEqual(window.loads, []);
  assert.deepEqual(reported, []);
});
