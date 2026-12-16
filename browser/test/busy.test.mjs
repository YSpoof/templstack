// The page's busy mark (add-runtime-events): data-templstack-busy on the
// html element once requests of the runtime have been under way without a
// break for busyDelay ms, until none is. The clock is fake, so the 200 ms
// are exact.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { busyAttribute, busyDelay, countRequest, navigationMarked } from "../busy.js";
import { setMark } from "../current.js";
import { swapPage } from "../navigatePage.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { openFrame } from "./liveFake.mjs";
import { EmptyFormData, SubmitEvent } from "./formFake.mjs";

// withTimers fakes setTimeout, and a random source of 0: a poll comes
// exactly after its period.
const withTimers = (t) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.mock.method(Math, "random", () => 0);
  t.after(() => mock.timers.reset());
};

const flush = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

const tick = async (ms) => {
  mock.timers.tick(ms);
  await flush();
};

const shard = (name, instance, words, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

const table = {
  c: [
    [(p) => async () => { await p.call(); }, "p"], // c.0: a call
    [(q, s) => async () => { await s.each(q.get(), () => {}); }, "sp"], // c.1: a stream
    [(f) => () => { f.cancel(); }, "F"], // c.2: cancels the upload of form "upload"
  ],
};

// page binds an html element with a button that calls procedure p, a
// button that reads stream feed, and content; marked() tells whether the
// html element carries the busy mark.
const page = (t, { content = [], fetch, options = {} } = {}) => {
  const errors = captureErrors(t);
  const fake = fakeFetch(options.answer ?? null, { ignoreAbort: options.ignoreAbort });
  const call = h("button", { ...on("click", "c.0", [options.entry ?? "p"]) });
  const read = h("button", { ...on("click", "c.1", [[9, "t", ""], "feed"]) });
  const html = h("html", {}, h("body", {}, call, read, ...content));
  const doc = makeDocument(html);
  const owner = start(doc, table, { fetch: fetch ?? fake.fetch });
  return { errors, doc, owner, requests: fake.requests, marked: () => html.hasAttribute(busyAttribute), call: () => call.dispatch("click"), read: () => read.dispatch("click") };
};

const ok = (r) => r.respond(200, "application/json", '["b",true]');

test("a call that ends within the delay never shows the mark", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call();
  await tick(busyDelay - 1);
  assert.equal(p.marked(), false);
  ok(p.requests[0]);
  await flush();
  await tick(busyDelay);
  assert.equal(p.marked(), false);
});

test("a call under way for the delay shows the mark until it ends", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call();
  await tick(busyDelay - 1);
  assert.equal(p.marked(), false);
  await tick(1);
  assert.equal(p.marked(), true);
  ok(p.requests[0]);
  await flush();
  assert.equal(p.marked(), false);
});

test("overlapping calls keep the mark on until the last one ends", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call();
  await tick(100);
  p.call();
  await tick(100);
  assert.equal(p.marked(), true, "200 ms after the first");
  ok(p.requests[0]);
  await flush();
  assert.equal(p.marked(), true, "the second is under way");
  await tick(busyDelay);
  assert.equal(p.marked(), true, "no flicker");
  ok(p.requests[1]);
  await flush();
  assert.equal(p.marked(), false);
});

test("a failed call removes the mark", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call();
  await tick(busyDelay);
  p.requests[0].respond(500, "text/plain", "boom");
  await flush();
  assert.equal(p.marked(), false);
});

// A navigation in place releases the page left: its aborted requests end
// their count, so the next page starts from none.
test("released page: its aborted call ends its count", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call();
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  p.owner.dispose();
  await flush();
  assert.equal(p.requests[0].aborted, true);
  assert.equal(p.marked(), false);
  const { fetch, requests } = fakeFetch();
  const next = h("button", { ...on("click", "c.0", ["p"]) });
  p.doc.body.appendChild(next);
  start(next, table, { fetch });
  next.dispatch("click");
  await tick(busyDelay - 1);
  assert.equal(p.marked(), false, "nothing left over from the page left");
  ok(requests[0]);
  await flush();
});

test("a stream counts from its start until it ends", async (t) => {
  withTimers(t);
  const { fetch, requests } = streamFetch();
  const p = page(t, { fetch });
  p.read();
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  requests[0].respond(200);
  requests[0].send('["value","t","a"]\n');
  await tick(busyDelay);
  assert.equal(p.marked(), true, "values arrive, the stream is under way");
  requests[0].send('["end"]\n');
  requests[0].close();
  await flush();
  assert.equal(p.marked(), false);
});

