// The History driver's history entries against a fake window
// (navigateHistoryFake.mjs): whose entry is whose, the application's state,
// and scroll positions.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { setTimeout as sleep } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { appEntries, everyPage, fragment, listed, origin, setup } from "./navigateHistoryFake.mjs";

/** until waits until check holds, five seconds at most; what names it in the failure. */
const until = async (check, what) => {
  const end = performance.now() + 5000;
  do await settle();
  while (!check() && performance.now() < end);
  assert.ok(check(), `not within 5 s: ${what}`);
};

/**
 * nothingMore waits for what must not follow a history step: until its
 * popstate was delivered (the fake window sends it in an immediate, set
 * before this one), then a moment.
 */
const nothingMore = async () => {
  await settle();
  await sleep(5);
};

test("without a build back and forward are the browser's", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { window, history, requests, path } = await setup(t, "/a", { build: null });
  await appEntries(history, "/b", "/c");
  assert.equal(path(), "/b");
  assert.deepEqual(requests, []);
  assert.deepEqual(window.loads, []);
  assert.deepEqual(history.state, { app: "/b" }, "the application's entry is left as it was");
});

test("a back whose response has no page header loads the entry", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  let header = {};
  const { window, doc, click, history, started } = await setup(t, "/a", { answer: (r) => [200, "text/html", new URL(r.url).pathname, "", header] });
  click("to/b");
  await settle();
  click("to/c");
  await settle();
  header = { "X-Templstack-Page": null };
  history.back();
  await until(() => window.loads.length === 1, "the document load");
  assert.deepEqual(window.loads, [["replace", `${origin}/b`]]);
  assert.equal(started.length, 2, "nothing more bound");
  assert.equal(doc.body.getAttribute("class"), "/c");
  assert.equal(warnings.length, 1);
});

test("an application entry of the page on screen is left to it; it gets back its own position", async (t) => {
  const { window, history, requests, path } = await setup(t, "/a", { patterns: listed });
  window.scrollTo(0, 40);
  history.pushState({ app: "/x" }, "", "/x");
  window.scrollTo(0, 70);
  await settle();
  history.pushState({ app: "/a?tab=2" }, "", "/a?tab=2");
  window.scrollTo(0, 90);
  await settle();
  history.back();
  await until(() => window.scrolls.at(-1)[1] === 70, "the position 70 restored");
  assert.equal(path(), "/x");
  assert.deepEqual(requests, []);
  assert.deepEqual(window.loads, []);
  assert.deepEqual(history.state, { app: "/x" }, "its state is left as it was");
  assert.deepEqual(window.scrolls.at(-1), [0, 70], "the position /x had");
});

test("an application entry made on another page loads as a document: address and page stay together", async (t) => {
  const { window, click, history, navigated, requests } = await setup(t, "/b");
  history.pushState(null, "", "/photos/7"); // the application, on page B
  click("to/a");
  await settle();
  assert.deepEqual(navigated, ["/a"]);
  history.back();
  await until(() => window.loads.length === 1, "the document load");
  assert.deepEqual(window.loads, [["reload", `${origin}/photos/7`]]);
  assert.equal(requests.length, 1, "nothing fetched for it");
});

test("an application entry with only another query on a listed page loads as a document on forward", async (t) => {
  const { window, click, history, navigated, requests } = await setup(t, "/a");
  click("to/b");
  await settle();
  history.pushState({ tab: 2 }, "", "/b?tab=2"); // the application, on page B
  history.go(-2);
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(navigated, ["/b", "/a"]);
  history.go(2);
  await until(() => window.loads.length === 1, "the document load");
  assert.deepEqual(window.loads, [["reload", `${origin}/b?tab=2`]]);
  assert.equal(requests.length, 2, "not fetched and swapped");
});

test("scroll restoration is the browser's until the runtime navigates in place", async (t) => {
  for (const [options, want] of [
    [{ build: null }, "auto"],
    [{ patterns: null }, "auto"],
    [{}, "manual"],
  ]) {
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args);
    const { history } = await setup(t, "/a", options);
    console.error = original;
    assert.equal(history.scrollRestoration, want, JSON.stringify(options));
  }
});


test("the application's state set before activation survives activation and every later write", async (t) => {
  const list = Promise.withResolvers();
  const { window, history, click, navigated } = await setup(t, "/a", {
    patterns: list.promise,
    before: (window) => window.history.replaceState({ route: "home", n: 1 }, ""), // before the runtime started
  });
  history.replaceState({ ...history.state, route: "home", n: 2 }, ""); // a router at DOMContentLoaded
  list.resolve(everyPage);
  await settle();
  assert.equal(history.state.route, "home");
  assert.equal(history.state.n, 2);
  assert.ok(history.state.templstack?.key, "marked");
  window.scrollTo(0, 30);
  click("to/b");
  await settle();
  assert.deepEqual({ route: history.entries[0].state.route, scroll: history.entries[0].state.templstack.scroll }, { route: "home", scroll: [0, 30] });
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(navigated, ["/b", "/a"], "still the runtime's entry: shown in place");
  assert.equal(history.state.route, "home");
});

