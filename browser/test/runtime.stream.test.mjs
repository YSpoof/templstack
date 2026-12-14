// Streams (add-streams): reading frames in order, back-pressure, failures,
// abort with the page part and by a policy, redirects, the shared limit.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { streamLimits } from "../stream.js";
import { serverUrl } from "../procedure.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";

// The translated form of
// `feed.Each(q.Get(), func(r string) { rows.Set(rows.Get() + "|" + r) }); done.Set(true)`,
// and texts of feed.Pending() and feed.Failed().
const table = {
  c: [
    [(q, rows, done, s) => async () => { (await s.each(q.get(), (r) => { rows.set(((rows.get() + "|") + r)); })); done.set(true); }, "sssp"],
    [(s) => String(s.pending()), "p"],
    [(s) => s.failed(), "p"],
  ],
};

const text = (data) => [comment(`ts$ ${data}`)];

// page binds a button that reads the stream of entry, and the texts of its
// state; rows is signal 1 and done signal 2.
const page = (t, entry = "feed", fnTable = table) => {
  const errors = captureErrors(t);
  const { fetch, requests } = streamFetch();
  const button = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], entry]) });
  const pending = h("span", {}, text(`c.1 ${JSON.stringify([entry])}`), "false", comment("/ts$"));
  const failed = h("span", {}, text(`c.2 ${JSON.stringify([entry])}`), "", comment("/ts$"));
  const owner = start(makeDocument(button, pending, failed), fnTable, { fetch });
  return {
    errors,
    requests,
    owner,
    rows: owner.signals.get("1"),
    done: owner.signals.get("2"),
    pending,
    failed,
    click: () => button.dispatch("click"),
  };
};

const value = (v) => `${JSON.stringify(["value", "t", v])}\n`;
const end = '["end"]\n';

// Scenario "Rows appended", and Pending() while the stream runs.
test("each passes the values in order and resolves after the last frame", async (t) => {
  const { errors, requests, rows, done, pending, click } = page(t);
  click();
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(requests[0].url, serverUrl("/_templstack/stream/feed"));
  assert.deepEqual(requests[0].body, ["a"]);
  assert.equal(requests[0].init.headers["X-Templstack-Request"], "1");
  requests[0].respond(200);
  requests[0].send(value("r1") + value("r2").slice(0, 7));
  await settle();
  assert.equal(rows.get(), "|r1");
  assert.equal(pending.textContent, "true");
  requests[0].send(value("r2").slice(7) + value("r3"));
  await settle();
  assert.equal(rows.get(), "|r1|r2|r3");
  assert.equal(done.get(), false);
  requests[0].send(end);
  requests[0].close();
  await settle();
  assert.equal(done.get(), true);
  assert.equal(pending.textContent, "false");
  assert.deepEqual(errors, []);
});

// Requirement "Back-pressure": the function returns a promise that the
// test settles; the reader is not asked for more meanwhile.
test("the next chunk is read only after the function returned", async (t) => {
  const slow = Promise.withResolvers();
  const seen = [];
  const slowTable = { ...table, c: [[(q, rows, done, s) => async () => { (await s.each(q.get(), (r) => { seen.push(r); return slow.promise; })); done.set(true); }, "sssp"], ...table.c.slice(1)] };
  const { errors, requests, done, click } = page(t, "feed", slowTable);
  click();
  await settle();
  requests[0].respond(200);
  requests[0].send(value("r1") + value("r2"));
  await settle();
  assert.deepEqual(seen, ["r1"]);
  const reads = requests[0].reads;
  requests[0].send(value("r3") + end);
  requests[0].close();
  await settle();
  assert.equal(requests[0].reads, reads);
  slow.resolve();
  await settle();
  assert.deepEqual(seen, ["r1", "r2", "r3"]);
  assert.equal(done.get(), true);
  assert.deepEqual(errors, []);
});

