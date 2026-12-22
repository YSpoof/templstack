// Fetching ahead (add-prefetch-triggers): the values and triggers of
// testdata/preload.json, keyboard focus, visible links, the limits, slow
// connections and the links never fetched ahead, under the History driver's
// fake with a fake clock and a fake IntersectionObserver.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock } from "./taskEnd.mjs";
import { readFileSync } from "node:fs";
import { prefetchConcurrent, prefetchDelay, preloadOf, triggersOf, visibleDelay, visiblePerPage } from "../prefetch.js";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { pageHeader, paths, settle, setup } from "./navigateHistoryFake.mjs";
import { forgetPages } from "../navigate.js";
import { fakeObservers, focusVisible } from "./prefetchFake.mjs";

const table = JSON.parse(readFileSync(new URL("../testdata/preload.json", import.meta.url), "utf8"));
const preload = "data-templstack-preload";
const attrs = (value) => (value === null ? {} : { [preload]: value });

test("values resolve and trigger as the shared table says", () => {
  assert.deepEqual(Object.keys(table).sort(), ["chains", "constants", "triggers"]);
  assert.deepEqual(table.constants, { prefetchDelay, visibleDelay, prefetchConcurrent, visiblePerPage });
  for (const c of table.chains) {
    assert.deepEqual(Object.keys(c).sort(), ["chain", "value", "why"]);
    // The chain runs from the outermost ancestor to the link.
    const [own, ...above] = c.chain.toReversed();
    const link = h("a", { href: "/b", ...attrs(own) });
    let top = link;
    for (const value of above) top = h("div", attrs(value), top);
    makeDocument(h("html", {}, h("body", {}, top)));
    assert.equal(preloadOf(link), c.value, `${c.why}: ${JSON.stringify(c.chain)}`);
  }
  for (const c of table.triggers) {
    assert.deepEqual(Object.keys(c).sort(), ["connection", "triggers", "value"]);
    assert.deepEqual(triggersOf(c.value, c.connection ?? undefined), c.triggers, JSON.stringify(c));
  }
  for (const value of ["hover", "visible", "off", "eager", "", null]) {
    assert.ok(table.chains.some((c) => c.value === value), `chain with ${value}`);
    assert.ok(table.triggers.some((c) => c.value === value && c.connection === null), `triggers of ${value}`);
  }
});

// prepare installs the History driver on /a with a fake clock and a fake
// observer, adds a list of links to paths under <ul data-templstack-preload=
// value> (ids "v" + path) and binds the body, as the runtime does. Requests
// wait for respond unless answer says otherwise.
const prepare = async (t, { value = "visible", links = [], connection, answer = () => null, observer = true } = {}) => {
  const io = fakeObservers();
  clock(t, { apis: ["setTimeout"] });
  const s = await setup(t, "/a", {
    answer,
    before: (window) => {
      if (observer) window.IntersectionObserver = io.Observer;
      if (connection) window.navigator.connection = connection;
    },
  });
  s.doc.body.appendChild(h("ul", attrs(value), ...links.map((path) => h("a", { href: path, id: `v${path}` }))));
  const owner = start(s.doc.body, {});
  const el = (id) => s.doc.getElementById(id);
  const respond = async (request) => {
    request.respond(200, "text/html", new URL(request.url).pathname, "", pageHeader);
    await settle();
  };
  return { ...s, io, owner, el, respond, tick: (ms) => mock.timers.tick(ms) };
};

const list = (n) => Array.from({ length: n }, (_, i) => `/p/${i}`);

// Scenarios "Tabbing to a link" and "Tabbing past".
test("a keyboard focus resting 80 ms fetches ahead; tabbing past and a pointer's focus do not", async (t) => {
  const s = await prepare(t, { value: "hover", links: list(3) });
  const focus = (id) => s.doc.dispatchEvent({ type: "focusin", target: s.el(id) });
  const blur = (id) => s.doc.dispatchEvent({ type: "focusout", target: s.el(id) });
  focus("v/p/0");
  s.tick(50);
  blur("v/p/0");
  focus("v/p/1");
  s.tick(prefetchDelay);
  assert.deepEqual(paths(s.requests), ["/p/1"]);
  focusVisible.value = false;
  t.after(() => (focusVisible.value = true));
  blur("v/p/1");
  focus("v/p/2");
  s.tick(500);
  assert.deepEqual(paths(s.requests), ["/p/1"], "a pointer's focus: its click follows anyway");
});

