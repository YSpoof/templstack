// The request state of a shard (add-pending-state): x.Pending() and
// x.Failed() in expressions, per page and per shard name, shared by its
// instances.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { parseCaptureType } from "../wire.js";
import { bound, comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { withTimers } from "./liveFake.mjs";
import { noAnswer } from "./rereadFake.mjs";

const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const text = (ref, payload) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), comment("/ts$")];

const flush = async () => {
  for (let i = 0; i < 6; i++) await settle();
};

const quiet = (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  return errors;
};

// grabbed holds the shard objects the handlers of c.2 saw when bound.
let grabbed = [];
const table = {
  c: [
    [(r) => !r.pending(), ["h"]], // hidden?={ !results.Pending() }
    [(r) => r.failed(), ["h"]], // { results.Failed() }
    [
      (r) => {
        grabbed.push(r);
        return () => {};
      },
      ["h"],
    ],
  ],
};

const html = (body) => [200, "text/html", body];
const isShard = (name) => (r) => String(r.url).endsWith(`/_templstack/shard/${name}`);

// searchPage places the shard "search" with the signal 0 as its argument
// (twice with the signal 1 for the second instance when twice is set), a
// spinner hidden while it is not pending, and a text of its failure.
// ignoreAbort lets a superseded request still be answered.
const searchPage = (t, { answer = () => null, twice = false, ignoreAbort = false } = {}) => {
  quiet(t);
  grabbed = [];
  const { fetch, requests } = fakeFetch(answer, { ignoreAbort });
  const doc = makeDocument(
    h("p", { id: "spinner", hidden: "", ...bound("hidden", "c.0", ["search"]) }),
    h("p", { id: "failed" }, text("c.1", ["search"])),
    h("button", { ...on("click", "c.2", ["search"]) }),
    shard("search", "1", [[0, "t", ""]], h("li", {}, "none")),
    twice ? shard("search", "2", [[1, "t", ""]], h("li", {}, "none")) : [],
  );
  for (const body of ["<li>a</li>", "<li>b</li>"]) doc.fragments.set(body, () => h("li", {}, body));
  const owner = start(doc, table, { fetch });
  const [state] = grabbed;
  const spinnerHidden = () => doc.getElementById("spinner").hasAttribute("hidden");
  const failedText = () => doc.getElementById("failed").textContent;
  return { doc, owner, requests, state, spinnerHidden, failedText, signal: (id) => owner.signals.get(String(id)) };
};

test("a shard capture has the descriptor h", () => {
  assert.deepEqual(parseCaptureType("h"), { kind: "shard" });
  assert.throws(() => parseCaptureType("[h]"));
});

// Scenarios "Server render" and "Spinner while searching".
test("a shard is pending from the change until the new content is shown", async (t) => {
  const s = searchPage(t);
  assert.equal(s.state.pending(), false);
  assert.equal(s.spinnerHidden(), true);
  s.signal(0).set("a");
  await flush();
  assert.equal(s.state.pending(), true);
  assert.equal(s.spinnerHidden(), false);
  s.requests[0].respond(...html("<li>a</li>"));
  await flush();
  assert.equal(s.state.pending(), false);
  assert.equal(s.spinnerHidden(), true);
  assert.equal(s.failedText(), "");
});

// Scenario "Superseded request".
test("a superseded request keeps the shard pending until the latest answer", async (t) => {
  const s = searchPage(t);
  s.signal(0).set("a");
  await flush();
  s.signal(0).set("b");
  await flush();
  assert.equal(s.requests.length, 2);
  assert.equal(s.requests[0].aborted, true);
  assert.equal(s.state.pending(), true);
  s.requests[1].respond(...html("<li>b</li>"));
  await flush();
  assert.equal(s.state.pending(), false);
  assert.equal(s.state.failed(), "", "a superseded request sets no failure");
});

// A superseded request that the server refused sets nothing either.
test("a superseded request answered with 400 or 413 sets no failure", async (t) => {
  for (const status of [400, 413]) {
    const s = searchPage(t, { ignoreAbort: true });
    s.signal(0).set("a");
    await flush();
    s.signal(0).set("b");
    await flush();
    s.requests[0].respond(status, "text/plain", "");
    await flush();
    assert.equal(s.state.failed(), "", `${status}: a superseded request sets no failure`);
    assert.equal(s.state.pending(), true, "the latest request is under way");
    s.requests[1].respond(...html("<li>b</li>"));
    await flush();
    assert.equal(s.state.pending(), false);
    assert.equal(s.state.failed(), "");
  }
});

