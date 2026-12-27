// The head region of a page a navigation renders in the browser
// (viewHead.js): headKey and mergeHead against the server's table
// (testdata/headmerge.json, written by ui/headmerge_test.go), and the
// rewrite of a frame document's head region in two parts, which the swap
// then takes as a server navigation's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { headKey, mergeHead, mergeViewHead } from "../viewHead.js";
import { headMarker } from "../navigateSwap.js";
import { swapPage } from "../navigate.js";
import { comment, h, makeDocument } from "./fakeDom.mjs";

const { keys, merge } = JSON.parse(readFileSync(new URL("../testdata/headmerge.json", import.meta.url), "utf8"));
const token = "BBBBBBBBBBBBBBBBBBBBBBBBBB";
const shown = "AAAAAAAAAAAAAAAAAAAAAAAAAA";

test("headKey is the server's key of each element, read from its attributes as the parser decoded them", () => {
  assert.ok(keys.length >= 25);
  for (const { html, name, attrs, key } of keys) {
    assert.equal(headKey(h(name, Object.fromEntries(attrs))), key, html);
  }
});

// A regular expression anchored at the end took 3 s for 40000 inner spaces
// and grows with their square; the scan takes under a millisecond. The
// bound leaves room for a slow machine.
test("headKey is linear in the spaces inside a name or a rel", () => {
  const inner = " ".repeat(60000);
  const start = performance.now();
  assert.equal(headKey(h("meta", { name: ` a${inner}b\u0085` })), `meta a${inner}b`);
  assert.equal(headKey(h("link", { rel: `\tA${inner}b ` })), "link a b");
  assert.ok(performance.now() - start < 1000, `took ${performance.now() - start} ms`);
});

test("mergeHead merges every case as the server does, also from the two parts of a frame document", () => {
  assert.ok(merge.length >= 15);
  for (const { name, literal, before, page, after, merged } of merge) {
    assert.deepEqual(mergeHead([literal, ...before, ...page, ...after]), merged, name);
    // The frame document's parts: head and blocks before, merged; blocks after, merged.
    assert.deepEqual(mergeHead([mergeHead([literal, ...before]), ...page, mergeHead(after)]), merged, `${name}, split`);
  }
});

// sources maps each element element() built to the markup it stands for.
const sources = new WeakMap();

/**
 * element builds the element of html, one start tag with double-quoted
 * attributes and, for a title, its text: the markup of the table's cases.
 */
const element = (html) => {
  const m = /^<(\w+)((?: [\w:-]+="[^"]*")*)>(?:([^<]*)<\/\1>)?$/.exec(html);
  assert.ok(m, html);
  const el = h(m[1], Object.fromEntries(Array.from(m[2].matchAll(/([\w:-]+)="([^"]*)"/g), ([, n, v]) => [n, v])), ...(m[3] ? [m[3]] : []));
  sources.set(el, html);
  return el;
};

/** markers are the comments of a frame document's head region with token. */
const markers = (t = token) => [`${headMarker} ${t}`, `${headMarker} ${t} page`, `/${headMarker} ${t}`];

/** answer is a frame document whose head holds a charset, then the given children. */
const answer = (...children) => makeDocument(h("html", {}, h("head", {}, h("meta", { charset: "utf-8" }), ...children), h("body", {})));

/** split is a frame document's region: before, the separator, after. */
const split = (before, after, [start, separator, end] = markers()) => answer(comment(start), ...before.map(element), comment(separator), ...after.map(element), comment(end));

/** region returns the head's children after its charset, comments as data, elements as their markup. */
const region = (doc) => doc.head.childNodes.slice(1).map((n) => (n.nodeType === 8 ? n.data : sources.get(n)));

const html = (pairs) => pairs.map(([, markup]) => markup);

test("mergeViewHead writes before, the view's blocks and after, merged, without the separator", () => {
  for (const { name, literal, before, page, after, merged } of merge) {
    const next = split(html(mergeHead([literal, ...before])), html(mergeHead(after)));
    assert.equal(
      mergeViewHead(next, token, page, (markup) => [element(markup)]),
      true,
      name,
    );
    const [start, , end] = markers();
    assert.deepEqual(region(next), [start, ...html(merged), end], name);
  }
});

test("the rewritten region is one the swap takes", () => {
  const next = split(['<meta name="description" content="layout">'], ['<link rel="canonical" href="/a">']);
  mergeViewHead(next, token, [[["title", "<title>Post</title>"]], [["meta description", '<meta name="description" content="post">']]], (markup) => [element(markup)]);
  const live = answer(comment(`${headMarker} ${shown}`), h("title", {}, "Before"), comment(`/${headMarker} ${shown}`));
  swapPage(live, next, shown, token);
  assert.deepEqual(region(live), [`${headMarker} ${token}`, "<title>Post</title>", '<meta name="description" content="post">', '<link rel="canonical" href="/a">', `/${headMarker} ${token}`]);
});

test("without a head region in two parts nothing changes", () => {
  const title = "<title>T</title>";
  const [start, separator, end] = markers();
  const cases = {
    "no separator (a GET's region)": answer(comment(start), element(title), comment(end)),
    "another token": split([title], [], markers(shown)),
    "the separator before the start": answer(comment(separator), comment(start), element(title), comment(end)),
    "two separators": answer(comment(start), comment(separator), comment(separator), comment(end)),
    "no region": answer(element(title)),
  };
  for (const [name, next] of Object.entries(cases)) {
    const before = region(next);
    assert.equal(mergeViewHead(next, token, [[["title", "<title>View</title>"]]], () => assert.fail("parsed")), false, name);
    assert.deepEqual(region(next), before, name);
  }
  assert.equal(mergeViewHead(split([title], []), null, [], () => []), false, "no token");
});
