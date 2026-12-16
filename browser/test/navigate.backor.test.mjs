// ui.BackOr (add-browser-calls-two) under both drivers: back when the page's
// session has an earlier entry to go back to, else the destination in
// place of the current entry. The History driver knows the entries it made
// in place; the Navigation API driver asks navigation.canGoBack.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { documentNavigation } from "../navigateDocument.js";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const quiet = (t) => {
  const originals = { error: console.error, warn: console.warn };
  console.error = () => {};
  console.warn = () => {};
  t.after(() => Object.assign(console, originals));
};
const urls = (entries) => entries.map((e) => e.url.replace(origin, ""));
const wait = () => sleep(5);

// Scenarios "Opened directly" and "Reached from the list".
test("history: backOr goes to the destination from the first entry, back from a later one", async (t) => {
  quiet(t);
  const { click, history, path } = await setupHistory(t, "/a");
  $.backOr("/list");
  await wait();
  assert.equal(path(), "/list");
  assert.deepEqual(urls(history.entries), ["/list"], "the destination replaced the entry");
  click("to/b");
  await wait();
  assert.equal(path(), "/b");
  $.backOr("/list");
  await wait();
  assert.equal(path(), "/list");
  assert.equal(history.index, 0, "went back");
});

// Back of the Navigation API steps this frame's own history, where
// canGoBack looked; history.back steps the joint history of every frame.
test("api: backOr follows navigation.canGoBack and goes back with navigation.back", async (t) => {
  quiet(t);
  const { window, doc, path } = await setupApi(t, {});
  const jointBacks = [];
  window.history.back = () => jointBacks.push(1);
  $.backOr("/list");
  await wait();
  assert.equal(path(), "/list");
  assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/list"]);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  await wait();
  assert.equal(path(), "/b");
  $.backOr("/list");
  await wait();
  assert.equal(path(), "/list");
  assert.equal(window.navigation.currentEntry.index, 0, "went back");
  assert.deepEqual(jointBacks, []);
});

// Scenario "An entry of the application": the first entry keeps a state the
// mark cannot join (the application's), a link is followed in place, and
// back returns to it; from there the runtime cannot tell what is before it.
test("history: backOr from the application's entry goes to the destination", async (t) => {
  quiet(t);
  const { click, history, path } = await setupHistory(t, "/a", { before: (window) => window.history.replaceState("home", "") });
  click("to/b");
  await wait();
  assert.equal(path(), "/b");
  history.back();
  await wait();
  assert.equal(path(), "/a");
  $.backOr("/list");
  await wait();
  assert.equal(path(), "/list");
  assert.deepEqual(urls(history.entries), ["/list", "/b"], "the destination replaced the application's entry");
});

// backOr asks the installed navigation to go back if it can; one that
// cannot tell goes to the destination.
test("backOr goes back where the navigation can, else to the destination", async (t) => {
  const done = [];
  t.after(() => $.navigateWith(null));
  for (const can of [true, false, undefined]) {
    $.navigateWith({ go: async (to, options) => done.push(["go", to, options.replace]), backIfAny: () => can === true && done.push(["back"]) > 0 });
    $.backOr("/list");
  }
  $.navigateWith({ go: async (to, options) => done.push(["go", to, options.replace, options.external]), back: () => done.push(["back"]) });
  $.backOr("https://pay.example/", true);
  await wait();
  assert.deepEqual(done, [["back"], ["go", "/list", true], ["go", "/list", true], ["go", "https://pay.example/", true, true]]);
});

// Before a driver is installed, or for good when it failed to load, the
// document's navigation goes back with the Navigation API where it says it
// can. Without the API, window.navigation may be a frame named navigation,
// whose members throw: that is no API. A refused back leaves no unhandled
// rejection.
test("the document navigation goes back only through the Navigation API", async (t) => {
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  t.after(() => process.off("unhandledRejection", onUnhandled));
  const backs = [];
  const api = (canGoBack) => ({
    NavigateEvent: class {
      intercept() {}
    },
    history: { back: () => backs.push("joint") },
    navigation: {
      canGoBack,
      addEventListener() {},
      back() {
        backs.push("frame");
        return { committed: Promise.reject(new DOMException("x", "AbortError")), finished: Promise.reject(new DOMException("x", "AbortError")) };
      },
    },
  });
  const frame = {
    history: { back: () => backs.push("joint") },
    get navigation() {
      return {
        get addEventListener() {
          throw new DOMException("Blocked a frame", "SecurityError");
        },
        get canGoBack() {
          throw new DOMException("Blocked a frame", "SecurityError");
        },
      };
    },
  };
  const results = [api(true), api(false), frame, {}].map((view) => {
    const doc = Object.create({ get defaultView() { return view; } });
    return documentNavigation(doc).backIfAny();
  });
  await wait();
  assert.deepEqual(results, [true, false, false, false]);
  assert.deepEqual(backs, ["frame"]);
  assert.deepEqual(unhandled, []);
});
