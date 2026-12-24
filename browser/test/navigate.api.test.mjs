// The Navigation API driver against a fake navigation object. The fake
// plays the browser's part: it fires navigate, runs the precommit handler,
// commits (changes the address), then runs the handler.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { setTimeout as sleep } from "node:timers/promises";
import { install } from "../navigate.js";
import { createPages } from "../navigatePage.js";
import { runtimeUrl } from "../ownScript.js";
import { link, origin, page, setup, tokens } from "./navigateApiFake.mjs";
import { fakeObservers } from "./prefetchFake.mjs";
import { start } from "./testStart.mjs";

test("the driver follows what the browser has", async (t) => {
  assert.equal((await setup(t)).driver, "api");
  const bare = { navigation: undefined };
  for (const window of [bare, { navigation: { addEventListener() {} }, NavigateEvent: class {} }]) {
    const doc = page("/a");
    doc.defaultView = Object.assign(window, {
      location: { href: `${origin}/a`, origin },
      history: { state: null, replaceState() {}, scrollRestoration: "auto" },
      navigator: {},
      addEventListener() {},
      scrollTo() {},
    });
    assert.equal(install(doc, () => {}, Promise.resolve(null)), "history");
  }
});

test("a navigation from a marked link is shown in place", async (t) => {
  const { window, doc, requests, started, announced, path } = await setup(t);
  const result = await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(result.intercepted, true);
  assert.equal(result.options.scroll, "manual");
  assert.equal(typeof result.options.precommitHandler, "function");
  assert.equal(requests[0].init.headers["X-Templstack-Navigate"], "1");
  // It asks for a document, so an error answer is the error page.
  assert.equal(requests[0].init.headers.Accept, "text/html");
  assert.equal(path(), "/b");
  assert.equal(doc.body.getAttribute("class"), "/b");
  assert.equal(started[0], doc.body);
  assert.deepEqual(result.scrolls, ["/b"], "the browser scrolls once, after the swap");
  assert.deepEqual(announced, [{ url: `${origin}/b`, driver: "api", swap: "body", render: "server", status: 200 }]);
});

test("other navigations are left to the browser", async (t) => {
  const { window, doc, requests } = await setup(t);
  const cases = [
    { url: "/c", sourceElement: link(doc, "toC") }, // data-templstack-reload
    { url: "/b", sourceElement: null }, // a script
    { url: "/b", sourceElement: link(doc, "toB"), canIntercept: false },
    { url: "/a#x", sourceElement: link(doc, "toB"), hashChange: true },
    { url: "/b", sourceElement: link(doc, "toB"), downloadRequest: "b.txt" },
    { url: "/b", sourceElement: link(doc, "toB"), formData: {} },
    { url: "/a", sourceElement: link(doc, "toB"), navigationType: "reload" },
    { url: "/a#y", navigationType: "traverse", hashChange: true },
    { url: "/a", navigationType: "traverse" }, // the shown page
  ];
  for (const fields of cases) assert.equal((await window.go(fields)).intercepted, false, JSON.stringify(fields.url));
  assert.equal(requests.length, 0);
});

test("without sourceElement the preceding click names the link", async (t) => {
  const { window, doc, path } = await setup(t, { sourceElement: false });
  const click = (id) => {
    const event = { type: "click", target: link(doc, id), button: 0, defaultPrevented: false };
    event.preventDefault = () => (event.defaultPrevented = true);
    doc.dispatchEvent(event);
    return event;
  };
  assert.equal((await window.go({ url: "/b" })).intercepted, false, "no click before it");
  click("toC");
  assert.equal((await window.go({ url: "/c" })).intercepted, false, "a link under data-templstack-reload");
  const event = click("toB");
  assert.equal(event.defaultPrevented, false, "the browser navigates; the driver only intercepts");
  assert.equal((await window.go({ url: "/b" })).intercepted, true);
  assert.equal(path(), "/b");
  assert.equal((await window.go({ url: "/b" })).intercepted, false, "the click counts once");
});

