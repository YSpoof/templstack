// Live resources (design-live-resources): a page that shows a resource
// declared with ui.Live lists it on its live connection with the
// generation its table carried (member l); a resource frame makes it ask
// again for the sets it shows, in one request, quietly: Pending() does not
// show it, Failed() does. The server's side is ui/resourceliveconn_test.go.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renewLive } from "../live.js";
import { createOwner } from "../reactive.js";
import { resource, resourceCache } from "../resource.js";
import { comment, fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent } from "./formFake.mjs";
import { connId, flush, livePage, nextWait, setVisibility, withTimers } from "./liveFake.mjs";
import { button, item, page0, respond, table, text } from "./resourceFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const rows = "queue.rows";
const q = [rows, "live"];
const save = ["app.save", "overlap", [], [rows]];

// rowsPage shows queue.rows for 1 and 2, from the table at generation 5,
// its Pending and Failed, a button that calls app.save, declared with
// queue.rows, and one that refreshes queue.rows.
const rowsPage = (t) => {
  withTimers(t);
  const data = { r: [[rows, ["1"], "t", "one"], [rows, ["2"], "t", "two"]], l: [[rows, 5]] };
  const nodes = [
    text("c.0", [q, page0("1")], "one"),
    text("c.0", [q, [1, "i", "2"]], "two"),
    text("c.1", [q], "idle"),
    text("c.2", [q], ""),
    button("c.9", [save]),
    button("c.5", [q]),
    comment(`ts= ${JSON.stringify(data)}`),
  ];
  const page = livePage(nodes, { table, answer: () => undefined });
  const html = page.doc.documentElement;
  return {
    ...page,
    texts: () => html.querySelectorAll("p").map((p) => p.textContent),
    resources: () => page.requests.filter((r) => String(r.url).includes("/_templstack/resource/")),
    calls: () => page.requests.filter((r) => String(r.url).includes("/_templstack/call/")),
    click: () => html.querySelectorAll("button")[0].dispatch("click"),
  };
};

// openWith answers the live request with the open frame that keeps the
// resources kept.
const openWith = async (request, kept) => {
  request.respond(200);
  request.send(`${JSON.stringify(["open", [], [], 30_000, connId, kept])}\n`);
  await flush();
};

const frame = async (request, gen) => {
  request.send(`${JSON.stringify(["resource", rows, gen])}\n`);
  await flush();
};

test("the page lists a live resource at its table's generation; a frame asks once for the shown sets, quietly", async (t) => {
  const p = rowsPage(t);
  await flush();
  assert.deepEqual(p.live[0].body, { shards: {}, resources: { [rows]: 5 } });
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 9);
  assert.deepEqual(
    p.resources().map((r) => r.body),
    [[["1"], ["2"]]],
  );
  assert.equal(p.texts()[2], "idle", "Pending() stays false");
  respond(p.resources()[0], item("ONE"), item("TWO"));
  await flush();
  assert.deepEqual(p.texts(), ["ONE", "TWO", "idle", ""]);
});

test("frames during a refresh under way ask once more, after it", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 9);
  await frame(p.live[0], 10);
  await frame(p.live[0], 11);
  assert.equal(p.resources().length, 1, "never two requests of a name at once");
  respond(p.resources()[0], item("a"), item("b"));
  await flush();
  assert.equal(p.resources().length, 2);
  respond(p.resources()[1], item("A"), item("B"));
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [2, ["A", "B", "idle", ""]]);
});

test("a failed refresh shows in Failed(), the values kept", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 9);
  p.resources()[0].respond(500, "text/plain", "down");
  await flush();
  assert.deepEqual(p.texts(), ["one", "two", "idle", "status 500"]);
});

// The server's generations start at 1; 0 is how a page lists a name it
// holds no generation of. A frame of generation 0 is none of the server's:
// it must not pass for the generation such a page "holds".
test("a frame of generation 0 is refused, also for a resource without a generation", async (t) => {
  withTimers(t);
  const nodes = [text("c.0", [q, page0("1")], "one"), comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", "one"]] })}`)];
  const p = livePage(nodes, { table, answer: () => undefined });
  await flush();
  assert.deepEqual(p.live[0].body, { shards: {}, resources: { [rows]: 0 } });
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 0);
  assert.deepEqual([p.state(), p.requests.length], ["lost", 0]);
});