// Scenarios "Failure frame" and "Cut off", and the other failures.
test("a failed, malformed or cut stream stops the handler and sets Failed()", async (t) => {
  for (const [answer, short] of [
    [(r) => r.send(value("r1") + '["fail"]\n'), "stream failed"],
    [(r) => (r.send(value("r1")), r.close()), "stream failed"],
    [(r) => r.send("not json\n"), "malformed stream"],
    [(r) => r.send('["value","t"]\n'), "malformed stream"],
    [(r) => r.send('["other"]\n'), "malformed stream"],
    [(r) => r.send('["end",1]\n'), "malformed stream"],
    [(r) => r.send(value("r1") + '["value","i","1"]\n'), "malformed stream"],
    [(r) => r.send('["value","t",1]\n'), "malformed stream"],
    [(r) => r.send(end + value("late")), "malformed stream"],
    [(r) => (r.send(end + "x"), r.close()), "stream failed"],
    [(r) => r.send("x".repeat(streamLimits.frameBytes)), "malformed stream"],
    [(r) => r.send(`["value","t","${"\u00e9".repeat(streamLimits.frameBytes / 2)}"]\n`), "malformed stream"],
    // Invalid UTF-8 in a frame.
    [(r) => r.sendBytes([0x5b, 0x22, 0xff, 0x22, 0x5d, 0x0a]), "malformed stream"],
  ]) {
    const { errors, requests, rows, done, failed, pending, click } = page(t);
    click();
    await settle();
    requests[0].respond(200);
    answer(requests[0]);
    await settle();
    assert.equal(done.get(), false, String(answer));
    assert.equal(failed.textContent, short, String(answer));
    assert.equal(pending.textContent, "false", String(answer));
    assert.equal(errors.length, 1, String(answer));
    assert.ok(rows.get() === "" || rows.get() === "|r1");
  }
  for (const [status, type, short] of [
    [500, "text/plain", "status 500"],
    [200, "application/json", "malformed stream"],
    [204, "", "malformed stream"],
  ]) {
    const { requests, failed, click } = page(t);
    click();
    await settle();
    requests[0].respond(status, type);
    await settle();
    assert.equal(failed.textContent, short, `${status} ${type}`);
  }
});

// A connection dropped in the middle of the body fails a read: once bytes
// of the body arrived, that is a stream cut off; before, a network error.
test("a read that fails after the first bytes is a cut stream", async (t) => {
  for (const [before, short] of [
    [(r) => r.send(value("r1")), "stream failed"],
    [() => {}, "network"],
  ]) {
    const { errors, requests, done, failed, click } = page(t);
    click();
    await settle();
    requests[0].respond(200);
    before(requests[0]);
    await settle();
    requests[0].failRead();
    await settle();
    assert.equal(done.get(), false);
    assert.equal(failed.textContent, short);
    assert.equal(errors.length, 1);
  }
});

// The function's own error stops the handler with that error and aborts
// the reading; it is not a failure of the stream.
test("a function that throws stops the handler with its error", async (t) => {
  const throwing = { ...table, c: [[(q, rows, done, s) => async () => { (await s.each(q.get(), () => { throw new $.Panic("boom"); })); done.set(true); }, "sssp"], ...table.c.slice(1)] };
  const { errors, requests, done, failed, click } = page(t, "feed", throwing);
  click();
  await settle();
  requests[0].respond(200);
  requests[0].send(value("r1"));
  await settle();
  assert.equal(done.get(), false);
  assert.equal(requests[0].cancelled, true);
  assert.equal(failed.textContent, "");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /boom/);
});

// Requirement "Streams end with their page part": a release aborts the
// request; the handler stops without a report.
test("a stream is aborted when its page part is released", async (t) => {
  const { errors, requests, rows, done, owner, click } = page(t);
  click();
  await settle();
  requests[0].respond(200);
  requests[0].send(value("r1"));
  await settle();
  owner.dispose();
  await settle();
  assert.equal(requests[0].aborted, true);
  requests[0].send(value("r2"));
  await settle();
  assert.equal(rows.get(), "|r1");
  assert.equal(done.get(), false);
  assert.deepEqual(errors, []);
});

// A stream belongs to the element that started it: when only that part of
// the page is released (its shard renders again), the request is aborted
// and the handler stops without a report, while the page stays. A call
// keeps its request then, for the stale shards its answer names.
test("a stream started in a shard ends when the shard renders again", async (t) => {
  const errors = captureErrors(t);
  const streams = streamFetch();
  const shards = fakeFetch(() => [200, "text/html; charset=utf-8", "<p>new</p>"]);
  const fetch = (url, init) => (String(url).includes("/_templstack/stream/") ? streams.fetch(url, init) : shards.fetch(url, init));
  const query = [0, "t", "a"];
  const reader = h("button", { ...on("click", "c.0", [query, [2, "t", ""], [3, "b", false], "feed"]) });
  const change = h("button", { ...on("click", "c.3", [query]) });
  const doc = makeDocument(change, comment(`ts# results 1 ${JSON.stringify([query])}`), reader, comment("/ts#"));
  doc.fragments.set("<p>new</p>", () => [h("p", {}, "new")]);
  const withChange = { c: [...table.c, [(q) => () => { q.set("b"); }, "s"]] };
  const page = start(doc, withChange, { fetch });
  reader.dispatch("click");
  await settle();
  streams.requests[0].respond(200);
  streams.requests[0].send(value("r1"));
  await settle();
  change.dispatch("click");
  await settle();
  await settle();
  assert.equal(shards.requests.length, 1);
  assert.equal(streams.requests[0].aborted, true);
  assert.equal(page.disposed, false);
  assert.equal(page.signals.get("2").get(), "|r1");
  assert.equal(page.signals.get("3").get(), false);
  assert.deepEqual(errors, []);
});

