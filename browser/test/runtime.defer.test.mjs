// Deferred shards (add-shard-defer): the marker's words, the load when the
// page is bound, failures, and the fetch a load goes through.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../bind.js";
import { isShardName } from "../policy.js";
import { readShardMarker } from "../shardMarker.js";
import { comment, fakeFetch, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { shard } from "./liveFake.mjs";

const shards = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));

// fallbackReads counts the runs of the fallback's reactive text.
let fallbackReads = 0;
const table = {
  a: [
    [(q) => q.get(), "s"], // a.0: a reactive text of the content
    [(q) => (fallbackReads++, q.get()), "s"], // a.1: the fallback's
  ],
};

const html = (text) => [200, "text/html; charset=utf-8", text];
const nameOf = (r) => new URL(r.url).pathname.split("/").at(-1);

// Scenario "Marker forms": the runtime reads the shared table's forms.
test("the runtime reads the start comments of the shared table", () => {
  const spec = (comment) => comment.slice(`ts# TOKEN `.length);
  for (const row of shards.starts) {
    const marker = readShardMarker(spec(row.comment));
    assert.equal(marker.name, row.name);
    assert.equal(marker.instance, row.instance);
    assert.deepEqual(
      [...marker.words].map(([word, value]) => (value === true ? word : `${word}=${value}`)),
      row.words,
    );
    assert.deepEqual(marker.payload, JSON.parse(row.payload));
  }
  assert.ok(shards.starts.some((row) => row.words.includes("defer")));
  for (const malformed of shards.malformed) assert.throws(() => readShardMarker(spec(malformed)), malformed);
});

// The name is the last segment of the shard request's address: one outside
// the server's rule of names is no shard's.
test("a start comment whose name is outside the rule of names is malformed", () => {
  assert.equal(readShardMarker("app.cards 1 []").name, "app.cards");
  for (const name of ["..", ".", "a/b", "-a", "a?b"]) assert.throws(() => readShardMarker(`${name} 1 []`), /name/, name);
  // The marker's rule and policy.js's are one rule, written twice.
  for (const name of ["a", "A1.b-c_d", "0", "a.", ".a", "_a", "a:b", "a%2F", "é", ""]) {
    const read = (() => {
      try {
        return readShardMarker(`${name} 1 []`).name === name;
      } catch {
        return false;
      }
    })();
    assert.equal(read, isShardName(name), JSON.stringify(name));
  }
});

// Scenarios "Page load with a deferred shard", "Three deferred shards" and
// "Content replaces the fallback".
test("each deferred shard is requested once when the page is bound, in document order", async () => {
  fallbackReads = 0;
  const { fetch, requests } = fakeFetch((r) => html(`<${nameOf(r)}>`));
  const doc = makeDocument(
    reactive("a.0", [[5, "t", "a"]], "a"),
    shard("placed", "1", [], []),
    shard("first", "2", ["defer"], [[0, "t", "go"]], h("p", { id: "skeleton" }, reactive("a.1", [[5, "t", "a"]], "a"))),
    shard("second", "3", ["defer"], []),
    shard("third", "4", ["defer"], []),
  );
  doc.fragments.set("<first>", () => [h("ul", {}, reactive("a.0", [[5, "t", "a"]], "a"))]);
  doc.fragments.set("<second>", () => ["two"]);
  doc.fragments.set("<third>", () => ["three"]);
  const owner = start(doc, table, { fetch });
  await settle();
  assert.deepEqual(
    requests.map((r) => [nameOf(r), r.body]),
    [
      ["first", { instance: "2", args: [[0, "t", "go"]], signals: {} }],
      ["second", { instance: "3", args: [], signals: {} }],
      ["third", { instance: "4", args: [], signals: {} }],
    ],
  );
  assert.equal(doc.textContent, "aatwothree");
  assert.equal(doc.querySelector("[id=skeleton]"), null, "the fallback is gone");
  // The content's binding works; the fallback's was released.
  const reads = fallbackReads;
  owner.signals.get("5").set("x");
  await settle();
  assert.equal(fallbackReads, reads);
  assert.equal(doc.querySelector("ul").textContent, "x");
});