test("after a loss the page lists the generation of the last frame; a stale one is asked for once", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 9);
  respond(p.resources()[0], item("a"), item("b"));
  await flush();
  p.live[0].close();
  await flush();
  await nextWait(p);
  assert.deepEqual(p.live[1].body, { shards: {}, resources: { [rows]: 9 } });
  await openWith(p.live[1], [rows]);
  await frame(p.live[1], 12);
  assert.equal(p.resources().length, 2);
});

test("a hidden page holds no connection and asks nothing; shown, it lists what it holds", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  await setVisibility(p, "hidden");
  assert.ok(p.live[0].aborted);
  assert.equal(p.resources().length, 0);
  await setVisibility(p, "visible");
  assert.deepEqual(p.live[1].body, { shards: {}, resources: { [rows]: 5 } });
  await openWith(p.live[1], [rows]);
  await frame(p.live[1], 13);
  assert.equal(p.resources().length, 1);
});

// A frame while a mutation that rides the resource is under way waits for
// its answer, which may bring that generation: an answer without one lands
// its riders, then the page asks once for every set it shows.
test("a frame during a mutation with riders waits for its answer, then asks once", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  assert.deepEqual(p.calls()[0].body, { args: [], resources: [[rows, ["1"]], [rows, ["2"]]] });
  await frame(p.live[0], 9);
  assert.equal(p.resources().length, 0, "held while the call is under way");
  p.calls()[0].respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: [item("ride1"), item("ride2")] }), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.deepEqual([p.resources().map((r) => r.body), p.texts()[0]], [[[["1"], ["2"]]], "ride1"]);
  respond(p.resources()[0], item("new1"), item("new2"));
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [1, ["new1", "new2", "idle", ""]]);
});

test("a frame during a call that fails asks once, quietly, after it", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  await frame(p.live[0], 9);
  assert.equal(p.resources().length, 0);
  p.calls()[0].respond(500, "text/plain", "down");
  await flush();
  assert.deepEqual([p.resources().length, p.texts()[0], p.texts()[2]], [1, "one", "idle"]);
});

test("a frame after a mutation's riders landed asks once", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  p.calls()[0].respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: [item("ride1"), item("ride2")] }), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.deepEqual([p.resources().length, p.texts()[0]], [0, "ride1"]);
  await frame(p.live[0], 9);
  assert.equal(p.resources().length, 1);
});

// A mutation that refreshes and invalidates a live resource: its answer
// carries the riders with the resource's generation from before their
// reads (member live), which the page then holds, as a fill from member l.
const rode = (call, gen, items = [item("ride1"), item("ride2")]) =>
  call.respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: items, live: [[rows, gen]] }), "", { "X-Templstack-Resources": rows });

test("a rider with the generation of its frame: the frame asks nothing, a newer one asks once", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  rode(p.calls()[0], 9);
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [0, ["ride1", "ride2", "idle", ""]]);
  await frame(p.live[0], 9);
  assert.equal(p.resources().length, 0, "the frame of the mutation's own invalidation");
  await frame(p.live[0], 10);
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"], ["2"]]], "another change");
  assert.equal(p.texts()[2], "idle", "Pending() stays false");
});

test("after a loss the page lists the rider's generation", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  rode(p.calls()[0], 9);
  await flush();
  p.live[0].close();
  await flush();
  await nextWait(p);
  assert.deepEqual(p.live[1].body, { shards: {}, resources: { [rows]: 9 } });
});

// The frame of the mutation's own invalidation reaches the page before
// its answer: it waits, and the answer's generation settles it.
test("the frame of the rider's generation before the rider lands: no request", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  await frame(p.live[0], 9);
  rode(p.calls()[0], 9);
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [0, ["ride1", "ride2", "idle", ""]]);
  await frame(p.live[0], 10);
  assert.equal(p.resources().length, 1, "a later change asks");
});

