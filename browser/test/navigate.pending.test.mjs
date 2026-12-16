// The pending marks of a navigation in place (add-pending-state), under both
// drivers: the History driver against navigateHistoryFake.mjs, the
// Navigation API driver against navigateApiFake.mjs. The clock is fake, so
// the 200 ms of the document mark are exact.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { copiesAttribute, maxRedirects, pendingAttribute, pendingDelay } from "../navigatePage.js";
import { busyAttribute, busyDelay, countRequest, handOver } from "../busy.js";
import { h, testBuild } from "./fakeDom.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const quiet = (t) => {
  const originals = { error: console.error, warn: console.warn };
  console.error = () => {};
  console.warn = () => {};
  t.after(() => Object.assign(console, originals));
};

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const pageHeaders = { "X-Templstack-Page": testBuild };

// slow leaves every fetch for the test to answer; answer answers it as the
// page of its path.
const slow = () => null;
const answer = async (request, path = new URL(request.url).pathname) => {
  request.respond(200, "text/html", path, "", pageHeaders);
  await flush();
};

// drivers set each driver up on /a and return what the scenarios use, the
// same for both: follow(id) clicks a link, back() goes back one entry.
const drivers = {
  history: async (t, respond = slow, options = {}) => {
    const s = await setupHistory(t, "/a", { answer: respond, ...options });
    return {
      ...s,
      follow: (id) => s.click(id),
      back: async () => {
        s.history.back();
        await flush();
      },
    };
  },
  api: (t, respond, options) => apiDriver(t, respond, options),
  // Safari's Navigation API has no precommit handlers.
  "api without precommit": (t, respond, options) => apiDriver(t, respond, { precommit: false, ...options }),
};

const apiDriver = async (t, respond = slow, options = {}) => {
  const s = await setupApi(t, { answer: respond, ...options });
  const controllers = [];
  return {
    ...s,
    controllers,
    follow: (id) => {
      const el = s.doc.getElementById(id);
      const controller = new AbortController();
      controllers.push(controller);
      s.window.go({ url: el.getAttribute("href"), sourceElement: el }, controller);
    },
    back: async () => {
      s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false });
      await flush();
    },
  };
};

