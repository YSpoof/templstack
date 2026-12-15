// Holding a shard's update (add-shard-hold): templstack:beforeshard before
// an answer that changes the page is applied, and detail.hold(promise),
// which delays the update until the promises settled or 5 seconds passed.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { flush, livePage, opened, shard, tick, withTimers } from "./liveFake.mjs";
import { holdLimit } from "../shardHold.js";

const html = (text, headers = {}) => [200, "text/html; charset=utf-8", text, "", headers];

const probe = {};
const table = {
  a: [
    [(s) => ((probe.shard = s), s.pending() ? "busy" : "idle"), "h"], // a.0: the shard's state
    [(list) => () => { list.refresh(); }, "h"], // a.1: a refresh
    [(add) => async () => { await add.call(); }, "p"], // a.2: a procedure call
  ],
};

// holdPage binds shard "search" of signal 0 whose content is <p>old</p>,
// and the text of its state before it; every request waits for its answer.
// log records the framework's events: ["before", instance, text] and
// ["shard", instance, text], text the document's when the event came.
const holdPage = ({ dev = false, nodes = null } = {}) => {
  const { fetch, requests } = fakeFetch(() => null);
  const doc = makeDocument(reactive("a.0", ["search"], "idle"), ...(nodes ?? shard("search", "1", [], [[0, "t", ""]], h("p", {}, "old"))));
  for (const text of ["new", "newer"]) doc.fragments.set(`<${text}>`, () => [h("p", {}, text)]);
  const log = [];
  doc.addEventListener("templstack:beforeshard", (e) => log.push(["before", e.detail.instance, doc.textContent]));
  doc.addEventListener("templstack:shard", (e) => log.push(["shard", e.detail.instance, doc.textContent]));
  const owner = start(doc, table, { fetch, dev });
  return { doc, owner, requests, log, query: owner.signals.get("0") };
};

// holding makes every templstack:beforeshard of doc hold what make returns.
const holding = (doc, make) => doc.addEventListener("templstack:beforeshard", (e) => e.detail.hold(make(e)));

// changed sends a request of the page's shard and answers it with text.
const changed = async (page, value, text, headers = {}) => {
  page.query.set(value);
  await flush();
  page.requests.at(-1).respond(...html(text, headers));
  await flush();
};

test("without a hold the answer is applied in the task of the event", async () => {
  for (const hold of [false, true]) {
    const page = holdPage();
    page.doc.addEventListener("templstack:beforeshard", (e) => {
      if (hold) e.detail.hold(42); // not thenable: ignored
      queueMicrotask(() => page.log.push(["microtask"]));
    });
    await changed(page, "go", "<new>");
    assert.deepEqual(
      page.log.map(([type]) => type),
      ["before", "shard", "microtask"],
      "the microtask queued in the listener runs after the update",
    );
    assert.equal(page.log[0][2], "busyold", "the event comes before anything changed");
  }
});

test("a listener that holds nothing costs no microtask", async () => {
  const counts = [];
  for (const listen of [false, true]) {
    const page = holdPage();
    if (listen) page.doc.addEventListener("templstack:beforeshard", () => {});
    page.query.set("go");
    await flush();
    page.requests[0].respond(...html("<new>"));
    let n = 0;
    while (!page.log.some(([type]) => type === "shard")) {
      await null;
      n++;
    }
    counts.push(n);
  }
  assert.equal(counts[0], counts[1]);
});

test("one hold delays the update, which stays pending, until its promise settles", async () => {
  const page = holdPage();
  const wait = Promise.withResolvers();
  holding(page.doc, () => wait.promise);
  await changed(page, "go", "<new>");
  assert.deepEqual(page.log, [["before", "1", "busyold"]]);
  assert.equal(page.doc.textContent, "busyold");
  assert.equal(probe.shard.pending(), true);
  wait.resolve();
  await flush();
  assert.deepEqual(page.log.at(-1), ["shard", "1", "busynew"]);
  await flush();
  assert.equal(page.doc.textContent, "idlenew");
  assert.equal(probe.shard.pending(), false);
});

test("two holds wait for both; a rejected one releases as a fulfilled one", async (t) => {
  const errors = captureErrors(t);
  const page = holdPage();
  const failures = [];
  page.doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const first = Promise.withResolvers();
  const second = Promise.withResolvers();
  holding(page.doc, () => first.promise);
  holding(page.doc, () => second.promise);
  await changed(page, "go", "<new>");
  first.reject(new Error("the listener's own"));
  await flush();
  assert.equal(page.doc.textContent, "busyold", "the second still holds");
  second.resolve();
  await flush();
  assert.equal(page.doc.textContent, "idlenew");
  assert.equal(probe.shard.failed(), "");
  assert.deepEqual(failures, []);
  assert.deepEqual(errors, []);
});

test("a hold that never settles delays the update by 5 seconds at most", async (t) => {
  withTimers(t);
  const page = holdPage();
  holding(page.doc, () => Promise.withResolvers().promise);
  await changed(page, "go", "<new>");
  assert.equal(holdLimit, 5000);
  await tick(holdLimit - 1);
  assert.equal(page.doc.textContent, "busyold");
  await tick(1);
  assert.equal(page.doc.textContent, "idlenew");
});

test("a newer request drops the held answer; the newer answer has its own event", async () => {
  const page = holdPage();
  const wait = Promise.withResolvers();
  holding(page.doc, () => wait.promise);
  await changed(page, "go", "<new>");
  await changed(page, "gox", "<newer>");
  assert.deepEqual(page.log, [
    ["before", "1", "busyold"],
    ["before", "1", "busyold"],
  ]);
  assert.equal(probe.shard.pending(), true, "the newer answer is held too");
  wait.resolve();
  await flush();
  assert.deepEqual(page.log.slice(2), [["shard", "1", "busynewer"]], "the dropped answer was never applied");
  assert.equal(page.doc.textContent, "idlenewer");
});

