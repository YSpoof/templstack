// The leave guard under both drivers (add-navigation-hooks): each row of
// design decision 2, with window.confirm refusing and accepting, the
// suspension of every document load the runtime starts and its end.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { origin, paths, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";
import "./ownScriptQuiet.mjs";

// guarded adds two guards to the page on screen, binds them and makes them
// true, and answers window.confirm with the answers in turn, recording the
// messages. It returns the guards' signals and the messages asked.
const guarded = async (window, doc, answers = []) => {
  const marker = (id, message) => ({ [`data-ts-a.${id}`]: `g leave ${JSON.stringify([[id, "b", false], message])}` });
  doc.body.appendChild(h("form", marker(0, "A")));
  doc.body.appendChild(h("form", marker(1, "B")));
  const read = [(dirty) => dirty.get(), "s"];
  const owner = start(doc.body, { a: [read, read] });
  const first = owner.signals.get("0");
  const second = owner.signals.get("1");
  first.set(true);
  second.set(true);
  await settle();
  const asked = [];
  window.confirm = (message) => {
    asked.push(message);
    return answers.shift() ?? true;
  };
  return { owner, first, second, asked, unloadGuarded: () => window.listens("beforeunload") };
};

// urlState declares, on the page on screen, page as URL state (an int, 1
// at first): guarded binds it with the guards.
const urlState = (doc) => doc.body.appendChild(h("p", bound("title", "a.0", [[2, "i", "1", ["q", "page", "1"]]])));

// Scenarios "Refused", "Accepted" and "Two guards", History driver.
test("history: a link asks first; refused, nothing changes; accepted, the page is shown", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc, [false, true]);
  const refused = s.click("to/b");
  await settle();
  assert.equal(refused.defaultPrevented, true, "the browser does not follow it either");
  assert.deepEqual([g.asked, s.requests.length, s.path(), s.history.entries.length], [["A"], 0, "/a", 1]);
  assert.equal(s.doc.body.getAttribute("class"), "/a", "the page keeps its input");
  s.click("to/b");
  await settle();
  assert.deepEqual([g.asked, s.navigated], [["A", "A"], ["/b"]]);
});

// Scenario "Cleared before going", and the redirects that never ask.
test("history: go asks unless the guard was cleared first; a redirect never asks", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc, [false]);
  assert.equal(await follow("/b", {}), false, "kept: go resolves to false");
  assert.deepEqual([g.asked, s.requests.length], [["A"], 0]);
  await follow("/c", { replace: false, external: true, redirect: true });
  assert.deepEqual([g.asked, s.navigated], [["A"], ["/c"]], "a procedure's redirect is not asked");
});

test("history: clearing the guards before go asks nothing", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc);
  g.first.set(false);
  g.second.set(false);
  await follow("/b", {});
  assert.deepEqual([g.asked, s.navigated], [[], ["/b"]]);
});

// A move within the page on screen unloads nothing: not asked, and the
// browser's dialog stays.
test("history: go to a fragment of the page on screen is not asked", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc);
  await follow("/a#x", {});
  assert.deepEqual([g.asked, s.window.loads, g.unloadGuarded()], [[], [["assign", `${origin}/a#x`]], true]);
});

// The same URL without its fragment is a document load: asked. A move to or
// between fragments of the page on screen is not.
for (const [driver, setup] of [["history", (t, path) => setupHistory(t, path)], ["api", (t, path) => setupApi(t, { path })]]) {
  test(`${driver}: go from a fragment to the same URL without it asks; kept, the page stays`, async (t) => {
    const s = await setup(t, "/form#x");
    const g = await guarded(s.window, s.doc, [false]);
    assert.equal(await follow("/form", {}), false);
    assert.deepEqual([g.asked, s.window.loads, g.unloadGuarded()], [["A"], [], true]);
  });

  test(`${driver}: go from a fragment to the same URL without it asks; allowed, the document loads`, async (t) => {
    const s = await setup(t, "/form#x");
    const g = await guarded(s.window, s.doc, [true]);
    await follow("/form", {});
    assert.deepEqual([g.asked, s.window.loads, g.unloadGuarded()], [["A"], [["assign", `${origin}/form`]], false]);
  });

  // A page with URL state: the fragment dropped is no change of URL state,
  // the document loads all the same.
  test(`${driver}: go from a fragment to the same URL without it asks on a page with URL state too`, async (t) => {
    const s = await setup(t, "/form#x");
    urlState(s.doc);
    const g = await guarded(s.window, s.doc, [false]);
    assert.equal(await follow("/form", {}), false);
    assert.deepEqual([g.asked, s.window.loads, g.unloadGuarded()], [["A"], [], true]);
  });

  test(`${driver}: go to a fragment, or between fragments, of the page on screen is not asked`, async (t) => {
    for (const [from, to] of [["/form", "/form#x"], ["/form#x", "/form#y"]]) {
      const s = await setup(t, from);
      const g = await guarded(s.window, s.doc, [false]);
      await follow(to, {});
      assert.deepEqual(g.asked, [], `${from} to ${to}`);
    }
  });

  test(`${driver}: a redirect from a fragment to the same URL without it is not asked`, async (t) => {
    const s = await setup(t, "/form#x");
    const g = await guarded(s.window, s.doc, [false]);
    await follow("/form", { redirect: true });
    assert.deepEqual([g.asked, s.window.loads], [[], [["assign", `${origin}/form`]]]);
  });
}