test("a link to the shown page arrives as replace and is intercepted", async (t) => {
  const { window, doc } = await setup(t);
  const result = await window.go({ url: "/a", navigationType: "replace", sourceElement: link(doc, "toB") });
  assert.equal(result.intercepted, true);
});

test("back and forward to another page are shown in place, without a precommit handler", async (t) => {
  const { window, doc, announced } = await setup(t);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  const result = await window.go({ url: "/a", navigationType: "traverse", cancelable: false });
  assert.equal(result.intercepted, true);
  assert.equal(result.options.precommitHandler, undefined);
  assert.equal(doc.body.getAttribute("class"), "/a");
  assert.deepEqual(result.scrolls, ["/a"], "scroll() restores the entry's position");
  assert.deepEqual(announced.map((d) => new URL(d.url).pathname), ["/b", "/a"]);
});

// A destination that answers with a redirect loads as a document: its
// target is not known before it is requested.
test("a redirect loads the destination as a document, before the commit", async (t) => {
  const { window, doc, started, warnings } = await setup(t, {
    answer: (r) => [200, "text/html", "/b2", `${origin}/b2`],
  });
  const result = await window.go({ url: "/b#x", sourceElement: link(doc, "toB") });
  assert.ok(result.cancelled, "the navigation did not commit");
  assert.deepEqual(window.loads, [["assign", `${origin}/b#x`]]);
  assert.deepEqual(started, []);
  assert.match(String(warnings[0][1]), /answers with a redirect/);
});

test("without precommit handlers a redirect puts the address back and loads the destination", async (t) => {
  const { window, doc, started } = await setup(t, { precommit: false, answer: () => [200, "text/html", "/b2", `${origin}/b2`] });
  const result = await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(result.options.precommitHandler, undefined);
  assert.deepEqual(window.replaced, [`${origin}/a`]);
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.deepEqual(started, []);
});

test("a back or forward to a page that now redirects reloads its entry", async (t) => {
  let redirect = false;
  const { window, doc } = await setup(t, { answer: (r) => [200, "text/html", new URL(r.url).pathname, redirect ? `${origin}/elsewhere` : ""] });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  redirect = true;
  await traverse(window, "/a");
  assert.deepEqual(window.loads, [["reload", `${origin}/a`]]);
});


test("a failure before the commit loads the page normally", async (t) => {
  for (const answer of [() => [200, "application/pdf", ""], () => [200, "text/html", "/other/x"]]) {
    const { window, doc, started, warnings } = await setup(t, { answer });
    const result = await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    assert.ok(result.cancelled, "the navigation was cancelled");
    assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
    assert.equal(started.length, 0);
    assert.equal(warnings.length, 1);
  }
});

test("without precommit handlers a failure puts the address back and loads the destination", async (t) => {
  const { window, doc, started } = await setup(t, { precommit: false, answer: () => [200, "application/pdf", ""] });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.deepEqual(window.replaced, [`${origin}/a`], "a download leaves the address as it was");
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.equal(started.length, 0);
});

test("a failed back or forward reloads the entry it went to", async (t) => {
  let fail = false;
  const { window, doc } = await setup(t, { answer: (r) => (fail ? [500, "text/plain", ""] : [200, "text/html", new URL(r.url).pathname]) });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  fail = true;
  await window.go({ url: "/a", navigationType: "traverse", cancelable: false });
  assert.deepEqual(window.loads, [["reload", `${origin}/a`]]);
  assert.deepEqual(window.replaced, []);
});

test("Stop after the address changed loads the page the address shows", async (t) => {
  for (const precommit of [true, false]) {
    const { window, doc } = await setup(t, { precommit, answer: (r) => (String(r.url).endsWith("/b") ? [200, "text/html", "/b"] : null) });
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    const controller = new AbortController();
    const pending = window.go({ url: "/a", navigationType: "traverse", cancelable: false }, controller);
    await settle();
    window.stop(controller); // no navigation is under way any more
    await pending;
    await sleep(5); // the reload waits for the end of the task that stopped
    assert.deepEqual(window.loads, [["reload", `${origin}/a`]], `precommit ${precommit}`);
  }
});

