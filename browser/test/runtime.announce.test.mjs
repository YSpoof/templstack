// The framework's own events for hand-written scripts (add-runtime-events):
// templstack:shard after a shard's markup was replaced, templstack:error
// when a request of a shard, a procedure or a stream failed. The form's
// cases are in form.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { staleFetch } from "../stale.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { shard, withTimers } from "./liveFake.mjs";
import { noAnswer } from "./rereadFake.mjs";
import { withTransitions } from "./transitionFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const html = (text) => [200, "text/html; charset=utf-8", text];

const flush = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

// heard records the framework's events on doc: type, detail, bubbles,
// cancelable and the document's text when the event came. A shard's
// elements are recorded as "name:text", with "!" when one is not in doc.
const heard = (doc) => {
  const log = [];
  const inDoc = (el) => {
    for (let n = el; n !== null; n = n.parentNode) if (n === doc) return true;
    return false;
  };
  const described = (detail) => (detail.elements ? { ...detail, elements: detail.elements.map((el) => `${el.localName}:${el.textContent}${inDoc(el) ? "" : "!"}`) } : detail);
  for (const type of ["templstack:shard", "templstack:error"]) {
    doc.addEventListener(type, (e) => log.push([e.type, described(e.detail), e.bubbles, e.cancelable, doc.textContent]));
  }
  return log;
};

const table = {
  c: [
    [(remove, done) => async () => { await remove.call(7n); done.set(true); }, "ps"],
    [(q, rows, s) => async () => { await s.each(q.get(), (r) => { rows.set(rows.get() + r); }); }, "ssp"],
    [(q, s) => async () => { await s.each(q.get(), () => { throw new Error("the function's own"); }); }, "sp"],
    [(s) => ((probe.shard = s), ""), "h"], // c.3: the shard's object, for a listener
    [(p) => ((probe.call = p), ""), "p"], // c.4: the procedure's
    [(q, s) => async () => { await s.each(q.get(), () => { throw undefined; }); }, "sp"], // c.5
  ],
};

// probe holds the objects translated code reads, for a listener to use.
const probe = {};

// shardPage binds a shard "search" of signal 0 whose content is "old", and
// a deferred shard "late" when defer is set.
const shardPage = ({ answer, ignoreAbort = false, transitions = false, defer = false } = {}) => {
  const { fetch, requests } = fakeFetch(answer, { ignoreAbort });
  const late = defer ? shard("late", "2", ["defer"], [], "wait") : [];
  const doc = makeDocument(h("section", { "data-templstack-transition": "" }, shard("search", "1", [], [[0, "t", ""]], "old")), ...late, reactive("c.3", ["search"], ""));
  // An answer of a text, an element and a comment; <empty> has nothing.
  for (const text of ["new", "newer", "later"]) doc.fragments.set(`<${text}>`, () => [" ", h("p", {}, text), comment("note")]);
  doc.fragments.set("<empty>", () => []);
  const calls = transitions ? withTransitions(doc, { hold: true }) : [];
  const log = heard(doc);
  const owner = start(doc, table, { fetch });
  return { doc, owner, log, requests, calls, query: owner.signals.get("0") };
};

const shardEvent = (instance, text, elements = [`p:${text.trim()}`]) => ["templstack:shard", { name: "search", instance, elements }, false, false, text];
const failed = (kind, name, status, reason, text) => ["templstack:error", { kind, name, status, reason }, false, false, text];

test("a refresh dispatches templstack:shard once, after the new markup is in place", async () => {
  const { log, requests, query } = shardPage();
  query.set("go");
  await flush();
  assert.deepEqual(log, []);
  requests[0].respond(...html("<new>"));
  await flush();
  assert.deepEqual(log, [shardEvent("1", " new")]);
});

test("templstack:shard of an answer without elements holds none", async () => {
  const { log, requests, query } = shardPage();
  query.set("go");
  await flush();
  requests[0].respond(...html("<empty>"));
  await flush();
  assert.deepEqual(log, [shardEvent("1", "", [])]);
});

test("the first load of a deferred shard dispatches templstack:shard", async () => {
  const { log } = shardPage({ answer: () => html("<later>"), defer: true });
  await flush();
  assert.deepEqual(log, [["templstack:shard", { name: "late", instance: "2", elements: ["p:later"] }, false, false, "old later"]]);
});

