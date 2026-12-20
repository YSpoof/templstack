// The redirect answers of procedures and shards, 204 with
// X-Templstack-Redirect, against a navigation that records where it was
// asked to go (navigateWith). The drivers' own handling of a destination is
// in navigate.redirect.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { settle } from "./taskEnd.mjs";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";

const attribute = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });
const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const redirect = (to) => [204, "", "", "", { "X-Templstack-Redirect": to }];

// recording installs a navigation whose go calls are recorded and end when
// the test resolves them.
const recording = (t) => {
  const gone = [];
  $.navigateWith({
    go: (to, options) => {
      const done = Promise.withResolvers();
      gone.push({ to, options, done });
      return done.promise;
    },
    back: () => gone.push({ back: true }),
  });
  t.after(() => $.navigateWith(null));
  return gone;
};

// The translated form of `signIn.Call(); done.Set(true)`, the pending and
// failed state of the procedure as text.
const table = {
  ab: [
    [(p, done) => async () => { await p.call(); done.set(true); }, "ps"], // ab.0
    [(p) => (p.pending() ? "busy" : "idle"), "p"], // ab.1
    [(p) => p.failed(), "p"], // ab.2
    [(done) => String(done.get()), "s"], // ab.3
  ],
};

const page = (fetch) => {
  const button = h("button", attribute("e", "click", "ab.0", ["signIn", [0, "b", false]]));
  const doc = makeDocument(button, reactive("ab.1", ["signIn"], "idle"), "|", reactive("ab.2", ["signIn"], ""), "|", reactive("ab.3", [[0, "b", false]], "false"));
  start(doc, table, { fetch });
  return { button, doc };
};

// Scenarios "Handler stops", "Pending until the page changes", "Failure
// state untouched" and "No build header needed".
test("a procedure redirect stops the handler, keeps pending until the destination shows and is not a failure", async (t) => {
  const errors = captureErrors(t);
  const gone = recording(t);
  const { fetch, requests } = fakeFetch();
  const { button, doc } = page(fetch);
  // A failure first, which the redirect leaves as it is.
  button.dispatch("click");
  await settle();
  requests[0].respond(500, "text/plain", "500");
  await settle();
  assert.equal(doc.textContent, "idle|status 500|false");
  errors.length = 0;
  button.dispatch("click");
  await settle();
  requests[1].respond(...redirect("/account"));
  await settle();
  assert.equal(gone.length, 1);
  assert.equal(gone[0].to, "/account");
  assert.deepEqual(gone[0].options, { replace: false, external: true, redirect: true }, "a push; the server admitted an absolute URL; a redirect, never asked");
  assert.equal(doc.textContent, "busy|status 500|false", "pending while the destination is on its way");
  gone[0].done.resolve();
  await settle();
  assert.equal(doc.textContent, "idle|status 500|false", "done never set, failed untouched");
  assert.deepEqual(errors, [], "nothing reported");
});

test("a procedure answer of 204 without the header is a malformed response", async (t) => {
  const errors = captureErrors(t);
  const gone = recording(t);
  const { fetch } = fakeFetch(() => [204, "", ""]);
  const { button, doc } = page(fetch);
  button.dispatch("click");
  await settle();
  assert.equal(gone.length, 0);
  assert.equal(doc.textContent, "idle|malformed response|false");
  assert.equal(errors.length, 1);
});

test("a redirect without a navigation is reported and ends the call", async (t) => {
  const errors = captureErrors(t);
  $.navigateWith(null);
  const { fetch } = fakeFetch(() => redirect("/account"));
  const { button, doc } = page(fetch);
  button.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "idle||false");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /navigation is not available/);
});

const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const shardTable = { cd: [[(q) => q.get(), "s"]] };

const inbox = (fetch) => {
  const doc = makeDocument(shard("inbox", "1", [[0, "t", "a"]], h("p", { class: "old" }, "old content")));
  const owner = start(doc, shardTable, { fetch });
  return { doc, query: owner.signals.get("0") };
};

// Scenarios "Redirect on a render again", "Content stays" and "Replaced
// entry".
test("a shard redirect replaces the entry and the content stays", async (t) => {
  const errors = captureErrors(t);
  const gone = recording(t);
  const { fetch } = fakeFetch(() => redirect("/login"));
  const { doc, query } = inbox(fetch);
  query.set("b");
  await settle();
  assert.deepEqual(gone.map((g) => [g.to, g.options]), [["/login", { replace: true, external: true, redirect: true }]]);
  assert.equal(doc.textContent, "old content");
  assert.deepEqual(errors, []);
});

