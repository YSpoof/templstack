// URL state under both drivers (add-url-state): links, GET forms, go and
// traversals that change only URL state set the signals and fetch nothing;
// writes keep the entry the runtime's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { origin, pageHeader, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { queryWriteDelay } from "../urlState.js";
import { visibleDelay } from "../prefetch.js";
import { fakeObservers } from "./prefetchFake.mjs";

// declare binds, on the page on screen, page as URL state (an int, 1 at
// first) and add as a presence flag (false at first), and adds links to
// /a?page=2 (id p2), /a?page=2&tag=go (id other) and /a?add= (id add).
const declare = (s) => {
  s.doc.body.appendChild(h("p", { id: "shown", ...bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]]) }));
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[1, "b", false, ["q", "add", false, "flag"]]])));
  s.doc.body.appendChild(h("a", { href: "/a?add=", id: "add" }));
  s.doc.body.appendChild(h("a", { href: "/a?page=2", id: "p2" }));
  s.doc.body.appendChild(h("a", { href: "/a?page=2&tag=go", id: "other" }));
  s.current.owner = start(s.doc.body, { a: [[(page) => page.get(), "s"]] });
  return s.current.owner.signals.get("0");
};

// shownPages makes the fakes release the page left and bind the new one, as
// the runtime's boot does.
const shownPages = (options) => {
  const current = { owner: null };
  return {
    current,
    options: {
      ...options,
      start: (body, token) => {
        current.owner?.dispose();
        current.owner = start(body, {}, { token: token ?? "T" });
      },
    },
  };
};

const history = async (t, options) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const shown = shownPages(options);
  const s = { ...(await setupHistory(t, "/a", shown.options)), current: shown.current };
  return { ...s, page: declare(s), address: () => s.window.location.href, entries: () => s.history.entries.length };
};
const api = async (t, options) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const shown = shownPages(options);
  const s = { ...(await setupApi(t, shown.options)), current: shown.current };
  const page = declare(s);
  // A click as the browser reports it to the driver: the click, then the
  // navigate event of the link.
  const ids = { "to/b": "toB" };
  const click = (id) => {
    const link = s.doc.getElementById(ids[id] ?? id);
    s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
    return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
  };
  return { ...s, page, click, navigated: s.announced, address: () => s.window.location.href, entries: () => s.window.entries.length };
};