// Scenario "Two instances".
test("a shard placed twice is pending while either instance is", async (t) => {
  const s = searchPage(t, { twice: true });
  s.signal(1).set("b");
  await flush();
  assert.equal(s.requests.length, 1);
  assert.equal(s.requests[0].body.instance, "2");
  assert.equal(s.state.pending(), true);
  s.signal(0).set("a");
  await flush();
  s.requests[0].respond(...html("<li>b</li>"));
  await flush();
  assert.equal(s.state.pending(), true, "the first instance is still busy");
  s.requests[1].respond(...html("<li>a</li>"));
  await flush();
  assert.equal(s.state.pending(), false);
});

// Scenarios "Server error" and "Cleared by a success"; starting a request
// does not clear a failure.
test("a failed render sets the failure text until a success clears it", async (t) => {
  for (const [answer, want] of [
    [[500, "text/html", "oops"], "status 500"],
    [[400, "text/plain", ""], "status 400"],
    [[413, "text/plain", ""], "status 413"],
    [[200, "application/json", "{}"], "malformed response"],
  ]) {
    const s = searchPage(t);
    s.signal(0).set("a");
    await flush();
    s.requests[0].respond(...answer);
    await flush();
    assert.equal(s.state.failed(), want);
    assert.equal(s.failedText(), want);
    assert.equal(s.state.pending(), false);
    assert.equal(s.doc.querySelectorAll("li")[0].textContent, "none", "the old content stays");
    s.signal(0).set("b");
    await flush();
    assert.equal(s.state.pending(), true);
    assert.equal(s.state.failed(), want, "starting a request clears nothing");
    s.requests[1].respond(...html("<li>b</li>"));
    await flush();
    assert.equal(s.state.failed(), "");
    assert.equal(s.failedText(), "");
  }
});

// Scenario "Update failed": a valid answer that cannot be put on the page is
// not a malformed response.
test("an answer the browser cannot put on the page fails with update failed", async (t) => {
  const s = searchPage(t);
  const end = s.doc.querySelectorAll("li")[0].nextSibling; // the shard's end comment
  assert.ok(end.data.startsWith("/ts#"));
  s.doc.getElementById("failed").appendChild(end);
  s.signal(0).set("a");
  await flush();
  s.requests[0].respond(...html("<li>a</li>"));
  await flush();
  assert.equal(s.state.failed(), "update failed");
  assert.equal(s.failedText(), "update failed");
  assert.equal(s.state.pending(), false);
});

test("a request that cannot reach the server fails with network", async (t) => {
  withTimers(t);
  const s = searchPage(t);
  s.signal(0).set("a");
  await flush();
  await noAnswer(() => s.requests);
  assert.equal(s.state.failed(), "network");
  assert.equal(s.state.pending(), false);
});

// Scenario "Not sent".
test("a request over the server's limits is not sent and fails with too large", async (t) => {
  const s = searchPage(t);
  s.signal(0).set("x".repeat(1 << 20));
  await flush();
  assert.equal(s.requests.length, 0);
  assert.equal(s.state.failed(), "too large");
  assert.equal(s.state.pending(), false);
});

// Scenario "Navigation resets state": a page bound anew starts with its own
// state.
test("each page has its own shard state", async (t) => {
  const first = searchPage(t, { answer: (r) => (isShard("search")(r) ? [500, "text/html", ""] : null) });
  first.signal(0).set("a");
  await flush();
  assert.equal(first.state.failed(), "status 500");
  const second = searchPage(t);
  assert.equal(second.state.failed(), "");
  assert.equal(second.failedText(), "");
});

// A shard whose owner is released while its request is under way is busy no
// more: here the page is released.
test("a released shard is not pending", async (t) => {
  const s = searchPage(t);
  s.signal(0).set("a");
  await flush();
  assert.equal(s.state.pending(), true);
  s.owner.dispose();
  await flush();
  assert.equal(s.requests[0].aborted, true);
  assert.equal(s.state.pending(), false);
});

test("a shard released before its queued request is sent is not pending", async (t) => {
  const s = searchPage(t);
  s.signal(0).set("a");
  // The request is sent in the update that queues it, once its bindings are
  // up to date; a release before that update sends nothing.
  s.owner.dispose();
  await flush();
  assert.equal(s.requests.length, 0);
  assert.equal(s.state.pending(), false);
});

// A redirect answer keeps the shard pending until the navigation is done.
test("a shard answered with a redirect stays pending until the destination is reached", async (t) => {
  const $ = await import("../expr.js");
  const going = Promise.withResolvers();
  $.navigateWith({ go: () => going.promise, back: () => {} });
  t.after(() => $.navigateWith(null));
  const s = searchPage(t);
  s.signal(0).set("a");
  await flush();
  s.requests[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/login" });
  await flush();
  assert.equal(s.state.pending(), true);
  going.resolve();
  await flush();
  assert.equal(s.state.pending(), false);
  assert.equal(s.state.failed(), "");
});
