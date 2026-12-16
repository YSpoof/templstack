// Optimistic layers and shards (add-optimistic): requirements "Optimistic
// values stay in the browser", "New content shows live layers", the
// refresh case of "How long an optimistic value shows", and an Effect
// function's run. The functions are the translator's output.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";

const shard = (name, instance, payload, ...content) => [comment(`ts# ${name} ${instance} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const shardWith = (words, name, instance, payload, ...content) => [comment(`ts# ${[name, instance, ...words].join(" ")} ${JSON.stringify(payload)}`), ...content, comment("/ts#")];
const reactive = (ref, payload, text) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), text, comment("/ts$")];
const isShardRequest = (r) => new URL(r.url).pathname.startsWith("/_templstack/shard/");
const shardRequests = (requests) => requests.filter(isShardRequest);

// bindPage binds doc and releases it after the test: the shard requests a
// run waits for are the document's, so a page left bound with a request
// never answered would hold the layers of the next tests.
const bindPage = (t, doc, fetch) => {
  const owner = start(doc, table, { fetch });
  t.after(() => owner.dispose());
  return owner;
};

// later is a promise the test resolves.
const later = () => Promise.withResolvers();
let gate = later();
let hold = later();

const table = {
  c: [
    // func() { q.SetOptimistic("go"); wait.Call() }: the run waits at gate.
    [(q) => async (e$, run$) => { q.optimistic("go", run$); await gate.promise; }, "s"],
    [(q) => q.get(), "s"],
    // func() { done.SetOptimistic(true); done.Set(toggle.Call()) }
    [(done, toggle) => async (e$, run$) => { done.optimistic(true, run$); done.set((await toggle.call())); }, "sp"],
    [(done) => String(done.get()), "s"],
    // func() { done.SetOptimistic(true); wait.Call(); list.Refresh() }
    [(done, list) => async (e$, run$) => { done.optimistic(true, run$); await gate.promise; list.refresh(); }, "sh"],
    // rx.Effect(q.Get(), func(v string) { saved.SetOptimistic(true); saved.Set(save.Call(v)) })
    [(q) => q.get(), "s"],
    [(saved, save) => async (v, run$) => { saved.optimistic(true, run$); saved.set((await save.call(v))); }, "sp"],
    [(q) => () => { q.set($.text(q.get()) + "!"); }, "s"],
    // func() { done.SetOptimistic(true); wait.Call(); list.Refresh(); hold.Call() }
    [(done, list) => async (e$, run$) => { done.optimistic(true, run$); await gate.promise; list.refresh(); await hold.promise; }, "sh"],
    // func() { status.SetOptimistic("saving"); q.Set("go") }
    [(status, q) => (e$, run$) => { status.optimistic("saving", run$); q.set("go"); }, "ss"],
    // func() { status.SetOptimistic("saving") }
    [(status) => (e$, run$) => { status.optimistic("saving", run$); }, "s"],
    // func() { done.SetOptimistic(true); list.Refresh(); done.Set(toggle.Call()) }
    [(done, list, toggle) => async (e$, run$) => { done.optimistic(true, run$); list.refresh(); done.set((await toggle.call())); }, "shp"],
    // rx.Effect(q.Get(), func(v string) { save.Call(v) })
    [(save) => async (v, run$) => { (await save.call(v)); }, "p"],
  ],
};

// Scenarios "Layer on an argument" and "Request during a layer".
test("a layer on a shard argument sends no request; requests carry the value", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const q = [0, "t", "g"];
  const guess = h("button", on("click", "c.0", [q]));
  const type = h("button", on("click", "c.7", [q]));
  const doc = makeDocument(guess, type, h("span", {}, reactive("c.1", [q], "g")), shard("hello.results", "1", [q]));
  bindPage(t, doc, fetch);
  guess.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "go");
  assert.equal(shardRequests(requests).length, 0);
  type.dispatch("click"); // q.Set(q.Get() + "!"): reads the layer, writes the value
  await settle();
  assert.equal(shardRequests(requests).length, 1);
  assert.deepEqual(requests[0].body.args, [[0, "t", "go!"]]);
  gate.resolve();
  gate = later();
});

// Scenario "Refresh caused by the call".
test("a layer shows until the shard its call refreshed has its new content", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const done = [0, "b", false];
  const click = h("button", on("click", "c.2", [done, "todos.toggle"]));
  const doc = makeDocument(click, h("span", {}, reactive("c.3", [done], "false")), shard("todos.list", "1", [], "old"));
  doc.fragments.set("new", () => ["new"]);
  bindPage(t, doc, fetch);
  click.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "trueold");
  requests[0].respond(200, "application/json", '["b",true]', "", { "X-Templstack-Refresh": "todos.list" });
  await settle();
  assert.equal(shardRequests(requests).length, 1);
  assert.equal(doc.textContent, "trueold");
  shardRequests(requests)[0].respond(200, "text/html", "new");
  await settle();
  assert.equal(doc.textContent, "truenew");
});

