// Navigations in place inside a view transition (add-view-transitions),
// under both drivers, with a fake startViewTransition.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate, setTimeout as sleep } from "node:timers/promises";
import "./fakeDomExtra.mjs"; // scroll offsets, blur, createComment
import { h, testToken } from "./fakeDom.mjs";
import { verifyKeep } from "../keep.js";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, link, setup as setupApi } from "./navigateApiFake.mjs";
import { withTransitions } from "./transitionFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

// optIn makes the page on screen and every page parsed later carry the
// attribute on html (the swap copies html's attributes from the destination).
const optIn = (s, value = "") => {
  s.doc.documentElement.setAttribute("data-templstack-transition", value);
  const parse = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new parse().parseFromString(text);
      doc.documentElement.setAttribute("data-templstack-transition", value);
      return doc;
    }
  };
};

// Each driver: follow(s, id) follows the link to id's page; back(s) goes back.
const drivers = [
  {
    name: "history",
    setup: setupHistory,
    follow: (s, path) => s.click(`to${path}`),
    back: (s) => s.history.back(),
    linkOf: (s) => s.doc.getElementById("to/b"),
  },
  {
    name: "api",
    setup: setupApi,
    follow: (s, path, controller) => s.window.go({ url: path, sourceElement: link(s.doc, "toB") }, controller),
    back: (s) => back(s.window),
    linkOf: (s) => link(s.doc, "toB"),
  },
];

for (const { name, setup, follow, back, linkOf } of drivers) {
  // Scenarios "Whole page" and "Back".
  test(`${name}: a page that opted in navigates inside forward and back transitions`, async (t) => {
    const s = await setup(t);
    optIn(s);
    const calls = withTransitions(s.doc);
    follow(s, "/b");
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    back(s);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/a");
    assert.deepEqual(
      calls.map((c) => c.types),
      [["forward"], ["back"]],
    );
  });

  // Scenario "Without the attribute".
  test(`${name}: without the attribute nothing is started`, async (t) => {
    const s = await setup(t);
    const calls = withTransitions(s.doc);
    follow(s, "/b");
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(calls.length, 0);
  });

  // Scenario "Turned off on a link".
  test(`${name}: off on the link wins over html`, async (t) => {
    const s = await setup(t);
    optIn(s);
    linkOf(s).setAttribute("data-templstack-transition", "off");
    const calls = withTransitions(s.doc);
    follow(s, "/b");
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(calls.length, 0);
  });

  // Scenarios "The new state is complete when captured" and "A navigation
  // with a view transition ends when the page is shown".
  test(`${name}: the swap, binding and scroll run inside the update; the navigation is done when it ran`, async (t) => {
    const s = await setup(t);
    optIn(s);
    const calls = withTransitions(s.doc, { hold: true });
    follow(s, "/b");
    await settle();
    assert.equal(calls.length, 1);
    assert.equal(s.doc.body.getAttribute("class"), "/a", "the old page until the update runs");
    calls[0].release();
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    if (name === "history") assert.deepEqual(s.navigated, ["/b"], "announced once the update ran");
  });

  // Scenario "Two quick clicks": the second, through ui.Go, supersedes the
  // first, whose update then changes nothing.
  test(`${name}: a superseded navigation's update changes nothing`, async (t) => {
    const { follow: go } = await import("../expr.js");
    const s = await setup(t);
    optIn(s);
    const calls = withTransitions(s.doc, { hold: true });
    const first = new AbortController();
    follow(s, "/b", first);
    await settle();
    go("/docs/b");
    first.abort(); // the browser aborts the first navigation's signal
    await settle();
    for (const call of calls) call.release();
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/docs/b");
  });

  // Kept elements are named for the transition: their own capture.
  test(`${name}: an element kept across the navigation is named during the transition`, async (t) => {
    const s = await setup(t);
    optIn(s);
    // Marks as Keep() writes them, with the render's token: the page's
    // verified as its binding does, the destination's by the navigation.
    const player = h("video", { id: "player", "data-templstack-keep": testToken });
    s.doc.body.appendChild(player);
    verifyKeep(player, testToken);
    const parse = globalThis.DOMParser;
    globalThis.DOMParser = class {
      parseFromString(text) {
        const doc = new parse().parseFromString(text);
        doc.querySelector("script").setAttribute("data-templstack-token", testToken);
        doc.body.appendChild(h("video", { id: "player", "data-templstack-keep": testToken }));
        return doc;
      }
    };
    const calls = withTransitions(s.doc, { hold: true });
    follow(s, "/b");
    await settle();
    assert.match(player.style.getPropertyValue("view-transition-name"), /^templstack-keep-\d+$/);
    // release() runs the update callback and returns when it returned: the
    // new state is captured after it, so by then one body is left, the new
    // one, holding the kept node (the old body's removal runs in a finally
    // inside the callback).
    calls[0].release();
    const bodies = s.doc.documentElement.childNodes.filter((n) => n.localName === "body");
    assert.equal(bodies.length, 1);
    assert.equal(bodies[0].getAttribute("class"), "/b");
    assert.equal(player.parentNode, bodies[0]);
    assert.match(player.style.getPropertyValue("view-transition-name"), /^templstack-keep-\d+$/, "still named for the new state's capture");
    calls[0].finish();
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(s.doc.getElementById("player"), player, "the same node, moved");
    assert.equal(player.style.getPropertyValue("view-transition-name"), "");
  });
}

