import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { copiesAttribute, swapPage } from "../navigateSwap.js";
import { createCache } from "../prefetch.js";
import { canonicalPath, followsInPlace, fragmentId, isPageList, matchesPage, prefetches, shouldHandle } from "../navigateRules.js";
import { readHead, runtimeUrl } from "../ownScript.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { setImmediate } from "node:timers/promises";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { fakeObservers } from "./prefetchFake.mjs";
import { start } from "./testStart.mjs";

const here = { href: "https://site.test/posts?page=2" };
const click = { button: 0, defaultPrevented: false, metaKey: false, ctrlKey: false, shiftKey: false, altKey: false };
const link = { href: "https://site.test/about", reload: false, preload: null, rel: "", download: false, target: "" };
const pages = ["/", "/about", "/posts", "/posts/{}"];

// handles runs shouldHandle with the given changes to an ordinary left click
// on a same-origin link to a listed page.
const handles = (eventChanges = {}, linkChanges = {}, location = here, patterns = pages) =>
  shouldHandle({ ...click, ...eventChanges }, { ...link, ...linkChanges }, location, patterns);

// The cases are shared with the server: a Go test reads the same file. path
// is a pathname as URL gives it (percent-encoded).
test("the page matcher agrees with the shared table", () => {
  const cases = JSON.parse(readFileSync(new URL("../testdata/pagematch.json", import.meta.url), "utf8"));
  assert.ok(cases.length > 20);
  for (const { patterns, path, page } of cases) assert.equal(matchesPage(path, patterns), page, `${path} in ${JSON.stringify(patterns)}`);
  // The path as URL gives it.
  assert.equal(matchesPage(new URL("https://site.test/posts/a b").pathname, ["/posts/{}"]), true);
  // An escaped slash inside a segment is data: the mux finds /{} (Serves),
  // whose string parameter then refuses the value (pagematch_test.go,
  // refusedValues, pins the same for /posts/a%2Fb).
  assert.equal(matchesPage("/a%2Fb", ["/{}"]), true);
});

// The spellings are shared with the server: ui/rules_test.go reads the same
// file for canonicalPath, which the generated templstackCanonical copies.
test("the canonical spelling of a path follows the shared table", () => {
  const cases = JSON.parse(readFileSync(new URL("../testdata/canonical.json", import.meta.url), "utf8"));
  assert.ok(cases.length > 20);
  for (const { path, canonical } of cases) assert.equal(canonicalPath(path), canonical, path);
});

test("the shared table holds rest pattern cases, marked rest", () => {
  const cases = JSON.parse(readFileSync(new URL("../testdata/pagematch.json", import.meta.url), "utf8"));
  const rest = cases.filter((c) => c.rest === true);
  assert.ok(rest.length >= 10);
  assert.ok(rest.every((c) => c.patterns.some((p) => p.endsWith("{...}"))));
  assert.ok(cases.filter((c) => c.rest !== true).every((c) => !c.patterns.some((p) => p.includes("{..."))), "every rest case is marked");
});

test("the shared table holds cases with ! entries, marked never", () => {
  const cases = JSON.parse(readFileSync(new URL("../testdata/pagematch.json", import.meta.url), "utf8"));
  const never = cases.filter((c) => c.never === true);
  assert.ok(never.length >= 8);
  for (const c of cases) assert.equal(c.patterns.some((p) => p.startsWith("!")), c.never === true, `${c.path} in ${c.patterns}`);
});

test("a link to a path a ! entry names is left to the browser and never fetched ahead", () => {
  const list = ["/", "/posts/{}", "!/posts/feed"];
  const feed = { ...link, href: "https://site.test/posts/feed", preload: "hover" };
  assert.equal(handles({}, feed, here, list), false);
  assert.equal(prefetches(feed, here, list), false);
  assert.equal(handles({}, { ...feed, href: "https://site.test/posts/7" }, here, list), true);
});

test("a ! entry is never a page and is validated as a pattern", () => {
  assert.equal(isPageList(["/posts/{}", "!/posts/feed", "!/api/{...}", "!/x/{}"]), true);
  for (const bad of ["!", "!posts", "!/a/{...}/b", "!/{x}", "!!/a", "!/a/"]) assert.equal(isPageList(["/", bad]), false, bad);
});