// Scenario "Back without the Navigation API".
test("history: back and forward are never asked", async (t) => {
  const s = await setupHistory(t);
  s.click("to/b");
  await settle();
  const g = await guarded(s.window, s.doc, [false]);
  s.history.back();
  await settle();
  assert.deepEqual([g.asked, s.navigated], [[], ["/b", "/a"]]);
});

// Scenario "Accepted navigation falls back", and the suspension's end.
test("history: an accepted navigation that loads a document suspends the browser's dialog until the next navigation", async (t) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  const page = (path) => (path === "/b" ? [200, "text/html", path, "", { "X-Templstack-Page": null }] : [200, "text/html", path]);
  const s = await setupHistory(t, "/a", { answer: (r) => page(new URL(r.url).pathname) });
  const g = await guarded(s.window, s.doc);
  assert.equal(g.unloadGuarded(), true);
  s.click("to/b");
  await settle();
  assert.deepEqual([g.asked, s.window.loads], [["A"], [["assign", `${origin}/b`]]]);
  assert.equal(g.unloadGuarded(), false, "the document load is not asked again");
  s.window.fire("pageshow", { persisted: true });
  assert.equal(g.unloadGuarded(), true, "back from the back-forward cache: guarded again");
  s.window.fire("pageshow", { persisted: false });
  s.click("to/c");
  await settle();
  assert.deepEqual(s.navigated, ["/c"]);
});

// Scenario "Shard redirect to a document".
test("history: a redirect that loads a document is not asked by the browser either", async (t) => {
  let g;
  // The runtime releases the page left, its guards with it.
  const s = await setupHistory(t, "/a", { patterns: ["/a", "/b"], start: () => g.owner.dispose() });
  g = await guarded(s.window, s.doc);
  await follow("/elsewhere", { replace: true, external: true, redirect: true });
  assert.deepEqual([g.asked, s.window.loads, g.unloadGuarded()], [[], [["replace", `${origin}/elsewhere`]], false]);
  s.click("to/b");
  await settle();
  assert.equal(g.unloadGuarded(), false, "a new page in place has no guard");
  assert.deepEqual(paths(s.requests), ["/b"]);
});

// The Navigation API driver.

test("api: a link asks before it is intercepted; refused, the navigation is cancelled", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc, [false, true]);
  const refused = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([refused.prevented, g.asked, s.requests.length, s.path()], [true, ["A"], 0, "/a"]);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([g.asked, s.path(), s.doc.body.getAttribute("class")], [["A", "A"], "/b", "/b"]);
});

test("api: go asks once; a redirect never asks", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc, [false, true]);
  assert.equal(await follow("/b", {}), false);
  assert.equal(s.requests.length, 0);
  await follow("/b", {});
  assert.deepEqual([g.asked, s.path()], [["A", "A"], "/b"], "go's own navigation is not asked again");
  await guarded(s.window, s.doc, [false]);
  await follow("/c", { replace: false, external: true, redirect: true });
  assert.equal(s.path(), "/c");
});

// Scenario "Back with the Navigation API", and a traversal the browser does
// not let be cancelled.
test("api: back asks when the browser lets it be cancelled", async (t) => {
  const s = await setupApi(t);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  const g = await guarded(s.window, s.doc, [false]);
  const kept = await s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: true });
  assert.deepEqual([kept.prevented, g.asked, s.path()], [true, ["A"], "/b"]);
  await s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false });
  assert.deepEqual([g.asked, s.path(), s.doc.body.getAttribute("class")], [["A"], "/a", "/a"], "not cancelable: not asked");
});

