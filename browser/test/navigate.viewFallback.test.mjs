// What a navigation the browser cannot render does (design-views-navigate.md
// 2.3): every failure ends in one server navigation of the same URL, never
// a broken page nor a loop, and marks the route, so the next navigation to
// it goes to the server at once; a parameter the browser does not read
// sends that navigation alone there. An answer without X-Templstack-View is
// the server's full page, shown as such, in the same request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { Template, h } from "./fakeDom.mjs";
import { regionOf } from "../region.js";
import { refreshResources } from "../resourceRides.js";
import { settle, setup, text, viewRegion } from "./navigateViewFake.mjs";

/**
 * viewOf returns a view module of the generator's form for /{} with the
 * capture types types (the parameter's first) whose render is fn, and
 * whose reads are reads: by default posts.list of the parameter.
 */
const viewOf = (fn, types = ["t", "q", "p"], reads = (c0) => [[1, [c0]]]) => ({ default: [fn, types], handles: ["posts.list", "app.save"], code: null, reads });

/**
 * serverPage asserts that the region on screen is the server's region of
 * path, shown by a page swap the server rendered.
 */
const serverPage = (s, path) => {
  assert.deepEqual([s.swaps.at(-1), s.renders.at(-1), text(s.doc, "regionText"), s.doc.getElementById("viewHeading")], [[path, "page"], "server", path, null]);
};

test("a view module that does not load: server navigations, imported once", async (t) => {
  const s = await setup(t, { module: new Error("gone"), loaded: false });
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual(s.methods(), ["GET /b", "GET /a"]);
  serverPage(s, "/a");
  assert.deepEqual(s.imports, [s.view]);
});

test("a view module of another form: server navigations", async (t) => {
  const s = await setup(t, { module: { default: "nothing" }, loaded: false });
  s.click("to/b");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual(s.methods(), ["GET /b", "GET /a"]);
  serverPage(s, "/a");
});

test("a parameter the browser does not read: that navigation alone goes through the server; the next URL of the route renders", async (t) => {
  // The page takes an int: /a is none, /5 is one, shown as its text.
  const extra = () => ({ layout: [h("a", { href: "/5", id: "to/5" })] });
  const s = await setup(t, { module: viewOf((c0, c1, c2) => viewRegion.default[0]($.itoa(c0), c1, c2), ["i", "q", "p"]), extra });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/5");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["GET /a", "POST /5"], ["server", "browser"], "5"]);
});

test("a page data request refused (405, no page of this build): one server navigation of the same URL, the route marked", async (t) => {
  for (const refusal of [[405, "text/plain", "no", "", { "X-Templstack-Page": null }], [404, "text/plain", "404 page not found", "", { "X-Templstack-Page": null }]]) {
    const s = await setup(t, { post: () => refusal });
    s.click("to/a");
    await settle();
    serverPage(s, "/a");
    s.click("to/b");
    await settle();
    assert.deepEqual(s.methods(), ["POST /a", "GET /a", "GET /b"]);
    serverPage(s, "/b");
  }
});

test("an answer without X-Templstack-View is the full page: shown in one request, the route not marked", async (t) => {
  const s = await setup(t, { post: (path) => (path === "/a" ? [200, "text/html", path] : undefined) });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "POST /b"], ["server", "browser"]]);
});

test("a view that throws after the answer: one server navigation of the same URL, the route marked", async (t) => {
  const quiet = console.error;
  console.error = () => {};
  t.after(() => (console.error = quiet));
  const throws = viewOf((c0, c1) => () => {
    c1.get(c0); // the read its reads list
    throw new Error("a Go panic");
  });
  const s = await setup(t, { module: throws });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.methods(), ["POST /a", "GET /a", "GET /b"]);
});

test("a read the answer does not carry: one server navigation of the same URL, the route marked", async (t) => {
  const s = await setup(t, { reads: () => [] });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.methods(), ["POST /a", "GET /a", "GET /b"]);
});

test("a read refreshed while the navigation was under way: this navigation alone goes through the server, the route not marked", async (t) => {
  let s = null;
  let refreshed = false;
  // A mutation's answer refreshes posts.list after the request was sent:
  // the answer's result of it is older, and the fill skips it.
  const post = () => {
    if (!refreshed) {
      refreshed = true;
      refreshResources(regionOf(s.doc).parent, ["posts.list"]);
    }
    return undefined;
  };
  s = await setup(t, { post });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a", "GET /a", "POST /b"], ["server", "browser"]]);
});

test("a network error on the page data request: the navigation's GET, which a service worker can answer, in place; the route not marked", async (t) => {
  let failed = false;
  const post = (path, request) => {
    if (!failed) {
      failed = true;
      request.fail(new TypeError("Failed to fetch"));
    }
    return undefined;
  };
  const s = await setup(t, { post });
  s.click("to/a");
  await settle();
  serverPage(s, "/a");
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.window.loads], [["POST /a", "GET /a", "POST /b"], ["server", "browser"], []]);
});