// Scenarios "Results list" and "Scrolled past".
test("links in the viewport for 200 ms are fetched ahead with low priority; one scrolled past is not", async (t) => {
  const s = await prepare(t, { links: list(4), answer: (r) => [200, "text/html", new URL(r.url).pathname] });
  const [a, b, c, d] = list(4).map((path) => s.el(`v${path}`));
  assert.ok([a, b, c, d].every(s.io.watches), "the walk handed the links over");
  s.io.show(a, b, c, d);
  s.tick(100);
  s.io.hide(d);
  s.tick(150);
  await settle();
  assert.deepEqual(paths(s.requests).sort(), ["/p/0", "/p/1", "/p/2"]);
  assert.ok(s.requests.every((r) => r.init.priority === "low"));
  s.tick(1000);
  assert.equal(s.requests.length, 3);
});

// Scenario "Long list", and once per page.
test("at most 8 visible prefetches per page, never more than 2 at once, each link once", async (t) => {
  const s = await prepare(t, { links: list(20) });
  const links = list(20).map((path) => s.el(`v${path}`));
  s.io.show(...links);
  s.tick(visibleDelay);
  for (let answered = 0; answered < s.requests.length; answered++) {
    assert.ok(s.requests.length - answered <= prefetchConcurrent, `${s.requests.length} requested, ${answered} answered`);
    await s.respond(s.requests[answered]);
  }
  assert.equal(s.requests.length, visiblePerPage);
  s.io.hide(...links);
  s.io.show(...links);
  s.tick(visibleDelay);
  await settle();
  assert.equal(s.requests.length, visiblePerPage, "each link once per page");
});

// Scenario "Hover during visible prefetches".
test("a hover goes before the waiting visible prefetches", async (t) => {
  const s = await prepare(t, { links: list(5) });
  s.el("to/b").setAttribute(preload, "hover");
  s.io.show(...list(5).map((path) => s.el(`v${path}`)));
  s.tick(visibleDelay);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1"]);
  s.doc.dispatchEvent({ type: "pointerover", target: s.el("to/b") });
  s.tick(prefetchDelay);
  assert.equal(s.requests.length, 2, "both slots taken");
  await s.respond(s.requests[0]);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/b"]);
});

test("a touch start aborts the older of two visible prefetches", async (t) => {
  const s = await prepare(t, { links: list(3) });
  s.el("to/c").setAttribute(preload, "hover");
  s.io.show(...list(3).map((path) => s.el(`v${path}`)));
  s.tick(visibleDelay);
  s.doc.dispatchEvent({ type: "touchstart", target: s.el("to/c") });
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/c"]);
  assert.deepEqual(s.requests.map((r) => r.aborted), [true, false, false]);
  assert.equal(s.requests[2].init.priority, "auto");
});

test("a press aborts the older of two visible prefetches, also for a link without preload", async (t) => {
  const s = await prepare(t, { links: list(3) });
  s.io.show(...list(3).map((path) => s.el(`v${path}`)));
  s.tick(visibleDelay);
  s.doc.dispatchEvent({ type: "pointerdown", target: s.el("to/c"), button: 0, pointerType: "mouse" });
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/c"]);
  assert.deepEqual(s.requests.map((r) => r.aborted), [true, false, false]);
  assert.equal(s.requests[2].init.priority, "auto");
});

test("a navigation drops the waiting prefetches", async (t) => {
  const s = await prepare(t, { links: list(5) });
  s.io.show(...list(5).map((path) => s.el(`v${path}`)));
  s.tick(visibleDelay);
  s.click("to/b");
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/b"]);
  await s.respond(s.requests[0]);
  await s.respond(s.requests[1]);
  assert.equal(s.requests.length, 3, "nothing waiting is fetched");
});

test("a link armed for the viewport is not fetched after a navigation starts", async (t) => {
  const s = await prepare(t, { links: list(1) });
  s.io.show(s.el("v/p/0"));
  s.tick(100);
  s.click("to/b");
  s.tick(visibleDelay);
  assert.deepEqual(paths(s.requests), ["/b"]);
});

test("nothing is fetched ahead when the visitor asked to save data", async (t) => {
  const s = await prepare(t, { links: list(2), connection: { saveData: true } });
  s.io.show(s.el("v/p/0"));
  s.doc.dispatchEvent({ type: "pointerover", target: s.el("v/p/1") });
  s.doc.dispatchEvent({ type: "touchstart", target: s.el("v/p/1") });
  s.tick(1000);
  assert.deepEqual(s.requests, []);
});

