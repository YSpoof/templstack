// Leaving a page in place (add-leave-hook), the meeting points: the calls
// of leave handlers (busy mark, failures, redirects, keepalive), navigations
// started during the wait, shards, Stop, and the moves that fire nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { bound, comment, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { leaveLimit } from "../leave.js";
import { busyAttribute } from "../busy.js";
import { origin } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";
import { answer, drivers, leaveMarker, leaving, settle } from "./leaveFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

// marks reads the html element's pending and busy marks.
const marks = (doc) => ["data-templstack-pending", busyAttribute].filter((name) => doc.documentElement.hasAttribute(name));

for (const [driver, setup, clickB] of drivers) {
  // The pending mark takes over from the leave call's busy mark at 200 ms:
  // the two never show together and leave no gap; the released page's count
  // ends at the swap, though the call goes on.
  test(`${driver}: a leave call's busy count goes to the navigation's mark and ends with its page`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    clickB(s);
    await settle();
    t.mock.timers.tick(199);
    await settle();
    assert.deepEqual(marks(s.doc), []);
    t.mock.timers.tick(1);
    await settle();
    assert.deepEqual(marks(s.doc), ["data-templstack-pending"], "the pending mark, never the busy mark");
    t.mock.timers.tick(leaveLimit);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    t.mock.timers.tick(1000);
    await settle();
    assert.deepEqual(marks(s.doc), [], "the call still under way marks nothing on the new page");
    answer(page.calls[0]);
    await settle();
  });

  // A failure after the release is the released page's: nothing reports it.
  test(`${driver}: a leave call that fails after the release dispatches no templstack:error`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    const errors = [];
    s.doc.addEventListener("templstack:error", (event) => errors.push(event.detail));
    t.mock.timers.enable({ apis: ["setTimeout"] });
    clickB(s);
    await settle();
    t.mock.timers.tick(leaveLimit);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    page.calls[0].respond(500, "text/plain", "boom");
    await settle();
    assert.deepEqual([errors, page.save.failed()], [[], ""]);
  });

  // Finding 1: a redirect answer to a leave call is not followed.
  test(`${driver}: a leave call answered with a redirect during the wait ends the wait and keeps the destination`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    clickB(s);
    await settle();
    page.calls[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/c" });
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b", "shown at once, not after the limit");
    assert.deepEqual([s.requests.map((r) => new URL(r.url).pathname), page.save.failed()], [["/b"], ""]);
  });

  // While the page lives the answer is the call's: its events are
  // dispatched (and the test's window catches them).
  test(`${driver}: a leave call answered during the wait dispatches its events`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const emitted = [];
    Object.setPrototypeOf(s.window, { dispatchEvent: (event) => emitted.push(event.type) });
    page = leaving(s.doc);
    clickB(s);
    await settle();
    answer(page.calls[0], { "X-Templstack-Emit": JSON.stringify([["app:saved", "1"]]) });
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), emitted], ["/b", ["app:saved"]]);
  });

  // Finding 3: the browser refuses a keepalive request when the budget is
  // used up; the call is sent once more without.
  test(`${driver}: a keepalive call the browser refuses is sent again without keepalive`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], {
      answer: (request) => {
        if (request.init.keepalive) request.fail(new TypeError("Failed to fetch: keepalive budget"));
        else return [200, "application/json", JSON.stringify(["b", true])];
      },
    });
    clickB(s);
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [true, false]);
    assert.deepEqual([s.doc.body.getAttribute("class"), page.save.failed()], ["/b", ""]);
  });

  test(`${driver}: a leave call whose body is over 64 KiB is sent without keepalive, and not again`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], { type: "t", value: "x".repeat(70_000) });
    clickB(s);
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [false]);
    page.calls[0].fail(new TypeError("Failed to fetch"));
    await settle();
    assert.equal(page.calls.length, 1);
    assert.equal(s.doc.body.getAttribute("class"), "/b");
  });

  // Navigations started from the leave: they replace the destination and
  // the leave is not run again.
  test(`${driver}: a navigation started by a leave listener replaces the destination, once`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    s.doc.addEventListener("templstack:leave", () => follow("/c", {}), { once: true });
    clickB(s);
    await settle();
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/c");
    assert.deepEqual(page.log.map(([what]) => what), ["leave", "call"]);
  });

  test(`${driver}: a navigation started by a leave handler replaces the destination, once`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [h("p", leaveMarker("c5.3", []))]);
    clickB(s);
    await settle();
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/c");
    assert.deepEqual(page.log.map(([what]) => what), ["leave", "call"]);
  });

  // A shard rendered again during the wait: the handler that already runs
  // goes on, and the new content's handler does not run in this leave.
  test(`${driver}: a shard rendered again during the wait runs no new leave handler`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const shard = [comment("ts# leave.panel 1 []"), h("p", { id: "panel", ...leaveMarker("c5.0", [[1, "i", "8"], "app.save"]) }), comment("/ts#")];
    s.doc.fragments.set("<panel>", () => [h("p", { id: "panel", ...leaveMarker("c5.0", [[2, "i", "9"], "app.save"]) })]);
    page = leaving(s.doc, [h("button", { id: "again", "data-ts-c5.4": 'e click ["leave.panel"]' }), ...shard], {
      answer: (request) => (Array.isArray(request.body) ? undefined : [200, "text/html", "<panel>"]),
    });
    clickB(s);
    await settle();
    assert.deepEqual(page.log.filter(([what]) => what === "call").map(([, , body]) => body), [["7"], ["8"]]);
    // Rendered again while the calls are under way.
    s.doc.getElementById("again").dispatch("click");
    await settle();
    assert.equal(page.calls.filter((r) => !Array.isArray(r.body)).length, 1, "the shard was requested");
    page.calls.filter((r) => Array.isArray(r.body)).forEach((r) => answer(r));
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(page.log.filter(([what]) => what === "call").length, 2, "the new content's handler did not run");
  });
}