// open sets driver up with the clock faked and two links of its own, "one"
// to /b and "two" to /c; html is the html element.
const open = async (t, driver, respond, options) => {
  quiet(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = await drivers[driver](t, respond, options);
  s.doc.body.appendChild(h("a", { href: "/b", id: "one" }));
  s.doc.body.appendChild(h("a", { href: "/c", id: "two" }));
  return { ...s, html: s.doc.documentElement, link: (id) => s.doc.getElementById(id) };
};

const pending = (el) => el.hasAttribute(pendingAttribute);

// recordLoads records, for each document load s's window starts, its kind
// and whether the html element or any link carried a mark then.
const recordLoads = (s) => {
  const seen = [];
  for (const kind of ["assign", "replace", "reload"]) {
    const load = s.window.location[kind];
    s.window.location[kind] = (url) => {
      seen.push([kind, pending(s.html) || s.doc.querySelectorAll("a").some(pending)]);
      load(url);
    };
  }
  return seen;
};

for (const driver of Object.keys(drivers)) {
  // Scenarios "Slow destination", "Slow navigation" and "Shown in place".
  test(`${driver}: a slow navigation marks the link at once and the document after 200 ms`, async (t) => {
    const s = await open(t, driver);
    const atAnnounce = [];
    s.doc.addEventListener("templstack:navigate", () => atAnnounce.push(pending(s.html)));
    const one = s.link("one");
    s.follow("one");
    await flush();
    assert.equal(one.getAttribute(pendingAttribute), "", "the link at once");
    assert.equal(pending(s.html), false);
    t.mock.timers.tick(pendingDelay - 1);
    assert.equal(pending(s.html), false, "not before 200 ms");
    t.mock.timers.tick(1);
    assert.equal(s.html.getAttribute(pendingAttribute), "", "the document after 200 ms");
    await answer(s.requests[0]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(pending(s.html), false);
    assert.equal(pending(one), false);
    assert.deepEqual(atAnnounce, [false], "removed before templstack:navigate");
  });

  // A redirect's busy mark (busy.js) is handed over to the navigation: it
  // goes in the same task as the navigation's own mark appears.
  test(`${driver}: a busy count handed over ends as the document is marked`, async (t) => {
    const s = await open(t, driver);
    const end = countRequest(s.doc);
    t.mock.timers.tick(busyDelay);
    assert.equal(s.html.hasAttribute(busyAttribute), true);
    handOver(s.doc, end);
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay - 1);
    assert.deepEqual([pending(s.html), s.html.hasAttribute(busyAttribute)], [false, true], "the busy mark until then");
    t.mock.timers.tick(1);
    assert.deepEqual([pending(s.html), s.html.hasAttribute(busyAttribute)], [true, false], "one task: one mark for the other");
    await answer(s.requests[0]);
    end();
    assert.equal(s.html.hasAttribute(busyAttribute), false);
  });

  // Scenario "Fast navigation".
  test(`${driver}: a fast navigation never marks the document`, async (t) => {
    const s = await open(t, driver);
    s.follow("one");
    await flush();
    t.mock.timers.tick(50);
    await answer(s.requests[0]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    t.mock.timers.tick(1000);
    assert.equal(pending(s.html), false);
  });

  // Scenario "Second click": latest wins, and the document's timer is kept.
  test(`${driver}: a second click moves the link mark and keeps the document's timer`, async (t) => {
    const s = await open(t, driver);
    const [one, two] = [s.link("one"), s.link("two")];
    s.follow("one");
    await flush();
    t.mock.timers.tick(150);
    s.follow("two");
    await flush();
    assert.equal(pending(one), false);
    assert.equal(pending(two), true);
    t.mock.timers.tick(50);
    assert.equal(pending(s.html), true, "200 ms after the first click");
    await answer(s.requests.at(-1));
    assert.equal(s.doc.body.getAttribute("class"), "/c");
    assert.equal(pending(s.html), false);
    assert.equal(pending(two), false);
  });

  // Scenario "Fallback to a document load".
  test(`${driver}: both marks are removed before a document load`, async (t) => {
    const s = await open(t, driver);
    const seen = recordLoads(s);
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    s.requests[0].respond(200, "application/pdf", "", "", pageHeaders);
    await flush();
    assert.deepEqual(s.window.loads, [["assign", "https://site.test/b"]]);
    assert.deepEqual(seen, [["assign", false]]);
  });

  test(`${driver}: go to a destination that loads as a document ends the marks of the navigation under way`, async (t) => {
    const s = await open(t, driver);
    const seen = recordLoads(s);
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    // follow settles once the page is left (mocked timers hold the fake's
    // pagehide).
    const going = $.follow("/x/y/z", { replace: false });
    await flush();
    assert.deepEqual(seen, [["assign", false]]);
    s.window.fire("pagehide", { persisted: false });
    await going;
  });

  test(`${driver}: back whose destination loads as a document removes the marks first`, async (t) => {
    const s = await open(t, driver, (r) => (new URL(r.url).pathname === "/b" ? [200, "text/html", "/b"] : null));
    s.follow("one");
    await flush();
    const seen = recordLoads(s);
    await s.back();
    t.mock.timers.tick(pendingDelay);
    s.requests.at(-1).respond(200, "application/pdf", "", "", pageHeaders);
    await flush();
    assert.equal(seen.length, 1);
    assert.equal(seen[0][1], false);
  });

  // Scenario "Return from the back-forward cache".
  test(`${driver}: a page restored from the back-forward cache shows no mark`, async (t) => {
    const s = await open(t, driver);
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    s.window.fire("pageshow", { persisted: false });
    assert.equal(pending(s.html), true, "a fresh load is no restore");
    s.window.fire("pageshow", { persisted: true });
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
  });

  // Scenario "Back shown in place".
  test(`${driver}: back shown in place marks the document only`, async (t) => {
    const s = await open(t, driver, (r) => (new URL(r.url).pathname === "/b" ? [200, "text/html", "/b"] : null));
    s.follow("one");
    await flush();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    const links = s.doc.querySelectorAll("a");
    await s.back();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    assert.ok(links.every((el) => !pending(el)));
    await answer(s.requests.at(-1));
    assert.equal(s.doc.body.getAttribute("class"), "/a");
    assert.equal(pending(s.html), false);
  });

  // Scenario "Hover prefetch".
  test(`${driver}: a prefetch marks nothing`, async (t) => {
    const s = await open(t, driver);
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "pointerover", target: s.link("one") });
    t.mock.timers.tick(100);
    await flush();
    assert.equal(s.requests.length, 1, "prefetched");
    t.mock.timers.tick(1000);
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
  });

  // Scenarios "Application's pending attribute" and "Pending mark during
  // the swap".
  test(`${driver}: the application's own attributes stay and the swap leaves the document's mark`, async (t) => {
    const s = await open(t, driver);
    const [one, two] = [s.link("one"), s.link("two")];
    one.setAttribute(pendingAttribute, "mine");
    s.follow("one");
    await flush();
    s.follow("two");
    await flush();
    assert.equal(one.getAttribute(pendingAttribute), "mine");
    t.mock.timers.tick(pendingDelay);
    const started = s.started.length;
    await answer(s.requests.at(-1));
    assert.equal(s.started.length, started + 1);
    assert.equal(one.getAttribute(pendingAttribute), "mine", "after the navigation ended");
    assert.equal(pending(two), false);
    assert.equal(pending(s.html), false);
    assert.equal(copiesAttribute(pendingAttribute), false, "neither copied nor removed by the swap");
  });

  test(`${driver}: go marks the document but no link`, async (t) => {
    const s = await open(t, driver);
    const going = $.follow("/b", { replace: false });
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    assert.ok(s.doc.querySelectorAll("a").every((el) => !pending(el)));
    await answer(s.requests[0]);
    await going;
    assert.equal(pending(s.html), false);
  });

  test(`${driver}: the start of the new page throwing ends the marks`, async (t) => {
    const s = await open(t, driver, slow, {
      start: () => {
        throw new Error("the page did not start");
      },
    });
    const one = s.link("one");
    s.follow("one");
    await flush();
    await answer(s.requests[0]);
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), false);
    assert.equal(pending(one), false);
  });

  test(`${driver}: a click on the link already pending keeps its mark until the navigation ends`, async (t) => {
    const s = await open(t, driver);
    const one = s.link("one");
    s.follow("one");
    await flush();
    s.follow("one");
    await flush();
    assert.equal(one.getAttribute(pendingAttribute), "");
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    await answer(s.requests.at(-1));
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(pending(one), false);
    assert.equal(pending(s.html), false);
  });

  // A redirect hop is part of the navigation: the marks stay until the
  // destination is shown.
  test(`${driver}: the marks stay through a redirect and end when the destination is shown`, async (t) => {
    const s = await open(t, driver);
    const one = s.link("one");
    s.follow("one");
    await flush();
    s.requests[0].respond(204, "", "", "", { ...pageHeaders, "X-Templstack-Redirect": "/c" });
    await flush();
    assert.equal(pending(one), true, "the link through the hop");
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    await answer(s.requests[1]);
    assert.equal(s.doc.body.getAttribute("class"), "/c");
    assert.equal(pending(one), false);
    assert.equal(pending(s.html), false);
  });

  // Scenario "Loop of redirects" of add-redirects: after the cap the
  // destination loads as a document, the marks removed first.
  test(`${driver}: a redirect loop past the cap removes the marks before the document load`, async (t) => {
    const hops = { "/b": "/c", "/c": "/b" };
    const s = await open(t, driver, (r) => [204, "", "", "", { ...pageHeaders, "X-Templstack-Redirect": hops[new URL(r.url).pathname] }]);
    const seen = recordLoads(s);
    s.follow("one");
    for (let i = 0; i < 4; i++) await flush();
    assert.equal(s.requests.length, maxRedirects + 1);
    assert.deepEqual(seen, [["assign", false]]);
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), false, "the document's timer is gone");
  });

  // The destination's own data-templstack-pending on its html element is
  // neither copied nor taken for the runtime's mark.
  test(`${driver}: a destination whose html element carries the pending attribute leaves no mark`, async (t) => {
    const s = await open(t, driver);
    const { DOMParser } = globalThis;
    globalThis.DOMParser = class {
      parseFromString(text) {
        const next = new DOMParser().parseFromString(text);
        next.documentElement.setAttribute(pendingAttribute, "theirs");
        return next;
      }
    };
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(s.html.getAttribute(pendingAttribute), "");
    await answer(s.requests[0]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(pending(s.html), false);
  });

  test(`${driver}: a refused redirect destination ends the marks`, async (t) => {
    const s = await open(t, driver);
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    s.requests[0].respond(204, "", "", "", { ...pageHeaders, "X-Templstack-Redirect": "//evil.example" });
    await flush();
    assert.deepEqual(s.window.loads, []);
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
  });
}