test("a superseded answer dispatches nothing; the newer one does", async () => {
  const { log, requests, query } = shardPage({ ignoreAbort: true });
  query.set("g");
  await flush();
  query.set("go");
  await flush();
  requests[0].respond(...html("<new>"));
  await flush();
  assert.deepEqual(log, []);
  requests[1].respond(...html("<newer>"));
  await flush();
  assert.deepEqual(log, [shardEvent("1", " newer")]);
});

test("in a view transition, templstack:shard comes after the swap ran", async () => {
  const { log, requests, query, calls } = shardPage({ transitions: true });
  query.set("go");
  await flush();
  requests[0].respond(...html("<new>"));
  await flush();
  assert.equal(calls.length, 1);
  assert.deepEqual(log, [], "the update waits for the transition");
  calls[0].release();
  await flush();
  assert.deepEqual(log, [shardEvent("1", " new")], "the elements after the swap, in the document");
});

test("a failed shard request dispatches templstack:error with status and reason", async (t) => {
  withTimers(t);
  captureErrors(t);
  for (const [answer, status, reason] of [
    [(r) => r.respond(500, "text/plain", "boom"), 500, "status 500"],
    [(r) => r.respond(400, "text/plain", "refused"), 400, "status 400"],
    [(r) => r.respond(200, "application/json", "{}"), 200, "malformed response"],
    [(r) => r.respond(412, "text/plain", "old", "", { "X-Templstack-Page": "b2" }), 412, "stale page"],
    [(r, requests) => noAnswer(() => requests), 0, "network"],
  ]) {
    const { log, requests, query } = shardPage();
    query.set("go");
    await flush();
    await answer(requests[0], requests);
    await flush();
    assert.deepEqual(log, [failed("shard", "search", status, reason, "old")], reason);
  }
});

test("a shard request refused before it is sent reports too large with status 0", async (t) => {
  captureErrors(t);
  const { log, requests, query } = shardPage();
  query.set("x".repeat(1 << 20));
  await flush();
  assert.equal(requests.length, 0);
  assert.deepEqual(log, [failed("shard", "search", 0, "too large", "old")]);
});

test("a superseded failure dispatches nothing", async (t) => {
  captureErrors(t);
  const { log, requests, query } = shardPage({ ignoreAbort: true });
  query.set("g");
  await flush();
  query.set("go");
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(log, []);
});

// callPage binds a button that calls procedure posts.remove through entry.
const callPage = (t, { entry = "posts.remove", fetch } = {}) => {
  const errors = captureErrors(t);
  const fake = fakeFetch(null, { ignoreAbort: true });
  const button = h("button", { ...on("click", "c.0", [entry, [0, "b", false]]) });
  const doc = makeDocument(button, reactive("c.4", [entry], ""));
  const log = heard(doc);
  const owner = start(doc, table, { fetch: fetch ?? fake.fetch });
  return { doc, errors, log, owner, requests: fake.requests, click: () => button.dispatch("click") };
};

test("a failed call dispatches templstack:error with status and reason", async (t) => {
  for (const [answer, status, reason] of [
    [(r) => r.respond(500, "text/plain", "boom"), 500, "status 500"],
    [(r) => r.respond(200, "application/json", "nope"), 200, "malformed response"],
    [(r) => r.respond(412, "text/plain", "old", "", { "X-Templstack-Page": "b2" }), 412, "stale page"],
    [(r) => r.fail(new TypeError("offline")), 0, "network"],
  ]) {
    const { log, requests, click } = callPage(t);
    click();
    await flush();
    answer(requests[0]);
    await flush();
    assert.deepEqual(log, [failed("procedure", "posts.remove", status, reason, "")], reason);
  }
});

test("a dropped call dispatches nothing", async (t) => {
  const replaced = callPage(t, { entry: ["posts.remove", "latest"] });
  replaced.click();
  await flush();
  replaced.click();
  await flush();
  replaced.requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(replaced.log, [], "replaced by a newer call");
  replaced.requests[1].respond(500, "text/plain", "boom");
  await flush();
  assert.equal(replaced.log.length, 1, "the newer call's failure");

  const released = callPage(t);
  released.click();
  await flush();
  released.owner.dispose();
  released.requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(released.log, [], "its owner was disposed");
});

test("a redirected call dispatches nothing", async (t) => {
  $.navigateWith({ go: async () => true, back() {} });
  t.after(() => $.navigateWith(null));
  const { log, requests, click } = callPage(t);
  click();
  await flush();
  requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/next" });
  await flush();
  assert.deepEqual(log, []);
});