test("a page fetched ahead (hover) is taken by the click: its page data request, rendered in the browser, no further request", async (t) => {
  const s = await setup(t);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  s.doc.dispatchEvent({ type: "pointerover", target: s.doc.getElementById("to/a") });
  await sleep(150);
  assert.deepEqual(s.methods(), ["POST /a"]);
  const sent = s.requests.length;
  s.click("to/a");
  await settle();
  assert.equal(s.requests.length, sent, "asked again");
  assert.deepEqual([s.renders, text(s.doc, "viewHeading")], [["browser"], "a"]);
});

test("a view whose reads throw: server navigations, no page data request", async (t) => {
  const throws = viewOf(viewRegion.default[0], undefined, () => {
    throw new Error("a Go panic");
  });
  const s = await setup(t, { module: throws });
  s.click("to/a");
  await settle();
  s.click("to/b");
  await settle();
  assert.deepEqual(s.methods(), ["GET /a", "GET /b"]);
  serverPage(s, "/b");
});

test("a chain's refusal of this build (403, no page) loads the URL as a document, as a GET navigation's refusal does", async (t) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  for (const method of ["POST", "GET"]) {
    const refusal = (path) => (path === "/a" ? [403, "text/plain", "403 forbidden"] : undefined);
    const s = await setup(t, method === "POST" ? { post: refusal } : { views: null, answer: refusal });
    s.click("to/a");
    await settle();
    assert.deepEqual(s.methods(), [`${method} /a`]);
    assert.deepEqual(s.window.loads.map(([how, url]) => [how, new URL(url).pathname]), [["assign", "/a"]], method);
  }
});

test("a chain's answer written without a Content-Type loads the URL as a document, on a page data request as on a GET navigation", async (t) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  // The server sets the page's Content-Type and build on a page data
  // request before the chain runs: the answer is parsed, and has no page
  // head. On a GET the chain answers before the page sets them: Go sniffs
  // the type, and there is no build.
  const answers = [
    ["POST", [403, "text/html; charset=utf-8", "raw no"]],
    ["GET", [403, "text/plain; charset=utf-8", "raw no", "", { "X-Templstack-Page": null }]],
    ["GET", [403, "text/html; charset=utf-8", "raw <p>no</p>", "", { "X-Templstack-Page": null }]],
  ];
  for (const [method, answer] of answers) {
    const refusal = (path) => (path === "/a" ? answer : undefined);
    const s = await setup(t, method === "POST" ? { post: refusal } : { views: null, answer: refusal });
    s.click("to/a");
    await settle();
    assert.deepEqual([s.methods(), s.window.loads.map(([how, url]) => [how, new URL(url).pathname])], [[`${method} /a`], [["assign", "/a"]]], JSON.stringify(answer));
  }
});

test("a redirect answer to the page data request is followed, and the destination decides again", async (t) => {
  const s = await setup(t, { post: (path) => (path === "/a" ? [204, "", "", "", { "X-Templstack-Redirect": "/c" }] : undefined) });
  s.click("to/a");
  await settle();
  // /c is of another frame: its POST is answered with the full page.
  assert.deepEqual([s.methods(), s.swaps.at(-1), s.renders], [["POST /a", "POST /c"], ["/c", "body"], ["server"]]);
});

test("a chain's redirect of the page data request, naming the build as a page's does, is followed; the route stays the browser's", async (t) => {
  let redirected = false;
  const post = (path) => {
    if (path !== "/a" || redirected) return undefined;
    redirected = true;
    return [204, "", "", "", { "X-Templstack-Redirect": "/b" }];
  };
  const s = await setup(t, { post });
  s.click("to/a");
  await settle();
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders, text(s.doc, "viewHeading")], [["POST /a", "POST /b", "POST /a"], ["browser", "browser"], "a"]);
});

// A declared shadow root (<template shadowrootmode>) in what a view rendered,
// through raw markup the generator does not see, say: the template the
// runtime parses the render in attaches none, as DOMParser attaches none for
// a server navigation. The view fails, and the server's page, which declares
// it too, loads as a document.
test("a view whose render declares a shadow root: the server navigation, which loads the document, once", async (t) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  const host = () => {
    const template = new Template({ fragments: new Map() });
    template.setAttribute("shadowrootmode", "open");
    return h("div", { id: "host" }, template);
  };
  const module = viewOf(() => () => '<div id="host"><template shadowrootmode="open"><p>in the shadow tree</p></template></div>');
  const s = await setup(t, { module, extra: (path) => ({ region: path === "/a" ? [host()] : [] }) });
  s.click("to/a");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.window.loads.map(([how, url]) => [how, new URL(url).pathname])], [["POST /a", "GET /a"], [], [["assign", "/a"]]]);
});