test("the application replacing the state of the runtime's entry keeps it the runtime's", async (t) => {
  const { history, click, navigated } = await setup(t, "/a");
  history.replaceState({ route: "home" }, "");
  assert.equal(history.state.route, "home");
  assert.ok(history.state.templstack?.key, "the mark is merged in");
  click("to/b");
  await settle();
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(navigated, ["/b", "/a"]);
});

test("a state the mark cannot join is not written: the entry is the application's", async (t) => {
  const { window, history, click, navigated } = await setup(t, "/a", { before: (window) => window.history.replaceState("home", "") });
  assert.equal(history.state, "home");
  click("to/b");
  await settle();
  assert.equal(history.entries[0].state, "home");
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(window.loads, [], "the entry of its own page, taken over by the application: shown in place, as under the Navigation API");
  assert.deepEqual(navigated, ["/b", "/a"]);
  assert.equal(history.state, "home", "still not written");
});

test("a fragment entry the application made before the runtime started keeps its state", async (t) => {
  const { history, window } = await setup(t, "/a", {
    before: (window) => {
      window.history.pushState({ panel: 2 }, "", "#top");
      window.history.pushState([1, 2], "", "#list");
      window.history.go(-2);
    },
  });
  await settle();
  history.forward();
  await until(() => history.state.templstack?.key, "the mark merged");
  assert.equal(history.state.panel, 2);
  assert.ok(history.state.templstack?.key, "merged");
  history.forward();
  await nothingMore();
  assert.deepEqual(history.state, [1, 2], "an array is not written");
  history.back();
  await settle();
  history.forward();
  await nothingMore();
  assert.deepEqual(history.state, [1, 2]);
  assert.deepEqual(window.loads, []);
});

// The same sequence runs under the Navigation API driver
// (navigate.api.test.mjs) with the same outcome.
test("both drivers: an application entry of A is A's again once A is shown again", async (t) => {
  const { window, click, history, navigated, doc, path } = await setup(t, "/a");
  history.pushState({ modal: 1 }, "", "/a/modal"); // the application, on A
  click("to/b");
  await settle();
  history.go(-2); // back to A's own entry: A in place
  await until(() => navigated.length === 2, "the page shown in place");
  history.forward(); // to the application's entry of A
  await nothingMore();
  assert.deepEqual(navigated, ["/b", "/a"]);
  assert.deepEqual(window.loads, [], "left to the application");
  assert.equal(path(), "/a/modal");
  assert.equal(doc.body.getAttribute("class"), "/a");
});

// The same sequence runs under the Navigation API driver
// (navigate.api.test.mjs).
test("both drivers: 200 application entries are remembered, an older one loads as a document", async (t) => {
  const { window, history, path } = await setup(t, "/a");
  for (let i = 0; i <= 200; i++) history.pushState(null, "", `/a/m${i}`); // the application, on A
  history.go(-200); // /a/m0, dropped: unknown
  await until(() => window.loads.length === 1, "the document load");
  await sleep(0); // its pagehide, in a timer set before this one
  assert.deepEqual(window.loads, [["reload", `${origin}/a/m0`]]);
  window.loads.length = 0;
  history.go(1); // /a/m1, still remembered: the application's
  await nothingMore();
  assert.deepEqual(window.loads, []);
  assert.equal(path(), "/a/m1");
  history.go(-2); // the page's own entry
  await nothingMore();
  assert.deepEqual(window.loads, []);
});


test("positions are kept per entry: the runtime's entry and the application's of the same page", async (t) => {
  const { window, history } = await setup(t, "/a");
  window.scrollTo(0, 0);
  await settle();
  history.pushState(null, "", "/a?photo=7"); // the application, on A
  window.scrollTo(0, 1500);
  await settle();
  history.back();
  await until(() => window.scrolls.at(-1)[1] === 0, "the position 0 restored");
  assert.deepEqual(window.scrolls.at(-1), [0, 0], "A's own position, not the one scrolled on the application's entry");
  history.forward();
  await until(() => window.scrolls.at(-1)[1] === 1500, "the position 1500 restored");
  assert.deepEqual(window.scrolls.at(-1), [0, 1500], "the application's entry gets its own back");
  history.back();
  await until(() => window.scrolls.at(-1)[1] === 0, "the position 0 restored");
  assert.deepEqual(window.scrolls.at(-1), [0, 0]);
});

test("a pushState that bypasses the runtime's wrapper makes an unknown entry: a document load on traversal", async (t) => {
  const { window, history } = await setup(t, "/a");
  Object.getPrototypeOf(history).pushState.call(history, null, "", "/a/hidden");
  history.back();
  await nothingMore();
  assert.deepEqual(window.loads, [], "A's own entry");
  history.forward();
  await until(() => window.loads.length === 1, "the document load");
  assert.deepEqual(window.loads, [["reload", `${origin}/a/hidden`]]);
});