for (const [driver, setup] of [["history", history], ["api", api]]) {
  // The visitor's last word is the change of URL state: the page asked for
  // before it, answered later, must not replace the one they stayed on.
  test(`${driver}: a change of URL state alone ends a navigation under way: its page, answered later, is not shown`, async (t) => {
    const s = await setup(t, { answer: () => null });
    const first = s.click("to/b");
    Promise.resolve(first).catch(() => {});
    await settle();
    assert.equal(s.requests.length, 1);
    await s.click("p2");
    await settle();
    assert.equal(s.requests[0].aborted, true, "the request of the navigation left is aborted");
    s.requests[0].respond(200, "text/html", "/b", "", pageHeader);
    t.mock.timers.tick(1000);
    await settle();
    assert.deepEqual([s.address(), s.page.get()], [`${origin}/a?page=2`, 2n]);
    assert.notEqual(s.doc.getElementById("p2"), null, "the page stays");
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false, "no pending mark left");
  });

  // Scenarios "Pager link" and "Back to the previous page number".
  test(`${driver}: a link that changes only URL state sets the signal, adds an entry and fetches nothing; back sets it again`, async (t) => {
    const s = await setup(t);
    await s.click("p2");
    await settle();
    assert.deepEqual([s.address(), s.page.get(), s.entries(), s.requests.length], [`${origin}/a?page=2`, 2n, 2, 0]);
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false, "no pending mark");
    assert.equal(s.navigated.length, 1, "templstack:navigate fired");
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.address(), s.page.get(), s.requests.length], [`${origin}/a`, 1n, 0]);
  });

  // Scenario "Link to the flag".
  test(`${driver}: a link to a presence flag sets it without a fetch; back and forward set it again`, async (t) => {
    const s = await setup(t);
    const add = s.current.owner.signals.get("1");
    await s.click("add");
    await settle();
    assert.deepEqual([s.address(), add.get(), s.entries(), s.requests.length], [`${origin}/a?add=`, true, 2, 0]);
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.address(), add.get()], [`${origin}/a`, false]);
    if (driver === "history") s.history.forward();
    else await s.window.go({ url: "/a?add=", navigationType: "traverse", key: "k1" });
    await settle();
    assert.deepEqual([s.address(), add.get(), s.requests.length], [`${origin}/a?add=`, true, 0]);
  });

  // Scenario "Another parameter".
  test(`${driver}: a link that changes another parameter too is fetched`, async (t) => {
    const s = await setup(t);
    await s.click("other");
    await settle();
    assert.equal(s.requests.length, 1);
  });

  test(`${driver}: ui.Go to a URL-state change sets the signal without a fetch`, async (t) => {
    const s = await setup(t);
    const result = await follow("/a?page=5", {});
    await settle();
    assert.notEqual(result, false);
    assert.deepEqual([s.address(), s.page.get(), s.requests.length, s.entries()], [`${origin}/a?page=5`, 5n, 0, 2]);
    await follow("/a?page=6", { replace: true });
    await settle();
    assert.deepEqual([s.page.get(), s.entries()], [6n, 2]);
  });

  test(`${driver}: a change is written back, and the entry stays the runtime's`, async (t) => {
    const s = await setup(t);
    s.page.set(3n);
    await settle();
    t.mock.timers.tick(queryWriteDelay);
    assert.deepEqual([s.address(), s.entries()], [`${origin}/a?page=3`, 1]);
    await s.click("to/b");
    await settle();
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a?page=3", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.address(), s.window.loads], [`${origin}/a?page=3`, []], "shown in place, not loaded as a document");
  });

  // Scenario "Link right after typing".
  test(`${driver}: a waiting write is made before a navigation starts`, async (t) => {
    const s = await setup(t);
    s.page.set(3n);
    await settle();
    await s.click("to/b");
    await settle();
    const first = driver === "history" ? s.history.entries[0].url : s.window.entries[0].url;
    assert.equal(first, `${origin}/a?page=3`);
  });

  test(`${driver}: a URL-state change asks no leave guard and prefetches nothing`, async (t) => {
    const s = await setup(t);
    const guard = s.doc.body.appendChild(h("form", { "data-ts-b.0": 'g leave ["Leave?"]' }));
    start(guard, { b: [[() => true, ""]] });
    s.window.confirm = () => assert.fail("asked");
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById("p2") });
    await s.click("p2");
    await settle();
    assert.deepEqual([s.page.get(), s.requests.length], [2n, 0]);
  });
}

for (const [driver, setup] of [["history", history], ["api", api]]) test(`${driver}: a GET form that changes only URL state fetches nothing`, async (t) => {
  const s = await setup(t);
  s.window.FormData = class {
    constructor(form) {
      this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value")]);
    }
    [Symbol.iterator]() {
      return this.entries[Symbol.iterator]();
    }
  };
  const form = h("form", { action: "/a" }, h("input", { name: "page", value: "4" }));
  s.doc.body.appendChild(form);
  const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
  s.window.fire("submit", event);
  await settle();
  assert.deepEqual([event.defaultPrevented, s.address(), s.page.get(), s.requests.length], [true, `${origin}/a?page=4`, 4n, 0]);
});

// Keep across navigation (add-keep-navigation): a change of URL state only
// swaps nothing, so nothing is carried: the body and a kept element stay
// the same nodes, in place.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a URL-state change swaps nothing and carries no kept element`, async (t) => {
    const s = await setup(t);
    const kept = s.doc.body.appendChild(h("video", { id: "player", "data-templstack-keep": "" }));
    const body = s.doc.body;
    await s.click("p2");
    await settle();
    assert.deepEqual([s.page.get(), s.doc.body === body, s.doc.getElementById("player") === kept, kept.parentNode === body], [2n, true, true, true]);
  });
}

// templstack:navigate says swap "none" for a change of URL state alone, and
// render "none": nothing was fetched or rendered; and the right values
// again for the next real navigation.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a change of URL state alone announces swap and render none; a navigation after it announces its own`, async (t) => {
    const s = await setup(t);
    const swaps = [];
    s.doc.addEventListener("templstack:navigate", (event) => swaps.push([event.detail.swap, event.detail.render]));
    await s.click("p2");
    await settle();
    await s.click("to/b");
    await settle();
    assert.deepEqual(swaps, [
      ["none", "none"],
      ["body", "server"],
    ]);
  });
}

