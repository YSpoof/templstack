// A view navigation's page data request names the head digest on screen in
// X-Templstack-Head, as a GET navigation does (navigateFetch.js
// navigateHeaders). The server's short answer to it (204 with this build,
// no redirect: the page's GET navigation would need another head, so the
// flash waits) loads the destination as a document, under both drivers. A
// prefetch is never answered so by the server (a flash waiting declines it
// without the build); given that answer anyway, it is dropped as declined,
// and the click's own request decides.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start as startRuntime, startPageRegion } from "../runtime.js";
import { h } from "./fakeDom.mjs";
import { page, table } from "./navigateRegionFake.mjs";
import { hover, origin } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { settle, setup as setupView, viewFile, viewRegion } from "./navigateViewFake.mjs";

/** posts are the page data requests of requests. */
const posts = (requests) => requests.filter((r) => r.init.method === "POST");

/** short is the short answer: 204, the build (asPage adds it), no redirect. */
const short = [204, "", ""];

test("history: a view navigation sends the head on screen; answered short, it loads the destination as a document", async (t) => {
  const s = await setupView(t, { post: () => short });
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  s.click("to/a");
  await settle();
  const sent = posts(s.requests);
  assert.deepEqual([s.methods(), sent.at(-1)?.init.headers["X-Templstack-Head"], s.window.loads], [["POST /a"], "head1", [["assign", `${origin}/a`]]]);
});

test("api: a view navigation sends the head on screen; answered short, it loads the destination as a document", async (t) => {
  const imports = [];
  const importView = async (name) => (name === "pages.js" ? { slash: false } : (imports.push(name), viewRegion));
  // The region fake's pages, which announce a frame, bound as the runtime's
  // boot binds them (navigate.flashed.test.mjs).
  const current = { owner: null };
  let s = null;
  s = await setupApi(t, {
    pageOf: page,
    navigation: { views: Promise.resolve({ "/{}": viewFile }), importView },
    answer: (r) => (r.init.method === "POST" ? short : [200, "text/html", new URL(r.url).pathname]),
    boot: (doc) => {
      current.owner = startRuntime(doc, table, { token: doc.querySelector("script").getAttribute("data-templstack-token"), fetch: globalThis.fetch });
    },
    start: (body, token, refresh, region) => {
      if (region !== null) return startPageRegion(s.doc, region, token);
      current.owner.dispose();
      current.owner = startRuntime(body, table, { token });
    },
  });
  t.after(() => current.owner.dispose());
  s.doc.body.appendChild(h("a", { href: "/x", id: "toX" }));
  // The first navigation to the route is its GET, which loads the view's module.
  await s.window.go({ url: "/b", sourceElement: s.doc.getElementById("to/b") });
  await settle();
  await s.window.go({ url: "/x", sourceElement: s.doc.getElementById("toX") });
  await settle();
  const sent = posts(s.requests);
  assert.deepEqual([imports, sent.length, sent[0]?.init.headers["X-Templstack-Head"], s.window.loads], [[viewFile], 1, "head1", [["assign", `${origin}/x`]]]);
});

test("a view prefetch sends the head too; answered short, it is dropped as declined: the click sends its own request", async (t) => {
  const s = await setupView(t, { post: (path, r) => (r.init.headers["X-Templstack-Prefetch"] === "1" ? short : undefined) });
  s.doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(s.doc, "to/a");
  const ahead = posts(s.requests).at(-1)?.init.headers;
  assert.ok(ahead && !Object.keys(ahead).some((name) => name.toLowerCase() === "accept"), "a data request asks for no HTML: no Accept header");
  s.click("to/a");
  await settle();
  assert.deepEqual([ahead?.["X-Templstack-Prefetch"], ahead?.["X-Templstack-Head"], s.methods(), s.renders, s.window.loads], ["1", "head1", ["POST /a", "POST /a"], ["browser"], []]);
});
