// Resources asked for again (add-resources): Refresh() in a handler, the
// X-Templstack-Resources header of a procedure's or a form's answer, the
// entries a mutation drops, a shard answer's results, and the table's.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { createOwner, effect } from "../reactive.js";
import { resource, resourceCache } from "../resource.js";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, response } from "./formFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { captureErrors } from "./testStart.mjs";
import { button, click, item, page0, posts, resourcePage, respond, text } from "./resourceFake.mjs";
import "./fakeDomExtra.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach(); // a request left unanswered ends with its page

const stats = "site.stats";

// shown is a page that shows posts at page (from the table at 1, 2 and 3)
// and stats, with buttons: next page, posts.Refresh(), a call of app.add.
const shown = (t) => {
  const p0 = page0();
  const data = { r: [[posts, ["1"], "t", "one"], [posts, ["2"], "t", "two"], [posts, ["3"], "t", "three"], [stats, [], "t", "s"]] };
  return resourcePage(t, () => [text("c.0", [posts, p0], "one"), text("c.11", [stats], "s"), button("c.13", [p0]), button("c.5", [posts]), button("c.9", ["app.add"])], data);
};

test("Refresh asks again for the sets the page shows, in one request, and drops the others", async (t) => {
  const p = shown(t);
  click(p, 1);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["1"]]], "2 and 3 dropped");
  respond(p.resources()[0], item("ONE"));
  await flush();
  assert.equal(p.texts()[0], "ONE");
  click(p);
  await flush();
  assert.deepEqual(p.resources().at(-1).body, [["2"]], "a dropped set is asked for again");
  assert.deepEqual(p.errors, []);
});

// call clicks the procedure button and returns its request.
const call = async (p) => {
  click(p, 2);
  await flush();
  return p.requests.filter((r) => String(r.url).includes("/_templstack/call/")).at(-1);
};

test("a call drops what nothing shows when it is sent; its header asks again once per name", async (t) => {
  const p = shown(t);
  const request = await call(p);
  assert.equal(p.resources().length, 0, "nothing asked while the call is under way");
  request.respond(200, "application/json", '["t",""]', "", { "X-Templstack-Resources": `${posts}, ${stats}` });
  await flush();
  assert.deepEqual(p.resources().map((r) => [r.url.split("/").at(-1), r.body]), [[posts, [["1"]]], [stats, [[]]]]);
  respond(p.resources()[0], item("ONE"));
  respond(p.resources()[1], item("S"));
  await flush();
  assert.deepEqual(p.texts(), ["ONE", "S"]);
  click(p);
  await flush();
  assert.deepEqual(p.resources().at(-1).body, [["2"]], "2 was dropped when the call was sent");
  assert.deepEqual(p.errors, []);
});

test("a call that names no resource asks nothing; a refresh of the page wins over the header", async (t) => {
  const refreshed = [];
  $.navigateWith({ go: async () => true, refresh: async () => refreshed.push(1) });
  t.after(() => $.navigateWith(null));
  const p = shown(t);
  (await call(p)).respond(200, "application/json", '["t",""]');
  await flush();
  assert.equal(p.resources().length, 0);
  click(p);
  await flush();
  assert.deepEqual(p.resources().map((r) => r.body), [[["2"]]], "the call dropped 2, which nothing showed");
  (await call(p)).respond(200, "application/json", '["t",""]', "", { "X-Templstack-Resources": posts, "X-Templstack-Refresh-Page": "1" });
  await flush();
  assert.deepEqual([p.resources().length, refreshed], [1, [1]]);
});

test("a call answered with a redirect or a failure asks nothing", async (t) => {
  $.navigateWith({ go: async () => true });
  t.after(() => $.navigateWith(null));
  const p = shown(t);
  (await call(p)).respond(204, "", "", "", { "X-Templstack-Redirect": "/done", "X-Templstack-Resources": posts });
  await flush();
  (await call(p)).respond(500, "text/plain", "x", "", { "X-Templstack-Resources": posts });
  await flush();
  assert.equal(p.resources().length, 0);
});

// items answers a request of formPage with status 200 and items.
const items = (request, ...list) => request.respond(200, {}, JSON.stringify(list));