test("a shard request counts; a deferred or lazy load and a poll do not", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch();
  // Without IntersectionObserver (node) a lazy shard loads at once.
  const content = [...shard("search", "1", [], [[0, "t", ""]], "old"), ...shard("late", "2", ["defer"], [], "wait"), ...shard("far", "4", ["lazy"], [], "later"), ...shard("stats", "3", ["every=5000"], [], "0")];
  const p = page(t, { content, fetch });
  p.doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  await flush();
  assert.equal(requests.length, 2, "the deferred and the lazy load");
  await tick(busyDelay);
  assert.equal(p.marked(), false, "a deferred or lazy load is not counted");
  requests[0].respond(200, "text/html", "<p>new</p>");
  requests[1].respond(200, "text/html", "<p>new</p>");
  await tick(5000);
  assert.equal(requests.length, 3, "the poll");
  await tick(busyDelay);
  assert.equal(p.marked(), false, "a poll is not counted");
  requests[2].respond(200, "text/html", "<p>new</p>");
  await flush();
  p.owner.signals.get("0").set("go");
  await flush();
  assert.equal(requests.length, 4, "the render again");
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  requests[3].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(p.marked(), false);
});

// formPage is page with a form; submit() submits it, requests[i].respond
// (status, headers) answers a submission.
const formPage = (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = EmptyFormData;
  t.after(() => (globalThis.FormData = original));
  // A form's body is no JSON: a fetch of its own.
  const requests = [];
  const fetch = () => {
    const answer = Promise.withResolvers();
    const respond = (status, headers = {}) => answer.resolve({ status, ok: status >= 200 && status < 300, headers: { get: (name) => headers[name] ?? null } });
    requests.push({ respond });
    return answer.promise;
  };
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const p = page(t, { content: [form], fetch });
  withWindow(p.doc, "http://localhost/signup");
  return { ...p, requests, submit: () => form.dispatchEvent(new SubmitEvent()) };
};

test("a form submission counts, also one whose page is released before its answer", async (t) => {
  withTimers(t);
  const { requests, ...p } = formPage(t);
  p.submit();
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  requests[0].respond(500);
  await flush();
  assert.equal(p.marked(), false);
  p.submit();
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  p.owner.dispose(); // the release ends its count (and aborts it)
  await flush();
  assert.equal(p.marked(), false);
  requests[1].respond(500);
  await flush();
  assert.equal(p.marked(), false);
});

// The mark counts the time the page has been busy without a break: a chain
// of overlapping short calls shows it, two short calls with a gap do not.
test("a chain of overlapping short calls shows the mark; calls with a gap do not", async (t) => {
  withTimers(t);
  const p = page(t);
  p.call(); // 0 to 150 ms
  await tick(100);
  p.call(); // 100 to 250 ms
  await tick(50);
  ok(p.requests[0]);
  await flush();
  await tick(50);
  assert.equal(p.marked(), true, "busy without a break for 200 ms");
  await tick(50);
  ok(p.requests[1]);
  await flush();
  assert.equal(p.marked(), false);
  p.call(); // a gap: counted anew
  await tick(150);
  ok(p.requests[2]);
  await flush();
  await tick(10);
  p.call();
  await tick(150);
  ok(p.requests[3]);
  await flush();
  await tick(busyDelay);
  assert.equal(p.marked(), false, "no call lasted 200 ms and none overlapped");
});

test("drop and queue policies: the mark ends with the last call", async (t) => {
  withTimers(t);
  const dropped = page(t, { options: { entry: ["p", "drop"] } });
  dropped.call();
  await flush();
  dropped.call(); // dropped: not counted
  await tick(busyDelay);
  assert.equal(dropped.requests.length, 1);
  assert.equal(dropped.marked(), true);
  ok(dropped.requests[0]);
  await flush();
  assert.equal(dropped.marked(), false, "the dropped call left no count");

  const queued = page(t, { options: { entry: ["p", "queue"] } });
  queued.call();
  await flush();
  queued.call(); // waits its turn, counted
  await tick(busyDelay);
  assert.equal(queued.marked(), true);
  ok(queued.requests[0]);
  await flush();
  assert.equal(queued.requests.length, 2, "the queued call is sent");
  assert.equal(queued.marked(), true);
  ok(queued.requests[1]);
  await flush();
  assert.equal(queued.marked(), false);
});

test("a superseded shard request ends its count", async (t) => {
  withTimers(t);
  const { fetch, requests } = fakeFetch();
  const p = page(t, { content: shard("search", "1", [], [[0, "t", ""]], "old"), fetch });
  p.doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  p.owner.signals.get("0").set("g");
  await flush();
  await tick(100);
  p.owner.signals.get("0").set("go");
  await flush();
  await tick(100);
  assert.equal(requests[0].aborted, true);
  assert.equal(p.marked(), true, "busy without a break");
  requests[1].respond(200, "text/html", "<p>new</p>");
  await flush();
  assert.equal(p.marked(), false, "the superseded request left no count");
});

// redirecting installs a navigation whose go marks the html element as the
// navigation's timer does, tells busy.js, and waits for the test; seen
// records the busy mark just before and after.
const redirecting = (t, p) => {
  const seen = [];
  const shown = Promise.withResolvers();
  $.navigateWith({
    go: () => {
      seen.push(p.marked());
      setMark(p.doc.documentElement, "data-templstack-pending", "");
      navigationMarked(p.doc);
      seen.push(p.marked());
      return shown.promise;
    },
    back() {},
  });
  t.after(() => $.navigateWith(null));
  return { seen, shown };
};