// Scenario "Change during the load".
test("a signal change during the load supersedes it", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(shard("results", "1", ["defer"], [[0, "t", "go"]], "loading"));
  doc.fragments.set("<p>x</p>", () => [h("p", {}, "x")]);
  const owner = start(doc, table, { fetch });
  await settle();
  owner.signals.get("0").set("x");
  await settle();
  assert.equal(requests.length, 2);
  assert.equal(requests[0].aborted, true);
  requests[1].respond(...html("<p>x</p>"));
  await settle();
  assert.equal(doc.textContent, "x");
});

// Scenario "Server error".
test("a failed load keeps the fallback, reports once and waits for a change", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(() => [500, "text/plain", "500 internal server error"]);
  const doc = makeDocument(shard("results", "1", ["defer"], [[0, "t", "go"]], h("p", {}, "fallback")));
  const owner = start(doc, { ...table, b: [[(r) => r.failed(), "h"]] }, { fetch });
  await settle();
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(doc.textContent, "fallback");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /shard results failed/);
  await settle();
  assert.equal(requests.length, 1, "no retry on its own");
  owner.signals.get("0").set("x");
  await settle();
  assert.equal(requests.length, 2, "a change tries again");
});

test("the failure state of a failed load is set", async () => {
  const { fetch } = fakeFetch(() => [500, "text/plain", ""]);
  let failed = null;
  const doc = makeDocument(shard("results", "1", ["defer"], []), comment('ts! b.0 b.1 [["results"],[]]'));
  const t = {
    b: [
      [(r) => r.failed(), "h"],
      [() => (v) => { failed = v; }, ""],
    ],
  };
  const original = console.error;
  console.error = () => {};
  try {
    start(doc, t, { fetch });
    await settle();
    await settle();
  } finally {
    console.error = original;
  }
  assert.equal(failed, "status 500");
});

// Scenario "Forged deferred marker" and "Unknown word".
test("a deferred marker without the page's token or with an unknown word sends nothing", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const forged = makeDocument(comment("ts# hello.results 1 defer []"), "x", comment("/ts#"));
  start(forged, table, { fetch, token: testToken });
  const unknown = makeDocument(shard("hello.results", "1", ["later"], []));
  start(unknown, table, { fetch });
  await settle();
  assert.equal(requests.length, 0);
  assert.ok(errors.some(([message, error]) => message === "templstack: shard hello.results skipped" && /unknown word later/.test(error)), JSON.stringify(errors.map(String)));
});

// Scenario "Prefetched page kept across a deferred load": the load goes
// through loadFetch, a render again through fetch.
test("a load goes through loadFetch and a render again through fetch", async () => {
  const loads = fakeFetch(() => html("<p>loaded</p>"));
  const renders = fakeFetch(() => html("<p>again</p>"));
  const doc = makeDocument(shard("results", "1", ["defer"], [[0, "t", "go"]]));
  doc.fragments.set("<p>loaded</p>", () => [h("p", {}, "loaded")]);
  doc.fragments.set("<p>again</p>", () => [h("p", {}, "again")]);
  const owner = start(doc, table, { fetch: renders.fetch, loadFetch: loads.fetch });
  await settle();
  assert.equal(loads.requests.length, 1);
  assert.equal(renders.requests.length, 0);
  owner.signals.get("0").set("x");
  await settle();
  assert.equal(loads.requests.length, 1);
  assert.equal(renders.requests.length, 1);
  assert.equal(doc.textContent, "again");
});

test("boot does not forget fetched pages for a deferred load", async (t) => {
  const answer = Promise.withResolvers();
  const original = globalThis.fetch;
  globalThis.fetch = () => answer.promise;
  t.after(() => (globalThis.fetch = original));
  const doc = withToken(
    makeDocument(
      h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })), h("body", {}, shard("results", "1", ["defer"], []))),
    ),
  );
  doc.defaultView = { location: { href: "https://site.test/" } };
  doc.fragments.set("<p>loaded</p>", () => [h("p", {}, "loaded")]);
  doc.markerToken = testToken;
  const forgotten = [];
  await boot(doc, async (name) => {
    if (name === "exprs.js") return { default: table };
    if (name === "pages.js") return { default: null };
    if (name === "navigate.js") return { install: () => "history", forgetPages: (d) => forgotten.push(d) };
    return { install: () => {} };
  });
  answer.resolve(new Response("<p>loaded</p>", { headers: { "Content-Type": "text/html", "X-Templstack-Token": testToken } }));
  await settle();
  await settle();
  assert.equal(doc.body.textContent, "loaded");
  assert.deepEqual(forgotten, []);
});