// Finding 4 and Stop: the visitor stops the navigation during the wait.
// Without a precommit handler the address shows /b already, so the page
// loads at once, not after the limit; the next navigation is a new leave.
test("api: Stop during the wait ends the leave at once", async (t) => {
  const s = await setupApi(t, { precommit: false, start: () => page.owner.dispose() });
  const page = leaving(s.doc);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const controller = new AbortController();
  s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }, controller);
  await settle();
  assert.equal(s.requests.length, 1, "the destination was fetched");
  s.window.stop(controller);
  await settle();
  t.mock.timers.tick(1); // the end of the task that stopped
  assert.deepEqual([s.window.loads.map(([how]) => how), s.doc.body.getAttribute("class")], [["reload"], "/a"]);
  assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false);
});

test("api: after Stop with a precommit handler the next navigation is a new leave", async (t) => {
  let page;
  const s = await setupApi(t, { start: () => page.owner.dispose() });
  page = leaving(s.doc);
  const controller = new AbortController();
  const stopped = s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }, controller);
  await settle();
  s.window.stop(controller);
  assert.ok((await stopped).cancelled, "the precommit handler gave up at once");
  await sleep(5); // the visitor clicks again in a later task
  s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await settle();
  assert.deepEqual(page.log.map(([what]) => what), ["leave", "call", "leave", "call"]);
  page.calls.forEach((r) => answer(r));
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/b");
});

// The Navigation API without a precommit handler (Safari): the address
// changes first, the swap still waits.
test("api: without a precommit handler the address moves first and the swap waits", async (t) => {
  let page;
  const s = await setupApi(t, { precommit: false, start: () => page.owner.dispose() });
  page = leaving(s.doc);
  s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await settle();
  assert.deepEqual([s.path(), s.doc.body.getAttribute("class")], ["/b", "/a"]);
  answer(page.calls[0]);
  await settle();
  assert.equal(s.doc.body.getAttribute("class"), "/b");
});

// A change of URL state alone and a link the browser loads fire nothing.
for (const [driver, setup] of drivers) {
  test(`${driver}: a URL-state change and a reload link fire no leave`, async (t) => {
    const s = await setup(t, { answer: () => null });
    const shown = s.doc.body.appendChild(h("p", bound("title", "c7.0", [[9, "i", "1", ["q", "page", "1"]]])));
    s.doc.body.appendChild(h("a", { href: "/a?page=2", id: "p2" }));
    s.doc.body.appendChild(h("a", { href: "/b", id: "reload", "data-templstack-reload": "" }));
    start(shown, { c7: [[(page) => page.get(), "s"]] });
    const page = leaving(s.doc);
    const click = (id) => {
      const target = s.doc.getElementById(id);
      const event = { type: "click", target, button: 0, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
      s.doc.dispatchEvent(event);
      if (driver === "api" && !event.defaultPrevented) return s.window.go({ url: target.getAttribute("href"), sourceElement: target });
      return event;
    };
    await click("p2");
    await settle();
    assert.equal(new URL(s.window.location.href).search, "?page=2", "the URL state changed");
    const reload = await click("reload");
    await settle();
    assert.ok(driver === "api" ? reload.intercepted === false : reload.defaultPrevented === false, "left to the browser");
    assert.deepEqual([page.log, s.requests.length], [[], 0]);
    assert.equal(origin, new URL(s.window.location.href).origin);
  });
}
