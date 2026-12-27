// The development checks and islands (design-pages-islands.md 1.2, 9): the
// server's first load renders a Component island's content inline, the
// browser's render writes the comments with defer and no content, which it
// loads after the bind. Both checks (blockPage.js on first load,
// navigateCheck.js after a view navigation) compare the islands' comments,
// without tokens, generations or the form of signal entries, and skip a
// Component's body; Defer's and Lazy's fallbacks are compared as written.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { islandsAside } from "../blockIsland.js";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, withWindow } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import "../blockPage.js";

test("islandsAside: a Component's content and the browser's empty defer are one; tokens, generations and signal entries aside", () => {
  const server = '<p><!--ts# T1 app.cards 0.1 every=5000 live=42 [["0:0"],"10"]--><b>x</b><!--ts# T1 app.inner 0.1.1 []--><i></i><!--/ts# T1--><!--/ts# T1--></p>';
  const browser = '<p><!--ts# T2 app.cards 0.1 defer every=5000 live=0 [["0:0","i","1"],"10"]--><!--/ts# T2--></p>';
  assert.equal(islandsAside(server), islandsAside(browser));
  assert.equal(islandsAside(browser), '<p><!--ts# app.cards 0.1 defer every=5000 live ["0:0","10"]--><!--/ts#--></p>');
});

// The markup of a check holds the page's text as it is: text that starts a
// shard's comment again and again without ever ending one made the lazy scan
// run to the end from each start, 5 s for 40000 of them, growing with their
// square. The bound leaves room for a slow machine.
test("islandsAside is linear in text that starts comments and ends none", () => {
  const text = "<!--ts# ".repeat(40000);
  const shard = "<!--ts# T app.cards 0.1 defer []--><!--/ts# T-->";
  const start = performance.now();
  assert.equal(islandsAside(text), text);
  assert.equal(islandsAside(`${shard}<p>${text}</p>`), `<!--ts# app.cards 0.1 defer []--><!--/ts#--><p>${text}</p>`);
  assert.ok(performance.now() - start < 1000, `took ${performance.now() - start} ms`);
});

test("islandsAside keeps a shard's time limit: a limit the two renders write differently is a difference", () => {
  const limited = (limit) => `<!--ts# T app.cards 0.1 defer every=5000 ${limit} []--><!--/ts# T-->`;
  assert.equal(islandsAside(limited("limit=300")), '<!--ts# app.cards 0.1 defer every=5000 limit=300 []--><!--/ts#-->');
  assert.notEqual(islandsAside(limited("limit=300")), islandsAside(limited("limit=0")));
  assert.notEqual(islandsAside(limited("limit=300")), islandsAside(limited("")));
});

test("islandsAside keeps Defer's and Lazy's fallbacks, and every difference outside the comments' payloads", () => {
  const fallback = (text) => `<!--ts# T app.cards 0.1 lazy []--><i>${text}</i><!--/ts# T-->`;
  assert.notEqual(islandsAside(fallback("a")), islandsAside(fallback("b")));
  assert.notEqual(islandsAside('<!--ts# T app.cards 0.1 defer []--><!--/ts# T-->'), islandsAside('<!--ts# T app.cards 0.2 defer []--><!--/ts# T-->'));
  assert.notEqual(islandsAside('<!--ts# T app.cards 0.1 defer ["a"]--><!--/ts# T-->'), islandsAside('<!--ts# T app.cards 0.1 defer ["b"]--><!--/ts# T-->'));
  // Without bodies (a region whose islands loaded since): every body aside.
  assert.equal(islandsAside(fallback("a"), false), islandsAside('<!--ts# T app.cards 0.1 lazy []--><b>loaded</b><!--/ts# T-->', false));
});

const file = "view-0123456789abcdef01234567.js";

/** view is a page view placing app.cards with Component and Defer. */
const view = (fallback) => ({
  default: [
    () => (b) => {
      const v_n = b.state("i", 1n);
      return b.island("component", "app.cards", [v_n], null) + b.island("defer", "app.cards", [v_n], () => `<i>${fallback}</i>`);
    },
    [],
  ],
});

const page = (t, module) => {
  const errors = captureErrors(t);
  const region = [comment('ts# app.cards 0.1 [["0:0","i","1"]]'), h("b", {}, "cards"), comment("/ts#"), comment('ts# app.cards 0.2 defer [["0:0","i","1"]]'), h("i", {}, "wait"), comment("/ts#")];
  const doc = makeDocument(h("html", {}, h("body", {}, comment("ts& page"), ...region, comment("/ts&"), comment(`ts= ${JSON.stringify({ v: [file, [], []] })}`))));
  withWindow(doc, "https://site.test/cards");
  parsing(doc);
  const fetch = () => Promise.reject(new Error("no network"));
  start(doc, {}, { dev: true, importView: async () => module, fetch, loadFetch: fetch });
  return errors;
};

const differences = (errors) => errors.map(([message]) => message).filter((m) => m.includes("differently"));

test("the first-load check of a page with islands: silent where the islands agree, a report where a fallback differs", async (t) => {
  const same = page(t, view("wait"));
  await settle();
  await settle();
  assert.deepEqual(differences(same), []);
  const other = page(t, view("later"));
  await settle();
  await settle();
  assert.equal(differences(other).length, 1);
});