test("a page list is well formed only with every pattern well formed", () => {
  for (const list of [null, [], ["/"], ["/a", "/a/{}", "/files/{...}", "/{...}", "/posts/{}/files/{...}"]]) {
    assert.equal(isPageList(list), true, JSON.stringify(list));
  }
  for (const list of [
    ["/a/{...}/b"],
    ["/{...}/{...}"],
    ["/{..}"],
    ["/{x}"],
    ["/a{}"],
    ["/files/{...}x"],
    ["/a/"],
    ["//a"],
    ["a"],
    ["/", 7],
    "/a",
    {},
  ]) {
    assert.equal(isPageList(list), false, JSON.stringify(list));
  }
});


test("a plain click on a same-origin link to a listed page is handled", () => {
  assert.equal(handles(), true);
  assert.equal(handles({}, { target: "_self" }), true);
  assert.equal(handles({}, { target: "_SELF" }), true);
  assert.equal(handles({}, { href: "https://site.test/about#team" }), true);
  assert.equal(handles({}, { href: "https://site.test/posts/7?x=1" }), true);
  assert.equal(handles({}, { href: "http://site.test/about" }, { href: "http://site.test/" }), true);
  for (const rel of ["nofollow", "noexternal", "external-link", "noopener noreferrer"]) assert.equal(handles({}, { rel }), true, rel);
});

test("a link to a path outside the list is left to the browser", () => {
  assert.equal(handles({}, { href: "https://site.test/files/report.pdf" }), false);
  assert.equal(handles({}, {}, here, []), false, "an empty list");
});

test("without a list, links load as documents", () => {
  assert.equal(handles({}, {}, here, null), false);
  assert.equal(handles({}, { href: "https://site.test/files/report.pdf" }, here, null), false);
});

test("until the list has loaded, links load as documents", () => {
  assert.equal(shouldHandle(click, link, here, undefined), false);
});

test("data-templstack-reload on the link or an ancestor means a normal load", () => {
  assert.equal(handles({}, { reload: true }), false);
});

test("rel external, download and other targets are left to the browser", () => {
  for (const rel of ["external", "external nofollow", "nofollow External", "noopener\texternal"]) assert.equal(handles({}, { rel }), false, rel);
  assert.equal(handles({}, { download: true }), false);
  for (const target of ["_blank", "_parent", "_top", "frame"]) {
    assert.equal(handles({}, { target }), false, target);
  }
});

test("modifier keys leave the click to the browser", () => {
  for (const key of ["metaKey", "ctrlKey", "shiftKey", "altKey"]) {
    assert.equal(handles({ [key]: true }), false, key);
  }
});

test("only the primary button is handled", () => {
  assert.equal(handles({ button: 1 }), false);
  assert.equal(handles({ button: 2 }), false);
});

test("a cancelled click is left alone", () => {
  assert.equal(handles({ defaultPrevented: true }), false);
});

test("a change of the fragment only is left to the browser", () => {
  assert.equal(handles({}, { href: "https://site.test/posts?page=2#top" }), false);
  assert.equal(handles({}, { href: "https://site.test/posts?page=2#" }), false);
  const atTop = { href: "https://site.test/posts?page=2#top" };
  assert.equal(handles({}, { href: "https://site.test/posts?page=2#top" }, atTop), false);
  assert.equal(handles({}, { href: "https://site.test/posts?page=2" }, atTop), false);
  // The same URL without fragment loads the page again, in place.
  assert.equal(handles({}, { href: here.href }), true);
  // Another query is another page.
  assert.equal(handles({}, { href: "https://site.test/posts?page=3#top" }), true);
});

test("other origins and schemes are left to the browser", () => {
  for (const href of [
    "https://other.test/about",
    "http://site.test/about", // another scheme is another origin
    "https://site.test:8443/about",
    "mailto:a@site.test",
    "javascript:alert(1)",
    "not a url",
  ]) {
    assert.equal(handles({}, { href }, here, null), false, href);
  }
  assert.equal(handles({}, { href: "file:///about" }, { href: "file:///index" }, null), false);
});