// Scenario "2G connection".
test("on a 2g connection visible acts as hover", async (t) => {
  const connection = { effectiveType: "2g" };
  const s = await prepare(t, { links: list(2), connection });
  s.io.show(s.el("v/p/0"), s.el("v/p/1"));
  s.tick(1000);
  assert.deepEqual(s.requests, []);
  s.doc.dispatchEvent({ type: "pointerover", target: s.el("v/p/1") });
  s.tick(prefetchDelay);
  assert.deepEqual(paths(s.requests), ["/p/1"]);
  // Read when a trigger fires: a faster connection counts at once.
  connection.effectiveType = "4g";
  s.io.hide(s.el("v/p/0"));
  s.io.show(s.el("v/p/0"));
  s.tick(visibleDelay);
  assert.deepEqual(paths(s.requests), ["/p/1", "/p/0"]);
});

// Scenarios "Link to the page on screen", "Excluded after arming", "Hover
// without the attribute", "Turned off below" and "Unknown value".
test("links to the page on screen, excluded or off and unknown values are never fetched ahead", async (t) => {
  const s = await prepare(t, { links: ["/p/0", "/a"] });
  s.el("to/a").setAttribute(preload, "hover");
  s.el("to/b").setAttribute(preload, "eager");
  s.el("to/c").setAttribute(preload, "off");
  for (const id of ["to/a", "to/b", "to/c", "to/docs/b"]) {
    s.doc.dispatchEvent({ type: "pointerover", target: s.el(id) });
    s.tick(prefetchDelay);
    s.doc.dispatchEvent({ type: "touchstart", target: s.el(id) });
    s.doc.dispatchEvent({ type: "focusin", target: s.el(id) });
    s.tick(prefetchDelay);
  }
  s.io.show(s.el("v/p/0"), s.el("v/a"));
  s.tick(100);
  s.el("v/p/0").setAttribute("data-templstack-reload", "");
  s.tick(visibleDelay);
  await settle();
  assert.deepEqual(s.requests, []);
});

// Links of a shard's new content are watched, and those of the content it
// replaced are not any more; a released owner takes its links along.
test("shard content is watched and released with its owner", async (t) => {
  const s = await prepare(t);
  const { fetch } = fakeFetch(() => [200, "text/html", "<nav>"]);
  let made = 0;
  s.doc.fragments.set("<nav>", () => h("a", { href: `/p/${made}`, id: `shard${made++}` }));
  const shard = h("ul", attrs("visible"), comment(`ts# menu 1 ${JSON.stringify([[0, "t", ""]])}`), comment("/ts#"));
  s.doc.body.appendChild(shard);
  const owner = start(shard, {}, { fetch });
  owner.signals.get("0").set("x");
  await settle();
  const first = s.el("shard0");
  assert.ok(s.io.watches(first));
  s.io.show(first);
  s.tick(100);
  owner.signals.get("0").set("y");
  await settle();
  assert.equal(s.io.watches(first), false, "the replaced content is released");
  assert.ok(s.io.watches(s.el("shard1")));
  s.tick(visibleDelay);
  assert.deepEqual(s.requests, [], "the released link's timer is gone");
  owner.dispose();
  assert.equal(s.io.watches(s.el("shard1")), false);
});

// Review finding 1: a prefetch that never answers gives up its slot after
// the cache lifetime, unless a navigation took it.
test("a prefetch that never answers is aborted after 30 seconds and frees its slot", async (t) => {
  const s = await prepare(t, { value: "hover", links: list(3) });
  for (const path of list(3)) {
    s.doc.dispatchEvent({ type: "touchstart", target: s.el(`v${path}`) });
  }
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1"], "both slots taken, the third waits");
  s.tick(30_000);
  await settle();
  assert.deepEqual(s.requests.map((r) => r.aborted), [true, true, false]);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/p/2"]);
});

// Review finding 3: a waiting visible prefetch goes when its link leaves
// the view or its part of the page is released.
test("a visible link that leaves the view or is released while it waits is not fetched", async (t) => {
  const s = await prepare(t, { links: list(4) });
  const links = list(4).map((path) => s.el(`v${path}`));
  s.io.show(...links);
  s.tick(visibleDelay);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1"], "two wait");
  s.io.hide(links[2]);
  s.owner.dispose(); // releases every link of the list
  await s.respond(s.requests[0]);
  await s.respond(s.requests[1]);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1"]);
});

