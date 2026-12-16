// A layout's shard across a page swap (keep-layouts-on-navigation, layouts-
// stay-bounds): the frame digest covers what the server rendered, not what
// the instance shows since. An instance whose content was replaced since its
// frame was rendered takes the destination's rendered content, or asks
// again when the destination holds its placeholder; one that was not is
// left alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { layout, settle, setup, text } from "./navigateRegionFake.mjs";

const shardRequests = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/"));

// Scenario "Shard refreshed since the frame": the answer holds the
// instance rendered; it is put in place without a request.
test("a layout shard refreshed since its frame takes the destination's content", async (t) => {
  const s = await setup(t);
  layout.menu = "out"; // a sign-out, say: the refresh shows it
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "menu"), "signed out");
  layout.menu = "in"; // signed in again: the next pages render the menu so
  const asked = shardRequests(s).length;
  s.click("to/b");
  await settle();
  assert.equal(s.doc.querySelector("h1").textContent, "/b", "a page swap");
  assert.equal(text(s.doc, "menu"), "signed in", "the destination's content");
  assert.equal(shardRequests(s).length, asked, "no request");
});

// Scenario "Deferred shard loaded since the frame": the answer holds its
// placeholder; the instance asks again at once.
test("a deferred layout shard asks again after a page swap", async (t) => {
  const s = await setup(t, { deferMenu: true });
  assert.equal(text(s.doc, "menu"), "signed in", "loaded");
  layout.menu = "out"; // signed out by a form in the region, which redirects
  const asked = shardRequests(s).length;
  s.click("to/b");
  await settle();
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
  assert.equal(shardRequests(s).length, asked + 1, "one request");
  assert.equal(text(s.doc, "menu"), "signed out");
});

// Scenario "Shard untouched since the frame": nothing is asked, nothing
// bound again.
test("a layout shard not replaced since its frame is left alone", async (t) => {
  const s = await setup(t);
  const shown = s.doc.getElementById("menu");
  s.click("to/b");
  await settle();
  assert.equal(s.doc.querySelector("h1").textContent, "/b");
  assert.equal(s.doc.getElementById("menu"), shown, "the same node");
  assert.equal(shardRequests(s).length, 0);
});

const menuAnswer = (request, who) => request.respond(200, "text/html", `menu ${who}`, "", { "X-Templstack-Token": "SHARDTOKENSHARDTOKENSHARD2" });

// Scenario "Request in flight, destination rendered": the older answer
// never lands over the destination's content, and nothing more is asked.
test("a layout shard's request in flight across a page swap is aborted when the destination holds its content", async (t) => {
  const s = await setup(t, { holdShard: true });
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  const [old] = shardRequests(s);
  layout.menu = "out"; // signed out meanwhile: the destination renders so
  s.click("to/b");
  await settle();
  assert.equal(text(s.doc, "menu"), "signed out");
  menuAnswer(old, "in"); // the answer of the request before the sign-out
  await settle();
  assert.equal(text(s.doc, "menu"), "signed out", "the older answer does not land");
  assert.equal(shardRequests(s).length, 1, "no request more");
});

// Scenario "Request in flight, destination's placeholder": the older
// request is aborted and exactly one new one is sent.
test("a deferred layout shard still loading across a page swap asks again once", async (t) => {
  const s = await setup(t, { deferMenu: true, holdShard: true });
  const [old] = shardRequests(s);
  s.click("to/b");
  await settle();
  assert.ok(old.aborted, "the older request is aborted");
  assert.equal(shardRequests(s).length, 2, "one new request");
  layout.menu = "out";
  menuAnswer(shardRequests(s)[1], "out");
  await settle();
  assert.equal(text(s.doc, "menu"), "signed out");
});

// Scenario "Request fails after a page swap": what a body swap would have
// shown, the destination's placeholder, replaces the old content.
test("a layout shard whose request after a page swap fails shows the destination's placeholder", async (t) => {
  const s = await setup(t, { deferMenu: true });
  assert.equal(text(s.doc, "menu"), "signed in");
  layout.shardStatus = 500;
  const error = console.error;
  console.error = () => {};
  t.after(() => (console.error = error));
  s.click("to/b");
  await settle();
  assert.equal(text(s.doc, "menu"), "loading");
});

// Scenario "Visitor's values in a layout shard": the destination's content
// is shown at once, the typed value stays, and one request follows since it
// differs from the server's.
test("a value typed in a refreshed layout shard survives a page swap", async (t) => {
  const s = await setup(t, { menuInput: true });
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  const field = s.doc.getElementById("q");
  field.value = "typed";
  field.dispatch("input");
  await settle();
  const asked = shardRequests(s).length;
  s.click("to/b");
  await settle();
  assert.equal(s.doc.getElementById("q").value, "typed");
  assert.equal(shardRequests(s).length, asked + 1, "one follow-up request");
});

// Scenario "Content put in place announced": scripts hear of the new
// content as of a shard's answer.
test("a layout shard's content put in place by a page swap is announced", async (t) => {
  const s = await setup(t);
  s.doc.getElementById("refreshMenu").dispatch("click");
  await settle();
  const heard = [];
  s.doc.addEventListener("templstack:shard", (event) => heard.push([event.detail.name, event.detail.instance]));
  s.click("to/b");
  await settle();
  assert.deepEqual(heard, [["app.menu", "1"]]);
});
