// Links to the page on screen (add-pending-state): the rule of
// testdata/current.json, the data-templstack-current lookup, and the
// aria-current marks the runtime sets on the loaded page, a page shown in
// place, a shard's new content and a link whose href a binding changed.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { isCurrent, markCurrent, modeOf, showing } from "../current.js";
import { start as startRuntime } from "../runtime.js";
import { start } from "./testStart.mjs";
import { Document, bound, comment, fakeFetch, h, makeDocument, testBuild, withWindow } from "./fakeDom.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { parsing } from "./blockFake.mjs";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/current.json", import.meta.url), "utf8"));

const quiet = (t) => {
  const original = console.error;
  console.error = () => {};
  t.after(() => (console.error = original));
};

// Scenarios "Exact", "Fragment", "Prefix by segments" and "Encoded path",
// among the table's cases.
test("links are current as the shared table says", () => {
  assert.ok(cases.length >= 40);
  for (const c of cases) {
    assert.deepEqual(Object.keys(c).sort(), ["current", "href", "location", "mode", "why"]);
    assert.equal(isCurrent(c.href, c.location, c.mode), c.current, `${c.why}: ${c.href} on ${c.location} (${c.mode})`);
  }
  for (const mode of ["exact", "prefix", "off"]) assert.ok(cases.some((c) => c.mode === mode && c.current === (mode !== "off")), mode);
});

// on builds a document whose page is at href.
const on = (href, ...children) => {
  const doc = makeDocument(h("html", {}, h("body", {}, ...children)));
  withWindow(doc, href);
  return doc;
};

// Scenarios "Section link", "Turned off above" and "Unknown value".
test("the nearest data-templstack-current decides and off above wins", () => {
  const doc = on(
    "https://site.test/posts/7",
    h("nav", { "data-templstack-current": "prefix" }, h("a", { href: "/posts", id: "section" }), h("a", { href: "/posts", id: "exact", "data-templstack-current": "exact" })),
    h("footer", { "data-templstack-current": "off" }, h("a", { href: "/posts/7", id: "below", "data-templstack-current": "prefix" })),
    h("a", { href: "/posts/7", id: "yes", "data-templstack-current": "yes" }),
    h("a", { href: "/posts/7", id: "plain" }),
  );
  const mode = (id) => modeOf(doc.getElementById(id));
  assert.deepEqual(["section", "exact", "below", "yes", "plain"].map(mode), ["prefix", "exact", "off", "off", "exact"]);
  for (const id of ["section", "below", "yes", "plain"]) markCurrent(doc.getElementById(id));
  const current = (id) => doc.getElementById(id).getAttribute("aria-current");
  assert.deepEqual(["section", "below", "yes", "plain"].map(current), ["page", null, null, "page"]);
});

// Scenarios "Server-rendered aria-current" and "Value changed by the
// application".
test("the application's aria-current is never changed", () => {
  const doc = on("https://site.test/", h("a", { href: "/", id: "step", "aria-current": "step" }), h("a", { href: "/", id: "mine" }), h("area", { href: "/", id: "area" }), h("p", { id: "p" }));
  const [step, mine, area, p] = ["step", "mine", "area", "p"].map((id) => doc.getElementById(id));
  for (const el of [step, mine, area, p]) markCurrent(el);
  assert.equal(step.getAttribute("aria-current"), "step");
  assert.equal(mine.getAttribute("aria-current"), "page");
  assert.equal(area.getAttribute("aria-current"), "page");
  assert.equal(p.getAttribute("aria-current"), null, "not a link");
  // A runtime mark the application changed stays when the link stops being
  // current; one it did not change goes.
  mine.setAttribute("aria-current", "false");
  mine.setAttribute("href", "/other");
  area.setAttribute("href", "/other");
  for (const el of [step, mine, area]) markCurrent(el);
  assert.equal(mine.getAttribute("aria-current"), "false");
  assert.equal(area.getAttribute("aria-current"), null);
  step.setAttribute("href", "/other");
  markCurrent(step);
  assert.equal(step.getAttribute("aria-current"), "step");
});

// The author's own aria-current, in either value, through renders of the
// link on the page at /a: [href, aria-current the render writes ("none":
// none), the attribute after it]. A render without one lets the runtime
// decide; the runtime's own mark is never taken for the author's.
const renders = [
  ["/a", "false", "false"],
  ["/a", "none", "page"],
  ["/a", "false", "false"],
  ["/a", "none", "page"],
  ["/b", "page", "page"],
  ["/b", "none", null],
  ["/a", "none", "page"],
  ["/b", "none", null],
];
const authorMark = (mark) => (mark === "none" ? {} : { "aria-current": mark });
const authorAttribute = (mark) => (mark === "none" ? "" : ` aria-current="${mark}"`);