test("an unchanged answer dispatches no templstack:beforeshard", async () => {
  const page = holdPage();
  await changed(page, "go", "<new>");
  assert.deepEqual(page.log.map(([type]) => type), ["before", "shard"]);
  // Equal content: applied, without an event before; it carries a digest.
  await changed(page, "gox", "<new>", { "X-Templstack-Digest": "313ddeHg4_7i60xNehYPJg" });
  assert.deepEqual(page.log.map(([type]) => type), ["before", "shard", "shard"]);
  // 204 with the digest sent: nothing.
  probe.shard.refresh();
  await flush();
  const digest = page.requests.at(-1).init.headers["X-Templstack-Digest"];
  assert.equal(digest, "313ddeHg4_7i60xNehYPJg");
  page.requests.at(-1).respond(204, "", "", "", { "X-Templstack-Digest": digest, "X-Templstack-Token": null });
  await flush();
  assert.equal(page.log.length, 3);
});

test("a held update of an instance that left the page is dropped without an error", async (t) => {
  const errors = captureErrors(t);
  // The page left: its owner released.
  const left = holdPage();
  const wait = Promise.withResolvers();
  holding(left.doc, () => wait.promise);
  await changed(left, "go", "<new>");
  left.owner.dispose();
  wait.resolve();
  await flush();
  assert.equal(left.doc.textContent, "busyold");
  assert.deepEqual(left.log.map(([type]) => type), ["before"]);

  // The parent rendered again: the inner instance was released.
  const nested = holdPage({ nodes: shard("outer", "1", [], [[0, "t", ""]], ...shard("search", "2", [], [[1, "t", ""]], h("p", {}, "old"))) });
  nested.doc.fragments.set("<outer>", () => [h("p", {}, "outer")]);
  const inner = Promise.withResolvers();
  nested.doc.addEventListener("templstack:beforeshard", (e) => e.detail.name === "search" && e.detail.hold(inner.promise));
  nested.owner.signals.get("1").set("go");
  await flush();
  nested.requests[0].respond(...html("<new>"));
  await flush();
  await changed(nested, "go", "<outer>");
  inner.resolve();
  await flush();
  assert.deepEqual(
    nested.log.map(([type, instance]) => [type, instance]),
    [
      ["before", "2"],
      ["before", "1"],
      ["shard", "1"],
    ],
  );
  assert.equal(nested.doc.textContent, "idleouter");
  assert.deepEqual(errors, []);
});

test("hold after dispatch does nothing and is reported once in development", async (t) => {
  const errors = captureErrors(t);
  const page = holdPage({ dev: true });
  let late = null;
  page.doc.addEventListener("templstack:beforeshard", (e) => (late = e.detail.hold));
  await changed(page, "go", "<new>");
  late(Promise.withResolvers().promise);
  late(Promise.withResolvers().promise);
  await changed(page, "gox", "<newer>");
  assert.equal(page.doc.textContent, "idlenewer", "nothing waits");
  late(Promise.withResolvers().promise);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /hold\(\) called after templstack:beforeshard/);
});

// Each cause of a shard update dispatches the event, before any node of the
// shard changed, and the update waits for the hold.
test("every cause of a shard update dispatches templstack:beforeshard and can be held", async (t) => {
  const isShard = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
  const refreshing = () => [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "list" }];
  const click = (page) => page.doc.querySelector("button").dispatch("click");
  const cases = [
    ["refresh", [], [], [h("button", { ...on("click", "a.1", ["list"]) })], click],
    ["signal argument", [], [[0, "t", ""]], [], (page) => page.owner.signals.get("0").set("go")],
    ["poll", ["every=2000"], [], [], () => tick(2000)],
    ["live frame", ["live=7"], [], [], async (page) => {
      await opened(page.live[0], ["list"]);
      page.live[0].send('["refresh","list",8]\n');
    }],
    ["procedure's refresh header", [], [], [h("button", { ...on("click", "a.2", ["add"]) })], click],
    ["lazy load", ["lazy"], [], [], () => {}],
    ["deferred load", ["defer"], [], [], () => {}],
  ];
  withTimers(t);
  for (const [cause, words, payload, more, act] of cases) {
    const wait = Promise.withResolvers();
    const seen = [];
    const page = livePage([...more, ...shard("list", "1", words, payload, "old")], {
      table,
      answer: (r) => (isShard(r) ? [200, "text/html", "<p>new</p>"] : refreshing()),
    });
    // A load is under way already; its answer comes after this.
    page.doc.addEventListener("templstack:beforeshard", (e) => {
      seen.push([e.detail.name, e.detail.instance, page.doc.textContent]);
      e.detail.hold(wait.promise);
    });
    await flush();
    await act(page);
    await flush();
    assert.deepEqual(seen, [["list", "1", "old"]], cause);
    assert.equal(page.doc.textContent, "old", `${cause}: held`);
    wait.resolve();
    await flush();
    assert.equal(page.doc.textContent, "new", `${cause}: applied`);
    page.owner.dispose();
    mock.timers.reset();
    mock.timers.enable({ apis: ["setTimeout"] });
  }
});

test("a page's first render dispatches no templstack:beforeshard", () => {
  const doc = makeDocument(...shard("list", "1", [], [], h("p", {}, "old")));
  const seen = [];
  doc.addEventListener("templstack:beforeshard", () => seen.push(true));
  start(doc, table, { fetch: fakeFetch(() => null).fetch });
  assert.deepEqual(seen, []);
});