test("api: a back to an entry that loads a document asks when cancelable, and its reload is not asked again", async (t) => {
  const s = await setupApi(t);
  s.window.history.pushState(null, "", "/elsewhere"); // the application's entry of /a
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  const g = await guarded(s.window, s.doc, [false, true]);
  // An entry made on another page is unknown here: it loads as a document.
  const kept = await s.window.go({ url: "/z", navigationType: "traverse", cancelable: true });
  assert.deepEqual([kept.prevented, s.window.loads], [true, []]);
  await s.window.go({ url: "/z", navigationType: "traverse", cancelable: true });
  assert.deepEqual([g.asked, s.window.loads.map(([how]) => how), g.unloadGuarded()], [["A", "A"], ["reload"], false]);
});

// An entry the driver does not know loads as a document, also one whose
// address differs from the page on screen's in URL state alone.
test("api: a back to an unknown entry of the page's URL state loads a document: asked when cancelable", async (t) => {
  const s = await setupApi(t);
  urlState(s.doc);
  const g = await guarded(s.window, s.doc, [false]);
  const kept = await s.window.go({ url: "/a?page=2", navigationType: "traverse", cancelable: true });
  assert.deepEqual([kept.prevented, g.asked, s.window.loads], [true, ["A"], []]);
});

// Review finding 5: once the visitor accepted, the old page's guards are
// not asked again while the destination loads, by a second click or a go.
for (const [driver, setup, go] of [
  ["history", (t, options) => setupHistory(t, "/a", options), (s) => s.click("to/c")],
  ["api", setupApi, (s) => s.window.go({ url: "/c", sourceElement: link(s.doc, "toB") })],
]) {
  test(`${driver}: a navigation the visitor accepted is not asked again until it ends`, async (t) => {
    const s = await setup(t, { answer: () => null });
    const g = await guarded(s.window, s.doc);
    if (driver === "history") s.click("to/b");
    else s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
    await settle();
    go(s);
    follow("/c", {}); // never answered: not awaited
    await settle();
    assert.deepEqual([g.asked, s.requests.length > 0], [["A"], true]);
  });
}

// A go the visitor accepted whose navigation never began (a navigate
// listener of the page, registered before the runtime's, cancelled it) left
// no page: the next navigation asks again.
test("api: after a go whose navigation the page cancelled, the next navigation is asked", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc, [true, false]);
  const go = s.window.go;
  s.window.go = (fields, controller) => go({ ...fields, defaultPrevented: true }, controller);
  await follow("/b", {});
  s.window.go = go;
  assert.deepEqual([g.asked, s.requests.length, s.path()], [["A"], 0, "/a"], "nothing began");
  const kept = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([g.asked, kept.prevented, s.path()], [["A", "A"], true, "/a"]);
});

// The same for a back to an entry that loads a document: accepted, then
// cancelled by a navigate listener registered after the runtime's, its
// handler never runs.
test("api: after an accepted back to an unknown entry that the page cancelled, the next navigation is asked", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc, [true, false]);
  const controller = new AbortController();
  let cancels = true;
  s.window.navigation.addEventListener("navigate", (event) => {
    if (!cancels) return;
    event.preventDefault();
    controller.abort(new DOMException("Navigation was aborted", "AbortError")); // as the browser ends a cancelled navigation
  });
  const cancelled = await s.window.go({ url: "/z", navigationType: "traverse", cancelable: true }, controller);
  cancels = false;
  await settle();
  assert.deepEqual([cancelled.prevented, g.asked, s.window.loads], [true, ["A"], []], "nothing began");
  const kept = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([g.asked, kept.prevented, s.path()], [["A", "A"], true, "/a"]);
});

// A "back trap": the listener that cancels the back writes the history in
// the same task, a navigation of its own that leaves no page.
test("api: after an accepted back that the page cancelled and answered with replaceState, the next navigation is asked", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc, [true, false]);
  const controller = new AbortController();
  s.window.navigation.addEventListener("navigate", (event) => {
    if (event.navigationType !== "traverse") return;
    event.preventDefault();
    controller.abort(new DOMException("Navigation was aborted", "AbortError")); // as the browser ends a cancelled navigation
    s.window.history.replaceState(null, "", "/a");
  });
  const cancelled = await s.window.go({ url: "/z", navigationType: "traverse", cancelable: true }, controller);
  await settle();
  assert.deepEqual([cancelled.prevented, g.asked, s.window.loads], [true, ["A"], []], "nothing began");
  const kept = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.deepEqual([g.asked, kept.prevented, s.path()], [["A", "A"], true, "/a"]);
});