// A frame read after the stream was replaced or released (the fake, as a
// browser may, still serves a chunk that arrived) reaches no function.
test("a frame after a replacement or a release is not passed on", async (t) => {
  {
    const { errors, requests, rows, click } = page(t, ["feed", "latest"]);
    click();
    await settle();
    requests[0].respond(200);
    requests[0].send(value("old"));
    click();
    await settle();
    assert.equal(rows.get(), "");
    assert.deepEqual(errors, []);
  }
  {
    const { errors, requests, rows, owner, click } = page(t);
    click();
    await settle();
    requests[0].respond(200);
    requests[0].send(value("late"));
    owner.dispose();
    await settle();
    assert.equal(rows.get(), "");
    assert.deepEqual(errors, []);
  }
});

// The other policies apply to streams too: a dropping stream read again
// while it runs sends nothing; queued reads run one after another.
test("drop and queue policies apply to streams", async (t) => {
  {
    const { errors, requests, rows, click } = page(t, ["feed", "drop"]);
    click();
    await settle();
    click();
    await settle();
    assert.equal(requests.length, 1);
    requests[0].respond(200);
    requests[0].send(value("one") + end);
    requests[0].close();
    await settle();
    assert.equal(rows.get(), "|one");
    assert.deepEqual(errors, []);
  }
  {
    const { errors, requests, rows, done, click } = page(t, ["feed", "queue"]);
    click();
    click();
    await settle();
    assert.equal(requests.length, 1);
    requests[0].respond(200);
    requests[0].send(value("first") + end);
    requests[0].close();
    await settle();
    assert.equal(requests.length, 2);
    requests[1].respond(200);
    requests[1].send(value("second") + end);
    requests[1].close();
    await settle();
    assert.equal(rows.get(), "|first|second");
    assert.equal(done.get(), true);
    assert.deepEqual(errors, []);
  }
});

// Scenario "Latest stream".
test("a latest stream read again aborts the earlier read", async (t) => {
  const { errors, requests, rows, done, click } = page(t, ["feed", "latest"]);
  click();
  await settle();
  requests[0].respond(200);
  requests[0].send(value("old"));
  await settle();
  click();
  await settle();
  assert.equal(requests[0].aborted, true);
  requests[1].respond(200);
  requests[1].send(value("new") + end);
  requests[1].close();
  await settle();
  assert.equal(rows.get(), "|old|new");
  assert.equal(done.get(), true);
  assert.deepEqual(errors, []);
});

// Scenario "Redirect".
test("a stream answered with a redirect is followed and stops the handler", async (t) => {
  const followed = [];
  $.navigateWith({ go: async (to) => followed.push(to), back() {} });
  t.after(() => $.navigateWith(null));
  const { errors, requests, done, failed, click } = page(t);
  click();
  await settle();
  requests[0].respond(204, "", { "X-Templstack-Redirect": "/login" });
  await settle();
  assert.deepEqual(followed, ["/login"]);
  assert.equal(done.get(), false);
  assert.equal(failed.textContent, "");
  assert.deepEqual(errors, []);
});

// The frame limit is the shared table's (the Go side: ui/stream_test.go).
test("the frame limit is the shared table's", () => {
  const shared = JSON.parse(readFileSync(new URL("../testdata/procedures.json", import.meta.url), "utf8"));
  assert.deepEqual(shared.streamLimits, streamLimits);
});

// A stream that ends dispatches no templstack:flash: its answer carries none.
test("a stream that ends fires no flash", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = streamFetch();
  const button = h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], "feed"]) });
  const doc = makeDocument(button);
  const flashes = [];
  doc.addEventListener("templstack:flash", (e) => flashes.push(e.detail));
  const owner = start(doc, table, { fetch });
  button.dispatch("click");
  await settle();
  requests[0].respond(200);
  requests[0].send(value("r1") + end);
  requests[0].close();
  await settle();
  assert.equal(owner.signals.get("2").get(), true);
  assert.deepEqual(flashes, []);
  assert.deepEqual(errors, []);
});