test("the rule without a click is the same as with one", () => {
  assert.equal(followsInPlace(link, here, pages), true);
  assert.equal(followsInPlace({ ...link, reload: true }, here, pages), false);
  assert.equal(followsInPlace({ ...link, href: "https://site.test/nothing" }, here, pages), false);
});

test("a link followed in place is fetched ahead unless its preload is off (prefetch.js decides on which trigger)", () => {
  assert.equal(prefetches(link, here, pages), true, "on press by default");
  assert.equal(prefetches({ ...link, preload: "hover" }, here, pages), true);
  assert.equal(prefetches({ ...link, preload: "off" }, here, pages), false);
  assert.equal(prefetches({ ...link, preload: "hover", reload: true }, here, pages), false);
  assert.equal(prefetches({ ...link, preload: "hover", href: "https://site.test/nothing" }, here, pages), false);
  assert.equal(prefetches({ ...link, preload: "hover" }, here, undefined), false);
  assert.equal(prefetches({ ...link, preload: "visible" }, here, pages), true);
  assert.equal(prefetches({ ...link, preload: "eager" }, here, pages), true, "as no value: on press");
  assert.equal(prefetches({ ...link, preload: "hover", href: here.href }, here, pages), false, "the URL on screen");
  assert.equal(prefetches({ ...link, preload: "hover", href: "https://site.test/posts" }, here, pages), true, "another query");
});

test("a page of another route tree is neither fetched ahead nor in place", () => {
  // The page list of the handler that served this page: another tree's
  // /admin is not in it, so the link loads as a document.
  const lan = ["/p/{}", "/t/{}"];
  const admin = { ...link, href: "https://site.test/admin", preload: "hover" };
  assert.equal(handles({}, { href: admin.href }, here, lan), false);
  assert.equal(followsInPlace(admin, here, lan), false);
  for (const preload of ["hover", "visible", "eager"]) assert.equal(prefetches({ ...admin, preload }, here, lan), false, preload);
  assert.equal(followsInPlace({ ...link, href: "https://site.test/p/abc" }, here, lan), true);
});

// The History driver: a page fetched ahead on hover and once visible is
// used by the click.
for (const value of ["hover", "visible"]) {
  test(`history: a ${value} prefetch is used by the click`, async (t) => {
    const io = fakeObservers();
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const { doc, click, requests, navigated } = await setupHistory(t, "/a", { before: (window) => (window.IntersectionObserver = io.Observer) });
    const target = doc.getElementById("to/b");
    target.setAttribute("data-templstack-preload", value);
    start(doc.body, {});
    if (value === "hover") doc.dispatchEvent({ type: "pointerover", target });
    else io.show(target);
    t.mock.timers.tick(200);
    assert.equal(requests.length, 1);
    click("to/b");
    for (let i = 0; i < 5; i++) await setImmediate();
    assert.equal(requests.length, 1);
    assert.deepEqual(navigated, ["/b"]);
  });
}

test("the cache keeps an entry for 30 seconds", () => {
  let now = 1000;
  const cache = createCache(() => now);
  cache.put("/a", "page a");
  now += 30_000;
  assert.equal(cache.has("/a"), true);
  now += 1;
  assert.equal(cache.has("/a"), false);
  assert.equal(cache.take("/a"), undefined);
});

test("the cache gives an entry once", () => {
  const cache = createCache(() => 0);
  cache.put("/a", "page a");
  assert.equal(cache.has("/a"), true);
  assert.equal(cache.take("/a"), "page a");
  assert.equal(cache.has("/a"), false);
  assert.equal(cache.take("/a"), undefined);
});

test("the cache holds one entry per URL, the latest", () => {
  let now = 0;
  const cache = createCache(() => now);
  cache.put("/a", "old");
  now = 20_000;
  cache.put("/a", "new");
  now = 40_000; // the old entry would have expired
  assert.equal(cache.take("/a"), "new");
  assert.equal(cache.take("/a"), undefined);
});

test("the cache drops the oldest entry beyond 8", () => {
  const cache = createCache(() => 0);
  for (let i = 0; i < 9; i++) cache.put(`/${i}`, i);
  assert.equal(cache.has("/0"), false);
  for (let i = 1; i < 9; i++) assert.equal(cache.take(`/${i}`), i);
});

