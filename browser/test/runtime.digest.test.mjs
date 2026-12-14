// The unchanged answer of a shard in the browser (add-live-shards, design
// decision 12): the digest a request carries, the 204 that leaves the
// content as it is, the forged 204, and what an unchanged answer keeps.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { validDigest } from "../shardDigest.js";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";

const shards = JSON.parse(readFileSync(new URL("../testdata/shards.json", import.meta.url), "utf8"));

const shard = (name, instance, words, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];

const flush = async () => {
  for (let i = 0; i < 4; i++) await settle();
};

const digestA = "313ddeHg4_7i60xNehYPJg";
const digestB = "h5SHNergNnElc2_7nSUPMQ";
const html = (text, digest = digestA, more = {}) => [200, "text/html; charset=utf-8", text, "", { "X-Templstack-Digest": digest, ...more }];
const same = (digest = digestA) => [204, "", "", "", { "X-Templstack-Digest": digest, "X-Templstack-Token": null }];

const probe = {};
const table = { c: [[(s) => ((probe.shard = s), ""), "h"]] };

// digestPage binds shard "list" of signal 0 whose content is a list, and a
// deferred shard "late" when defer is set; every request waits for its
// answer.
const digestPage = ({ defer = false } = {}) => {
  const { fetch, requests } = fakeFetch(() => null);
  const late = defer ? shard("late", "2", ["defer"], [], "wait") : [];
  const doc = makeDocument(shard("list", "1", [], [[0, "t", ""]], h("ul", {}, "old")), ...late, reactive("c.0", ["list"], ""));
  doc.fragments.set("<new>", () => [h("ul", {}, "new")]);
  doc.fragments.set("<newer>", () => [h("ul", {}, "newer")]);
  const events = [];
  doc.addEventListener("templstack:shard", (e) => events.push(e.detail.name));
  const owner = start(doc, table, { fetch });
  return { doc, owner, requests, events, query: owner.signals.get("0"), refresh: () => probe.shard.refresh() };
};

const sentDigest = (request) => request.init.headers["X-Templstack-Digest"] ?? null;

// answered applies a first answer: a change of the query to "go".
const answered = async (page, answer = html("<new>")) => {
  page.query.set("go");
  await flush();
  page.requests.at(-1).respond(...answer);
  await flush();
};

test("the digests of the shared table are of the form the runtime keeps", () => {
  assert.ok(shards.digests.length >= 3);
  for (const row of shards.digests) assert.ok(validDigest(row.digest), row.digest);
  for (const bad of ["", "313ddeHg4_7i60xNehYPJ", "313ddeHg4_7i60xNehYPJg=", "313ddeHg4+7i60xNehYPJg", null]) assert.equal(validDigest(bad), false, String(bad));
});

// Scenario "Poll of an idle list" from the browser's side: the values did
// not change, so the next request carries the digest.
test("a request with the values of the last answer carries its digest", async () => {
  const page = digestPage();
  await answered(page);
  assert.equal(sentDigest(page.requests[0]), null, "the first request had nothing to send");
  page.refresh();
  await flush();
  assert.equal(sentDigest(page.requests[1]), digestA);
});

// Scenario "Visitor typed since".
test("a request after the visitor changed a value carries no digest", async () => {
  const page = digestPage();
  await answered(page);
  page.query.set("gone");
  await flush();
  assert.equal(sentDigest(page.requests[1]), null);
  page.requests[1].respond(...html("<newer>", digestB));
  await flush();
  page.query.set("go"); // the values of the first answer, not of the content shown
  await flush();
  assert.equal(sentDigest(page.requests[2]), null, "the digest is of the content shown");
});

// Scenario "First load".
test("a deferred shard's first load carries no digest", async () => {
  const page = digestPage({ defer: true });
  await flush();
  assert.equal(page.requests.length, 1);
  assert.equal(sentDigest(page.requests[0]), null);
});

// Scenario "Unchanged poll", and "Unchanged answer" of "Event after a shard
// update".
test("an unchanged answer changes no node, ends as a success and dispatches nothing", async () => {
  const page = digestPage();
  await answered(page);
  assert.deepEqual(page.events, ["list"]);
  const ul = page.doc.querySelector("ul");
  page.refresh();
  await flush();
  assert.equal(probe.shard.pending(), true);
  page.requests[1].respond(...same());
  await flush();
  assert.equal(page.doc.querySelector("ul"), ul);
  assert.equal(ul.textContent, "new");
  assert.equal(probe.shard.pending(), false);
  assert.equal(probe.shard.failed(), "");
  assert.deepEqual(page.events, ["list"], "no templstack:shard for an unchanged answer");
  page.refresh();
  await flush();
  assert.equal(sentDigest(page.requests[2]), digestA, "the digest stays after an unchanged answer");
});

// Scenario "Forged 204", and a 204 naming another digest.
test("a 204 without the digest sent is a malformed response", async (t) => {
  captureErrors(t);
  for (const [first, second] of [
    [null, same()],
    [html("<new>"), same(digestB)],
    [html("<new>"), [204, "", "", "", { "X-Templstack-Token": null }]],
  ]) {
    const page = digestPage();
    if (first !== null) await answered(page, first);
    page.refresh();
    await flush();
    page.requests.at(-1).respond(...second);
    await flush();
    assert.equal(probe.shard.failed(), "malformed response");
    assert.equal(page.doc.querySelector("ul").textContent, first === null ? "old" : "new");
  }
});

// A 200 whose digest is not of the form, or none, keeps nothing to send.
test("an answer without a valid digest sends none next", async () => {
  for (const answer of [html("<new>", "short"), [200, "text/html", "<new>"]]) {
    const page = digestPage();
    await answered(page, answer);
    page.refresh();
    await flush();
    assert.equal(sentDigest(page.requests[1]), null);
  }
});

// Scenario "Script set a class".
test("a script's change inside the shard survives an unchanged answer, not a changed one", async () => {
  const page = digestPage();
  await answered(page);
  const ul = page.doc.querySelector("ul");
  ul.setAttribute("class", "open");
  page.refresh();
  await flush();
  page.requests[1].respond(...same());
  await flush();
  assert.equal(page.doc.querySelector("ul").getAttribute("class"), "open");
  page.refresh();
  await flush();
  page.requests[2].respond(...html("<newer>", digestB));
  await flush();
  assert.equal(page.doc.querySelector("ul").getAttribute("class"), null, "a changed answer resets it");
});
