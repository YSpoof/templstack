// The development check of a page's view on first load (design-page-views.md
// section 4): once a page in development is bound, the view its signal
// table names (member v) renders the region from the table's data alone and
// its markup is compared with the server's. A read one side makes alone, a
// view that fails and a difference are reported in the console; the page is
// left as it is, no request is sent, and a page without a view, or in
// production, loads nothing. The views are the fixtures view*.mjs, in the
// generator's form.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, serialize, withWindow } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import "../blockPage.js"; // loaded on demand by the runtime; here ahead, so one task settles a check
import * as posts from "./viewPosts.mjs";
import * as throws from "./viewThrows.mjs";
import * as plain from "./viewPlain.mjs";

const file = "view-0123456789abcdef01234567.js";

const table = {
  e: [
    // e.0: for _, t := range posts.Get(ctx, sort) { <li key=t>{ t }</li> }
    [
      (list, sort) => (b) => {
        let o = b.list();
        for (const t of list.get(sort)) {
          b.row(o.length, t);
          o += `<li data-templstack-key="${b.esc(t)}">${b.esc(t)}</li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["q", "t"],
    ],
    [(n) => n.get(), ["si"]], // e.1: the count
    [(n) => () => n.set(n.get() + 1n), ["si"]], // e.2: count up
    [() => (b, s) => `<i>${b.esc(s)}</i>`, []], // e.3: a component
  ],
};

const listed = ["posts.list", ["new"], "[t]", ["a", "b"]];

/**
 * postsRegion is the region the server writes for posts.Index("new"), in
 * the tests' short marker form; heading replaces its heading's text.
 */
const postsRegion = (heading = "Posts by new") => [
  h("h1", {}, heading),
  h("p", {}, comment('ts$ e.1 [["0:0","i","0"]]'), "0", comment("/ts$"), h("button", { "data-ts-e.2": 'e click [["0:0","i","0"]]' }, "+")),
  h("ul", {}, comment('ts% e.0 ["posts.list","new"]'), comment("ts%r "), h("li", { "data-templstack-key": "a" }, "a"), h("li", { "data-templstack-key": "b" }, "b"), comment("/ts%r"), comment("/ts%")),
];

/**
 * page binds a page at /posts with region and the table data, as boot does
 * in development (dev, importView) unless options say otherwise, and
 * returns what the test reads; module is the view importView gives.
 */
const page = (t, { region = postsRegion(), data = { r: [listed], v: [file, ["new", "posts.list"], [listed]] }, module = posts, ...options } = {}) => {
  const errors = captureErrors(t);
  const doc = makeDocument(h("html", {}, h("body", {}, comment("ts& page"), ...region, comment("/ts&"), comment(`ts= ${JSON.stringify(data)}`))));
  withWindow(doc, "https://site.test/posts");
  parsing(doc);
  const imported = [];
  const renders = [];
  const importView = async (name) => {
    imported.push(name);
    if (module === null) throw new Error(`cannot load ${name}`);
    const [fn, types] = module.default;
    return { default: [(...captures) => (renders.push(captures), fn(...captures)), types] };
  };
  const fetched = [];
  const fetch = (...args) => (fetched.push(args), Promise.reject(new Error("no network")));
  const owner = start(doc, table, { dev: true, importView, fetch, ...options });
  return { doc, owner, errors, imported, renders, fetched, before: serialize(doc), signals: [...owner.signals.keys()] };
};

/** checked waits for the check under way, then returns what the page shows. */
const checked = async (p) => {
  await settle();
  await settle();
  return { after: serialize(p.doc), signals: [...p.owner.signals.keys()] };
};

const messages = (p) => p.errors.map(([message]) => message);

test("a view that renders the server's region is silent, and changes nothing on the page", async (t) => {
  const p = page(t);
  const { after, signals } = await checked(p);
  assert.deepEqual(p.imported, [file]);
  assert.equal(p.renders.length, 1);
  assert.equal(p.renders[0][0], "new");
  assert.deepEqual(messages(p), []);
  assert.equal(after, p.before, "the page's nodes");
  assert.deepEqual(signals, p.signals, "the page's signals");
  assert.deepEqual(p.fetched, [], "no request");
});

test("a view whose markup differs is reported once, at the first difference", async (t) => {
  const p = page(t, { region: postsRegion("Posts by old") });
  await checked(p);
  assert.deepEqual(messages(p), ['templstack: page /posts: the browser renders it differently from the server: "old</h1><p>0<button>+</button></p><ul><li>a</li><li>b</li></ul>" on the server, "new</h1><p>0<button>+</button></p><ul><li>a</li><li>b</li></ul>" in the browser']);
});

test("a read only the view makes is reported, not compared", async (t) => {
  const p = page(t, { data: { r: [listed], v: [file, ["new", "posts.list"], []] } });
  await checked(p);
  assert.deepEqual(messages(p), ['templstack: page /posts: the browser reads resource posts.list("new"), which the server\'s render of the page did not read']);
  assert.deepEqual(p.fetched, [], "no request");
});

// The scratch cache of the check is the page's only by its root: a set the
// page did not embed must not reach the page as a request under way or a
// failure, before or after the scratch owner is disposed.
test("a read only the view makes leaves the page's busy mark and error events alone", async (t) => {
  const p = page(t, { data: { r: [listed], v: [file, ["new", "posts.list"], []] } });
  const failures = [];
  p.doc.addEventListener("templstack:error", (event) => failures.push(event));
  await checked(p);
  await sleep(250);
  assert.deepEqual(failures, [], "no templstack:error");
  assert.equal(p.doc.documentElement.getAttribute("data-templstack-busy"), null, "no busy mark");
});

test("a read only the server made is reported", async (t) => {
  const price = ["shop.price", ["a", "2"], "f", "1.5"];
  const p = page(t, { data: { r: [listed], v: [file, ["new", "posts.list"], [listed, price]] } });
  await checked(p);
  assert.deepEqual(messages(p), ['templstack: page /posts: the server read resource shop.price("a", "2"), which the browser\'s view does not read']);
});

test("a view that throws, or fails to load, is reported; the page works", async (t) => {
  for (const module of [throws, null]) {
    const p = page(t, { module });
    const { after } = await checked(p);
    assert.deepEqual(messages(p), ["templstack: page /posts: the view failed"]);
    assert.equal(after, p.before);
    p.errors.length = 0;
    p.doc.querySelectorAll("button")[0].dispatch("click");
    await settle();
    assert.equal(p.doc.querySelectorAll("p")[0].textContent, "1+", "the page's bindings");
    assert.deepEqual(messages(p), []);
  }
});

test("a view of the expression table's components alone checks the region", async (t) => {
  const p = page(t, { region: [h("h1", {}, "About"), h("i", {}, "us")], data: { v: [file, [], []] }, module: plain });
  await checked(p);
  assert.equal(p.renders.length, 1);
  assert.deepEqual(messages(p), []);
});

test("no view, no region, or production: nothing is imported or rendered", async (t) => {
  const cases = [
    { data: { r: [listed] } }, // no member v
    { dev: false }, // production: a stray member v is ignored
    { importView: null }, // a start that is not the page's first load
  ];
  for (const options of cases) {
    const p = page(t, options);
    const { after } = await checked(p);
    assert.deepEqual([p.imported, p.renders, messages(p), after === p.before], [[], [], [], true], JSON.stringify(options));
  }
  // A page without its region.
  const errors = captureErrors(t);
  const doc = makeDocument(h("body", {}, ...postsRegion(), comment(`ts= ${JSON.stringify({ r: [listed], v: [file, ["new", "posts.list"], [listed]] })}`)));
  parsing(doc);
  const imported = [];
  start(doc, table, { dev: true, importView: async (name) => imported.push(name) });
  await settle();
  assert.deepEqual([imported, errors], [[], []]);
});