// Review finding 1: back from another page to an entry of a URL state is
// that entry's page, by the keys it had, not the keys of the page shown.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: back from another page to a URL-state entry shows it in place`, async (t) => {
    const s = await setup(t);
    await s.click("p2");
    await settle();
    await s.click("to/b");
    await settle();
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a?page=2", navigationType: "traverse", key: "k1" });
    await settle();
    assert.deepEqual([s.address(), s.window.loads, s.doc.body.getAttribute("class")], [`${origin}/a?page=2`, [], "/a"]);
  });
}

test("history: back from another page to a URL-state entry the application took over shows it in place", async (t) => {
  const s = await history(t);
  await s.click("p2");
  await settle();
  s.history.replaceState(null, ""); // the application clears the state: its entry now
  await s.click("to/b");
  await settle();
  s.history.back();
  await settle();
  assert.deepEqual([s.address(), s.window.loads, s.doc.body.getAttribute("class")], [`${origin}/a?page=2`, [], "/a"]);
});

// Review finding 2: back to an entry of the page on screen that has a
// fragment sets the signals from its URL too.
test("api: back to an entry of the shown page with a fragment sets the URL state", async (t) => {
  const s = await api(t);
  s.window.history.pushState(null, "", "/a#results"); // as a fragment link makes one: k1
  await s.click("p2"); // k2
  await settle();
  assert.equal(s.page.get(), 2n);
  await s.window.go({ url: "/a#results", navigationType: "traverse", key: "k1" });
  await settle();
  assert.deepEqual([s.address(), s.page.get(), s.requests.length], [`${origin}/a#results`, 1n, 0]);
});

// Review finding 3: while a navigation is under way nothing is written; a
// change made meanwhile is written once the navigation is cancelled.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: no write while a navigation is under way`, async (t) => {
    const s = await setup(t, { answer: () => null });
    const going = s.click("to/b");
    await settle();
    s.page.set(5n);
    await settle();
    t.mock.timers.tick(1000);
    assert.equal(s.address().replace(/\/b$/, "/a"), `${origin}/a`, "nothing written during the navigation");
    assert.equal(s.address().includes("page=5"), false);
    void going;
  });
}

test("history: a change made during a navigation that was refused is written afterwards", async (t) => {
  const error = console.error;
  console.error = () => {};
  t.after(() => (console.error = error));
  let pending = null;
  const s = await history(t, { answer: (r) => (pending = r) && null });
  s.click("to/b");
  await settle();
  s.page.set(5n);
  await settle();
  pending.respond(204, "", "", "", { "X-Templstack-Redirect": "//elsewhere.test/" }); // refused: the page stays
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(s.address(), `${origin}/a?page=5`);
});

// Review finding 4: the waiting write is made before the leave question, so
// a link to the URL the write makes is a reload in place, which asks.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a link to the URL a waiting write makes asks the leave guard`, async (t) => {
    const s = await setup(t);
    s.doc.body.appendChild(h("a", { href: "/a?page=3", id: "p3" }));
    const guard = s.doc.body.appendChild(h("form", { "data-ts-b.0": 'g leave ["Leave?"]' }));
    start(guard, { b: [[() => true, ""]] });
    const asked = [];
    s.window.confirm = (message) => asked.push(message) > 0;
    s.page.set(3n);
    await settle();
    await s.click("p3");
    await settle();
    assert.deepEqual(asked, ["Leave?"]);
  });
}

// Review finding 5: in a browser whose navigate event has no sourceElement,
// the waiting write's replaceState must not use up the click it follows.
test("api: a waiting write does not use up the click in a browser without sourceElement", async (t) => {
  const s = await api(t, { sourceElement: false });
  s.page.set(3n);
  await settle();
  const link = s.doc.getElementById("toB");
  s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
  await s.window.go({ url: "/b" });
  await settle();
  assert.deepEqual([s.address(), s.window.loads, s.doc.body.getAttribute("class")], [`${origin}/b`, [], "/b"]);
});