// Scenario "Superseded request".
test("a redirect answer to a superseded shard request is ignored", async (t) => {
  const gone = recording(t);
  const { fetch, requests } = fakeFetch();
  const { query } = inbox(fetch);
  query.set("b");
  await settle();
  query.set("c");
  await settle();
  requests[0].respond(...redirect("/login"));
  await settle();
  assert.equal(gone.length, 0);
  requests[1].respond(...redirect("/later"));
  await settle();
  assert.deepEqual(gone.map((g) => g.to), ["/later"]);
});

test("the translated navigation calls reach the installed navigation", (t) => {
  const gone = recording(t);
  $.go("/a", false);
  $.go("https://pay.example/", true, true);
  $.back();
  assert.deepEqual(
    gone.map((g) => (g.back ? "back" : [g.to, g.options])),
    [["/a", { replace: false, external: false }], ["https://pay.example/", { replace: true, external: true }], "back"],
  );
});

// Scenarios "Refused destination in the browser" and "Forged destination",
// through the History driver's navigation.
test("a refused destination of a procedure or shard is reported once and nothing navigates", async (t) => {
  const errors = captureErrors(t);
  const { window } = await setupHistory(t, "/a");
  const { fetch } = fakeFetch(() => redirect("javascript:alert(1)"));
  const { button, doc } = page(fetch);
  button.dispatch("click");
  await settle();
  await settle();
  assert.equal(doc.textContent, "idle||false", "pending false, failed untouched, done not set");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /refused/);
  const shardFetch = fakeFetch(() => redirect("//evil.example"));
  const { doc: shardDoc, query } = inbox(shardFetch.fetch);
  query.set("b");
  await settle();
  await settle();
  assert.equal(errors.length, 2);
  assert.equal(shardDoc.textContent, "old content");
  assert.deepEqual(window.loads, []);
});

// Scenario "Forged destination": a shard that keeps answering with the same
// refused destination on every render again reports it once.
test("a refused shard destination is reported once per shard instance", async (t) => {
  const errors = captureErrors(t);
  await setupHistory(t, "/a");
  let to = "//evil.example";
  const { fetch, requests } = fakeFetch(() => redirect(to));
  const { query } = inbox(fetch);
  for (const value of ["b", "c", "d"]) {
    query.set(value);
    await settle();
    await settle();
  }
  assert.equal(requests.length, 3);
  assert.equal(errors.length, 1, "the same destination again is not reported");
  to = "javascript:alert(1)";
  query.set("e");
  await settle();
  await settle();
  assert.equal(errors.length, 2, "another refused destination is");
});

// A procedure and a shard may redirect to an absolute URL whose origin the
// server admitted: it loads as a document, pushed or replacing.
test("a procedure or shard redirect to an admitted absolute URL loads it as a document", async (t) => {
  const errors = captureErrors(t);
  const { window } = await setupHistory(t, "/a");
  const { fetch } = fakeFetch(() => redirect("https://pay.example/checkout?id=1"));
  const { button } = page(fetch);
  button.dispatch("click");
  await settle();
  await settle();
  const { query } = inbox(fetch);
  query.set("b");
  await settle();
  await settle();
  assert.deepEqual(window.loads, [
    ["assign", "https://pay.example/checkout?id=1"],
    ["replace", "https://pay.example/checkout?id=1"],
  ]);
  assert.deepEqual(errors, []);
});

// Two calls that redirect at the same time: the later navigation takes
// over, both calls end, and nothing is reported.
test("two procedure calls that redirect at the same time end on the later destination", async (t) => {
  const errors = captureErrors(t);
  const { path, history } = await setupHistory(t, "/a");
  const { fetch, requests } = fakeFetch();
  const { button, doc } = page(fetch);
  button.dispatch("click");
  button.dispatch("click");
  await settle();
  assert.equal(requests.length, 2);
  requests[0].respond(...redirect("/b"));
  requests[1].respond(...redirect("/c"));
  await sleep(10);
  assert.equal(path(), "/c");
  assert.deepEqual(history.entries.map((e) => new URL(e.url).pathname), ["/a", "/c"]);
  assert.equal(doc.textContent, "idle||false", "both calls ended, done never set");
  assert.deepEqual(errors.filter((e) => !String(e[0]).includes("did not find its own script element")), []);
});
