// The keepalive of a leave handler's call (a lasting call, procedure.js):
// decided before it is sent, from the bytes of the page's keepalive calls
// under way, and never a reason to send a call twice: a keepalive request
// that fails may have reached the server, as any call that got no answer.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h, on } from "./fakeDom.mjs";
import { captureErrors } from "./testStart.mjs";
import { leaveLimit } from "../leave.js";
import { answer, drivers, leaveMarker, leaving, settle } from "./leaveFake.mjs";

const offline = () => new TypeError("Failed to fetch");

for (const [driver, setup, clickB] of drivers) {
  // The leave waits for its calls: one that fails during the wait fails
  // while its page is still the current one, and is reported as any call.
  test(`${driver}: a keepalive call that fails without an answer before the release is sent once and reported failed`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const errors = [];
    s.doc.addEventListener("templstack:error", (event) => errors.push(event.detail));
    page = leaving(s.doc);
    clickB(s);
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [true]);
    page.calls[0].fail(offline());
    await settle();
    assert.equal(page.calls.length, 1, "not sent again");
    assert.deepEqual([errors, page.save.failed()], [[{ kind: "procedure", name: "app.save", status: 0, reason: "network" }], "network"]);
  });

  // After the release the failure is the released page's: lost, silently.
  test(`${driver}: a keepalive call that fails without an answer after the release is sent once and reported nowhere`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const logged = captureErrors(t);
    const errors = [];
    s.doc.addEventListener("templstack:error", (event) => errors.push(event.detail));
    page = leaving(s.doc);
    clickB(s);
    await settle();
    t.mock.timers.tick(leaveLimit);
    await settle();
    assert.equal(page.owner.disposed, true);
    page.calls[0].fail(offline());
    await settle();
    // The fake navigation's new page logs that it binds nothing.
    const own = logged.filter(([message]) => !String(message).includes("did not find its own script element"));
    assert.deepEqual([page.calls.length, errors, own, page.save.failed()], [1, [], [], ""]);
  });

  test(`${driver}: a leave call of 70 KiB is sent once, without keepalive`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    page = leaving(s.doc, [], { type: "t", value: "x".repeat(70 * 1024) });
    clickB(s);
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [false]);
    answer(page.calls[0]);
    await settle();
    assert.equal(page.calls.length, 1);
  });

  test(`${driver}: of two leave calls of 40 KiB under way, the second goes without keepalive`, async (t) => {
    let page;
    const s = await setup(t, { start: () => page.owner.dispose() });
    const big = "x".repeat(40 * 1024);
    const second = h("div", leaveMarker("c5.0", [[0, "t", big], "app.save"]));
    page = leaving(s.doc, [second], { type: "t", value: big });
    clickB(s);
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [true, false]);
    for (const call of page.calls) answer(call);
    await settle();
    assert.equal(page.calls.length, 2);
  });

  test(`${driver}: an ordinary call that fails without an answer is sent once, without keepalive`, async (t) => {
    const s = await setup(t);
    captureErrors(t);
    const errors = [];
    s.doc.addEventListener("templstack:error", (event) => errors.push(event.detail));
    const page = leaving(s.doc, [h("button", { id: "save", ...on("click", "c5.2", [[0, "i", "7"], "app.save"]) })]);
    s.doc.getElementById("save").dispatch("click");
    await settle();
    assert.deepEqual(page.calls.map((r) => r.init.keepalive), [false]);
    page.calls[0].fail(offline());
    await settle();
    assert.deepEqual([page.calls.length, errors.map((e) => e.reason)], [1, ["network"]]);
  });
}
