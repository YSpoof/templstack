// A redirect answer to a view navigation, whoever wrote it (a directory's
// middleware, whose HTTP redirect the server turns into the framework's
// answer, or a resource whose function calls cx.Redirect): the runtime
// follows it in place, one more navigation of the destination, which is a
// view navigation when the destination's route has a view and a GET when it
// has none. The page data request is never sent again to the new address
// with the old page's reads; the address bar ends on the destination; a
// chain of redirects is bounded by maxRedirects (navigateFetch.js), after
// which the last destination loads as a document. A read that chose a
// status (cx.Fail(403), cx.Fail(410)) is answered by the server with the
// page its GET navigation gives, which the runtime shows in place.
import { after, test } from "node:test";
import assert from "node:assert/strict";
import { maxRedirects } from "../navigateFetch.js";
import { settle, setup, text } from "./navigateViewFake.mjs";

// The runtime reports a navigation it hands to the document or refuses.
const quiet = { error: console.error, warn: console.warn };
console.error = console.warn = () => {};
after(() => Object.assign(console, quiet));

const redirect = (to) => [204, "", "", "", { "X-Templstack-Redirect": to }];

/** at returns the path and query of the address bar of s. */
const at = (s) => {
  const url = new URL(s.window.location.href);
  return url.pathname + url.search;
};

/** pages returns each request of s that is a page's, as [METHOD URL, body]. */
const pages = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).map((r) => [`${r.init.method ?? "GET"} ${new URL(String(r.url)).pathname}${new URL(String(r.url)).search}`, r.body]);

test("a redirect answer to a view navigation is followed in place: the destination's own view navigation, the address on the destination", async (t) => {
  const s = await setup(t, { post: (path) => (path === "/a" ? redirect("/login?next=%2Fa") : undefined) });
  const before = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(pages({ requests: s.requests.slice(before) }), [
    ["POST /a", [["posts.list", ["a"]]]],
    ["POST /login?next=%2Fa", [["posts.list", ["login"]]]],
  ]);
  assert.deepEqual([at(s), s.swaps.at(-1), s.renders, text(s.doc, "viewHeading")], ["/login?next=%2Fa", ["/login", "page"], ["browser"], "login"]);
  assert.deepEqual(s.window.loads, []);
});

test("a redirect to a page whose route has no view is a GET of it, never the old page's reads sent to it", async (t) => {
  const s = await setup(t, { post: (path) => (path === "/a" ? redirect("/x/y") : undefined) });
  const before = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(pages({ requests: s.requests.slice(before) }), [["POST /a", [["posts.list", ["a"]]]], ["GET /x/y", null]]);
  assert.deepEqual([at(s), s.renders, s.window.loads], ["/x/y", ["server"], []]);
  const { headers, method } = s.requests.at(-1).init;
  assert.deepEqual([method ?? "GET", headers["X-Templstack-Navigate"], headers["X-Templstack-Data"]], ["GET", "1", undefined]);
});

test("a redirect met after another one is followed too, each hop its own request", async (t) => {
  const hops = { "/a": "/c", "/c": "/x/y" };
  const s = await setup(t, { post: (path) => (hops[path] === undefined ? undefined : redirect(hops[path])) });
  const before = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(pages({ requests: s.requests.slice(before) }).map(([request]) => request), ["POST /a", "POST /c", "GET /x/y"]);
  assert.equal(at(s), "/x/y");
});

test("redirects that bounce between two view pages: followed maxRedirects times, one request each, then the destination of the last one loads as a document; the page on screen (/b) stays meanwhile", async (t) => {
  const bounce = { "/a": "/b", "/b": "/a" };
  const s = await setup(t, { post: (path) => (bounce[path] === undefined ? undefined : redirect(bounce[path])) });
  const before = s.requests.length;
  const start = at(s);
  s.click("to/a");
  await settle();
  const sent = pages({ requests: s.requests.slice(before) });
  assert.equal(sent.length, maxRedirects + 1);
  assert.equal(maxRedirects, 10);
  // Each hop reads for its own page, never the first page's.
  sent.forEach(([request, body], i) => {
    const path = i % 2 === 0 ? "/a" : "/b";
    assert.deepEqual([request, body], [`POST ${path}`, [["posts.list", [path.slice(1)]]]], `hop ${i}`);
  });
  assert.deepEqual([s.window.loads.map(([how, url]) => [how, new URL(url).pathname]), at(s), s.renders], [[["assign", "/b"]], start, []]);
});

test("a destination of another origin, which the server sends only when AllowRedirect admitted it, is not shown in place: it loads as a document, nothing more is sent", async (t) => {
  const s = await setup(t, { post: (path) => (path === "/a" ? redirect("https://other.example/x") : undefined) });
  const before = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual([pages({ requests: s.requests.slice(before) }).map(([request]) => request), s.window.loads, s.renders], [["POST /a"], [["assign", "https://other.example/x"]], []]);
});

test("a destination the form rule refuses (a backslash, a scheme-relative address) ends the navigation: the page stays, nothing loads, nothing is sent after", async (t) => {
  for (const to of ["//evil.example/x", "/login?next=a\\b", "/a\\b"]) {
    const s = await setup(t, { post: (path) => (path === "/a" ? redirect(to) : undefined) });
    const before = s.requests.length;
    const start = at(s);
    s.click("to/a");
    await settle();
    assert.deepEqual([pages({ requests: s.requests.slice(before) }).map(([request]) => request), at(s), s.window.loads, s.renders], [["POST /a"], start, [], []], to);
  }
});

test("a read that chose a status (cx.Fail(403), cx.Fail(410)): the server's page of the GET navigation, shown in place with the route kept for the browser", async (t) => {
  for (const status of [403, 410]) {
    const s = await setup(t, { post: (path) => (path === "/a" ? [status, "text/html", "/a"] : undefined) });
    const before = s.requests.length;
    s.click("to/a");
    await settle();
    assert.deepEqual([pages({ requests: s.requests.slice(before) }).map(([request]) => request), s.renders, s.swaps.at(-1), at(s), s.window.loads], [["POST /a"], ["server"], ["/a", "page"], "/a", []], String(status));
    assert.equal(text(s.doc, "regionText"), "/a");
    s.click("to/b");
    await settle();
    assert.deepEqual([s.renders, text(s.doc, "viewHeading")], [["server", "browser"], "b"], String(status));
  }
});
