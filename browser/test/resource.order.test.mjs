// What a mutation's refresh of a resource must win over (add-resources):
// a set refreshed and left before its request, a shard answer sent before
// the refresh, a handler's read right after the mutation; a redirect of a
// superseded request, a request that throws, and the cache's bound.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { createOwner } from "../reactive.js";
import { maxUnshown, resource, resourceCache } from "../resource.js";
import { timersOf } from "../device.js";
import { comment, makeDocument, testToken } from "./fakeDom.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { button, item, page0, resourcePage, respond, seen, text } from "./resourceFake.mjs";

const posts = "posts.list";
const click = (p, i = 0) => p.html.querySelectorAll("button")[i].dispatch("click");
const calls = (p) => p.requests.filter((r) => String(r.url).includes("/_templstack/call/"));
const refreshed = (request, names = posts) => request.respond(200, "application/json", '["t",""]', "", { "X-Templstack-Resources": names });

test("a refreshed set that nothing shows by its request is dropped, not kept with its old value", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), button("c.15", ["app.save", p0])], { r: [[posts, ["1"], "t", "one"]] });
  click(p);
  await flush();
  refreshed(calls(p)[0]);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]]], "1 is no longer shown when the request is built");
  respond(p.resources()[0], item("two"));
  await flush();
  p.owner.signals.get("0").set(1n);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]], [["1"]]], "1 is asked for again, not shown from before the mutation");
  assert.deepEqual(p.errors, []);
});

test("a handler's read right after a mutation that refreshes the set waits for the refreshed value", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), button("c.14", ["app.save", posts, p0])], { r: [[posts, ["1"], "t", "one"]] });
  click(p);
  await flush();
  refreshed(calls(p)[0]);
  await flush();
  assert.deepEqual([seen, p.resources().map((r) => r.body)], [[], [[["1"]]]]);
  respond(p.resources()[0], item("ONE"));
  await flush();
  assert.deepEqual([seen, p.texts(), p.errors], [["ONE"], ["ONE"], []]);
});

test("the refresh registers before the handler goes on, also when an update is queued by the call's end", async (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), text("c.1", [posts], "idle"), button("c.14", ["app.save", posts, p0])], { r: [[posts, ["1"], "t", "one"]] });
  click(p);
  await flush();
  refreshed(calls(p)[0]);
  await flush();
  respond(p.resources()[0], item("ONE"));
  await flush();
  assert.deepEqual([seen, p.resources().length], [["ONE"], 1]);
});

// shardPage shows posts at 1 outside shard "part", whose argument is
// signal 5, and a button that calls app.save; the shard's answer carries
// posts at 1 as its render saw it.
const shardPage = (t) => {
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), comment(`ts# part 1 ${JSON.stringify([[5, "t", "a"]])}`), comment("/ts#"), button("c.9", ["app.save"])], { r: [[posts, ["1"], "t", "one"]] });
  p.doc.fragments.set("again", () => [comment(`ts= ${JSON.stringify({ r: [[posts, ["1"], "t", "before the save"]] })}`)]);
  const shard = () => p.requests.find((r) => String(r.url).includes("/_templstack/shard/"));
  return { ...p, shard };
};

// raced sends the shard's request, then the call, whose answer refreshes
// posts: the shard's answer is older than the refresh.
const raced = async (t) => {
  const p = shardPage(t);
  p.owner.signals.get("5").set("b");
  await flush();
  click(p);
  await flush();
  refreshed(calls(p)[0]);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"]]]);
  return p;
};

test("a shard answer sent before a refresh lands before the refresh's answer: the refreshed value wins", async (t) => {
  const p = await raced(t);
  p.shard().respond(200, "text/html", "again");
  await flush();
  respond(p.resources()[0], item("after the save"));
  await flush();
  assert.deepEqual([p.texts(), p.errors], [["after the save"], []]);
});

test("a shard answer sent before a refresh lands after the refresh's answer: the refreshed value stays", async (t) => {
  const p = await raced(t);
  respond(p.resources()[0], item("after the save"));
  await flush();
  p.shard().respond(200, "text/html", "again");
  await flush();
  assert.deepEqual([p.texts(), p.errors], [["after the save"], []]);
});

test("a shard answer sent after a refresh fills the cache", async (t) => {
  const p = shardPage(t);
  click(p);
  await flush();
  refreshed(calls(p)[0]);
  await flush();
  p.owner.signals.get("5").set("b");
  await flush();
  p.doc.fragments.set("again", () => [comment(`ts= ${JSON.stringify({ r: [[posts, ["1"], "t", "newer"]] })}`)]);
  p.shard().respond(200, "text/html", "again");
  await flush();
  assert.deepEqual(p.texts(), ["newer"]);
});