test("the author's aria-current wins across a shard's renders on the server", async () => {
  const { fetch, requests } = fakeFetch();
  const [href, mark] = renders[0];
  const main = h("main", {}, comment('ts# list 1 [[0,"t",""]]'), h("a", { href, id: "l", ...authorMark(mark) }), comment("/ts#"));
  const doc = makeDocument(h("html", {}, h("body", {}, main)));
  withWindow(doc, "https://site.test/a");
  const { signals } = start(doc, {}, { fetch });
  assert.equal(doc.getElementById("l").getAttribute("aria-current"), renders[0][2]);
  for (const [i, [href, mark, want]] of renders.entries()) {
    signals.get("0").set(String(i));
    await settle();
    doc.fragments.set(`r${i}`, () => [h("a", { href, id: "l", ...authorMark(mark) })]);
    requests.at(-1).respond(200, "text/html", `r${i}`);
    for (let j = 0; j < 3; j++) await settle();
    assert.equal(doc.getElementById("l").getAttribute("aria-current"), want, `render ${i}: ${href} ${mark}`);
  }
});

test("the author's aria-current wins across a block's renders in the browser", async () => {
  const table = { d: [[(href, mark) => (b) => `<a id="l" href="${b.esc(href.get())}"${authorAttribute(mark.get())}>x</a>`, ["st", "st"]]] };
  const [href, mark] = renders[0];
  const div = h("div", {}, comment(`ts% d.0 [[0,"t",${JSON.stringify(href)}],[1,"t",${JSON.stringify(mark)}]]`), h("a", { id: "l", href, ...authorMark(mark) }, "x"), comment("/ts%"));
  const doc = on("https://site.test/a", div);
  parsing(doc);
  const { signals } = start(doc, table);
  assert.equal(doc.getElementById("l").getAttribute("aria-current"), renders[0][2]);
  for (const [i, [href, mark, want]] of renders.entries()) {
    signals.get("0").set(href);
    signals.get("1").set(mark);
    await settle();
    assert.equal(doc.getElementById("l").getAttribute("aria-current"), want, `render ${i}: ${href} ${mark}`);
  }
});

// Scenario "Links to the page on screen": the loaded page, and a page
// without its token.
test("the loaded page's links to it are marked, but only on a page with its token", (t) => {
  quiet(t);
  const links = () => [h("a", { href: "/about", id: "about" }), h("a", { href: "/", id: "home" }), h("svg", {}, h("a", { href: "/about", id: "svgLink" }))];
  const doc = on("https://site.test/about", ...links());
  start(doc, {});
  assert.equal(doc.getElementById("about").getAttribute("aria-current"), "page");
  assert.equal(doc.getElementById("home").getAttribute("aria-current"), null);
  assert.equal(doc.getElementById("svgLink").getAttribute("aria-current"), "page");
  const bare = on("https://site.test/about", ...links());
  startRuntime(bare, {}, { token: null });
  assert.equal(bare.getElementById("about").getAttribute("aria-current"), null);
});

// Scenario "Shard content".
test("a shard's new content is marked", async () => {
  const { fetch } = fakeFetch(() => [200, "text/html", "<nav>"]);
  const doc = on("https://site.test/posts", comment(`ts# menu 1 ${JSON.stringify([[0, "t", ""]])}`), comment("/ts#"));
  doc.fragments.set("<nav>", () => h("a", { href: "/posts", id: "inShard" }));
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("x");
  for (let i = 0; i < 5; i++) await settle();
  assert.equal(doc.getElementById("inShard").getAttribute("aria-current"), "page");
});

// Scenario "Reactive href".
test("a link whose href a binding changes is checked again", async () => {
  const table = { c: [[(to) => to.get(), "s"]] };
  const doc = on("https://site.test/posts", h("a", { href: "/posts", id: "link", ...bound("href", "c.0", [[0, "t", "/posts"]]) }));
  const owner = start(doc, table);
  const link = doc.getElementById("link");
  assert.equal(link.getAttribute("aria-current"), "page");
  owner.signals.get("0").set("/other");
  await settle();
  assert.equal(link.getAttribute("href"), "/other");
  assert.equal(link.getAttribute("aria-current"), null);
  owner.signals.get("0").set("/posts");
  await settle();
  assert.equal(link.getAttribute("aria-current"), "page");
});

// Scenario "Navigation bar after a navigation", under both drivers; under
// the Navigation API without precommit handlers the address shows the URL
// before a redirect until the navigation is done, and the destination's
// links are marked for the destination all the same.
const bindShown = (body, token) => startRuntime(body, {}, { token: token ?? "T" });
const current = (doc) => doc.querySelectorAll("a[aria-current]").map((a) => a.getAttribute("href"));

test("history: a page shown in place has its links to itself marked", async (t) => {
  quiet(t);
  const { click, doc } = await setupHistory(t, "/a", { start: bindShown });
  click("to/b");
  for (let i = 0; i < 5; i++) await settle();
  assert.equal(doc.body.getAttribute("class"), "/b");
  assert.deepEqual(current(doc), ["/b"]);
});