// A newer navigation aborts a back or forward whose page is still on its way
// (as Chrome does: see the fake) and decides what is shown: nothing loads as
// a document, whenever the aborted fetch rejects (during the abort, or while
// the newer navigate event is dispatched, Chrome's order), whether the newer
// one starts in a later task or in the same one, and whether the browser
// shows it (forward again) or loads it as a document (a link the runtime
// leaves to the browser).
test("a back or forward a newer navigation supersedes while its page is fetched loads nothing", async (t) => {
  const newer = {
    forward: (window) => traverse(window, "/b"),
    documentLink: (window, doc) => window.go({ url: "/c", sourceElement: link(doc, "toC") }),
  };
  for (const [kind, sameTask, late] of [
    ["forward", false, true],
    ["forward", true, true],
    ["forward", false, false],
    ["forward", true, false],
    ["documentLink", false, true],
  ]) {
    const name = `${kind}, same task ${sameTask}, late rejection ${late}`;
    const { window, doc, requests, path } = await setup(t, { ignoreAbort: late, answer: (r) => (String(r.url).endsWith("/b") ? [200, "text/html", "/b"] : null) });
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    // The aborted fetch rejects while the newer navigate event is dispatched.
    if (late) window.navigation.addEventListener("navigate", () => requests[1]?.aborted && requests[1].fail(new DOMException("aborted", "AbortError")));
    const first = traverse(window, "/a"); // its page never answers
    if (!sameTask) await settle();
    await Promise.all([first, newer[kind](window, doc)]);
    await sleep(5);
    assert.equal(requests[1].aborted, true, name);
    assert.deepEqual(window.loads, [], name);
    assert.equal(doc.body.getAttribute("class"), "/b", name);
    if (kind === "forward") assert.equal(path(), "/b", name);
  }
});

test("an abort before the address changed loads nothing", async (t) => {
  const { window, doc } = await setup(t, { answer: () => null });
  const controller = new AbortController();
  const pending = window.go({ url: "/b", sourceElement: link(doc, "toB") }, controller);
  await settle();
  window.stop(controller);
  await pending;
  await sleep(5); // past the task that stopped
  assert.deepEqual(window.loads, []);
});

test("the address without its fragment, from a fragment, is the browser's", async (t) => {
  const { window, doc } = await setup(t, { path: "/a#x" });
  assert.equal((await window.go({ url: "/a", sourceElement: link(doc, "toB") })).intercepted, false);
  assert.equal((await window.go({ url: "/a?q", sourceElement: link(doc, "toB") })).intercepted, true);
});

test("a click a later listener cancelled does not mark a script navigation", async (t) => {
  const { window, doc } = await setup(t, { sourceElement: false });
  const event = { type: "click", target: link(doc, "toB"), button: 0, defaultPrevented: false };
  event.preventDefault = () => (event.defaultPrevented = true);
  doc.dispatchEvent(event);
  event.preventDefault(); // a listener after the runtime's: no navigation follows
  // A script navigates to the same URL in the same task.
  assert.equal((await window.go({ url: "/b" })).intercepted, false);
});

test("a navigation superseded while fetching ends silently", async (t) => {
  const { window, doc, requests, started, warnings } = await setup(t, { answer: () => null });
  const controller = new AbortController();
  const pending = window.go({ url: "/b", sourceElement: link(doc, "toB") }, controller);
  await settle();
  controller.abort();
  const result = await pending;
  assert.equal(requests[0].aborted, true);
  assert.ok(result.cancelled);
  assert.deepEqual([window.loads, started, warnings], [[], [], []]);
});

test("a hover prefetch is used by the navigation", async (t) => {
  const { window, doc, requests } = await setup(t);
  link(doc, "toB").setAttribute("data-templstack-preload", "hover");
  doc.dispatchEvent({ type: "pointerover", target: link(doc, "toB") });
  await sleep(150);
  assert.equal(requests.length, 1);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(requests.length, 1);
});