test("a failed call's layer waits for the shard requests of that moment, then shows the old value", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const done = [0, "b", false];
  const click = h("button", on("click", "c.2", [done, "todos.toggle"]));
  const refresh = h("button", on("click", "c.4", [[1, "b", false], "todos.list"]));
  const doc = makeDocument(click, h("span", {}, reactive("c.3", [done], "false")), refresh, shard("todos.list", "1", [], "old"));
  doc.fragments.set("new", () => ["new"]);
  bindPage(t, doc, fetch);
  click.dispatch("click");
  refresh.dispatch("click");
  gate.resolve(); // the second handler refreshes the list
  gate = later();
  await settle();
  assert.equal(shardRequests(requests).length, 1);
  requests[0].respond(500, "text/plain", "");
  await settle();
  assert.equal(doc.textContent, "trueold", "the list's request is pending");
  shardRequests(requests)[0].respond(200, "text/html", "new");
  await settle();
  assert.equal(doc.textContent, "falsenew");
});

// Scenario "Refresh lands before the run ends", and "Server value under a
// layer".
test("new content shows a live layer, and a server value goes under it without a follow-up request", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const done = ["1:0", "b", false];
  const click = h("button", on("click", "c.8", [done, "todos.list"]));
  const doc = makeDocument(shard("todos.list", "1", [], click, h("span", {}, reactive("c.3", [done], "false"))));
  const content = (value) => () => [h("button", on("click", "c.8", [["1:0", "b", value], "todos.list"])), h("span", {}, reactive("c.3", [["1:0", "b", value]], String(value)))];
  doc.fragments.set("rendered false", content(false));
  doc.fragments.set("rendered true", content(true));
  const { signals } = bindPage(t, doc, fetch);
  const s = signals.get(JSON.stringify("1:0"));
  click.dispatch("click");
  gate.resolve();
  gate = later();
  await settle();
  assert.equal(shardRequests(requests).length, 1);
  shardRequests(requests)[0].respond(200, "text/html", "rendered false");
  await settle();
  assert.equal(doc.textContent, "true", "new content shows the layer");
  assert.equal(shardRequests(requests).length, 1, "no follow-up request");
  // A second refresh, still under the layer of a new run, brings true.
  doc.querySelector("button").dispatch("click");
  gate.resolve();
  gate = later();
  await settle();
  shardRequests(requests)[1].respond(200, "text/html", "rendered true");
  await settle();
  assert.equal(s.value(), true);
  assert.equal(shardRequests(requests).length, 2);
  hold.resolve();
  hold = later();
  await settle();
  assert.equal(doc.textContent, "true", "the value the server brought");
});

// Requirement "Runs": an Effect function's run.
test("an Effect function's layer shows while its call is under way", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const q = [0, "t", "a"];
  const saved = [1, "b", false];
  const type = h("button", on("click", "c.7", [q]));
  const doc = makeDocument(type, comment(`ts! c.5 c.6 ${JSON.stringify([[q], [saved, "save"]])}`), h("span", {}, reactive("c.3", [saved], "false")));
  bindPage(t, doc, fetch);
  type.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "true");
  requests[0].respond(200, "application/json", '["b",false]');
  await settle();
  assert.equal(doc.textContent, "false");
});

// typedPage binds a button whose run layers status (signal 1) and writes q
// (signal 0), an argument of a shard with words, and a text of status.
const typedPage = (t, words, fallback = []) => {
  const { fetch, requests } = fakeFetch(null);
  const q = [0, "t", ""];
  const status = [1, "t", "idle"];
  const click = h("button", on("click", "c.9", [status, q]));
  const doc = makeDocument(click, h("span", {}, reactive("c.1", [status], "idle")), shardWith(words, "search", "1", [q], ...fallback));
  doc.fragments.set("found", () => ["found"]);
  bindPage(t, doc, fetch);
  return { click: () => click.dispatch("click"), doc, requests };
};

// Scenario "Debounced shard".
test("a layer waits for a debounced shard's delay and the request after it", async (t) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.after(() => mock.timers.reset());
  const { click, doc, requests } = typedPage(t, ["debounce=300"]);
  click();
  await settle();
  assert.equal(doc.textContent, "saving");
  mock.timers.tick(300);
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(doc.textContent, "saving");
  requests[0].respond(200, "text/html", "found");
  await settle();
  assert.equal(doc.textContent, "idlefound");
});

// Scenario "Lazy shard not loaded".
test("a layer does not wait for a lazy shard that has not loaded", async (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  t.after(() => delete globalThis.IntersectionObserver);
  const { click, doc, requests } = typedPage(t, ["lazy"], [h("div", {}, "...")]);
  click();
  await settle();
  assert.equal(requests.length, 0);
  assert.equal(doc.textContent, "idle...");
});

