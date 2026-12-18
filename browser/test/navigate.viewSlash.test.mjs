// View navigations in a tree whose addresses end in a slash (pages.js
// slash): as in any other tree, one page data request, the view rendered in
// the browser, the same fallbacks; the request goes to the address with
// the final slash, which the address bar and the history keep. A link
// written without the slash, which the server would redirect, is sent to
// the address with it at once: no request more.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { items, pageRequest, settle, setup, text } from "./navigateViewFake.mjs";

/** nameOf is the parameter of the page /{} at path, without the slashes. */
const nameOf = (path) => path.split("/").filter(Boolean).join("/");
const at = (s) => new URL(s.window.location.href).pathname;

/**
 * slashSetup is setup for a slash tree: links to /x/ and to /y, written
 * without the slash; as its route handler, the server answers a GET
 * navigation of an address without the final slash with the redirect
 * answer to the address with it.
 */
const slashSetup = (t, options = {}) =>
  setup(t, {
    slash: true,
    reads: (path) => [["posts.list", [nameOf(path)], "[t]", items(nameOf(path))]],
    answer: (path) => (path === "/" || path.endsWith("/") ? undefined : [204, "", "", "", { "X-Templstack-Redirect": `${path}/` }]),
    extra: () => ({ layout: [h("a", { href: "/x/", id: "to/x/" }), h("a", { href: "/y", id: "to/y" })] }),
    ...options,
  });

test("a link with the final slash: one page data request there, the view rendered, the address kept", async (t) => {
  const s = await slashSetup(t);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /x/"], ["browser"], "/x/"]);
  assert.deepEqual(pageRequest(s).body, [["posts.list", ["x"]]]);
  assert.equal(text(s.doc, "viewHeading"), "x");
});

test("a link without the final slash: one page data request to the address with it, which the address bar and the history show", async (t) => {
  const s = await slashSetup(t);
  s.click("to/y");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /y/"], ["browser"], "/y/"]);
  assert.equal(text(s.doc, "viewHeading"), "y");
  assert.ok(!s.window.history.entries.some((entry) => new URL(entry.url).pathname === "/y"));
});

test("back and forward render the pages in the browser at their addresses with the slash", async (t) => {
  const s = await slashSetup(t);
  s.click("to/x/");
  await settle();
  s.click("to/y");
  await settle();
  s.window.history.back();
  await settle();
  assert.deepEqual([at(s), text(s.doc, "viewHeading")], ["/x/", "x"]);
  s.window.history.forward();
  await settle();
  assert.deepEqual([at(s), text(s.doc, "viewHeading")], ["/y/", "y"]);
  assert.deepEqual([s.methods(), s.renders], [["POST /x/", "POST /y/", "POST /x/", "POST /y/"], ["browser", "browser", "browser", "browser"]]);
});

test("the view module not loaded yet: the server's navigation of the address with the slash, one request", async (t) => {
  const s = await slashSetup(t, { loaded: false });
  s.click("to/y");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["GET /y/"], ["server"], "/y/"]);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods().at(-1), s.renders.at(-1), at(s)], ["POST /x/", "browser", "/x/"]);
});

test("a network error on the page data request: the server's navigation of the link, its redirect followed in place", async (t) => {
  let failed = false;
  const post = (path, request) => {
    if (!failed) {
      failed = true;
      request.fail(new TypeError("Failed to fetch"));
    }
    return undefined;
  };
  const s = await slashSetup(t, { post });
  s.click("to/y");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s), s.window.loads], [["POST /y/", "GET /y", "GET /y/"], ["server"], "/y/", []]);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods().at(-1), s.renders.at(-1)], ["POST /x/", "browser"]);
});

test("a read the answer does not carry (NotYet): the server's navigation, and the route goes there from then on", async (t) => {
  const s = await slashSetup(t, { reads: (path) => (path === "/y/" ? [] : [["posts.list", [nameOf(path)], "[t]", items(nameOf(path))]]) });
  t.mock.method(console, "error", () => {});
  s.click("to/y");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /y/", "GET /y", "GET /y/"], ["server"], "/y/"]);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods().at(-1), s.renders.at(-1)], ["GET /x/", "server"]);
});

test("outside a slash tree a link with the final slash goes to the address without it, in one request", async (t) => {
  const s = await setup(t, { extra: () => ({ layout: [h("a", { href: "/x/", id: "to/x/" })] }) });
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /x"], ["browser"], "/x"]);
});