test("a visible prefetch is used by the navigation", async (t) => {
  const io = fakeObservers();
  t.mock.timers.enable({ apis: ["setTimeout"] });
  // The observer starts once the page list has loaded: the fake window gets
  // one before that.
  const patterns = Promise.withResolvers();
  const { window, doc, requests } = await setup(t, { patterns: patterns.promise });
  window.IntersectionObserver = io.Observer;
  patterns.resolve(["/", "/{}", "/{}/{}"]);
  await settle();
  link(doc, "toB").setAttribute("data-templstack-preload", "visible");
  start(doc.body, {});
  io.show(link(doc, "toB"));
  t.mock.timers.tick(200);
  assert.equal(requests.length, 1);
  assert.equal(requests[0].init.priority, "low");
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(requests.length, 1);
  assert.equal(doc.body.getAttribute("class"), "/b");
});

test("the tab shown again forgets the pages fetched ahead", async (t) => {
  const { window, doc, requests } = await setup(t);
  link(doc, "toB").setAttribute("data-templstack-preload", "hover");
  doc.dispatchEvent({ type: "pointerover", target: link(doc, "toB") });
  await sleep(150);
  doc.dispatchEvent({ type: "visibilitychange", target: doc });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(requests.length, 2);
});

test("the destination's token is handed to the page start", async (t) => {
  const { window, doc, startTokens } = await setup(t);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  await window.go({ url: "/a", navigationType: "traverse", cancelable: false });
  assert.deepEqual(startTokens, [tokens["/b"], null], "/a announces none: nothing binds");
});

test("a destination whose script src is relative is read against its own URL", async (t) => {
  // A site in the runtime's own folder: there "runtime.js" is this runtime.
  const site = runtimeUrl.replace(/\/runtime\.js$/, "");
  const { doc } = await setup(t, {
    site,
    answer: (r) => [200, "text/html", new URL(String(r.url)).pathname.replace(new URL(site).pathname, ""), String(r.url)],
  });
  // A file: site is never followed in place, so the destination is
  // prepared directly.
  const pages = createPages(doc, () => {}, "api", Promise.resolve(null));
  const { token } = await pages.prepare(new URL(`${site}/rel`));
  assert.equal(token, tokens["/rel"]);
});

// A parser with scripting off reads a noscript's content as markup, and an
// end tag there can close an ancestor and carry what follows out of it
// (noscript_e2e_test.go): a destination with a noscript outside its head
// loads as a document, where the content is text.
test("a destination with a noscript outside its head loads as a document", async (t) => {
  const { window, doc, startTokens } = await setup(t);
  for (const path of ["/evil", "/evilPlain"]) await window.go({ url: path, sourceElement: link(doc, "toB") });
  assert.deepEqual(startTokens, [], "nothing shown in place");
  assert.equal(doc.getElementById("forged"), null);
  assert.deepEqual(window.loads, [["assign", `${origin}/evil`], ["assign", `${origin}/evilPlain`]]);
});

// traverse goes back or forward to path, an entry the application made with
// pushState.
const traverse = (window, path) => window.go({ url: path, navigationType: "traverse", cancelable: false });

test("without a build no traversal is intercepted", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { window, requests } = await setup(t, { build: null });
  assert.equal((await traverse(window, "/b")).intercepted, false);
  assert.equal(requests.length, 0);
  assert.equal(errors.length, 1, "the missing build is reported");
});

test("a traversal whose response has no page header loads the entry", async (t) => {
  let header = {};
  const { window, doc, started } = await setup(t, { answer: (r) => [200, "text/html", new URL(r.url).pathname, "", header] });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  await window.go({ url: "/c", sourceElement: link(doc, "toB") });
  header = { "X-Templstack-Page": null };
  assert.equal((await traverse(window, "/b")).intercepted, true);
  assert.deepEqual(window.loads, [["reload", `${origin}/b`]]);
  assert.equal(started.length, 2, "nothing more bound");
  assert.equal(doc.body.getAttribute("class"), "/c");
});

