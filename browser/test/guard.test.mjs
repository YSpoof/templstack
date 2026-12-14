// The leave guard (add-navigation-hooks): ConfirmLeave's markers, kind g,
// the beforeunload listener present only while a guard is true, the message
// of the first true guard in document order, suspension, release with the
// owner and a forged marker.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { guardMessage, mayLeave, resumeGuard, suspendGuard } from "../guard.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";

const table = { a: [[(dirty) => dirty.get(), "s"]] };
// guard is the marker of a guard reading the bool signal id, with message.
const guard = (id, message, ref = "a.0") => ({ [`data-ts-${ref}`]: `g leave ${JSON.stringify([[id, "b", false], message])}` });

const page = (...children) => {
  const doc = makeDocument(h("html", {}, h("body", {}, ...children)));
  const window = withWindow(doc, "https://site.test/a");
  return { doc, window, listening: () => window.listenerCount("beforeunload") };
};

test("the beforeunload listener is there exactly while a guard is true and not suspended", async () => {
  const { doc, window, listening } = page(h("form", guard(0, "Leave?")));
  const owner = start(doc, table);
  const dirty = owner.signals.get("0");
  assert.equal(listening(), 0, "a false guard adds no listener");
  dirty.set(true);
  await settle();
  assert.equal(listening(), 1);
  const event = { type: "beforeunload", preventDefault() { this.prevented = true; } };
  window.dispatchEvent(event);
  assert.equal(event.prevented, true);
  assert.equal(event.returnValue, "");
  suspendGuard(doc);
  assert.equal(listening(), 0, "suspended");
  resumeGuard(doc);
  assert.equal(listening(), 1);
  dirty.set(false);
  await settle();
  assert.equal(listening(), 0);
});

// Scenarios "Two guards" and "Cleared before going".
test("the first true guard in document order gives the message, read when asked", async () => {
  const { doc, window } = page(h("form", guard(0, "A")), h("form", guard(1, "B", "a.1")));
  const owner = start(doc, { a: [...table.a, ...table.a] });
  assert.equal(guardMessage(doc), null);
  owner.signals.get("1").set(true);
  assert.equal(guardMessage(doc), "B", "read now, before any effect ran");
  owner.signals.get("0").set(true);
  assert.equal(guardMessage(doc), "A");
  const asked = [];
  window.confirm = (message) => asked.push(message) > 1;
  assert.equal(mayLeave(doc), false, "refused");
  assert.equal(mayLeave(doc), true, "accepted");
  assert.deepEqual(asked, ["A", "A"]);
  owner.signals.get("0").set(false);
  owner.signals.get("1").set(false);
  assert.equal(mayLeave(doc), true, "nothing asked without a true guard");
  assert.equal(asked.length, 2);
});

test("a guard goes with its part of the page", async () => {
  const { doc, listening } = page(h("form", guard(0, "Leave?")));
  const owner = start(doc, table);
  owner.signals.get("0").set(true);
  await settle();
  assert.equal(listening(), 1);
  owner.dispose();
  assert.equal(guardMessage(doc), null);
  assert.equal(listening(), 0);
});

// Scenario "Forged marker".
test("a guard without the page's token or with a malformed payload guards nothing", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { doc } = page(h("form", { "data-ts-a.0": "FORGED g leave [true,\"Leave?\"]" }), h("form", { "data-ts-a.1": "T g leave [true]" }), h("form", { "data-ts-a.2": 'T g stay [true,"x"]' }));
  startRuntime(doc, { a: [[() => true, ""], [() => true, ""], [() => true, ""]] }, { token: "T" });
  assert.equal(guardMessage(doc), null);
  assert.equal(errors.length, 2, "the malformed ones are reported");
});

// Review finding 4: a document load that kept the page (a download, a 204,
// a load the visitor stopped) leaves the guard suspended until the visitor
// acts on the page again.
test("trusted input on the page resumes a suspended guard", async () => {
  const { doc, window, listening } = page(h("form", guard(0, "Leave?")));
  const owner = start(doc, table);
  owner.signals.get("0").set(true);
  await settle();
  suspendGuard(doc);
  window.dispatchEvent({ type: "keydown", isTrusted: false });
  assert.equal(listening(), 0, "a script's event is no sign");
  window.dispatchEvent({ type: "pointerdown", isTrusted: true });
  assert.equal(listening(), 1);
  assert.deepEqual([window.listenerCount("pointerdown"), window.listenerCount("keydown")], [0, 0], "one shot");
  suspendGuard(doc);
  window.dispatchEvent({ type: "keydown", isTrusted: true });
  assert.equal(listening(), 1);
});

test("a guard whose condition throws guards nothing and breaks no navigation", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const { doc, window, listening } = page(h("form", guard(0, "Leave?")));
  const owner = start(doc, { a: [[(dirty) => { if (dirty.get()) throw new Error("broken"); return false; }, "s"]] });
  owner.signals.get("0").set(true);
  await settle();
  window.confirm = () => assert.fail("asked");
  assert.deepEqual([guardMessage(doc), mayLeave(doc), listening()], [null, true, 0]);
});

test("a guard in a shard that renders again is replaced by the new content's", async () => {
  const { comment, fakeFetch } = await import("./fakeDom.mjs");
  const { fetch } = fakeFetch(() => [200, "text/html", "<form>"]);
  let made = 0;
  const shard = [comment(`ts# editor 1 ${JSON.stringify([[0, "b", true]])}`), comment("/ts#")];
  const { doc, listening } = page(...shard);
  doc.fragments.set("<form>", () => h("form", guard(0, `Leave ${made++}?`)));
  const owner = start(doc, table, { fetch });
  owner.signals.get("0").set(false);
  await settle();
  await settle();
  owner.signals.get("0").set(true);
  for (let i = 0; i < 5; i++) await settle();
  assert.equal(guardMessage(doc), `Leave ${made - 1}?`, "the new content's guard");
  assert.equal(made >= 2, true, "rendered again");
  assert.equal(listening(), 1, "one listener, still");
});