test("with a page list of null, back and forward are the browser's and nothing is fetched", async (t) => {
  const { window, history, requests, path } = await setup(t, "/a", {
    patterns: null,
    // An entry with the runtime's mark, from before a reload.
    before: (window) => {
      window.history.pushState({ templstack: { key: "old" } }, "", "/b");
      window.history.go(-1);
    },
  });
  await settle();
  history.forward();
  await settle();
  history.back();
  await nothingMore();
  assert.equal(path(), "/a");
  assert.deepEqual(requests, []);
  assert.deepEqual(window.loads, []);
});

test("a link to the URL already shown replaces the entry; back reaches the page before it", async (t) => {
  const { click, history, navigated, path } = await setup(t, "/a");
  click("to/b");
  await settle();
  click("to/b");
  await settle();
  assert.equal(history.entries.length, 2, "replaced, not added");
  history.back();
  await until(() => navigated.length === 3, "the page shown in place");
  assert.deepEqual(navigated, ["/b", "/b", "/a"]);
  assert.equal(path(), "/a");
});

test("a fragment entry of the application's entry is the page's own, as under the Navigation API", async (t) => {
  const { window, history, path } = await setup(t, "/search?q=1");
  history.pushState({ q: 2 }, "", "/search?q=2"); // the application, on the shown page
  window.followFragment("#results"); // the visitor clicks a fragment link
  await settle();
  history.back();
  await settle();
  history.forward();
  await nothingMore();
  assert.deepEqual(window.loads, []);
  assert.equal(path(), "/search#results");
  assert.equal(new URL(window.location.href).search, "?q=2");
});

test("scroll positions are kept for the 200 most recent entries", async (t) => {
  const { window, history } = await setup(t, "/a");
  window.scrollTo(0, 7);
  await settle();
  for (let i = 0; i <= 200; i++) history.pushState(null, "", `/a?p=${i}`); // each leaves a position
  history.go(-201); // the page's own entry, whose position is the oldest
  await nothingMore();
  assert.deepEqual(window.scrolls.at(-1), [0, 7], "no scroll: its position was dropped");
  assert.equal(window.scrolls.length, 1);
});

test("the application clearing the state of the runtime's entry sees null; the entry is then its own", async (t) => {
  for (const cleared of [null, undefined]) {
    const { window, history, click, navigated } = await setup(t, "/a");
    assert.ok(history.state.templstack, "the runtime's entry");
    history.replaceState(cleared, "");
    assert.equal(history.state ?? null, null, String(cleared));
    window.followFragment("#x");
    await settle();
    history.back();
    await nothingMore();
    assert.deepEqual(window.loads, [], "the application's entry of the page on screen");
    click("to/b");
    await settle();
    history.back();
    await until(() => navigated.length === 2, "the page shown in place");
    assert.deepEqual(window.loads, [], "the entry of its own page, taken over by the application: shown in place, as under the Navigation API");
  }
});

test("a relative URL given to replaceState resolves against the document's base", async (t) => {
  const { history, doc } = await setup(t, "/docs/b");
  doc.head.appendChild(h("base", { href: "/other/" }));
  history.replaceState({ k: 1 }, "", "b"); // /other/b: another page than /docs/b
  assert.equal(history.state.templstack, undefined, "not the runtime's entry any more: no mark merged");
  assert.equal(new URL(history.entries[0].url).pathname, "/other/b");
});

test("a first write the browser refuses (a state near its size limit) leaves the entry the application's; the listeners are added", async (t) => {
  const { window, history, click, navigated } = await setup(t, "/a", {
    before: (window) => {
      window.history.replaceState({ huge: true }, "");
      // The browser refuses a state over its limit; this one is at it.
      const refuse = Object.getPrototypeOf(window.history).replaceState;
      window.history.replaceState = function (state, ...rest) {
        if (state?.huge && state.templstack) throw new DOMException("too large", "DataCloneError");
        return refuse.call(this, state, ...rest);
      };
    },
  });
  assert.deepEqual(history.state, { huge: true });
  assert.equal(history.scrollRestoration, "manual");
  assert.ok(window.listens("scroll") && window.listens("pagehide"));
  click("to/b");
  await settle();
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(window.loads, [], "the entry of its own page, taken over by the application: shown in place, as under the Navigation API");
});

test("an entry pushed through a pushState taken before the runtime loaded loads the document (a limit of this driver)", async (t) => {
  let early;
  const { window, history } = await setup(t, "/a", { before: (window) => (early = window.history.pushState) });
  early.call(history, { app: 1 }, "", "/a/early");
  history.back();
  await nothingMore();
  assert.deepEqual(window.loads, []);
  history.forward();
  await until(() => window.loads.length === 1, "the document load");
  assert.deepEqual(window.loads, [["reload", `${origin}/a/early`]]);
});

// The same sequence runs under the Navigation API driver
// (navigate.api.test.mjs).
test("both drivers: A clears its state, the visitor goes to B and back: A in place", async (t) => {
  const { window, history, click, navigated } = await setup(t, "/a");
  history.replaceState(null, "");
  click("to/b");
  await settle();
  history.back();
  await until(() => navigated.length === 2, "the page shown in place");
  assert.deepEqual(window.loads, []);
  assert.deepEqual(navigated, ["/b", "/a"]);
  assert.equal(history.state, null);
});