// A view without addEventListener never reports the reload's end: the
// request never settles, as when the page reloads for another build.
test("a call whose page reloads for another build dispatches nothing", async (t) => {
  const items = new Map();
  const view = { sessionStorage: { getItem: (k) => items.get(k) ?? null, setItem: (k, v) => items.set(k, v) } };
  const fake = fakeFetch(() => [412, "text/plain", "old", "", { "X-Templstack-Page": "b2" }]);
  const { log, click } = callPage(t, { fetch: staleFetch(fake.fetch, "b1", view, async () => true) });
  click();
  await flush();
  assert.equal(fake.requests.length, 1);
  assert.equal(items.size, 1, "the reload was recorded");
  assert.deepEqual(log, []);
});

// streamPage binds a button that reads stream feed through the function of
// expression ref, through entry.
const streamPage = (t, ref, entry = "feed") => {
  const errors = captureErrors(t);
  const { fetch, requests } = streamFetch();
  const payload = ref === "c.1" ? [[0, "t", "a"], [1, "t", ""], entry] : [[0, "t", "a"], entry];
  const button = h("button", { ...on("click", ref, payload) });
  const doc = makeDocument(button);
  const log = heard(doc);
  start(doc, table, { fetch });
  return { errors, log, requests, click: () => button.dispatch("click") };
};

test("a failed stream dispatches templstack:error with kind stream", async (t) => {
  for (const [answer, status, reason] of [
    [(r) => r.respond(500, "text/plain"), 500, "status 500"],
    [(r) => (r.respond(200), r.send("garbage\n")), 200, "malformed stream"],
    [(r) => (r.respond(200), r.send('["fail"]\n')), 200, "stream failed"],
    // The answer came; its body could not be read.
    [(r) => (r.respond(200), r.failRead()), 200, "network"],
  ]) {
    const { log, requests, click } = streamPage(t, "c.1");
    click();
    await flush();
    answer(requests[0]);
    await flush();
    assert.deepEqual(log, [failed("stream", "feed", status, reason, "")], reason);
  }
});

test("an error of the stream's own function dispatches nothing", async (t) => {
  const { log, requests, click } = streamPage(t, "c.2");
  click();
  await flush();
  requests[0].respond(200);
  requests[0].send('["value","t","r"]\n');
  await flush();
  assert.deepEqual(log, []);
});

// The events come after the runtime's bookkeeping: inside a listener the
// request has ended, and a retry from it is sent.
test("inside a shard's templstack:error the shard is not pending and a retry is sent", async (t) => {
  captureErrors(t);
  const { doc, requests, query } = shardPage();
  const seen = [];
  doc.addEventListener("templstack:error", () => {
    seen.push(probe.shard.pending());
    probe.shard.refresh();
  });
  query.set("go");
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(seen, [false]);
  assert.equal(requests.length, 2, "the retry");
});

test("inside a call's templstack:error the call has ended, also for the drop policy", async (t) => {
  const { log, requests, click, doc } = callPage(t, { entry: ["posts.remove", "drop"] });
  const seen = [];
  doc.addEventListener("templstack:error", () => {
    seen.push(probe.call.pending());
    if (seen.length === 1) probe.call.call(7n).catch(() => {});
  });
  click();
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(seen, [false]);
  assert.equal(requests.length, 2, "the retry was sent, not dropped");
  assert.equal(log.length, 1);
});

test("a listener that throws leaves the bookkeeping done", async (t) => {
  const { errors, requests, click, doc } = callPage(t, { entry: ["posts.remove", "drop"] });
  doc.addEventListener("templstack:error", () => {
    throw new Error("the listener's own");
  });
  click();
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.equal(probe.call.pending(), false);
  assert.ok(errors.some(([, error]) => error?.message === "the listener's own"), "reported");
  click();
  await flush();
  assert.equal(requests.length, 2, "the next call is sent");
});