// duringNews opens a page whose mutation is under way, with riders, when
// another tab's news comes and the frame of its generation, not moved.
const duringNews = async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  renewLive(p.doc);
  await flush();
  await openWith(p.live[1], [rows]);
  await frame(p.live[1], 5);
  assert.equal(p.resources().length, 0, "held while the call is under way");
  return p;
};
const asks = (p) => p.resources().map((r) => [r.body, r.init.byNews === true]);
const both = [["1"], ["2"]];

test("another tab's news during a mutation: its riders, read under the old session, land, then the page asks", async (t) => {
  const p = await duringNews(t);
  rode(p.calls()[0], 5);
  await flush();
  assert.deepEqual([asks(p), p.texts()[0]], [[[both, false]], "ride1"], "the mutation refreshes the name too");
  respond(p.resources()[0], item("new1"), item("new2"));
  await flush();
  assert.deepEqual(p.texts(), ["new1", "new2", "idle", ""]);
  await frame(p.live[1], 6);
  assert.deepEqual(asks(p)[1], [both, false], "a later change is not the news'");
});

test("a request of the page's own while news is held is not the news', and does not use it up", async (t) => {
  const p = await duringNews(t);
  p.doc.documentElement.querySelectorAll("button")[1].dispatch("click"); // Refresh()
  await flush();
  respond(p.resources()[0], item("own1"), item("own2"));
  await flush();
  rode(p.calls()[0], 5);
  await flush();
  assert.deepEqual(asks(p), [[both, false], [both, false]]);
});

// Another change, or one during the riding reads: the rider lands, then
// every set shown is asked for again, once.
test("a frame newer than the rider's generation before it lands: the riders land, then one request", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  await frame(p.live[0], 10);
  rode(p.calls()[0], 9);
  await flush();
  assert.deepEqual([p.resources().map((r) => r.body), p.texts()[0]], [[[["1"], ["2"]]], "ride1"]);
  respond(p.resources()[0], item("new1"), item("new2"));
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [1, ["new1", "new2", "idle", ""]]);
  p.live[0].close();
  await flush();
  await nextWait(p);
  assert.deepEqual(p.live[1].body, { shards: {}, resources: { [rows]: 10 } }, "the page holds the frame's generation");
});

test("a refresh of the page's own after the rider left wins over it, whatever its generation", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  await frame(p.live[0], 9);
  p.doc.documentElement.querySelectorAll("button")[1].dispatch("click"); // Refresh()
  await flush();
  assert.equal(p.resources().length, 1);
  rode(p.calls()[0], 9);
  await flush();
  assert.equal(p.texts()[0], "one", "the rider is older than the page's refresh");
  respond(p.resources().at(-1), item("new1"), item("new2"));
  await flush();
  assert.deepEqual(p.texts(), ["new1", "new2", "idle", ""]);
});

test("a rider clears Failed() as its own request would", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  await frame(p.live[0], 9);
  p.resources()[0].respond(500, "text/plain", "down");
  await flush();
  p.click();
  await flush();
  rode(p.calls()[0], 9);
  await flush();
  assert.deepEqual([p.resources().length, p.texts()], [1, ["ride1", "ride2", "idle", ""]]);
});

// A set the page stopped showing while the mutation ran: its item lands in
// the cache, where nothing shows it; a frame asks for the shown set only.
test("a rider for a set the page stopped showing", async (t) => {
  withTimers(t);
  const nodes = [text("c.0", [q, page0("1")], "one"), button("c.9", [save]), button("c.13", [page0()]), comment(`ts= ${JSON.stringify({ r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] })}`)];
  const p = livePage(nodes, { table, answer: () => undefined });
  const resources = () => p.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  await flush();
  await openWith(p.live[0], [rows]);
  const [saveButton, next] = p.doc.documentElement.querySelectorAll("button");
  saveButton.dispatch("click");
  await flush();
  next.dispatch("click");
  await flush();
  assert.deepEqual(resources().map((r) => r.body), [[["2"]]]);
  const call = p.requests.find((r) => String(r.url).includes("/_templstack/call/"));
  call.respond(200, "application/json", JSON.stringify({ result: ["t", ""], resources: [item("ride1")], live: [[rows, 9]] }), "", { "X-Templstack-Resources": rows });
  await flush();
  assert.deepEqual(resources().map((r) => r.body), [[["2"]], [["2"]]], "the shown set did not ride: asked again");
  respond(resources()[1], item("two"));
  await flush();
  await frame(p.live[0], 9);
  assert.equal(resources().length, 2);
  await frame(p.live[0], 10);
  assert.deepEqual(resources()[2].body, [["2"]]);
});

