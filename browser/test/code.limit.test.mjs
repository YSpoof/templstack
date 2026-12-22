// The time limit of a code module's import outside a navigation (code.js):
// an import that has not settled in 30 s fails each limited waiter (a
// shard answer's, start-up's) with an error whose short is "timeout", for
// that waiter only: the import goes on and serves later waiters and a
// navigation's (unlimited) one. A rejected import stays failed for the
// document; a settled import leaves no timer.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { codeLimit, installCode, loadCode, loadPageCode } from "../code.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, testToken, withToken, withWindow } from "./fakeDom.mjs";
import { realEvents } from "./frameworkEventsFake.mjs";
import { flush, shard } from "./liveFake.mjs";
import { abortListeners, timers } from "./limitFake.mjs";
import { busyAttribute, busyDelay } from "../busy.js";

const moduleA = `code-${"a".repeat(24)}.js`;

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

test("the limit of an import is 30 s", () => {
  assert.equal(codeLimit, 30_000);
});

test("a limited wait fails at its limit for itself only; a later one waits again, and the import serves it once it settles", async (t) => {
  const clockOf = timers(t);
  const doc = makeDocument(h("body", {}));
  const table = {};
  const imported = Promise.withResolvers();
  let imports = 0;
  installCode(doc, table, () => {
    imports++;
    return imported.promise;
  });
  const outcome = [];
  loadCode(doc, [moduleA]).catch((error) => outcome.push(error.short));
  await flush();
  assert.equal(clockOf.live(codeLimit), 1);
  await tick(codeLimit - 1);
  assert.deepEqual(outcome, []);
  await tick(1);
  assert.deepEqual(outcome, ["timeout"]);
  loadCode(doc, [moduleA]).then(() => outcome.push("loaded"), (error) => outcome.push(error.short));
  await flush();
  assert.deepEqual(outcome, ["timeout"], "a later answer waits again, up to its own limit");
  assert.equal(clockOf.live(codeLimit), 1);
  imported.resolve({ default: { x: 1 } });
  await flush();
  assert.deepEqual([outcome, table.x, imports, clockOf.all()], [["timeout", "loaded"], 1, 1, 0], "imported once; no timer left");
});

test("a limited lapse leaves a navigation's load of the same module pending and usable", async (t) => {
  const clockOf = timers(t);
  const doc = makeDocument(h("body", {}));
  const table = {};
  const imported = Promise.withResolvers();
  installCode(doc, table, () => imported.promise);
  const outcome = [];
  loadCode(doc, [moduleA], false).then(() => outcome.push("navigation"), (error) => outcome.push(`navigation ${error.short}`));
  loadCode(doc, [moduleA]).catch((error) => outcome.push(`answer ${error.short}`));
  await flush();
  assert.equal(clockOf.live(codeLimit), 1, "the navigation's load sets no timer of its own");
  await tick(codeLimit);
  assert.deepEqual(outcome, ["answer timeout"]);
  imported.resolve({ default: { x: 1 } });
  await flush();
  assert.deepEqual([outcome, table.x], [["answer timeout", "navigation"], 1]);
});

test("a navigation's loads set no timer: loadPageCode and loadCode with false", async (t) => {
  const clockOf = timers(t);
  const doc = makeDocument(h("body", {}));
  installCode(doc, {}, () => Promise.withResolvers().promise);
  loadCode(doc, [moduleA], false);
  loadPageCode(doc, [withToken(h("body", {}, comment(`ts= {"m":["${moduleA}"]}`)))], testToken);
  await flush();
  assert.equal(clockOf.all(), 0);
});

test("an import that settles leaves no timer; a rejected one stays rejected", async (t) => {
  const clockOf = timers(t);
  const doc = makeDocument(h("body", {}));
  const table = {};
  let n = 0;
  installCode(doc, table, () => (n++ === 0 ? Promise.resolve({ default: { x: 1 } }) : Promise.reject(new Error("refused"))));
  await loadCode(doc, [moduleA]);
  assert.deepEqual([table.x, clockOf.all()], [1, 0]);
  const other = `code-${"b".repeat(24)}.js`;
  await assert.rejects(loadCode(doc, [other]), /refused/);
  await assert.rejects(loadCode(doc, [other]), /refused/);
  assert.equal(clockOf.all(), 0);
});

test("a shard whose answer names a hung module fails with timeout at 30 s, also without a limit of its own", async (t) => {
  timers(t);
  captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const answer = `<p>new</p><!--ts= {"m":["${moduleA}"]}-->`;
  const doc = realEvents(makeDocument(comment("ts# panel 1 defer limit=0 []"), "loading", comment("/ts#")));
  doc.fragments.set(answer, () => [h("p", {}, ...reactive("aaaa.0", [], "new")), comment(`ts= {"m":["${moduleA}"]}`)]);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(`${e.detail.reason} ${e.detail.status}`));
  installCode(doc, {}, () => Promise.withResolvers().promise);
  const owner = start(doc, {}, { fetch });
  t.after(() => owner.dispose());
  await flush();
  requests[0].respond(200, "text/html", answer);
  await flush();
  await tick(codeLimit);
  assert.deepEqual(events, ["timeout 0"], "status 0 although the answer's headers came");
  assert.equal(doc.textContent, "loading");
});