test("an application entry of the page on screen is the browser's", async (t) => {
  const { window, requests, path } = await setup(t, { patterns: ["/a", "/b"] });
  window.history.pushState(null, "", "/x");
  window.history.pushState(null, "", "/a?tab=2");
  assert.equal((await traverse(window, "/x")).intercepted, false);
  assert.equal(path(), "/x");
  assert.deepEqual(requests, []);
  assert.deepEqual(window.loads, []);
});

test("an application entry made on another page loads as a document: address and page stay together", async (t) => {
  const { window, doc, requests, announced } = await setup(t, { path: "/b" });
  window.history.pushState(null, "", "/photos/7"); // the application, on page B
  await window.go({ url: "/a", sourceElement: link(doc, "toB") });
  assert.deepEqual(announced.map((d) => new URL(d.url).pathname), ["/a"]);
  const result = await traverse(window, "/photos/7");
  assert.equal(result.intercepted, true);
  assert.deepEqual(window.loads, [["reload", `${origin}/photos/7`]], "the address and the document go there");
  assert.equal(requests.length, 1, "nothing fetched for it");
});

test("an application entry with only another query on a listed page loads as a document on forward", async (t) => {
  const { window, doc, requests } = await setup(t);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  window.history.pushState({ tab: 2 }, "", "/b?tab=2"); // the application, on page B
  await traverse(window, "/a");
  assert.equal(doc.body.getAttribute("class"), "/a");
  assert.equal((await traverse(window, "/b?tab=2")).intercepted, true);
  assert.deepEqual(window.loads, [["reload", `${origin}/b?tab=2`]]);
  assert.equal(requests.length, 2, "not fetched and swapped");
});

test("an unknown entry loads as a document", async (t) => {
  const { window, requests } = await setup(t);
  const result = await traverse(window, "/b");
  assert.equal(result.intercepted, true);
  assert.equal(result.options.scroll, "manual", "the old page does not jump");
  assert.equal(result.options.focusReset, "manual", "nor lose focus");
  assert.deepEqual(window.loads, [["reload", `${origin}/b`]]);
  assert.deepEqual(requests, []);
});

test("without a build of its own the runtime refuses every response, also one without the header", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { doc } = await setup(t, { build: null, answer: () => [200, "text/html", "/b", "", { "X-Templstack-Page": null }] });
  const pages = createPages(doc, () => {}, "api", Promise.resolve(["/{}"]));
  await assert.rejects(pages.prepare(new URL(`${origin}/b`)), /not a page of this build/);
});

test("an abort that leaves an application entry of the page on screen current reloads nothing", async (t) => {
  // Entries: /b (page B), /a (page A, in place), /x (the application's, on A).
  const { window, doc } = await setup(t, { path: "/b", answer: (r) => (new URL(r.url).pathname === "/b" ? null : [200, "text/html", "/a"]) });
  await window.go({ url: "/a", sourceElement: link(doc, "toB") });
  window.history.pushState(null, "", "/x");
  const controller = new AbortController();
  const pending = window.go({ url: "/b", navigationType: "traverse", cancelable: false }, controller);
  await settle();
  // The visitor goes forward to the application's entry before /b arrived:
  // the browser's traversal ends the pending one.
  assert.equal((await traverse(window, "/x")).intercepted, false);
  window.stop(controller);
  await pending;
  await sleep(5); // past the task that stopped
  assert.deepEqual(window.loads, []);
  assert.equal(doc.body.getAttribute("class"), "/a");
});

test("a back across a build change reloads: address and page end on the destination", async (t) => {
  let build = {};
  const { window, doc, started, path } = await setup(t, { answer: (r) => [200, "text/html", new URL(r.url).pathname, "", build] });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  build = { "X-Templstack-Page": "build2" }; // a deploy
  const result = await traverse(window, "/a");
  assert.equal(result.intercepted, true);
  assert.equal(path(), "/a", "the address is on the destination");
  assert.deepEqual(window.loads, [["reload", `${origin}/a`]], "and the document follows");
  assert.equal(started.length, 1, "nothing of the new build shown in place");
});