// A transition's update that queues a follow-up request (a value the
// visitor changed meanwhile) replaced the markup although the follow-up
// supersedes its request.
test("a shard update in a view transition that queues a follow-up dispatches templstack:shard", async () => {
  const { fetch, requests } = fakeFetch();
  const value = (n) => [comment(`ts$ c.6 [["1:0","i","${n}"]]`), String(n), comment("/ts$")];
  const doc = makeDocument(h("section", { "data-templstack-transition": "" }, shard("results", "1", [], [[0, "i", "0"]], ...value(0))));
  doc.fragments.set("<v5>", () => value(5));
  const calls = withTransitions(doc, { hold: true });
  const log = heard(doc);
  const owner = start(doc, { c: [...table.c, ...Array(6 - table.c.length).fill([() => "", ""]), [(n) => n.get(), "s"]] }, { fetch });
  owner.signals.get("0").set(1n);
  await flush();
  owner.signals.get('"1:0"').set(9n); // the visitor's value, kept over the answer's 5
  requests[0].respond(...html("<v5>"));
  await flush();
  calls[0].release();
  await flush();
  assert.equal(requests.length, 2, "the follow-up for the kept value");
  assert.deepEqual(
    log.map(([type, detail]) => [type, detail]),
    [["templstack:shard", { name: "results", instance: "1", elements: [] }]],
  );
});

// The handler stops, but the failure is the page's, which stays
// (procedure.released.test.mjs has the flash and the events).
test("a call whose part of the page was released still announces its failure", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const button = () => h("button", { ...on("click", "c.0", ["posts.remove", [1, "b", false]]) });
  const inside = button();
  const doc = makeDocument(shard("part", "1", [], [[0, "t", ""]], inside));
  doc.fragments.set("<again>", () => [button()]);
  const log = heard(doc);
  const owner = start(doc, table, { fetch });
  inside.dispatch("click");
  await flush();
  owner.signals.get("0").set("x");
  await flush();
  requests[1].respond(...html("<again>"));
  await flush();
  requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.deepEqual(log.map(([type]) => type), ["templstack:shard", "templstack:error"]);
});

test("a stream replaced by a newer one dispatches nothing", async (t) => {
  const { log, requests, click } = streamPage(t, "c.1", ["feed", "latest"]);
  click();
  await flush();
  click();
  await flush();
  requests[1].respond(200);
  requests[1].send('["end"]\n');
  requests[1].close();
  await flush();
  assert.equal(requests[0].aborted, true);
  assert.deepEqual(log, []);
});

test("a stream function that throws undefined dispatches nothing and fails no further", async (t) => {
  const { log, requests, click, errors } = streamPage(t, "c.5");
  click();
  await flush();
  requests[0].respond(200);
  requests[0].send('["value","t","r"]\n');
  await flush();
  assert.deepEqual(log, []);
  assert.ok(!errors.some((args) => args.some((a) => a instanceof TypeError)), "no TypeError");
});

// The owner released between a transition's swap and the code after it:
// the elements may have left the page, so no event.
test("a shard whose owner is released right after its transition's swap dispatches nothing", async () => {
  const { log, requests, query, calls, owner } = shardPage({ transitions: true });
  query.set("go");
  await flush();
  requests[0].respond(...html("<new>"));
  await flush();
  calls[0].release();
  owner.dispose();
  await flush();
  assert.deepEqual(log, []);
});

// A shard inside the content: the outer event holds the inner shard's
// elements among its own; the inner shard was bound anew, not rendered, and
// dispatches nothing.
test("templstack:shard of a shard with a nested shard holds the nested content", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(...shard("outer", "1", [], [[0, "t", ""]], "old"));
  doc.fragments.set("<nested>", () => [h("div", {}, "a"), comment("ts# inner 2 []"), h("p", {}, "in"), comment("/ts#")]);
  const log = heard(doc);
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(...html("<nested>"));
  await flush();
  assert.deepEqual(
    log.map(([type, detail]) => [type, detail]),
    [["templstack:shard", { name: "outer", instance: "1", elements: ["div:a", "p:in"] }]],
  );
});

// Keyed rows that swapped places: the elements are the kept ones, in their
// new order.
test("templstack:shard holds kept elements where the update moved them", async () => {
  const { fetch, requests } = fakeFetch();
  const row = (key) => h("li", { "data-templstack-key": key }, key);
  const [a, b] = [row("a"), row("b")];
  const doc = makeDocument(...shard("rows", "1", [], [[0, "t", ""]], a, b));
  doc.fragments.set("<swapped>", () => [row("b"), row("a")]);
  const seen = [];
  doc.addEventListener("templstack:shard", (e) => seen.push(e.detail.elements));
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(...html("<swapped>"));
  await flush();
  assert.equal(seen.length, 1);
  assert.equal(seen[0].length, 2);
  assert.ok(seen[0][0] === b && seen[0][1] === a, "the same elements, in the new order");
});