// A submission in place that rides the resource holds a frame as a call
// does: its stay's generation settles it; a failure asks once after it.
test("a form's submission holds a frame: its stay settles it, a failure asks once", async (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  const submissions = [];
  const wrap = (fetch) => (url, init) => {
    if (!String(url).includes("_form=")) return fetch(url, init);
    const { promise, resolve } = Promise.withResolvers();
    submissions.push((status, body, headers = {}) => resolve({ status, ok: status < 300, headers: { get: (name) => headers[name.toLowerCase()] ?? null }, json: async () => body }));
    return promise;
  };
  const marker = JSON.stringify(["items.add", 0, "", [], [], [], [rows]]);
  const data = { r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] };
  const form = h("form", { method: "post", action: "/?_form=items.add", "data-ts-form": marker }, h("input", { name: "Name", value: "milk" }));
  const p = livePage([h("body", {}, text("c.0", [q, page0("1")], "one"), form), comment(`ts= ${JSON.stringify(data)}`)], { table, wrap, answer: () => undefined });
  withWindow(p.doc, "http://localhost/items");
  const resources = () => p.requests.filter((r) => String(r.url).includes("/_templstack/resource/"));
  await flush();
  await openWith(p.live[0], [rows]);
  form.dispatchEvent(new SubmitEvent(null));
  await flush();
  await frame(p.live[0], 9);
  submissions[0](200, { resources: [item("stayed")], live: [[rows, 9]] }, { "content-type": "application/json", "x-templstack-stay": "1", "x-templstack-resources": rows });
  await flush();
  assert.deepEqual([resources().length, p.doc.documentElement.querySelector("p").textContent], [0, "stayed"]);
  form.dispatchEvent(new SubmitEvent(null));
  await flush();
  await frame(p.live[0], 10);
  assert.equal(resources().length, 0);
  submissions[1](500, null, { "content-type": "text/plain" });
  await flush();
  assert.deepEqual(resources().map((r) => r.body), [[["1"]]]);
});

test("a malformed member live fails the call and lands nothing", async (t) => {
  const p = rowsPage(t);
  await flush();
  await openWith(p.live[0], [rows]);
  p.click();
  await flush();
  rode(p.calls()[0], 0);
  await flush();
  assert.deepEqual([p.resources().length, p.texts()[0]], [0, "one"]);
});

// Only the page's own cache joins the connection: a view check's scratch
// cache, whose requests do not go through the page's fetch, never does.
test("a cache that does not ask through the page's fetch never joins the connection", async () => {
  const doc = makeDocument(h("html", {}));
  withWindow(doc);
  const net = fakeFetch(() => undefined);
  const owner = createOwner(new Map());
  const root = doc.documentElement;
  const refuse = () => Promise.reject(new Error("no request"));
  resource(q, { owner, dev: false, loadFetch: net.fetch, resources: resourceCache(owner, root, refuse) });
  await flush();
  assert.equal(net.requests.length, 0);
  resource(q, { owner, dev: false, loadFetch: net.fetch, resources: resourceCache(owner, root, net.fetch) });
  await flush();
  assert.deepEqual(
    net.requests.map((r) => [String(r.url).endsWith("/_templstack/live"), r.body]),
    [[true, { shards: {}, resources: { [rows]: 0 } }]],
  );
  owner.dispose();
});
