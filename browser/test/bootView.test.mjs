// The boot of an ssr=false page (design-pages-islands.md 5.4): a document
// whose page region is empty, of a pattern pages.js csr lists, is rendered
// by the browser through the view navigation of its own URL in place: its
// module, its reads with the URL's parameters and query, one page data
// request, the render, the region bound. Any failure ends in the server
// navigation of the same URL, which the server answers with the full page.
// A boot whose navigation ended in a document load leaves a mark in session
// storage: the next document's boot of that URL renders nothing, so no
// loop.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bootView } from "../bootView.js";
import { regionOf } from "../region.js";
import { settle, setup, text, viewFile, viewRegion } from "./navigateViewFake.mjs";

const storage = () => {
  const items = new Map();
  return { items, getItem: (key) => items.get(key) ?? null, setItem: (key, value) => items.set(key, String(value)), removeItem: (key) => items.delete(key) };
};

/**
 * emptied shows the document of s as a document load of an ssr=false page
 * leaves it: the page region empty, its bindings gone.
 */
const emptied = (s) => {
  const { start, end } = regionOf(s.doc);
  while (start.nextSibling !== end) start.parentNode.removeChild(start.nextSibling);
  s.window.sessionStorage = storage();
};

const pages = (csr = ["/{}"]) => Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views: { "/{}": viewFile }, csr });

const pageRequests = (s, from) => s.methods().slice(from);

test("an ssr=false page renders in the browser: one page data request, the view bound in the empty region, nothing more", async (t) => {
  const s = await setup(t);
  emptied(s);
  const loads = s.window.loads.length;
  await bootView(s.doc, pages());
  await settle();
  assert.deepEqual(s.methods(), ["POST /b"]);
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(text(s.doc, "viewHeading"), "b");
  s.doc.getElementById("viewInc").dispatch("click");
  await settle();
  assert.equal(text(s.doc, "viewCount"), "1");
  assert.equal(s.window.loads.length, loads); // no document load
  assert.equal(s.window.location.href, "https://site.test/b");
});

test("a page the csr list does not name, or a region that is not empty, is left alone", async (t) => {
  const s = await setup(t);
  emptied(s);
  await bootView(s.doc, pages(["/"]));
  await settle();
  assert.deepEqual([s.methods(), s.renders], [[], []]);
});

test("a view that throws ends in the server navigation of the same URL", async (t) => {
  const broken = { ...viewRegion, default: [() => () => { throw new Error("broken view"); }, ["t", "q", "p"]] };
  const errors = [];
  t.mock.method(console, "error", (...args) => errors.push(args.join(" ")));
  const s = await setup(t, { module: broken });
  emptied(s);
  await bootView(s.doc, Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views: { "/{}": s.view }, csr: ["/{}"] }));
  await settle();
  assert.deepEqual(s.methods(), ["POST /b", "GET /b"]);
  assert.deepEqual(s.renders, ["server"]);
  assert.notEqual(s.doc.getElementById("regionText"), null); // the server's region
});

test("a view module that fails to load ends in the server navigation of the same URL", async (t) => {
  t.mock.method(console, "error", () => {});
  const s = await setup(t, { module: new Error("no module"), loaded: false });
  emptied(s);
  await bootView(s.doc, Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views: { "/{}": s.view }, csr: ["/{}"] }));
  await settle();
  assert.deepEqual(s.methods(), ["GET /a"]);
  assert.deepEqual(s.renders, ["server"]);
});

test("a read the server answers with the full page shows it as the server's", async (t) => {
  const s = await setup(t, { post: (path) => [200, "text/html", path] });
  emptied(s);
  await bootView(s.doc, pages());
  await settle();
  assert.deepEqual(s.methods(), ["POST /b"]);
  assert.deepEqual(s.renders, ["server"]);
});

test("no loop: a boot whose fallback became a document load marks the URL; the next document's boot of it renders nothing, once", async (t) => {
  t.mock.method(console, "error", () => {});
  let refusing = false;
  const refused = () => (refusing ? [200, "text/plain", "refused"] : undefined);
  const s = await setup(t, { post: refused, answer: refused });
  emptied(s);
  refusing = true;
  await bootView(s.doc, pages());
  await settle();
  assert.deepEqual(s.window.loads.at(-1), ["replace", "https://site.test/b"]);
  const marks = [...s.window.sessionStorage.items.keys()];
  assert.equal(marks.length, 1);
  // The next document: the same URL, its region empty again.
  const from = s.methods().length;
  const loads = s.window.loads.length;
  await bootView(s.doc, pages());
  await settle();
  assert.deepEqual([pageRequests(s, from), s.window.loads.length], [[], loads]);
  assert.equal(s.window.sessionStorage.items.size, 0); // the one after tries again
});

/**
 * opened leaves the document of s at its address's fragment, as a visitor's
 * document load of /b#viewHeading: the page region empty.
 */
const opened = (s, address) => {
  emptied(s);
  s.window.history.replaceState(null, "", address);
};

const scrolled = (s) => s.doc.getElementById("viewHeading").scrolledIntoView ?? 0;

test("a fragment of the URL stays in the address and the page scrolls to its target once the region is bound", async (t) => {
  const s = await setup(t);
  opened(s, "/b?x=1#viewHeading");
  const loads = s.window.loads.length;
  await bootView(s.doc, pages());
  await settle();
  assert.deepEqual(s.methods(), ["POST /b"]);
  assert.deepEqual(s.renders, ["browser"]);
  assert.equal(s.window.loads.length, loads); // the fragment did not turn the boot into a document load
  assert.equal(s.window.location.href, "https://site.test/b?x=1#viewHeading");
  assert.equal(scrolled(s), 1);
});

test("a boot without a fragment scrolls nowhere", async (t) => {
  const s = await setup(t);
  opened(s, "/b");
  await bootView(s.doc, pages());
  await settle();
  assert.equal(s.window.location.href, "https://site.test/b");
  assert.equal(scrolled(s), 0);
});

test("a fragment naming no element leaves the address with it and scrolls nowhere", async (t) => {
  const s = await setup(t);
  opened(s, "/b#nothing");
  await bootView(s.doc, pages());
  await settle();
  assert.equal(s.window.location.href, "https://site.test/b#nothing");
  assert.equal(scrolled(s), 0);
});

test("the server navigation fallback keeps the fragment too: in the address, and scrolled to", async (t) => {
  const broken = { ...viewRegion, default: [() => () => { throw new Error("broken view"); }, ["t", "q", "p"]] };
  t.mock.method(console, "error", () => {});
  const s = await setup(t, { module: broken });
  opened(s, "/b#regionText");
  await bootView(s.doc, Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views: { "/{}": s.view }, csr: ["/{}"] }));
  await settle();
  assert.deepEqual(s.methods(), ["POST /b", "GET /b"]);
  assert.deepEqual(s.renders, ["server"]);
  assert.equal(s.window.location.href, "https://site.test/b#regionText");
  assert.equal(s.doc.getElementById("regionText").scrolledIntoView, 1);
});

test("the page's own address is no destination to refuse: a query with a backslash, or a long one, renders as any other", async (t) => {
  for (const query of ["?q=a\\b", `?q=${"x".repeat(5000)}`]) {
    const s = await setup(t);
    opened(s, `/b${query}`);
    await bootView(s.doc, pages());
    await settle();
    assert.deepEqual(s.methods(), ["POST /b"]);
    assert.deepEqual(s.renders, ["browser"]);
    assert.equal(s.window.location.href, `https://site.test/b${query}`);
  }
});
