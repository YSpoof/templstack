// The boot of an ssr=false page (bootView.js) in a tree whose addresses end
// in a slash (pages.js slash): the document at the page's address with its
// final slash and an empty region is rendered by the browser through one
// page data request to that address, a parameter route's value read
// without the slash; the address keeps its slash, its query and its
// fragment; the fallback is the server's page at the same address. A
// document without the slash, which the server redirects as a GET, cannot
// be loaded: should one be, the boot renders it at the address with the
// slash, without a loop.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bootView } from "../bootView.js";
import { regionOf } from "../region.js";
import { items, pageRequest, settle, setup, text, viewFile, viewRegion } from "./navigateViewFake.mjs";

const storage = () => {
  const items = new Map();
  return { items, getItem: (key) => items.get(key) ?? null, setItem: (key, value) => items.set(key, String(value)), removeItem: (key) => items.delete(key) };
};

/** nameOf is the last segment of path, the page's parameter. */
const nameOf = (path) => path.split("/").filter(Boolean).at(-1) ?? "";

const pages = (csr, views = { "/{}": viewFile }) => Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views, csr, slash: true });

/**
 * twoParams is the view of viewRegion.mjs for the pattern /{}/{}: two
 * string parameters, the heading and the read of posts.list the second.
 * Its name is its own: the runtime keeps the first module of a name.
 */
const twoParams = { ...viewRegion, default: [(c0, c1, c2, c3) => viewRegion.default[0](c1, c2, c3), ["t", "t", "q", "p"]], reads: (c0, c1) => [[2, [c1]]] };
const twoParamsFile = "view-0000000000000000000000ff.js";

/**
 * slashSetup is setup for a slash tree whose page /{} has the view of
 * viewRegion.mjs (options.module): the table of a page carries posts.list of
 * its last segment; the server answers a GET of an address without the
 * final slash with the redirect answer to the address with it.
 */
const slashSetup = (t, options = {}) =>
  setup(t, {
    slash: true,
    reads: (path) => [["posts.list", [nameOf(path)], "[t]", items(nameOf(path))]],
    answer: (path, request) => (request.init.method === "POST" || path === "/" || path.endsWith("/") ? undefined : [204, "", "", "", { "X-Templstack-Redirect": `${path}/` }]),
    ...options,
  });

/**
 * opened leaves the document of s as a document load of address, an
 * ssr=false page, leaves it: the page region empty, a new tab's storage.
 */
const opened = (s, address) => {
  const { start, end } = regionOf(s.doc);
  while (start.nextSibling !== end) start.parentNode.removeChild(start.nextSibling);
  s.window.sessionStorage = storage();
  s.window.history.replaceState(null, "", address);
};

test("a slash address: one page data request to it, the view rendered and bound, the address kept", async (t) => {
  const s = await slashSetup(t);
  opened(s, "/tool/");
  const loads = s.window.loads.length;
  await bootView(s.doc, pages(["/{}"]));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /tool/"], ["browser"]]);
  assert.deepEqual(pageRequest(s).body, [["posts.list", ["tool"]]]);
  assert.equal(text(s.doc, "viewHeading"), "tool");
  s.doc.getElementById("viewInc").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "viewCount"), "1");
  assert.equal(s.window.loads.length, loads);
  assert.equal(s.window.location.href, "https://site.test/tool/");
});

test("a parameter route: the value read without the slash, one request to /items/7/", async (t) => {
  const views = { "/{}/{}": twoParamsFile };
  const s = await slashSetup(t, { module: twoParams, views });
  opened(s, "/items/7/");
  await bootView(s.doc, pages(["/{}/{}"], views));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /items/7/"], ["browser"]]);
  assert.deepEqual(pageRequest(s).body, [["posts.list", ["7"]]]);
  assert.equal(text(s.doc, "viewHeading"), "7");
  assert.equal(s.window.location.href, "https://site.test/items/7/");
});

test("the address keeps its slash, its query and its fragment, scrolled to once the region is bound", async (t) => {
  const s = await slashSetup(t);
  opened(s, "/tool/?x=1#viewHeading");
  await bootView(s.doc, pages(["/{}"]));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /tool/"], ["browser"]]);
  assert.equal(s.window.location.href, "https://site.test/tool/?x=1#viewHeading");
  assert.equal(s.doc.getElementById("viewHeading").scrolledIntoView, 1);
});

test("a document without the slash, which the server never leaves: rendered at the address with it, one request, no loop", async (t) => {
  const s = await slashSetup(t);
  opened(s, "/tool");
  const loads = s.window.loads.length;
  await bootView(s.doc, pages(["/{}"]));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /tool/"], ["browser"]]);
  assert.equal(text(s.doc, "viewHeading"), "tool");
  assert.equal(s.window.loads.length, loads);
  assert.equal(s.window.location.href, "https://site.test/tool/");
  assert.equal(s.window.sessionStorage.items.size, 0);
});

test("the fallback is the server's page at the slash address, its fragment kept", async (t) => {
  const broken = { ...viewRegion, default: [() => () => { throw new Error("broken view"); }, ["t", "q", "p"]] };
  t.mock.method(console, "error", () => {});
  const s = await slashSetup(t, { module: broken });
  opened(s, "/tool/#regionText");
  await bootView(s.doc, pages(["/{}"], { "/{}": s.view }));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /tool/", "GET /tool/"], ["server"]]);
  assert.equal(s.window.location.href, "https://site.test/tool/#regionText");
  assert.equal(s.doc.getElementById("regionText").scrolledIntoView, 1);
});

test("a fallback that ended in a document load marks the slash address: the next document's boot renders nothing", async (t) => {
  t.mock.method(console, "error", () => {});
  let refusing = false;
  const refused = () => (refusing ? [200, "text/plain", "refused"] : undefined);
  const s = await slashSetup(t, { post: refused, answer: refused });
  opened(s, "/tool/");
  refusing = true;
  await bootView(s.doc, pages(["/{}"]));
  await settle();
  assert.deepEqual(s.window.loads.at(-1), ["replace", "https://site.test/tool/"]);
  assert.deepEqual([...s.window.sessionStorage.items.values()], ["https://site.test/tool/"]);
  const from = s.methods().length;
  const loads = s.window.loads.length;
  await bootView(s.doc, pages(["/{}"]));
  await settle();
  assert.deepEqual([s.methods().slice(from), s.window.loads.length], [[], loads]);
});