// Review finding 4: a link that waits from a hover keeps its place when it
// also comes into view.
test("a link waiting from a hover is not moved behind the visible ones when it comes into view", async (t) => {
  const s = await prepare(t, { links: list(4) });
  const links = list(4).map((path) => s.el(`v${path}`));
  s.io.show(links[0], links[1]);
  s.tick(visibleDelay);
  s.doc.dispatchEvent({ type: "pointerover", target: links[3] });
  s.tick(prefetchDelay);
  s.io.show(links[2], links[3]);
  s.tick(visibleDelay);
  await s.respond(s.requests[0]);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/p/3"]);
});

// Review finding 5: a visible link counts when it is fetched, not when it
// waits; a navigation that stops leaves the page's links in view armed
// again.
test("a visible link dropped by a navigation that stopped is fetched once the page stays", async (t) => {
  const error = console.error;
  console.error = () => {};
  t.after(() => (console.error = error));
  const refused = [204, "", "", "", { "X-Templstack-Redirect": "//elsewhere.test/" }];
  const s = await prepare(t, { links: list(3), answer: (r) => (new URL(r.url).pathname === "/b" ? refused : null) });
  s.io.show(...list(3).map((path) => s.el(`v${path}`)));
  s.tick(visibleDelay);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1"], "/p/2 waits");
  s.click("to/b"); // drops what waits; its destination is refused, the page stays
  await settle();
  await s.respond(s.requests[0]);
  await s.respond(s.requests[1]);
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/b"]);
  s.tick(visibleDelay);
  await settle();
  assert.deepEqual(paths(s.requests), ["/p/0", "/p/1", "/b", "/p/2"]);
});

test("a visible prefetch a touch aborted does not count against the page", async (t) => {
  const s = await prepare(t, { links: list(9) });
  s.el("to/c").setAttribute(preload, "hover");
  const links = list(9).map((path) => s.el(`v${path}`));
  s.io.show(...links);
  s.tick(visibleDelay);
  s.doc.dispatchEvent({ type: "touchstart", target: s.el("to/c") });
  assert.equal(s.requests[0].aborted, true);
  for (let answered = 1; answered < s.requests.length; answered++) await s.respond(s.requests[answered]);
  const visible = paths(s.requests).filter((path) => path.startsWith("/p/"));
  assert.equal(visible.length, visiblePerPage + 1, "eight fetched, besides the aborted one");
});

// Review finding 6: once a page spent its visible prefetches, links coming
// into view arm nothing.
test("once eight visible links were fetched, links coming into view arm no timer", async (t) => {
  const s = await prepare(t, { links: list(12), answer: (r) => [200, "text/html", new URL(r.url).pathname] });
  const links = list(12).map((path) => s.el(`v${path}`));
  s.io.show(...links.slice(0, 8));
  s.tick(visibleDelay);
  await settle();
  assert.equal(s.requests.length, visiblePerPage);
  const mocked = globalThis.setTimeout;
  let armed = 0;
  globalThis.setTimeout = (fn, ms, ...rest) => {
    if (ms === visibleDelay) armed++;
    return mocked(fn, ms, ...rest);
  };
  try {
    s.io.show(...links.slice(8));
  } finally {
    globalThis.setTimeout = mocked;
  }
  assert.equal(armed, 0);
});

// Review finding 7: a prefetch says so in X-Templstack-Prefetch; the click's
// own request does not, and a prefetch a click takes stays what it was.
test("a prefetch carries X-Templstack-Prefetch besides X-Templstack-Navigate and the head on screen", async (t) => {
  const s = await prepare(t, { value: "hover", links: list(1), answer: (r) => [200, "text/html", new URL(r.url).pathname] });
  s.doc.dispatchEvent({ type: "touchstart", target: s.el("v/p/0") });
  s.click("to/b");
  await settle();
  const headers = s.requests.map((r) => r.init.headers);
  assert.deepEqual(headers, [
    { Accept: "text/html", "X-Templstack-Navigate": "1", "X-Templstack-Prefetch": "1", "X-Templstack-Head": "head1" },
    { Accept: "text/html", "X-Templstack-Navigate": "1", "X-Templstack-Head": "head1" },
  ]);
});

// The review's missing cases.

