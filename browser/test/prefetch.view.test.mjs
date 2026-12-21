// Fetching ahead a page the browser renders from its view (docs/navigation.md,
// "Prefetch"): every trigger, a press included, sends the request its click
// sends, the page data request, marked X-Templstack-Prefetch, once the view's
// module loaded; the click takes that answer and renders the page in the
// browser, unless it was asked with another frame or visitor than the page on
// screen's, was declined, used, too old, or a procedure call came after it:
// the click then sends the data request again. A link to a page the server
// renders is fetched ahead as before: its page's GET.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { forgetPages } from "../navigate.js";
import { h } from "./fakeDom.mjs";
import { hover } from "./navigateHistoryFake.mjs";
import { layout } from "./navigateRegionFake.mjs";
import { fakeObservers } from "./prefetchFake.mjs";
import { settle, setup, text } from "./navigateViewFake.mjs";

/** ahead lists the page requests marked as a prefetch, as "METHOD path". */
const ahead = (s) =>
  s.requests.filter((r) => !String(r.url).includes("/_templstack/") && r.init.headers?.["X-Templstack-Prefetch"] === "1").map((r) => `${r.init.method ?? "GET"} ${new URL(String(r.url)).pathname}`);

/** links are layout links of the tests' own: /d, a page of the view, and /a/b, one without. */
const links = () => ({ layout: [h("a", { href: "/d", id: "to/d", "data-templstack-preload": "visible" }), h("a", { href: "/a/b", id: "to/a/b" })] });

const preload = (s, value = "hover") => s.doc.body.setAttribute("data-templstack-preload", value);

/** triggers rest the pointer, focus, touch, press or show the link id. */
const triggers = {
  hover: (s, id) => (preload(s), hover(s.doc, id)),
  focus: async (s, id) => {
    preload(s);
    s.doc.dispatchEvent({ type: "focusin", target: s.doc.getElementById(id) });
    await sleep(150);
  },
  touch: (s, id) => (preload(s), s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById(id) }), settle()),
  press: (s, id) => (s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById(id), button: 0, pointerType: "mouse" }), settle()),
  viewport: async (s, id) => {
    s.io.show(s.doc.getElementById(id));
    await sleep(250);
  },
};

const open = async (t, options = {}) => {
  const io = fakeObservers();
  const s = await setup(t, { extra: links, before: (window) => (window.IntersectionObserver = io.Observer), ...options });
  return { ...s, io };
};

for (const [trigger, fire] of Object.entries(triggers)) {
  const [id, path] = trigger === "viewport" ? ["to/d", "/d"] : ["to/a", "/a"];
  test(`${trigger} on a link to a page of a view: one page data request ahead, no GET; the click takes it, rendered in the browser`, async (t) => {
    const s = await open(t);
    await fire(s, id);
    await settle();
    assert.deepEqual([s.methods(), ahead(s)], [[`POST ${path}`], [`POST ${path}`]]);
    if (trigger === "viewport") assert.equal(s.requests.at(-1).init.priority, "low");
    s.click(id);
    await settle();
    assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [[`POST ${path}`], ["browser"], path.slice(1)]);
  });
}

test("a hover before the view's module loaded: the module is imported, then the page data request ahead; the click takes it", async (t) => {
  const s = await open(t, { loaded: false });
  await triggers.hover(s, "to/b");
  await settle();
  assert.deepEqual([s.imports, s.methods(), ahead(s)], [[s.view], ["POST /b"], ["POST /b"]]);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /b"], ["browser"], "b"]);
});

test("a hover on a link to a page without a view fetches its page, as before; the click takes it", async (t) => {
  const s = await open(t);
  await triggers.hover(s, "to/a/b");
  assert.deepEqual([s.methods(), ahead(s)], [["GET /a/b"], ["GET /a/b"]]);
  s.click("to/a/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["GET /a/b"], ["server"]]);
});

test("an answer asked for another frame than the one on screen is dropped: the click asks again, the route is not given up", async (t) => {
  const s = await open(t);
  await triggers.hover(s, "to/a");
  s.click("to/c"); // another layout: frame2
  await settle();
  s.click("to/a");
  await settle();
  // The server answers frame2's request with the whole page of /a.
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /c", "POST /a"], ["server", "server"]]);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods().at(-1), s.renders.at(-1)], ["POST /b", "browser"]);
});

test("an answer asked for another visitor than the one on screen is dropped: the click asks again", async (t) => {
  // As the server: the frame document for the visitor the page was rendered for.
  const s = await open(t, { post: (path, r) => (r.init.headers["X-Templstack-Visitor"] === (layout.visitor ?? "") ? undefined : [200, "text/html", path]) });
  await triggers.hover(s, "to/a");
  layout.visitor = "v2"; // a sign-in
  s.click("to/d");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /a", "POST /d", "POST /a"], ["server", "browser"], "a"]);
});

test("a prefetch the server declines (204, a flash waits) is dropped: the click sends the page data request", async (t) => {
  const s = await open(t, { post: (path, r) => (r.init.headers["X-Templstack-Prefetch"] === "1" ? [204, "", "", "", { "X-Templstack-Page": null }] : undefined) });
  await triggers.hover(s, "to/a");
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), ahead(s), s.renders, text(s.doc, "viewHeading")], [["POST /a", "POST /a"], ["POST /a"], ["browser"], "a"]);
});

test("an answer is used once: a second click to the page asks again", async (t) => {
  const s = await open(t);
  await triggers.hover(s, "to/a");
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /b", "POST /a"], ["browser", "browser", "browser"]]);
});

test("an answer older than 30 seconds is dropped: the click asks again", async (t) => {
  mock.timers.enable({ apis: ["Date"], now: Date.now() });
  t.after(() => mock.timers.reset());
  const s = await open(t);
  await triggers.hover(s, "to/a");
  mock.timers.tick(30_001);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /a"], ["browser"]]);
});

// The runtime forgets the answers fetched ahead when a procedure call or a
// shard request is sent and when it is answered (runtime.js): it may change
// what the server renders.
test("a procedure call after the prefetch drops its answer: the click asks again", async (t) => {
  const s = await open(t);
  await triggers.hover(s, "to/a");
  forgetPages(s.doc);
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /a"], ["browser"]]);
});

test("the tab shown again drops the answer: the click asks again", async (t) => {
  const s = await open(t);
  await triggers.hover(s, "to/a");
  s.doc.visibilityState = "visible";
  s.doc.dispatchEvent({ type: "visibilitychange", target: s.doc });
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /a"], ["browser"]]);
});