// The browser animated a swipe back itself: nothing is started.
test("api: a traversal the browser animated starts no transition", async (t) => {
  const s = await setupApi(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await settle();
  const entries = s.window.entries;
  await s.window.go({ url: entries[0].url, navigationType: "traverse", key: entries[0].key, cancelable: false, hasUAVisualTransition: true });
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  assert.equal(calls.length, 1, "only the link's");
});

// The History mark gains an index: a push writes the shown one plus one, a
// replace keeps it; a mark without one counts as forward.
test("history: the mark carries the entry's index", async (t) => {
  const s = await setupHistory(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  s.click("to/b");
  await settle();
  assert.equal(s.window.history.state.templstack.index, 1);
  s.click("to/c");
  await settle();
  assert.equal(s.window.history.state.templstack.index, 2);
  s.doc.getElementById("to/a").setAttribute("data-templstack-replace", "");
  s.click("to/a");
  await settle();
  assert.equal(s.window.history.state.templstack.index, 2, "a replace keeps it");
  assert.deepEqual(
    calls.map((c) => c.types[0]),
    ["forward", "forward", "forward"],
  );
});

// The browser animated the swipe back itself (Safari 18 on iOS, which runs
// the History driver): no transition is started on top of it.
test("history: a traversal the browser animated starts no transition", async (t) => {
  const s = await setupHistory(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  s.click("to/b");
  await settle();
  const fire = s.window.fire.bind(s.window);
  s.window.fire = (type, event) => fire(type, type === "popstate" ? { ...event, hasUAVisualTransition: true } : event);
  s.history.back();
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  assert.equal(calls.length, 1, "only the link's");
});

// Without a transition the order is the one before view transitions: the
// navigation is announced before the new page's first update, so a page
// whose binding calls ui.Go keeps the announcement of its own arrival.
test("history: without a transition the arrival is announced before a binding's ui.Go", async (t) => {
  const { follow: go } = await import("../expr.js");
  let first = true;
  const s = await setupHistory(t, "/a", {
    start: () => {
      if (!first) return;
      first = false;
      queueMicrotask(() => go("/c")); // as an effect of the new page would, in its first update
    },
  });
  s.click("to/b");
  await settle();
  assert.deepEqual(s.navigated, ["/b", "/c"]);
});

// Stopped while the browser captures the old page, with no navigation taking
// over: the address already shows the destination (no precommit handler),
// so that page is loaded, as when the stop comes during the fetch.
test("api: a navigation stopped before its update ran loads the page the address shows", async (t) => {
  const s = await setupApi(t, { precommit: false });
  optIn(s);
  const calls = withTransitions(s.doc, { hold: true });
  const controller = new AbortController();
  s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }, controller);
  await settle();
  assert.equal(calls.length, 1);
  s.window.stop(controller);
  calls[0].release();
  await settle();
  await sleep(5); // past the task that stopped
  assert.equal(s.doc.body.getAttribute("class"), "/a", "the update changed nothing");
  assert.equal(new URL(s.window.entries.at(-1).url).pathname, "/b");
  assert.equal(s.window.loads.length, 1);
});

// The entry is written when the swap starts: a navigation superseded while
// its transition waits leaves no entry, and the one that takes over gets the
// next index.
test("history: a navigation superseded before its update writes no entry", async (t) => {
  const { follow: go } = await import("../expr.js");
  const s = await setupHistory(t);
  optIn(s);
  const calls = withTransitions(s.doc, { hold: true });
  s.click("to/b");
  await settle();
  assert.equal(calls.length, 1);
  assert.deepEqual(s.history.entries.map((e) => new URL(e.url).pathname), ["/a"], "nothing written before the swap");
  go("/docs/b");
  await settle();
  for (const call of calls) call.release();
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/docs/b");
  assert.deepEqual(s.history.entries.map((e) => new URL(e.url).pathname), ["/a", "/docs/b"]);
  assert.equal(s.history.state.templstack.index, 1);
});

// A traversal of more than one entry: back two, then forward two.
test("history: a traversal of two entries is typed by the order of the marks", async (t) => {
  const s = await setupHistory(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  s.click("to/b");
  await settle();
  s.click("to/c");
  await settle();
  s.history.go(-2);
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  s.history.go(2);
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/c");
  assert.deepEqual(
    calls.map((c) => c.types[0]),
    ["forward", "forward", "back", "forward"],
  );
});

test("api: a traversal of two entries is typed by the entries' indexes", async (t) => {
  const { follow: go } = await import("../expr.js");
  const s = await setupApi(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await settle();
  go("/docs/b"); // ui.Go
  await settle();
  const [first, , last] = s.window.entries;
  await s.window.go({ url: first.url, navigationType: "traverse", key: first.key, cancelable: false });
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  await s.window.go({ url: last.url, navigationType: "traverse", key: last.key, cancelable: false });
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/docs/b");
  assert.deepEqual(
    calls.map((c) => c.types[0]),
    ["forward", "forward", "back", "forward"],
  );
});

// An entry whose mark has no index (an older build's) counts as forward,
// even going back to it.
test("history: a traversal to a mark without an index is typed forward", async (t) => {
  const s = await setupHistory(t);
  optIn(s);
  const calls = withTransitions(s.doc);
  s.click("to/b");
  await settle();
  const { templstack, ...rest } = s.history.entries[0].state;
  s.history.entries[0].state = { ...rest, templstack: { key: templstack.key } };
  s.history.back();
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  assert.deepEqual(
    calls.map((c) => c.types[0]),
    ["forward", "forward"],
  );
});

// A browser without transition types: the navigation's update goes in alone
// (an untyped transition).
for (const { name, setup, follow } of drivers) {
  test(`${name}: a browser without types runs the navigation in an untyped transition`, async (t) => {
    const s = await setup(t);
    optIn(s);
    const calls = withTransitions(s.doc, { objects: false });
    follow(s, "/b");
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(calls.length, 1);
    assert.equal(calls[0].types, null);
  });
}

// Audit finding 6: a navigation started while the new page binds (inside
// the transition's update) aborts the one that showed it; the driver still
// names the page on screen, so back to the page before is to another page.
test("api: a navigation started while the new page binds leaves the shown page named", async (t) => {
  let s;
  let once = true;
  const first = new AbortController();
  s = await setupApi(t, {
    start: (body) => {
      if (once && body.getAttribute("class") === "/b") {
        once = false;
        // As the browser: the new navigation aborts the one under way.
        s.window.go({ url: "/b#x" });
        first.abort();
      }
    },
  });
  optIn(s);
  withTransitions(s.doc);
  s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }, first);
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/b");
  // Back to /a is to another page: fetched and shown, not taken for a move
  // within the page on screen.
  await s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
  await settle();
  assert.deepEqual([s.doc.body.getAttribute("class"), s.window.loads], ["/a", []]);
});

// A browser that renders no frame (headless Chrome under a virtual time
// budget) never calls the update: the transition is given up after 500 ms,
// and the page is shown once, its pending marks ended, its kept node named
// no more.
for (const { name, setup, follow } of drivers) {
  test(`${name}: a navigation whose transition the browser never runs is shown without it`, async (t) => {
    const s = await setup(t);
    optIn(s);
    const player = h("video", { id: "player", "data-templstack-keep": testToken });
    s.doc.body.appendChild(player);
    verifyKeep(player, testToken);
    const parse = globalThis.DOMParser;
    globalThis.DOMParser = class {
      parseFromString(text) {
        const doc = new parse().parseFromString(text);
        doc.querySelector("script").setAttribute("data-templstack-token", testToken);
        doc.body.appendChild(h("video", { id: "player", "data-templstack-keep": testToken }));
        return doc;
      }
    };
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const calls = withTransitions(s.doc, { stall: "never" });
    follow(s, "/b");
    await settle();
    assert.equal(calls.length, 1);
    assert.equal(s.doc.body.getAttribute("class"), "/a");
    t.mock.timers.tick(500);
    await settle();
    t.mock.timers.tick(100);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(s.doc.getElementById("player"), player);
    assert.equal(player.style.getPropertyValue("view-transition-name"), "");
    assert.equal(s.doc.querySelector("[data-templstack-pending]"), null, "the pending marks ended");
    if (name === "history") assert.deepEqual(s.navigated, ["/b"]);
    calls[0].release(); // the browser's call, late: nothing more
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    if (name === "history") assert.deepEqual(s.navigated, ["/b"]);
  });
}