const forgets = { forgetPages: (doc) => forgetPages(doc), "the tab shown again": (doc) => doc.dispatchEvent({ type: "visibilitychange", target: doc }) };
for (const [name, forget] of Object.entries(forgets)) {
  test(`${name} during a prefetch drops it: the click asks again`, async (t) => {
    const s = await prepare(t, { value: "hover", links: list(1) });
    s.doc.dispatchEvent({ type: "touchstart", target: s.el("v/p/0") });
    forget(s.doc); // the prefetch is still under way
    await s.respond(s.requests[0]);
    s.click("v/p/0");
    await settle();
    assert.deepEqual(paths(s.requests), ["/p/0", "/p/0"]);
  });
}

test("a pointer that focuses a link and clicks it makes one request", async (t) => {
  const s = await prepare(t, { value: "hover", links: list(1), answer: (r) => [200, "text/html", new URL(r.url).pathname] });
  focusVisible.value = false;
  t.after(() => (focusVisible.value = true));
  s.doc.dispatchEvent({ type: "pointerover", target: s.el("v/p/0") });
  s.tick(50);
  s.doc.dispatchEvent({ type: "focusin", target: s.el("v/p/0") });
  s.click("v/p/0");
  await settle();
  s.tick(1000);
  assert.deepEqual([paths(s.requests), s.navigated], [["/p/0"], ["/p/0"]]);
});

test("visible links that differ only in their fragment share one request", async (t) => {
  const s = await prepare(t, { links: ["/p/0#a", "/p/0#b"] });
  s.io.show(s.el("v/p/0#a"), s.el("v/p/0#b"));
  s.tick(visibleDelay);
  await settle();
  assert.deepEqual(paths(s.requests), ["/p/0"]);
});

test("visible links that download, open elsewhere or lead to another origin are never fetched", async (t) => {
  const s = await prepare(t);
  const others = [h("a", { href: "/p/0", download: "" }), h("a", { href: "/p/1", target: "_blank" }), h("a", { href: "https://other.test/p/2" })];
  const list = h("ul", attrs("visible"), ...others);
  s.doc.body.appendChild(list);
  start(list, {});
  s.io.show(...others);
  s.tick(1000);
  assert.deepEqual(s.requests, []);
});

test("without IntersectionObserver visible links are fetched on hover only", async (t) => {
  const s = await prepare(t, { links: list(1), observer: false });
  assert.equal(s.io.watches(s.el("v/p/0")), false);
  s.doc.dispatchEvent({ type: "pointerover", target: s.el("v/p/0") });
  s.tick(prefetchDelay);
  assert.deepEqual(paths(s.requests), ["/p/0"]);
});

test("links walked before the page list loaded are watched once it has", async (t) => {
  const io = fakeObservers();
  const patterns = Promise.withResolvers();
  const s = await setup(t, "/a", { patterns: patterns.promise, before: (window) => (window.IntersectionObserver = io.Observer) });
  s.doc.body.appendChild(h("ul", attrs("visible"), h("a", { href: "/p/0", id: "early" })));
  start(s.doc.body, {});
  assert.equal(io.watches(s.doc.getElementById("early")), false, "no observer before the list");
  patterns.resolve(["/{}", "/{}/{}"]);
  await settle();
  assert.equal(io.watches(s.doc.getElementById("early")), true);
});

// A link's address is content: one that is no URL (http://[) is no link to
// fetch, and must not stop the others or the navigation's end.
test("a link whose address is no URL is never fetched and breaks nothing: the others are, and a navigation still ends", async (t) => {
  t.mock.method(console, "warn", () => {});
  const answer = (r) => [200, "text/html", new URL(r.url).pathname, "", new URL(r.url).pathname === "/b" ? { "X-Templstack-Page": null } : {}];
  const s = await prepare(t, { links: list(2), answer });
  const bad = h("a", { href: "http://[", id: "bad" });
  const more = h("ul", attrs("visible"), bad);
  s.doc.body.appendChild(more);
  start(more, {});
  const [a, b] = list(2).map((path) => s.el(`v${path}`));
  s.io.show(bad, a, b);
  s.tick(visibleDelay);
  await settle();
  assert.deepEqual(paths(s.requests).sort(), ["/p/0", "/p/1"]);
  for (const type of ["pointerover", "pointerdown", "touchstart", "focusin"]) s.doc.dispatchEvent({ type, target: bad, button: 0, pointerType: "mouse" });
  // A destination that is no page loads as a document: the navigation ends
  // with the page still on screen, its links in view armed again.
  s.click("to/b");
  await settle();
  assert.deepEqual(s.window.loads, [["assign", "https://site.test/b"]]);
  assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false);
});