// The same sequence runs under the History driver (navigate.entries.test.mjs)
// with the same outcome.
test("both drivers: an application entry of A is A's again once A is shown again", async (t) => {
  const { window, doc, path } = await setup(t);
  window.history.pushState({ modal: 1 }, "", "/a/modal"); // the application, on A
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal((await window.go({ url: "/a", key: "k0", navigationType: "traverse", cancelable: false })).intercepted, true, "A in place");
  assert.equal((await traverse(window, "/a/modal")).intercepted, false, "left to the application");
  assert.deepEqual(window.loads, []);
  assert.equal(path(), "/a/modal");
  assert.equal(doc.body.getAttribute("class"), "/a");
});

// The same sequence runs under the History driver (navigate.entries.test.mjs).
test("both drivers: 200 application entries are remembered, an older one loads as a document", async (t) => {
  const { window, path } = await setup(t);
  for (let i = 0; i <= 200; i++) window.history.pushState(null, "", `/a/m${i}`); // the application, on A
  assert.equal((await traverse(window, "/a/m0")).intercepted, true, "dropped: unknown");
  assert.deepEqual(window.loads, [["reload", `${origin}/a/m0`]]);
  window.loads.length = 0;
  assert.equal((await traverse(window, "/a/m1")).intercepted, false, "still remembered: the application's");
  assert.deepEqual(window.loads, []);
  assert.equal(path(), "/a/m1");
  assert.equal((await window.go({ url: "/a", key: "k0", navigationType: "traverse", cancelable: false })).intercepted, false, "the page's own entry stays known");
  assert.deepEqual(window.loads, []);
});


test("with a page list of null, back and forward are the browser's and nothing is fetched", async (t) => {
  const { window, requests } = await setup(t, { patterns: null });
  window.history.pushState(null, "", "/x");
  assert.equal((await window.go({ url: "/a", key: "k0", navigationType: "traverse", cancelable: false })).intercepted, false);
  assert.equal((await traverse(window, "/b")).intercepted, false, "an unknown entry too");
  assert.deepEqual(requests, []);
  assert.deepEqual(window.loads, []);
});

test("a link to the URL already shown replaces the entry; back reaches the page before it", async (t) => {
  const { window, doc } = await setup(t);
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  const again = await window.go({ url: "/b", navigationType: "replace", sourceElement: link(doc, "toB") });
  assert.equal(again.intercepted, true);
  assert.equal(window.entries.length, 2, "replaced, not added");
  assert.equal((await traverse(window, "/a")).intercepted, true);
  assert.equal(doc.body.getAttribute("class"), "/a");
});

test("two entries of one page: each gets its own position from the browser", async (t) => {
  // The browser keeps a position per entry. Shown again in place, the page
  // is scrolled by event.scroll() after the swap, to the position of the
  // entry traversed to; between entries of the page on screen the browser
  // scrolls by itself.
  const { window, doc } = await setup(t);
  window.history.pushState(null, "", "/a#second"); // a second entry of A
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  const back = await traverse(window, "/a#second");
  assert.equal(back.intercepted, true);
  assert.deepEqual(back.scrolls, ["/a"], "scrolled once, after the swap");
  const first = await window.go({ url: "/a", key: "k0", navigationType: "traverse", cancelable: false });
  assert.equal(first.intercepted, false, "the other entry of the page on screen: the browser restores its position");
});

// The same sequence runs under the History driver (navigate.entries.test.mjs).
test("both drivers: A clears its state, the visitor goes to B and back: A in place", async (t) => {
  const { window, doc } = await setup(t);
  window.history.replaceState(null, "");
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal((await window.go({ url: "/a", key: "k0", navigationType: "traverse", cancelable: false })).intercepted, true);
  assert.deepEqual(window.loads, []);
  assert.equal(doc.body.getAttribute("class"), "/a");
});