test("api: a page shown in place has its links to itself marked, also after a redirect", async (t) => {
  quiet(t);
  for (const precommit of [true, false]) {
    const answer = (r) => (new URL(r.url).pathname === "/b" ? [204, "", "", "", { "X-Templstack-Redirect": "/c", "X-Templstack-Page": testBuild }] : [200, "text/html", new URL(r.url).pathname]);
    const { window, doc } = await setupApi(t, { precommit, answer, start: bindShown });
    await window.go({ url: "/b", sourceElement: doc.getElementById("toB") });
    assert.equal(doc.body.getAttribute("class"), "/c");
    assert.deepEqual(current(doc), ["/c"], `precommit ${precommit}`);
  }
});

// Without a precommit handler the address, and so the document's base,
// still is the URL before the redirect while the destination's links are
// marked: a relative href resolves against the destination all the same.
test("api: relative links are marked for the destination of a redirect", async (t) => {
  quiet(t);
  for (const precommit of [true, false]) {
    const answer = (r) => (new URL(r.url).pathname === "/b" ? [204, "", "", "", { "X-Templstack-Redirect": "/docs/c", "X-Templstack-Page": testBuild }] : [200, "text/html", new URL(r.url).pathname]);
    const { window, doc } = await setupApi(t, { precommit, answer, start: bindShown });
    const { DOMParser } = globalThis;
    globalThis.DOMParser = class {
      parseFromString(text) {
        const next = new DOMParser().parseFromString(text);
        next.body.appendChild(h("a", { href: "c", id: "relative" }));
        return next;
      }
    };
    await window.go({ url: "/b", sourceElement: doc.getElementById("toB") });
    assert.equal(doc.body.getAttribute("class"), "/docs/c");
    assert.equal(doc.getElementById("relative").getAttribute("aria-current"), "page", `precommit ${precommit}`);
  }
});

// A pass over many links reads the document once: the lookups of its base
// and of its address do not grow with the number of links.
const countingDocument = (href, base, links) => {
  const doc = makeDocument(h("html", {}, h("head", {}, ...(base === null ? [] : [h("base", { href: base })])), h("body", {}, ...links)));
  withWindow(doc, href);
  const counts = { base: 0, url: 0 };
  class Counting extends Document {
    get URL() {
      counts.url++;
      return super.URL;
    }
    querySelector(selector) {
      if (selector === "base[href]") counts.base++;
      return super.querySelector(selector);
    }
    get baseURI() {
      counts.base++;
      return super.baseURI;
    }
  }
  Object.setPrototypeOf(doc, Counting.prototype);
  return { doc, counts };
};

test("a pass looks the base up once, however many links it marks", (t) => {
  quiet(t);
  for (const [base, shown] of [[null, false], [null, true], ["https://site.test/docs/", false], ["https://site.test/docs/", true]]) {
    const lookups = [20, 200].map((n) => {
      const links = Array.from({ length: n }, (_, i) => h("a", { href: i === 0 ? "c" : `d${i}`, id: `l${i}` }));
      const { doc, counts } = countingDocument("https://site.test/docs/c", base, links);
      const bind = () => startRuntime(doc, {}, { token: "T" });
      if (shown) showing(doc, "https://site.test/docs/c", bind);
      else bind();
      assert.equal(doc.getElementById("l0").getAttribute("aria-current"), "page", `${base} ${shown}`);
      assert.equal(doc.getElementById("l1").getAttribute("aria-current"), null);
      return counts;
    });
    for (const kind of ["base", "url"]) {
      const [few, many] = lookups.map((counts) => counts[kind]);
      assert.equal(few, many, `${kind} ${base} ${shown}: ${few} and ${many}`);
      assert.ok(many <= 2, `${kind} ${base} ${shown}: ${many}`);
    }
  }
});

test("a pass after the base changed reads the new base", () => {
  const doc = on("https://site.test/docs/c", h("a", { href: "c", id: "rel" }));
  const head = h("head", {}, h("base", { href: "https://site.test/docs/" }));
  doc.documentElement.insertBefore(head, doc.body);
  const rel = doc.getElementById("rel");
  markCurrent(rel);
  assert.equal(rel.getAttribute("aria-current"), "page");
  head.firstChild.setAttribute("href", "https://site.test/other/");
  markCurrent(rel);
  assert.equal(rel.getAttribute("aria-current"), null);
  startRuntime(doc, {}, { token: "T" });
  assert.equal(rel.getAttribute("aria-current"), null);
  head.firstChild.setAttribute("href", "https://site.test/docs/");
  startRuntime(doc, {}, { token: "T" });
  assert.equal(rel.getAttribute("aria-current"), "page");
});
