// Navigations the browser renders (design-views-navigate.md section 2): a
// navigation in place to a page whose view module is loaded sends the page
// data request with the frame and visitor on screen, renders the view into
// the empty region of the server's frame document and shows it by today's
// region swap, bound as a server's region: handlers, Class toggles, a
// State with Bind, a block over a resource, signals "0:N" in the registry,
// the old region released. templstack:navigate says who rendered the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { regionOf } from "../region.js";
import { h } from "./fakeDom.mjs";
import { log, settle, setup, text, viewFile, viewRegion } from "./navigateViewFake.mjs";


const pageRequest = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).at(-1);
const items = (s) => s.doc.getElementById("viewList").childNodes.filter((n) => n.nodeType === 1).map((n) => n.textContent);
const press = (s, id) => s.doc.getElementById(id).dispatch("click");

// withClipboard makes navigator.clipboard.writeText wait for the test.
const withClipboard = (t) => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "navigator");
  const clipboard = Promise.withResolvers();
  Object.defineProperty(globalThis, "navigator", { value: { clipboard: { writeText: () => clipboard.promise } }, configurable: true, writable: true });
  t.after(() => {
    if (original) Object.defineProperty(globalThis, "navigator", original);
    else delete globalThis.navigator;
  });
  return clipboard;
};

test("a view navigation sends one page data request with the reads, the frame and the visitor on screen", async (t) => {
  const s = await setup(t);
  s.click("to/a");
  await settle();
  assert.deepEqual(s.methods(), ["POST /a"]);
  const { init, body } = pageRequest(s);
  assert.deepEqual(body, [["posts.list", ["a"]]]);
  assert.deepEqual(init.headers, {
    "X-Templstack-Navigate": "1",
    "Content-Type": "application/json",
    "X-Templstack-Request": "1",
    "X-Templstack-Data": "1",
    "X-Templstack-Frame": "frame1",
    "X-Templstack-Visitor": "",
    "X-Templstack-Page": "build1",
  });
  assert.equal(init.redirect, "manual");
  assert.deepEqual([s.swaps.at(-1), s.renders], [["/a", "page"], ["browser"]]);
});

test("the region the view rendered is shown and bound: a handler, a Class toggle, a State with Bind, a block over a resource", async (t) => {
  const s = await setup(t);
  s.click("to/a");
  await settle();
  assert.deepEqual([text(s.doc, "viewHeading"), text(s.doc, "viewCount"), items(s)], ["a", "0", ["a1", "a2"]]);
  assert.equal(s.doc.getElementById("regionText"), null); // the server's region is gone
  press(s, "viewInc");
  press(s, "viewToggle");
  const input = s.doc.getElementById("viewInput");
  input.value = "typed";
  input.dispatch("input");
  await settle();
  assert.deepEqual([text(s.doc, "viewCount"), s.doc.getElementById("viewToggled").getAttribute("class"), text(s.doc, "viewEcho")], ["1", "on", "typed"]);
  // The layout stays bound.
  press(s, "inc");
  await settle();
  assert.equal(text(s.doc, "count"), "1");
});

test("the view's signals are the region's identities 0:N in the registry; the old region's owner is disposed and its scope dropped", async (t) => {
  const s = await setup(t);
  const registry = s.current.owner.signals;
  const old = regionOf(s.doc);
  const serverSignal = registry.get('"0:0"');
  assert.ok(serverSignal !== undefined);
  s.click("to/a");
  await settle();
  assert.equal(old.owner.disposed, true);
  const scoped = [...registry.keys()].filter((key) => key.startsWith('"0:'));
  assert.deepEqual(scoped, ['"0:0"', '"0:1"', '"0:2"']);
  assert.notEqual(registry.get('"0:0"'), serverSignal);
  press(s, "viewInc");
  await settle();
  assert.equal(registry.get('"0:0"').get(), 1n);
  assert.notEqual(regionOf(s.doc).owner, old.owner);
});

test("a view navigation after a view navigation replaces the rendered region; its handler's run ends with it", async (t) => {
  const clipboard = withClipboard(t);
  const s = await setup(t);
  s.click("to/a");
  await settle();
  const first = regionOf(s.doc).owner;
  press(s, "viewCopy");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading"), items(s)], [["POST /a", "POST /b"], ["browser", "browser"], "b", ["b1", "b2"]]);
  assert.equal(first.disposed, true);
  clipboard.resolve();
  await settle();
  assert.deepEqual(log.filter((line) => line === "copied"), []);
});

test("a handler's run of a rendered region goes on while the region stays", async (t) => {
  const clipboard = withClipboard(t);
  const s = await setup(t);
  s.click("to/a");
  await settle();
  press(s, "viewCopy");
  await settle();
  clipboard.resolve();
  await settle();
  assert.deepEqual(log.filter((line) => line === "copied"), ["copied"]);
});

test("a procedure of a rendered region calls the server", async (t) => {
  const s = await setup(t, { holdCalls: true });
  s.click("to/a");
  await settle();
  press(s, "viewSave");
  await settle();
  assert.ok(s.requests.some((r) => String(r.url).endsWith("/_templstack/call/app.save")));
});

test("a frame that differs is answered with the full page in the same request: render server; the route stays the browser's", async (t) => {
  const s = await setup(t);
  s.click("to/c"); // another layout
  await settle();
  s.click("to/a"); // back to the first
  await settle();
  assert.deepEqual([s.methods(), s.swaps.slice(-2), s.renders], [["POST /c", "POST /a"], [["/c", "body"], ["/a", "body"]], ["server", "server"]]);
  assert.equal(text(s.doc, "regionText"), "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods().at(-1), s.renders.at(-1)], ["POST /b", "browser"]);
  s.click("to/bz"); // a change of URL state alone
  await settle();
  assert.deepEqual([s.swaps.at(-1)[1], s.renders.at(-1)], ["none", "none"]);
});

test("with the view on the frame of another layout the frame document is no region swap: one server navigation of the same URL, the route marked, the render released", async (t) => {
  const s = await setup(t, { post: (path) => [200, "text/html", `view /c${path}`, "", { "X-Templstack-View": "1" }] });
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.swaps.at(-1), s.renders], [["POST /a", "GET /a"], ["/a", "page"], ["server"]]);
  assert.equal(text(s.doc, "regionText"), "/a");
  await assert.rejects(viewRegion.seen.filter((r) => r.name === "a").at(-1).save.call());
  s.click("to/b");
  await settle();
  assert.deepEqual(s.methods().slice(2), ["GET /b"]);
});

test("a navigation aborted after the render releases the render", async (t) => {
  // The region of /b holds the leave of the page until app.hold answers,
  // which it never does.
  const extra = (path) => ({ region: path === "/b" ? [h("form", { "data-ts-e2.5": `t leave ${JSON.stringify(["app.hold"])}` })] : [] });
  const s = await setup(t, { extra });
  s.click("to/a");
  await settle();
  assert.deepEqual(s.methods(), ["POST /a"]);
  const rendered = viewRegion.seen.filter((r) => r.name === "a").at(-1);
  s.click("to/c"); // a newer navigation aborts it
  await settle();
  await assert.rejects(rendered.save.call());
  assert.equal(s.doc.getElementById("viewHeading"), null);
});

test("with the view module imported by the navigation the page is the server's; the next one renders", async (t) => {
  const s = await setup(t, { loaded: false });
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["GET /b", "POST /a"], ["server", "browser"]]);
  assert.deepEqual(s.imports, [viewFile]);
});