// formPage binds form "add" with a context whose cache shows posts at 1
// and holds 2, which nothing shows.
const formPage = (t) => {
  const original = globalThis.FormData;
  globalThis.FormData = FakeFormData;
  t.after(() => {
    globalThis.FormData = original;
  });
  captureErrors(t);
  const el = h("form", { method: "post", "data-ts-form": '["add"]' }, h("input", { name: "Name", value: "" }));
  const doc = makeDocument(h("html", {}, h("body", {}, el)));
  const view = withWindow(doc, "http://localhost/items");
  const requests = [];
  const fetch = (url, init) => {
    const { promise, resolve } = Promise.withResolvers();
    requests.push({ url: String(url), body: init.body, respond: (...args) => resolve(response(...args)) });
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, view, fetch, root: doc, resources: resourceCache(owner, doc, fetch) };
  const q = resource(posts, ctx);
  const page = { n: 1n };
  const shownValues = [];
  owner.onDispose(effect(() => shownValues.push(q.get(page.n))));
  return { ctx, el, q, page, requests, shownValues, owner };
};

test("a form's stay answer asks again for the named resources; its submission dropped the others", async (t) => {
  const f = formPage(t);
  form(["add", {}], f.ctx);
  bindForm(f.el, '["add"]', f.ctx);
  await flush();
  items(f.requests[0], item("one")); // the first read of 1
  await flush();
  assert.deepEqual(f.shownValues, ["one"]);
  // 2 is cached, then nothing shows it.
  f.q.fetch({ timers: { owner: f.owner } }, 2n);
  await flush();
  items(f.requests[1], item("two"));
  await flush();
  const submit = async (headers) => {
    f.el.dispatchEvent(new SubmitEvent());
    await flush();
    f.requests.at(-1).respond(204, { "X-Templstack-Stay": "1", ...headers });
    await flush();
  };
  await submit({});
  assert.equal(f.requests.length, 3, "a stay without the header asks nothing");
  // 2 was dropped when the form was sent: a handler's read asks for it again.
  f.q.fetch({ timers: { owner: f.owner } }, 2n);
  await flush();
  assert.deepEqual(JSON.parse(f.requests[3].body), [["2"]]);
  items(f.requests[3], item("two"));
  await flush();
  await submit({ "X-Templstack-Resources": posts });
  assert.deepEqual(f.requests.slice(5).map((r) => [r.url.split("/").at(-1), JSON.parse(r.body)]), [[posts, [["1"]]]]);
  items(f.requests[5], item("ONE"));
  await flush();
  assert.deepEqual(f.shownValues, ["one", "ONE"]);
});

test("a shard answer's results overwrite the cache: its readers outside render again, its content binds with no request", async (t) => {
  const p0 = page0();
  const inside = () => [text("c.0", [posts, p0], "fresh")];
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), comment(`ts# part 1 ${JSON.stringify([[5, "t", "a"]])}`), text("c.0", [posts, p0], "one"), comment("/ts#")], { r: [[posts, ["1"], "t", "one"]] });
  const answer = [...inside(), comment(`ts= ${JSON.stringify({ r: [[posts, ["1"], "t", "fresh"]] })}`)];
  p.doc.fragments.set("again", () => answer);
  p.owner.signals.get("5").set("b");
  await flush();
  const shard = p.requests.find((r) => String(r.url).includes("/_templstack/shard/"));
  shard.respond(200, "text/html", "again");
  await flush();
  assert.deepEqual([p.texts(), p.resources().length, p.errors], [["fresh", "fresh"], 0, []]);
});

test("a table entry whose value does not decode is reported and skipped; the others fill the cache", async (t) => {
  const p0 = page0();
  const data = { r: [[stats, [], "i", "x"], [posts, ["1"], "t", "one"]] };
  const p = resourcePage(t, () => [text("c.0", [posts, p0], "one"), text("c.11", [stats], "s")], data);
  await flush();
  assert.deepEqual(p.resources().map((r) => [r.url.split("/").at(-1), r.body]), [[stats, [[]]]]);
  assert.equal(p.errors.length, 1);
  assert.match(p.errors[0][0], /result of resource site.stats in the signal table skipped/);
});

// A refresh covers the argument changes of its own turn, as a shard's does
// (shard.refreshTurn.test.mjs): the debounced want of the new set goes out
// with the refresh, once, and nothing follows after the delay.
for (const [order, ref] of [
  ["a change, then Refresh()", "c.24"],
  ["Refresh(), then a change", "c.25"],
]) {
  test(`a debounced resource sends ${order} of one turn once`, async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const p0 = page0();
    const entry = [posts, "debounce=300"];
    const p = resourcePage(t, () => [text("c.0", [entry, p0], "first"), button(ref, [entry, p0])], { r: [[posts, ["1"], "t", "first"]] });
    click(p);
    await flush();
    assert.deepEqual(p.resources().map((r) => r.body), [[["2"]]], "the new set at once");
    respond(p.resources()[0], item("second"));
    await flush();
    t.mock.timers.tick(1000);
    await flush();
    assert.deepEqual([p.resources().length, p.texts()], [1, ["second"]]);
  });
}