// freshPage is shardPage whose save, declared with the shard when riding,
// refreshes the shard and posts together: the shard's fresh content shows
// posts at 2, a set the page did not hold, and its table carries it.
const freshPage = (t, riding) => {
  const save = riding ? ["app.save", "overlap", ["part"]] : "app.save";
  const p0 = page0();
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), comment(`ts# part 1 ${JSON.stringify([[5, "t", "a"]])}`), comment("/ts#"), button("c.9", [save])], { r: [[posts, ["1"], "t", "one"]] });
  p.doc.fragments.set("fresh", () => [text("c.3", [posts, "2"], "two"), comment(`ts= ${JSON.stringify({ r: [[posts, ["2"], "t", "two"]] })}`)]);
  const headers = { "X-Templstack-Refresh": "part", "X-Templstack-Resources": posts };
  return { ...p, headers };
};

const sets = (p) => p.resources().map((r) => r.body);

test("a mutation that refreshes a shard and a resource: the shard's fresh content fills the cache", async (t) => {
  const p = freshPage(t, false);
  click(p);
  await flush();
  calls(p)[0].respond(200, "application/json", '["t",""]', "", p.headers);
  await flush();
  p.requests.find((r) => String(r.url).includes("/_templstack/shard/")).respond(200, "text/html", "fresh");
  await flush();
  assert.deepEqual([sets(p), p.errors], [[[["1"]]], []], "the set the fresh content shows needs no request");
});

test("a mutation whose answer carries the shard and refreshes a resource: the rider's content fills the cache", async (t) => {
  const p = freshPage(t, true);
  click(p);
  await flush();
  const call = calls(p)[0];
  assert.equal(call.body.shards.length, 1, "the shard rides");
  const shards = [{ name: "part", instance: "1", html: "fresh", token: testToken, digest: "1".padEnd(22, "D") }];
  call.respond(200, "application/json", JSON.stringify({ result: ["t", ""], shards }), "", p.headers);
  await flush();
  assert.deepEqual([sets(p), p.errors], [[[["1"]]], []], "the set the rider's content shows needs no request");
});

test("a redirect answer of a superseded request is not followed", async (t) => {
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to) });
  t.after(() => $.navigateWith(null));
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "one"), button("c.5", [posts])], { r: [[posts, ["1"], "t", "one"]] });
  click(p);
  await flush();
  click(p);
  await flush();
  p.resources()[0].respond(204, "", "", "", { "X-Templstack-Redirect": "/signin" });
  await flush();
  assert.deepEqual(went, []);
  p.resources()[1].respond(204, "", "", "", { "X-Templstack-Redirect": "/signin" });
  await flush();
  assert.deepEqual(went, ["/signin"]);
});

test("a request that throws ends its sets as failed: Pending is not left on", async (t) => {
  const broken = (fetch) => (url, init) =>
    fetch(url, init).then((response) => String(url).includes("/resource/") ? { get ok() { throw new TypeError("broken"); } } : response);
  const p = resourcePage(t, () => [text("c.0", [posts, page0()], "one"), text("c.1", [posts], "idle"), text("c.2", [posts], ""), button("c.13", [page0()])], { r: [[posts, ["1"], "t", "one"]] }, { fetch: broken });
  click(p);
  await flush();
  respond(p.resources()[0], item("two"));
  await flush();
  assert.deepEqual(p.texts(), ["one", "idle", "malformed response"]);
});

test("the cache keeps at most maxUnshown sets nothing shows per name, dropping the oldest", async () => {
  const page = createOwner(new Map());
  const asked = [];
  const fetch = async (url, init) => {
    asked.push(JSON.parse(init.body)[0][0]);
    return { ok: true, status: 200, headers: { get: () => null }, json: async () => [["t", "v"]] };
  };
  const q = resource(posts, { resources: resourceCache(page, makeDocument(), fetch) });
  const run = { timers: timersOf(page) };
  for (let i = 1; i <= maxUnshown + 1; i++) {
    await q.fetch(run, BigInt(i));
    await flush();
  }
  asked.length = 0;
  await q.fetch(run, BigInt(maxUnshown + 1));
  await q.fetch(run, 2n);
  assert.deepEqual(asked, []);
  const first = q.fetch(run, 1n);
  await flush();
  await first;
  assert.deepEqual(asked, ["1"], "the oldest was dropped");
  page.dispose();
});

test("a table's results nothing shows are bounded the same way", async (t) => {
  const r = Array.from({ length: maxUnshown + 2 }, (_, i) => [posts, [String(i + 1)], "t", "v"]);
  const p = resourcePage(t, () => [button("c.4", [posts, page0()]), button("c.13", [page0()])], { r });
  click(p);
  await flush();
  assert.deepEqual([seen, p.resources().length], [[], 1], "1 was dropped: asked for");
  click(p, 1);
  click(p, 1);
  click(p);
  await flush();
  assert.deepEqual([seen.length, p.resources().length], [1, 1], "3 was kept");
});