// A poll under way when the run ends is waited for; a later poll is not.
test("a layer waits for a poll under way, not for the next poll", async (t) => {
  mock.timers.enable({ apis: ["setTimeout"] });
  t.mock.method(Math, "random", () => 0);
  t.after(() => mock.timers.reset());
  const { fetch, requests } = fakeFetch(null);
  const status = [0, "t", "idle"];
  const click = h("button", on("click", "c.10", [status]));
  const doc = makeDocument(click, h("span", {}, reactive("c.1", [status], "idle")), shardWith(["every=5000"], "stats", "1", []));
  doc.fragments.set("polled", () => []);
  bindPage(t, doc, fetch);
  mock.timers.tick(5000);
  await settle();
  assert.equal(requests.length, 1, "a poll under way");
  click.dispatch("click");
  await settle();
  assert.equal(doc.textContent, "saving");
  requests[0].respond(200, "text/html", "polled");
  await settle();
  assert.equal(doc.textContent, "idle");
  // Between polls: nothing pending, the next poll is not waited for.
  click.dispatch("click");
  await settle();
  await settle();
  assert.equal(doc.textContent, "idle");
  mock.timers.tick(5000);
  await settle();
  assert.equal(requests.length, 2, "the next poll");
  requests[1].respond(200, "text/html", "polled");
});

// A call that fails while the refresh its handler asked for is pending.
test("a failed call's layer waits for the refresh its own handler asked for", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const done = [0, "b", false];
  const click = h("button", on("click", "c.11", [done, "todos.list", "todos.toggle"]));
  const doc = makeDocument(click, h("span", {}, reactive("c.3", [done], "false")), shard("todos.list", "1", [], "old"));
  doc.fragments.set("new", () => ["new"]);
  bindPage(t, doc, fetch);
  click.dispatch("click");
  await settle();
  const call = requests.find((r) => !isShardRequest(r));
  call.respond(500, "text/plain", "");
  await settle();
  assert.equal(doc.textContent, "trueold");
  shardRequests(requests)[0].respond(200, "text/html", "new");
  await settle();
  assert.equal(doc.textContent, "falsenew");
});

// Pinned in docs/reactivity.md: an effect that saves a layered signal sees,
// and sends, the guess.
test("an effect that saves a layered signal sends the guess", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const q = [0, "t", "g"];
  const guess = h("button", on("click", "c.0", [q]));
  const doc = makeDocument(guess, comment(`ts! c.5 c.12 ${JSON.stringify([[q], ["save"]])}`));
  bindPage(t, doc, fetch);
  guess.dispatch("click");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(requests[0].body, ["go"]);
  gate.resolve();
  gate = later();
});

// A handler whose part of the page is released while its call is under
// way goes on (handler-runs-to-its-end): it writes the answer, and its layer
// ends after that write, so the page goes from the guess to the answer.
test("a run whose part of the page is released writes its answer, and its layer ends after it", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch(null);
  const done = [0, "b", false];
  const content = () => [h("button", on("click", "c.2", [done, "todos.toggle"])), h("span", {}, reactive("c.3", [done], "false"))];
  const doc = makeDocument(shard("todos.list", "1", [], ...content()), h("button", on("click", "c.4", [[1, "b", false], "todos.list"])));
  doc.fragments.set("again", content);
  const { signals } = bindPage(t, doc, fetch);
  const s = signals.get("0");
  doc.querySelector("button").dispatch("click");
  await settle();
  assert.equal(s.get(), true);
  doc.querySelectorAll("button")[1].dispatch("click"); // refreshes the list
  gate.resolve();
  gate = later();
  await settle();
  shardRequests(requests)[0].respond(200, "text/html", "again");
  await settle();
  assert.equal(doc.textContent, "true", "the new content shows the live layer");
  requests.find((r) => !isShardRequest(r)).respond(200, "application/json", '["b",true]');
  await settle();
  await settle();
  assert.deepEqual([s.value(), s.get(), doc.textContent], [true, true, "true"]);
});

// Navigation in place releases the page: its call is aborted, its run ends
// and its layer goes; the next page has its own signals.
test("a page released by navigation in place takes its live run's layer with it", async (t) => {
  captureErrors(t);
  const { fetch } = fakeFetch(null);
  const done = [0, "b", false];
  const page = () => makeDocument(h("button", on("click", "c.2", [done, "todos.toggle"])), h("span", {}, reactive("c.3", [done], "false")));
  const first = page();
  const owner = start(first, table, { fetch });
  const s = owner.signals.get("0");
  first.querySelector("button").dispatch("click");
  await settle();
  assert.equal(s.get(), true);
  owner.dispose();
  const second = page();
  bindPage(t, second, fetch);
  await settle();
  await settle();
  assert.equal(s.get(), false, "the old page's layer ended");
  assert.equal(second.textContent, "false");
});