test("a module that rejects with null fails the shard with update failed", async (t) => {
  timers(t);
  captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const answer = `<p>new</p><!--ts= {"m":["${moduleA}"]}-->`;
  const doc = realEvents(makeDocument(comment("ts# panel 1 defer []"), "loading", comment("/ts#")));
  doc.fragments.set(answer, () => [h("p", {}, "new"), comment(`ts= {"m":["${moduleA}"]}`)]);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail.reason));
  installCode(doc, {}, () => Promise.reject(null)); // eslint-disable-line prefer-promise-reject-errors
  const owner = start(doc, {}, { fetch });
  t.after(() => owner.dispose());
  await flush();
  requests[0].respond(200, "text/html", answer);
  await flush();
  assert.deepEqual(events, ["update failed"]);
});

test("an aborted wait ends at once with the signal's reason and leaves no timer and no listener", async (t) => {
  const clockOf = timers(t);
  const listeners = abortListeners(t);
  const doc = makeDocument(h("body", {}));
  const imported = Promise.withResolvers();
  installCode(doc, {}, () => imported.promise);
  const outcome = [];
  const aborted = new AbortController();
  loadCode(doc, [moduleA], true, aborted.signal).catch((error) => outcome.push(error.name));
  const lapsed = new AbortController();
  loadCode(doc, [moduleA], true, lapsed.signal).catch((error) => outcome.push(error.short));
  await flush();
  assert.equal(clockOf.live(codeLimit), 2);
  aborted.abort();
  await flush();
  assert.deepEqual([outcome, clockOf.live(codeLimit), listeners.of(aborted.signal)], [["AbortError"], 1, 0], "ended at once, its timer and listener gone");
  await assert.rejects(loadCode(doc, [moduleA], true, aborted.signal), { name: "AbortError" }, "an aborted signal waits for nothing");
  assert.equal(clockOf.live(codeLimit), 1);
  await tick(codeLimit);
  assert.deepEqual([outcome, listeners.total()], [["AbortError", "timeout"], 0], "a lapse removes the listener");
  imported.resolve({ default: {} });
  await flush();
  assert.deepEqual([outcome, clockOf.all()], [["AbortError", "timeout"], 0]);
});

test("an import that settles removes each waiter's listener", async (t) => {
  timers(t);
  const listeners = abortListeners(t);
  const doc = makeDocument(h("body", {}));
  const imported = Promise.withResolvers();
  installCode(doc, {}, () => imported.promise);
  const signal = new AbortController().signal;
  const waits = [loadCode(doc, [moduleA], true, signal), loadCode(doc, [moduleA], true, signal)];
  await flush();
  assert.equal(listeners.of(signal), 2);
  imported.resolve({ default: {} });
  await Promise.all(waits);
  assert.equal(listeners.of(signal), 0);
});

// hungShard starts a page whose shard panel, rendered with argument "a",
// asks again on each write of its argument; an answer that names moduleA
// waits on an import that never settles.
const hungShard = (t) => {
  const clockOf = timers(t);
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const html = h("html", {}, h("body", {}, ...shard("panel", "1", [], [[0, "t", "a"]], h("p", {}, "old"))));
  const doc = realEvents(makeDocument(html));
  doc.fragments.set(hungAnswer, () => [h("p", {}, "new"), comment(`ts= {"m":["${moduleA}"]}`)]);
  doc.fragments.set("<p>plain</p>", () => [h("p", {}, "plain")]);
  withWindow(doc);
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail.reason));
  installCode(doc, {}, () => Promise.withResolvers().promise);
  const owner = start(doc, {}, { fetch });
  t.after(() => owner.dispose());
  return { clockOf, errors, requests, events, owner, marked: () => html.hasAttribute(busyAttribute), write: (v) => owner.signals.get("0").set(v) };
};

const hungAnswer = `<p>new</p><!--ts= {"m":["${moduleA}"]}-->`;

test("a shard superseded while its answer waits on a hung module ends at once: no busy mark, no timer, nothing reported", async (t) => {
  const p = hungShard(t);
  p.write("b");
  await tick(0);
  p.requests[0].respond(200, "text/html", hungAnswer);
  await tick(busyDelay);
  assert.equal(p.marked(), true, "busy while the module loads");
  p.write("c");
  await tick(0);
  p.requests[1].respond(200, "text/html", "<p>plain</p>");
  await flush();
  assert.deepEqual([p.marked(), p.clockOf.live(codeLimit)], [false, 0], "the older wait ended with its request");
  await tick(codeLimit);
  assert.deepEqual([p.events, p.errors], [[], []]);
});

test("a shard released while its answer waits on a hung module ends at once: no busy mark, no timer, nothing reported", async (t) => {
  const p = hungShard(t);
  p.write("b");
  await tick(0);
  p.requests[0].respond(200, "text/html", hungAnswer);
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  p.owner.dispose();
  await flush();
  assert.deepEqual([p.marked(), p.clockOf.all()], [false, 0], "the release ends the wait");
  await tick(codeLimit);
  assert.deepEqual([p.events, p.errors], [[], []]);
});