test("a call answered with a redirect hands the mark over to the navigation's", async (t) => {
  withTimers(t);
  const p = page(t);
  const { seen, shown } = redirecting(t, p);
  p.call();
  await tick(busyDelay);
  p.requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/next" });
  await flush();
  assert.deepEqual(seen, [true, false], "the busy mark goes as the navigation's appears");
  shown.resolve(true);
  await flush();
  assert.equal(p.marked(), false);
});

test("a submission answered with a redirect hands the mark over to the navigation's", async (t) => {
  withTimers(t);
  const p = formPage(t);
  const { seen, shown } = redirecting(t, p);
  p.submit();
  await tick(busyDelay);
  p.requests[0].respond(204, { "X-Templstack-Redirect": "/done" });
  await flush();
  assert.deepEqual(seen, [true, false]);
  shown.resolve(true);
  await flush();
  assert.equal(p.marked(), false);
});

// A stay (add-form-stay-flash-reset) ends the count when the submission
// ends and hands nothing over: no navigation follows it.
test("a submission answered with a stay ends the mark at once", async (t) => {
  withTimers(t);
  const p = formPage(t);
  p.submit();
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  p.requests[0].respond(204, { "X-Templstack-Stay": "1" });
  await flush();
  assert.equal(p.marked(), false, "ended, not waiting for a navigation's mark");
  navigationMarked(p.doc);
  assert.equal(p.marked(), false);
});

// An upload (form-uploads) counts from its start to its end, its progress
// changing nothing; a cancel ends it.
test("an upload counts until its answer; a cancel ends the count", async (t) => {
  withTimers(t);
  const original = globalThis.FormData;
  globalThis.FormData = EmptyFormData;
  t.after(() => (globalThis.FormData = original));
  const requests = [];
  const fetch = (url, init) => {
    const answer = Promise.withResolvers();
    init.signal.addEventListener("abort", () => answer.reject(init.signal.reason), { once: true });
    requests.push({ init, respond: (status, headers = {}) => answer.resolve(new Response(null, { status, headers })) });
    return answer.promise;
  };
  const form = h("form", { method: "post", "data-ts-form": '["upload",1000]' });
  const cancel = h("button", { ...on("click", "c.2", [["upload", {}]]) });
  const p = page(t, { content: [form, cancel], fetch });
  withWindow(p.doc, "http://localhost/upload");
  form.dispatchEvent(new SubmitEvent());
  await tick(busyDelay);
  assert.equal(p.marked(), true, "from its start");
  requests[0].init.onProgress(1000, 1000);
  await tick(busyDelay);
  assert.equal(p.marked(), true, "while the answer is awaited, the body sent");
  requests[0].respond(204, { "X-Templstack-Stay": "1" });
  await flush();
  assert.equal(p.marked(), false, "until its end");
  form.dispatchEvent(new SubmitEvent());
  await tick(busyDelay);
  assert.equal(p.marked(), true);
  cancel.dispatch("click");
  await flush();
  assert.equal(requests[1].init.signal.aborted, true);
  assert.equal(p.marked(), false, "a cancel ends it");
});

// A navigation in place swaps the html element's attributes: the busy mark
// stays as it is, and a page that carries one does not bring it.
test("a navigation's swap keeps the busy mark and does not copy one", (t) => {
  withTimers(t);
  const page = (attributes = {}) => makeDocument(h("html", attributes, h("head"), h("body", {}, "x")));
  const shown = page({ lang: "en" });
  const end = countRequest(shown);
  mock.timers.tick(busyDelay);
  swapPage(shown, page({ lang: "pt" }));
  assert.deepEqual([shown.documentElement.getAttribute("lang"), shown.documentElement.hasAttribute(busyAttribute)], ["pt", true]);
  end();
  assert.equal(shown.documentElement.hasAttribute(busyAttribute), false);
  const idle = page();
  swapPage(idle, page({ [busyAttribute]: "" }));
  assert.equal(idle.documentElement.hasAttribute(busyAttribute), false, "not copied");
});

// Scenario "Push": a frame of the live connection makes a shard ask, and
// neither that request nor the held connection counts.
test("a live connection and a request a frame causes do not count", async (t) => {
  withTimers(t);
  const shards = fakeFetch();
  const live = streamFetch();
  const fetch = (url, init) => (String(url).endsWith("/_templstack/live") ? live.fetch(url, init) : shards.fetch(url, init));
  const p = page(t, { content: shard("tool.cards", "1", ["live=7"], [], "old"), fetch });
  await flush();
  assert.equal(live.requests.length, 1);
  live.requests[0].respond(200);
  live.requests[0].send(`${JSON.stringify(openFrame(["tool.cards"]))}\n`);
  await tick(busyDelay);
  assert.equal(p.marked(), false, "the connection is not counted");
  live.requests[0].send('["refresh","tool.cards",8]\n');
  await flush();
  assert.equal(shards.requests.length, 1);
  await tick(busyDelay * 2);
  assert.equal(p.marked(), false, "the frame's request is not counted");
});