// The html element's mark stays through the swap until the destination is
// shown: the page's bindings start while it is still there.
test("history: the swap leaves the document's mark until the destination is shown", async (t) => {
  quiet(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = await setupHistory(t, "/a", { answer: slow });
  const html = s.doc.documentElement;
  const atStart = [];
  s.started.push = (body) => atStart.push(pending(html));
  s.click("to/b");
  await flush();
  t.mock.timers.tick(pendingDelay);
  await answer(s.requests[0]);
  assert.deepEqual(atStart, [true]);
  assert.equal(pending(html), false);
});

// A move to an entry of the page on screen during a navigation ends it,
// under the History driver, and its marks with it.
test("history: a fragment entry of the page on screen ends the marks", async (t) => {
  const s = await open(t, "history");
  s.follow("one");
  await flush();
  t.mock.timers.tick(pendingDelay);
  s.window.followFragment("#x");
  await flush();
  assert.equal(pending(s.html), false);
  assert.equal(pending(s.link("one")), false);
});

// An entry the runtime cannot show, reached during a navigation, loads as a
// document: the marks go first.
test("history: back to an unknown entry during a navigation removes the marks before the load", async (t) => {
  const s = await open(t, "history");
  const { pushState } = Object.getPrototypeOf(s.history);
  pushState.call(s.history, null, "", "/z");
  pushState.call(s.history, null, "", "/y");
  const seen = recordLoads(s);
  s.follow("one");
  await flush();
  t.mock.timers.tick(pendingDelay);
  s.history.back();
  await flush();
  assert.deepEqual(seen, [["reload", false]]);
});

test("api: a traversal that loads as a document removes the marks first", async (t) => {
  const s = await open(t, "api");
  const seen = recordLoads(s);
  s.follow("one");
  await flush();
  t.mock.timers.tick(pendingDelay);
  s.window.go({ url: "/zzz", navigationType: "traverse", cancelable: false });
  await flush();
  assert.deepEqual(seen, [["reload", false]]);
});

// Every other move between entries during a navigation that the History
// driver does not show in place ends the navigation's marks: to the
// application's entry of the page on screen, to an entry of that page whose
// state takes no mark, and to the runtime's entry of a path that is no page.
for (const [name, entries, step] of [
  ["the application's entry", (history) => {
    history.pushState({ app: 1 }, "", "/p");
    history.back();
  }, 1],
  ["an entry whose state takes no mark", (history) => {
    Object.getPrototypeOf(history).pushState.call(history, "state", "", "/a#q");
    history.back();
  }, 1],
  ["the runtime's entry of no page", (history) => {
    const { pushState } = Object.getPrototypeOf(history);
    pushState.call(history, { templstack: { key: "k9" } }, "", "/x/y/z");
    pushState.call(history, null, "", "/w");
  }, -1],
]) {
  test(`history: a move to ${name} during a navigation ends the marks`, async (t) => {
    const s = await open(t, "history");
    entries(s.history);
    await flush();
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    s.history.go(step);
    await flush();
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
  });
}

// Scenario "Stop" of the Navigation API: an abort without a newer
// navigation ends the marks.
for (const precommit of [true, false]) {
  test(`api: the visitor stopping a navigation ends the marks (precommit ${precommit})`, async (t) => {
    const s = await open(t, "api", slow, { precommit });
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    s.window.stop(s.controllers[0]);
    await flush();
    t.mock.timers.tick(1); // the end of the task that stopped
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
  });

  // The prefetched page does not watch the navigation's signal: the marks
  // end at the Stop, not when the prefetch answers.
  test(`api: stopping a navigation to a prefetched destination ends the marks at once (precommit ${precommit})`, async (t) => {
    const s = await open(t, "api", slow, { precommit });
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "pointerover", target: s.link("one") });
    t.mock.timers.tick(100);
    await flush();
    assert.equal(s.requests.length, 1, "prefetched, not answered yet");
    s.follow("one");
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    s.window.stop(s.controllers[0]);
    await flush();
    t.mock.timers.tick(1);
    assert.equal(pending(s.html), false);
    assert.equal(pending(s.link("one")), false);
    assert.equal(s.requests.length, 1, "the click used the prefetch");
  });

  test(`api: a newer navigation keeps the marks of the aborted one (precommit ${precommit})`, async (t) => {
    const s = await open(t, "api", slow, { precommit });
    s.follow("one");
    await flush();
    s.window.navigation.transition = { finished: Promise.withResolvers().promise };
    s.follow("two");
    s.controllers[0].abort();
    await flush();
    t.mock.timers.tick(pendingDelay);
    assert.equal(pending(s.html), true);
    assert.equal(pending(s.link("two")), true);
  });
}