test("a renewed entry counts as the newest", () => {
  const cache = createCache(() => 0);
  for (let i = 0; i < 8; i++) cache.put(`/${i}`, i);
  cache.put("/0", "again");
  cache.put("/8", 8);
  assert.equal(cache.take("/0"), "again");
  assert.equal(cache.has("/1"), false);
});

test("fragment ids are decoded", () => {
  assert.equal(fragmentId("#team"), "team");
  assert.equal(fragmentId("#a%20b"), "a b");
  assert.equal(fragmentId("#100%"), "100%");
  assert.equal(fragmentId(""), "");
});

test("only the html element's own attributes are copied", () => {
  for (const name of ["lang", "dir", "class", "data-theme", "data-templstack-reload"]) assert.equal(copiesAttribute(name), true, name);
  for (const name of ["data-templstack", "data-ts-ab12.0"]) assert.equal(copiesAttribute(name), false, name);
});

test("the swap replaces the body element and keeps every child", () => {
  const oldBody = h("body", { class: "pageA", onclick: "x" }, "\n", h("h1", {}, "A"), "\n");
  const doc = makeDocument(
    h("html", { lang: "en", class: "old", "data-templstack": "ready", "data-ts-ab12.0": "b title []" }, h("head", {}), oldBody),
  );
  doc.title = "A";
  // No whitespace between the elements: a live child list loses every other
  // one when it is walked while its nodes move.
  const next = makeDocument(
    h("html", { lang: "de", dir: "rtl" }, h("head", {}), h("body", { class: "pageB" }, h("h1", {}, "B"), h("p", {}), h("ul", {}), h("a", {}))),
  );
  next.title = "B";
  const body = swapPage(doc, next);
  assert.equal(doc.body, body);
  assert.equal(oldBody.parentNode, null, "the old body is gone with its listeners");
  assert.deepEqual(
    body.childNodes.map((n) => n.localName),
    ["h1", "p", "ul", "a"],
  );
  assert.equal(body.getAttribute("class"), "pageB");
  assert.equal(doc.title, "B");
  assert.deepEqual(
    doc.documentElement.attributes.map((a) => [a.name, a.value]),
    [
      ["lang", "de"],
      ["data-templstack", "ready"],
      ["data-ts-ab12.0", "b title []"],
      ["dir", "rtl"],
    ],
  );
});

test("among the entries that cover a path the most specific decides, the ! entry on a tie", () => {
  const tree = ["/{...}", "!/api/{}", "/api/docs"];
  assert.equal(matchesPage("/api/docs", tree), true, "a literal page beats a ! entry with a parameter");
  assert.equal(matchesPage("/api/x", tree), false);
  assert.equal(matchesPage("/other", tree), true);
  assert.equal(matchesPage("/posts/feed", ["/posts/{}", "!/posts/feed"]), false, "a more specific ! entry");
  assert.equal(matchesPage("/posts/7", ["/posts/{}", "!/posts/{}"]), false, "the same pattern: the ! entry wins");
  const rest = ["/{...}", "!/api/{...}", "/api/docs/intro"];
  assert.deepEqual(["/api/docs/intro", "/api/docs", "/x"].map((p) => matchesPage(p, rest)), [true, false, true]);
  assert.equal(matchesPage("/files", ["/files/{...}", "!/files"]), false, "an exact pattern beats a rest one");
});

test("the head digest is read from the framework's own script element", () => {
  const page = (...scripts) => {
    const doc = makeDocument(h("html", {}, h("head", {}, h("style", {}, "anything"), ...scripts), h("body", {})));
    doc.defaultView = { location: { href: "https://site.test/a" } };
    return doc;
  };
  const own = (digest) => h("script", { src: runtimeUrl, ...(digest === undefined ? {} : { "data-templstack-head": digest }) });
  assert.equal(readHead(page(own("d1"))), "d1");
  assert.equal(readHead(page(own("d1"), h("script", { src: "/other.js", "data-templstack-head": "d2" }))), "d1", "another script does not count");
  assert.equal(readHead(page(own(undefined))), null, "none");
  assert.equal(readHead(page(own(""))), null, "empty");
  assert.equal(readHead(page(own("d1"), own("d2"))), null, "two that disagree");
});
