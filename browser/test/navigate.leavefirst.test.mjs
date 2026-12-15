// Leave work before the fetch (add-leave-before-fetch) under both drivers:
// a leave handler with on.BeforeFetch, or a listener that held
// templstack:leave, makes the navigation fetch the destination only once
// that work has settled or the leave limit has passed, and never take a
// copy fetched before; without either the fetch starts at once, as before.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { follow, go, refreshPage } from "../expr.js";
import { start } from "./testStart.mjs";
import { leaveLimit } from "../leave.js";
import { holding } from "../shardHold.js";
import { answer, drivers, leaveMarker, leaving, settle } from "./leaveFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const first = { field: "leave/beforeFetch" };

/**
 * pages returns the paths of the page requests made so far.
 */
const pages = (s) => s.requests.map((r) => new URL(r.url).pathname);

/**
 * forward goes forward to /b under each driver, after a back from it.
 */
const forwards = { history: (s) => s.history.forward(), api: (s) => s.window.go({ url: "/b", navigationType: "traverse" }) };

/**
 * toB is the id of the link to /b in each driver's fake page.
 */
const toB = { history: "to/b", api: "toB" };

for (const [driver, setup, clickB, back] of drivers) {
  // Scenarios "No opt-in" and "Late hold": the event fires and the fetch
  // is requested in the click's own call, the handler starts a microtask
  // later, as before the option existed; a hold after the dispatch holds
  // nothing.
  test(`${driver}: without the option the destination is requested in the click's task, before the handler starts`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    let detail;
    s.doc.addEventListener("templstack:leave", (event) => (detail = event.detail));
    const before = s.requests.length;
    clickB(s);
    assert.deepEqual([pages(s).slice(before), page.log.map(([what]) => what)], [["/b"], ["leave"]], "no microtask before the event and the fetch");
    detail.hold(Promise.withResolvers().promise);
    await settle();
    assert.deepEqual([page.log.map(([what]) => what), page.calls.length], [["leave", "call"], 1]);
    assert.equal(s.doc.body.getAttribute("class"), "/a", "the swap still waits");
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // The default path as before the option existed: the click takes the
  // copy fetched ahead before the leave handler's call, whose fetch forgets
  // the fetched pages, is sent.
  test(`${driver}: without the option a prefetched destination is used although the leave handler calls a procedure`, async (t) => {
    let page;
    const order = [];
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], { onCall: () => order.push(`post after ${pages(s).length} pages`) });
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById(toB[driver]) });
    await settle();
    assert.deepEqual(pages(s).filter((path) => path === "/b"), ["/b"], "fetched ahead");
    clickB(s);
    await settle();
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([pages(s).filter((path) => path === "/b"), order, s.doc.body.getAttribute("class")], [["/b"], ["post after 1 pages"], "/b"]);
  });

  // The leave handlers start after the handler that navigated has returned:
  // `ui.Go("/b"); n.Set(9)` saves 9.
  test(`${driver}: without the option a leave handler sees what the navigating handler set after ui.Go`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [h("button", { id: "go", "data-ts-c5.5": `e click ${JSON.stringify([[0, "i", "7"]])}` })]);
    s.doc.getElementById("go").dispatch("click");
    await settle();
    assert.deepEqual(page.log.filter(([what]) => what === "call").map(([, , body]) => body), [["9"]]);
    answer(page.calls[0]);
    await settle();
  });

  // Scenario "Draft saved before the destination renders".
  test(`${driver}: with on.BeforeFetch the destination is requested once the handler's call answered`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    const before = s.requests.length;
    clickB(s);
    await settle();
    assert.deepEqual([page.log.map(([what]) => what), pages(s).slice(before)], [["leave", "call"], []]);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual(pages(s).slice(before), ["/b"]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // A handler without the option starts with the event and holds only the
  // swap, as before.
  test(`${driver}: a handler without the option beside one with it holds the swap, not the fetch`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [h("p", leaveMarker("c5.2", [[0, "i", "8"], "app.save"]))], first);
    const before = s.requests.length;
    clickB(s);
    await settle();
    assert.deepEqual([page.log.map(([what]) => what), pages(s).slice(before)], [["leave", "call", "call"], []]);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([pages(s).slice(before), s.doc.body.getAttribute("class")], [["/b"], "/a"], "fetched; the swap waits for the other");
    answer(page.calls[1]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // Scenario "Script saves before the fetch".
  test(`${driver}: a promise held on templstack:leave holds the fetch until it settles`, async (t) => {
    const s = await setup(t);
    const save = Promise.withResolvers();
    s.doc.addEventListener("templstack:leave", (event) => event.detail.hold(save.promise));
    const before = s.requests.length;
    clickB(s);
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    save.resolve();
    await settle();
    assert.deepEqual(pages(s).slice(before), ["/b"]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // Scenario "Failing save": a rejection releases as a fulfilment does;
  // values that are not thenable hold nothing.
  test(`${driver}: a rejected held promise releases the fetch, and a plain value holds nothing`, async (t) => {
    const s = await setup(t);
    const save = Promise.withResolvers();
    s.doc.addEventListener("templstack:leave", (event) => {
      event.detail.hold(42);
      event.detail.hold(save.promise);
    });
    const before = s.requests.length;
    clickB(s);
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    save.reject(new Error("offline"));
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // Scenario "Slow save".
  test(`${driver}: a save slower than the limit lets the fetch go after ${leaveLimit} ms`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const before = s.requests.length;
    clickB(s);
    await settle();
    t.mock.timers.tick(leaveLimit - 1);
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    t.mock.timers.tick(1);
    await settle();
    assert.deepEqual(pages(s).slice(before), ["/b"]);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(page.calls[0].aborted, false, "the call goes on");
  });

  // Scenario "Hovered link": the prefetched copy predates the save.
  test(`${driver}: a prefetched copy is dropped and the destination requested again after the save`, async (t) => {
    let saved = false;
    const answerPage = (r) => [200, "text/html", new URL(r.url).pathname === "/b" && !saved ? "/stale" : new URL(r.url).pathname];
    let page;
    const s = await setup(t, { answer: answerPage, start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById(toB[driver]) });
    await settle();
    const before = s.requests.length;
    assert.equal(s.requests.at(-1).init.headers["X-Templstack-Prefetch"], "1", "fetched ahead");
    clickB(s);
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    saved = true;
    answer(page.calls[0]);
    await settle();
    assert.deepEqual(pages(s).slice(before), ["/b"]);
    assert.equal(s.requests.at(-1).init.headers["X-Templstack-Prefetch"], undefined);
    assert.equal(s.doc.body.getAttribute("class"), "/b", "the copy fetched after the save");
  });

  // Every page fetched ahead before the wait is forgotten, not only the
  // destination: C, fetched ahead on A, is fetched again when B goes on to it.
  test(`${driver}: after leave work first, other pages fetched ahead before it are fetched again`, async (t) => {
    const s = await setup(t);
    s.doc.body.appendChild(h("a", { href: "/c", id: "plainC" }));
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    for (const id of [toB[driver], "plainC"]) s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById(id) });
    await settle();
    assert.deepEqual(pages(s).filter((path) => path !== "/a").sort(), ["/b", "/c"], "both fetched ahead");
    const save = Promise.withResolvers();
    let held = false; // B's own leave holds nothing
    s.doc.addEventListener("templstack:leave", (event) => {
      if (!held) event.detail.hold(save.promise);
      held = true;
    });
    clickB(s);
    await settle();
    save.resolve();
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    const before = s.requests.length;
    await follow("/c", {});
    await settle();
    assert.deepEqual([pages(s).slice(before), s.doc.body.getAttribute("class")], [["/c"], "/c"]);
  });

  // A navigation started inside the dispatch of templstack:leave takes the
  // path of leave work first also on a page without the option: it waits
  // for the handlers' start and forgets the pages fetched ahead.
  test(`${driver}: a navigation a leave listener starts on a page without the option fetches afresh`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    s.doc.body.appendChild(h("a", { href: "/c", id: "plainC" }));
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById("plainC") });
    await settle();
    const before = s.requests.length;
    let followed = false;
    s.doc.addEventListener("templstack:leave", () => {
      if (!followed) follow("/c", {});
      followed = true;
    });
    clickB(s);
    await settle();
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([pages(s).slice(before).filter((path) => path === "/c"), s.doc.body.getAttribute("class")], [["/c"], "/c"]);
  });

  // Scenario "Back and forward".
  test(`${driver}: back and forward fetch the entry's page after the save`, async (t) => {
    let page = { owner: { dispose() {} } };
    const s = await setup(t, { start: () => page.owner.dispose() });
    clickB(s);
    await settle();
    for (const [move, from, to] of [
      [back, "/b", "/a"],
      [forwards[driver], "/a", "/b"],
    ]) {
      page = leaving(s.doc, [], first);
      const before = s.requests.length;
      move(s);
      await settle();
      assert.deepEqual([s.doc.body.getAttribute("class"), pages(s).slice(before)], [from, []], `${from} → ${to} waits`);
      answer(page.calls[0]);
      await settle();
      assert.deepEqual([s.doc.body.getAttribute("class"), pages(s).slice(before)], [to, [to]]);
    }
  });

  // ui.Go (ui.Replace takes the same path).
  test(`${driver}: ui.Go fetches after the save`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    const before = s.requests.length;
    go("/c", false);
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([pages(s).slice(before), s.doc.body.getAttribute("class"), s.path()], [["/c"], "/c", "/c"]);
  });

  // Scenario "Second click during the wait".
  test(`${driver}: a navigation that replaces one waiting fetches only its own destination, after the same save`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    const before = s.requests.length;
    clickB(s);
    await settle();
    follow("/c", {});
    await settle();
    assert.deepEqual(pages(s).slice(before), []);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([pages(s).slice(before), s.doc.body.getAttribute("class")], [["/c"], "/c"]);
    assert.deepEqual(page.log.map(([what]) => what), ["leave", "call"], "one leave");
  });

  // Scenario "Visitor stays".
  test(`${driver}: a visitor who stays at the guard causes no leave work and no fetch`, async (t) => {
    const s = await setup(t);
    const page = leaving(s.doc, [], first);
    const guard = s.doc.body.appendChild(h("form", { "data-ts-c6.0": `g leave ${JSON.stringify([[9, "b", true], "Stay?"])}` }));
    start(guard, { c6: [[(on) => on.get(), "s"]] });
    s.window.confirm = () => false;
    const before = s.requests.length;
    assert.equal(await follow("/c", {}), false);
    await settle();
    assert.deepEqual([page.log, page.calls.length, pages(s).slice(before)], [[], 0, []]);
  });

  // Scenario "Pending mark during the wait".
  test(`${driver}: the link is marked pending from the click and the page from ${200} ms, during the wait`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], first);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const anchor = s.doc.getElementById(toB[driver]);
    clickB(s);
    await settle();
    assert.deepEqual([anchor.hasAttribute("data-templstack-pending"), s.doc.documentElement.hasAttribute("data-templstack-pending")], [true, false]);
    t.mock.timers.tick(200);
    await settle();
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), true);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.doc.documentElement.hasAttribute("data-templstack-pending")], ["/b", false]);
  });

  // ui.RefreshPage leaves nothing: no leave work, the page fetched at once.
  test(`${driver}: a refresh of the page runs no leave work`, async (t) => {
    const s = await setup(t);
    const page = leaving(s.doc, [], first);
    const before = s.requests.length;
    refreshPage();
    await settle();
    assert.deepEqual([pages(s).slice(before), page.log, page.calls.length], [["/a"], [], 0]);
  });
}

// The hold of templstack:leave shares the contract of
// templstack:beforeshard's: a late call is reported once per document and
// event, in development only.
test("a late hold is reported once per document and event in development", (t) => {
  const errors = [];
  t.mock.method(console, "error", (text) => errors.push(text));
  const doc = {};
  let late;
  holding(doc, "templstack:leave", true, "late leave", (hold) => (late = hold));
  late(Promise.resolve());
  late(Promise.resolve());
  holding(doc, "templstack:leave", false, "quiet", (hold) => (late = hold));
  late(Promise.resolve());
  holding(doc, "templstack:other", true, "late other", (hold) => (late = hold));
  late(Promise.resolve());
  assert.deepEqual(errors, ["late leave", "late other"]);
});
