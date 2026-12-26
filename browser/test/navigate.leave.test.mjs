// Leaving a page in place (add-leave-hook) under both drivers: the event
// templstack:leave, the leave handlers it is followed by, the wait that
// holds the swap, and the navigations that have neither.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { leaveLimit } from "../leave.js";
import { origin } from "./navigateHistoryFake.mjs";
import { answer, drivers, leaveMarker, leaving, settle, table } from "./leaveFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

for (const [driver, setup, clickB, back] of drivers) {
  // Scenarios "Link to another page" and "Fast handler".
  test(`${driver}: the event fires before the swap, the handler runs after it, and the swap waits for the handler's call`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    t.mock.timers.enable({ apis: ["setTimeout"] }); // the pending mark comes after 200 ms
    clickB(s);
    await settle();
    assert.deepEqual(page.log, [
      ["leave", "/a", `${origin}/b`, true],
      ["call", "/a", ["7"]],
    ]);
    assert.equal(s.doc.body.getAttribute("class"), "/a", "the swap waits for the call");
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), false, "not yet: 200 ms");
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.equal(page.log.length, 2, "once");
  });

  // Scenario "Slow handler" and the call that survives the release.
  test(`${driver}: a handler slower than the limit holds the swap no longer, and its call is not aborted`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    clickB(s);
    await settle();
    t.mock.timers.tick(leaveLimit - 1);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/a");
    assert.equal(s.doc.documentElement.hasAttribute("data-templstack-pending"), true, "the pending mark covers the wait");
    t.mock.timers.tick(1);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    assert.deepEqual([page.owner.disposed, page.calls[0].aborted, page.calls[0].init.keepalive], [true, false, true]);
    // The answer after the release is ignored: a redirect is not followed,
    // its events are not dispatched, and Failed() stays as it was.
    const emitted = [];
    Object.setPrototypeOf(s.window, { dispatchEvent: (event) => emitted.push(event.type) });
    const pages = s.requests.length;
    page.calls[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/c", "X-Templstack-Emit": JSON.stringify([["app:saved", "1"]]) });
    await settle();
    assert.deepEqual([s.path(), s.requests.length, emitted, page.save.failed()], ["/b", pages, [], ""]);
  });

  // Scenario "Second click during the wait".
  test(`${driver}: a second navigation during the wait replaces the destination and runs nothing again`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc);
    clickB(s);
    await settle();
    follow("/c", {});
    await settle();
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/c");
    assert.deepEqual(page.log.map(([what]) => what), ["leave", "call"]);
  });

  // Scenario "Back".
  test(`${driver}: back to another page leaves the page once, with the wait`, async (t) => {
    let page = { owner: { dispose() {} } };
    const s = await setup(t, { start: () => page.owner.dispose() });
    clickB(s);
    await settle();
    page = leaving(s.doc);
    back(s);
    await settle();
    assert.deepEqual(page.log, [
      ["leave", "/b", `${origin}/a`, true],
      ["call", "/b", ["7"]],
    ]);
    assert.equal(s.doc.body.getAttribute("class"), "/b", "the swap waits");
    answer(page.calls[0]);
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/a");
  });

  // Scenario "Destination of another build".
  test(`${driver}: a destination that loads as a document fires the event once and loads after the handler`, async (t) => {
    const other = (r) => (new URL(r.url).pathname === "/b" ? [200, "text/html", "/b", "", { "X-Templstack-Page": "build2" }] : [200, "text/html", new URL(r.url).pathname]);
    const warn = console.warn;
    console.warn = () => {};
    t.after(() => (console.warn = warn));
    const s = await setup(t, { answer: other });
    const page = leaving(s.doc);
    clickB(s);
    await settle();
    assert.deepEqual([page.log.map(([what]) => what), s.window.loads], [["leave", "call"], []]);
    answer(page.calls[0]);
    await settle();
    assert.deepEqual([page.log.length, s.window.loads.map(([, url]) => url)], [2, [`${origin}/b`]]);
  });

  // Scenario "Failing call" and a handler that throws.
  test(`${driver}: failing leave handlers are reported and never stop the navigation`, async (t) => {
    const errors = captureErrors(t);
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [h("p", leaveMarker("c5.1", []))]);
    clickB(s);
    await settle();
    page.calls[0].respond(500, "text/plain", "boom");
    await settle();
    assert.equal(s.doc.body.getAttribute("class"), "/b");
    const reported = errors.map(([text]) => String(text)).filter((text) => text.includes("handler c5."));
    assert.deepEqual(reported.sort(), ["templstack: handler c5.0 failed", "templstack: handler c5.1 failed"]);
  });

  // Scenarios "Guard kept the page", "URL state only" (a fragment here) and
  // a prefetch: no event, no handler.
  test(`${driver}: nothing runs for a fragment, a prefetch or a navigation the guard kept`, async (t) => {
    const s = await setup(t, { answer: () => null });
    const page = leaving(s.doc);
    await follow("/a#x", {});
    s.doc.body.setAttribute("data-templstack-preload", "hover");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.querySelector('a[href="/b"]') });
    const guard = s.doc.body.appendChild(h("form", { "data-ts-c6.0": `g leave ${JSON.stringify([[9, "b", true], "Stay?"])}` }));
    start(guard, { c6: [[(on) => on.get(), "s"]] });
    s.window.confirm = () => false;
    assert.equal(await follow("/c", {}), false);
    await settle();
    assert.deepEqual(page.log, []);
  });

  // A whole kept element is never bound (keep.js): a leave handler inside
  // it never runs, on this page or the next.
  test(`${driver}: a leave handler inside a kept element never runs`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const kept = h("aside", { id: "panel", "data-templstack-keep": "" }, h("p", leaveMarker("c5.0", [[1, "i", "9"], "app.save"])));
    page = leaving(s.doc, [kept]);
    clickB(s);
    await settle();
    assert.deepEqual(page.log.map(([what, , body]) => [what, body]), [["leave", `${origin}/b`], ["call", ["7"]]]);
  });

  // Scenario "Shard replaced the element".
  test(`${driver}: a leave handler whose part of the page was released does not run`, async (t) => {
    const s = await setup(t);
    const page = leaving(s.doc);
    page.owner.dispose();
    clickB(s);
    await settle();
    assert.deepEqual(page.log.map(([what]) => what), ["leave"]);
    assert.equal(s.doc.body.getAttribute("class"), "/b", "nothing to wait for");
  });
}

// A call that is not a leave handler's is aborted with its page, and sent
// without keepalive, as before.
test("a click handler's call is aborted with the page and sent without keepalive", async () => {
  const { fetch, requests } = fakeFetch(() => undefined);
  const button = h("button", { "data-ts-c5.2": `e click ${JSON.stringify([[0, "i", "7"], "app.save"])}` });
  const owner = start(makeDocument(button), table, { fetch });
  button.dispatch("click");
  await settle();
  owner.dispose();
  assert.deepEqual([requests[0].init.keepalive, requests[0].aborted], [false, true]);
});

// A leave handler's call outlives its page: it carries no shard instance
// (add-single-flight), whatever its procedure declares.
for (const [driver, setup, clickB] of drivers) {
  test(`${driver}: a leave handler's call of a procedure that declares shards carries none`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const panel = [comment("ts# app.panel 1 []"), h("p", {}, "panel"), comment("/ts#")];
    page = leaving(s.doc, panel, { entry: ["app.save", "overlap", ["app.panel"]] });
    clickB(s);
    await settle();
    assert.deepEqual(page.log.slice(1), [["call", "/a", ["7"]]], "the body is the plain array");
    assert.equal(page.calls.length, 1);
    answer(page.calls[0]);
    await settle();
  });
}