// Review finding 6: a refused navigation keeps the waiting prefetches.
test("api: a click the visitor refused keeps the waiting prefetches", async (t) => {
  const s = await setupApi(t, { answer: () => null });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  const links = ["/p/0", "/p/1", "/p/2"].map((href) => s.doc.body.appendChild(h("a", { href })));
  for (const target of links) s.doc.dispatchEvent({ type: "touchstart", target });
  assert.equal(s.requests.length, 2, "the third waits");
  await guarded(s.window, s.doc, [false]);
  const click = { type: "click", target: link(s.doc, "toB"), button: 0, defaultPrevented: false, preventDefault: () => (click.defaultPrevented = true) };
  s.doc.dispatchEvent(click);
  s.window.fire("click", click);
  const kept = await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  assert.equal(kept.prevented, true);
  s.requests[0].respond(200, "text/html", "/p/0", "", { "X-Templstack-Page": "build1" });
  await settle();
  assert.deepEqual(s.requests.map((r) => new URL(r.url).pathname), ["/p/0", "/p/1", "/p/2"]);
});

// The review's missing cases.

test("history: a prefetch never asks", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById("to/b") });
  await settle();
  assert.deepEqual([g.asked, paths(s.requests)], [[], ["/b"]]);
});

test("history: a fragment entry and a traversal within the page are not asked", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc);
  s.window.followFragment("#x");
  await settle();
  s.history.back();
  await settle();
  assert.deepEqual([g.asked, s.requests.length], [[], 0]);
});

test("api: a traversal to an entry of the page on screen is not asked", async (t) => {
  const s = await setupApi(t);
  s.window.history.pushState(null, "", "/a#x");
  const g = await guarded(s.window, s.doc);
  await s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: true });
  assert.deepEqual([g.asked, s.requests.length], [[], 0]);
});

test("history: a link with data-templstack-reload is the browser's: no confirm, the beforeunload listener stays", async (t) => {
  const s = await setupHistory(t);
  const g = await guarded(s.window, s.doc);
  s.doc.getElementById("to/b").setAttribute("data-templstack-reload", "");
  const click = s.click("to/b");
  assert.deepEqual([click.defaultPrevented, g.asked, g.unloadGuarded()], [false, [], true]);
});

test("api: a replacing link under a guard asks once", async (t) => {
  const s = await setupApi(t);
  const g = await guarded(s.window, s.doc);
  s.doc.body.setAttribute("data-templstack-replace", "");
  const click = { type: "click", target: link(s.doc, "toB"), button: 0, defaultPrevented: false, preventDefault: () => (click.defaultPrevented = true) };
  s.doc.dispatchEvent(click);
  s.window.fire("click", click);
  await settle();
  assert.deepEqual([g.asked, s.path(), s.window.entries.length], [["A"], "/b", 1]);
});

// The reload of a stale page (add-build-check) and of a development rebuild
// goes through the navigation: a true guard asks once, and the reload that
// follows is a real one, with the browser's own question suspended; kept,
// nothing loads; ask false (a rebuild) does not ask.
for (const [driver, setup] of [
  ["history", setupHistory],
  ["api", setupApi],
]) {
  test(`${driver}: reloadPage asks the guard once, then reloads with the guard suspended`, async (t) => {
    const { reloadPage } = await import("../expr.js");
    const s = await setup(t);
    const g = await guarded(s.window, s.doc, [false, true]);
    assert.equal(reloadPage(), false, "kept");
    assert.deepEqual([g.asked, s.window.loads], [["A"], []]);
    assert.equal(reloadPage(), true);
    assert.deepEqual([g.asked, s.window.loads.map(([how]) => how), g.unloadGuarded()], [["A", "A"], ["reload"], false]);
  });

  test(`${driver}: reloadPage without asking, for a development rebuild`, async (t) => {
    const { reloadPage } = await import("../expr.js");
    const s = await setup(t);
    const g = await guarded(s.window, s.doc, []);
    assert.equal(reloadPage({ ask: false }), true);
    assert.deepEqual([g.asked, s.window.loads.map(([how]) => how), g.unloadGuarded()], [[], ["reload"], false]);
  });
}
