// Fetching ahead and file-like pages in a tree whose addresses end in a
// slash (pages.js slash): a press on a link whose route has a view, in
// either form of its address, sends the view's page data request ahead to
// the address with the slash, which the click takes; a link marked hover is
// fetched ahead on hover, once, at the address the server answers without a
// redirect, and the click takes that answer.
// A page whose last segment is a name with a dot (/feed.xml) has no
// address the browser can tell (addressOf): its link navigates through
// the server, a GET, never a page data request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { hover } from "./navigateHistoryFake.mjs";
import { items, settle, setup, text, viewFile } from "./navigateViewFake.mjs";

/** nameOf is the parameter of the page /{} at path, without the slashes. */
const nameOf = (path) => path.split("/").filter(Boolean).join("/");
const at = (s) => new URL(s.window.location.href).pathname;
/** prefetching gives, for each page request, whether it is a prefetch. */
const prefetching = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).map((r) => r.init.headers?.["X-Templstack-Prefetch"] === "1");

/**
 * slashSetup is setup for a slash tree: links to /x/, to /y, written
 * without the slash, and to /feed.xml, a page of its own whose pattern
 * ends in a name with a dot and which has a view too; as its route
 * handler, the server answers a GET navigation of a page's address
 * without the final slash with the redirect answer to the address with it,
 * and /feed.xml as it is.
 */
const slashSetup = (t, options = {}) =>
  setup(t, {
    slash: true,
    patterns: ["/", "/feed.xml", "/{}", "/{}/{}"],
    views: { "/{}": viewFile, "/feed.xml": viewFile },
    reads: (path) => [["posts.list", [nameOf(path)], "[t]", items(nameOf(path))]],
    answer: (path) => (path === "/" || path === "/feed.xml" || path.endsWith("/") ? undefined : [204, "", "", "", { "X-Templstack-Redirect": `${path}/` }]),
    extra: () => ({ layout: [h("a", { href: "/x/", id: "to/x/" }), h("a", { href: "/y", id: "to/y" }), h("a", { href: "/feed.xml", id: "to/feed" })] }),
    ...options,
  });

const press = (s, id) => s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById(id), button: 0, pointerType: "mouse" });

for (const [id, address] of [["to/x/", "/x/"], ["to/y", "/y/"]]) {
  test(`a press on ${id}, whose route has a view, sends the page data request to ${address} ahead: the click takes it`, async (t) => {
    const s = await slashSetup(t);
    press(s, id);
    await settle();
    assert.deepEqual([s.methods(), prefetching(s).at(-1)], [[`POST ${address}`], true]);
    s.click(id);
    await settle();
    assert.deepEqual([s.methods(), s.renders, at(s)], [[`POST ${address}`], ["browser"], address]);
    assert.equal(text(s.doc, "viewHeading"), nameOf(address));
  });
}

test("a link with the slash marked hover is fetched once on hover, its page data request; the click takes that answer", async (t) => {
  const s = await slashSetup(t);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/x/");
  assert.deepEqual([s.methods(), prefetching(s).at(-1)], [["POST /x/"], true]);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /x/"], ["browser"], "/x/"]);
});

// The prefetch asks for the address the server answers (navigateView.js
// address), as the click does: one request for both.
test("a link without the slash marked hover is fetched once on hover, at the address with the slash; the click takes that answer", async (t) => {
  const s = await slashSetup(t);
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/y");
  assert.deepEqual([s.methods(), prefetching(s).at(-1)], [["POST /y/"], true]);
  s.click("to/y");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /y/"], ["browser"], "/y/"]);
  assert.ok(!s.window.history.entries.some((entry) => new URL(entry.url).pathname === "/y"));
});

test("a link without the slash whose route has no view: the hover fetches the address with the slash, the click takes that answer", async (t) => {
  const s = await slashSetup(t, { extra: () => ({ layout: [h("a", { href: "/a/b", id: "to/a/b" })] }) });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/a/b");
  assert.deepEqual([s.methods(), prefetching(s).at(-1)], [["GET /a/b/"], true]);
  s.click("to/a/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["GET /a/b/"], ["server"], "/a/b/"]);
});

test("outside a slash tree a link with the slash is fetched on hover without it; the click takes that answer", async (t) => {
  const s = await setup(t, {
    patterns: ["/", "/{}"],
    views: { "/{}": viewFile },
    answer: (path) => (path !== "/" && path.endsWith("/") ? [204, "", "", "", { "X-Templstack-Redirect": path.slice(0, -1) }] : undefined),
    extra: () => ({ layout: [h("a", { href: "/x/", id: "to/x/" })] }),
  });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/x/");
  assert.deepEqual([s.methods(), prefetching(s).at(-1)], [["POST /x"], true]);
  s.click("to/x/");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /x"], ["browser"], "/x"]);
});

test("a redirect the server answers a prefetch with is followed by the click, as before", async (t) => {
  const s = await slashSetup(t, {
    post: (path) => (path === "/z/" ? [204, "", "", "", { "X-Templstack-Redirect": "/x/" }] : undefined),
    extra: () => ({ layout: [h("a", { href: "/z/", id: "to/z/" })] }),
  });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/z/");
  assert.deepEqual(s.methods(), ["POST /z/"]);
  s.click("to/z/");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["POST /z/", "POST /x/"], ["browser"], "/x/"]);
});

test("a file-like page of a slash tree: the click navigates through the server, one GET of its address, no page data request", async (t) => {
  const s = await slashSetup(t);
  s.click("to/feed");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s), s.window.loads], [["GET /feed.xml"], ["server"], "/feed.xml", []]);
});

test("a file-like page whose answer is no page: one GET, then the document load of its address, no page data request", async (t) => {
  const original = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = original));
  const s = await slashSetup(t, {
    answer: (path) => (path === "/feed.xml" ? [200, "application/xml", "<rss/>", "", { "X-Templstack-Page": null }] : undefined),
  });
  s.click("to/feed");
  await settle();
  assert.deepEqual(s.methods(), ["GET /feed.xml"]);
  assert.deepEqual(s.window.loads.map(([, url]) => new URL(url).pathname), ["/feed.xml"]);
});

test("a press on a file-like page's link fetches it ahead: its route is no view navigation; the click takes that answer", async (t) => {
  const s = await slashSetup(t);
  press(s, "to/feed");
  await settle();
  assert.deepEqual([s.methods(), prefetching(s).at(-1)], [["GET /feed.xml"], true]);
  s.click("to/feed");
  await settle();
  assert.deepEqual([s.methods(), s.renders, at(s)], [["GET /feed.xml"], ["server"], "/feed.xml"]);
});