// Review finding 6: a traversal the visitor refused at the leave guard
// keeps the waiting write.
test("api: a back the visitor refused keeps the waiting write", async (t) => {
  const s = await api(t);
  const guard = s.doc.body.appendChild(h("form", { "data-ts-b.0": 'g leave ["Leave?"]' }));
  start(guard, { b: [[() => true, ""]] });
  s.window.confirm = () => false;
  s.page.set(3n);
  await settle();
  const kept = await s.window.go({ url: "/z", navigationType: "traverse", cancelable: true });
  assert.equal(kept.prevented, true);
  t.mock.timers.tick(queryWriteDelay);
  assert.equal(s.address(), `${origin}/a?page=3`);
});

// The build check's reload loads the address as it is: a waiting write is
// dropped, not made.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a reload drops a waiting write`, async (t) => {
    const { reloadPage } = await import("../expr.js");
    const s = await setup(t);
    s.page.set(3n);
    await settle();
    reloadPage({ ask: false });
    t.mock.timers.tick(5000);
    assert.deepEqual([s.address(), s.window.loads.map(([how]) => how)], [`${origin}/a`, ["reload"]]);
  });
}

// The join with view transitions: a change of URL state alone swaps nothing,
// so it never animates, and the History driver orders its entries right.
for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a URL-state change and its traversal start no view transition`, async (t) => {
    const { withTransitions } = await import("./transitionFake.mjs");
    const s = await setup(t);
    s.doc.documentElement.setAttribute("data-templstack-transition", "");
    const calls = withTransitions(s.doc);
    await s.click("p2");
    await settle();
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/a", navigationType: "traverse", key: "k0" });
    await settle();
    assert.deepEqual([s.address(), s.page.get(), s.requests.length, calls.length], [`${origin}/a`, 1n, 0, 0]);
  });
}

test("history: the mark keeps its key, index and scroll through a URL-state push, write and save", async (t) => {
  const s = await history(t);
  const mark = () => s.history.state.templstack;
  const first = mark().index ?? 0;
  await s.click("p2");
  await settle();
  const { key } = mark();
  assert.deepEqual(mark(), { key, index: first + 1 }, "a push: one more");
  s.page.set(5n);
  await settle();
  t.mock.timers.tick(queryWriteDelay);
  assert.deepEqual([s.address(), mark()], [`${origin}/a?page=5`, { key, index: first + 1 }], "the write keeps the mark");
  s.window.fire("pagehide", { persisted: false });
  assert.deepEqual([mark().key, mark().index, Array.isArray(mark().scroll)], [key, first + 1, true], "the save keeps the index");
  follow("/a?page=7", { replace: true });
  await settle();
  assert.deepEqual([s.address(), mark().index, mark().key === key], [`${origin}/a?page=7`, first + 1, false], "a replace: the same index, a new key");
});

// history.pushState refuses a URL whose user or password differ from the
// document's (SecurityError): such a link is the browser's.
test("history: a link with credentials in its address is left to the browser, also one that would change only URL state", async (t) => {
  const s = await history(t);
  for (const href of ["https://user:secret@site.test/a?page=2", "https://user@site.test/b"]) {
    const link = s.doc.body.appendChild(h("a", { href, id: href }));
    const event = s.click(href);
    await settle();
    assert.equal(event.defaultPrevented, false, href);
    link.remove?.();
  }
  assert.deepEqual([s.address(), s.entries(), s.requests.length], [`${origin}/a`, 1, 0]);
});

// The page stays on screen: nothing ends what waits to be fetched ahead on
// it. (The Navigation API driver never cancelled it for such a change.)
test("history: a change of URL state alone leaves the links in view armed: they are fetched ahead", async (t) => {
  const io = fakeObservers();
  const s = await history(t, { before: (window) => (window.IntersectionObserver = io.Observer) });
  const link = h("a", { href: "/p/0" });
  const list = s.doc.body.appendChild(h("ul", { "data-templstack-preload": "visible" }, link));
  start(list, {});
  io.show(link);
  t.mock.timers.tick(visibleDelay / 2);
  s.click("p2");
  t.mock.timers.tick(visibleDelay / 2);
  await settle();
  assert.deepEqual(s.requests.map((r) => new URL(r.url).pathname), ["/p/0"]);
});
