// A view navigation in a slash tree to the other form of a page's address
// whose redirect the form rule of destinations refuses (a backslash in the
// query, more than 4096 bytes): the browser does not build that redirect,
// it goes to the server, whose HTTP redirect (an opaque redirect to the
// runtime's fetch) loads the address as a document.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { origin } from "./navigateHistoryFake.mjs";
import { items, settle, setup } from "./navigateViewFake.mjs";

const nameOf = (path) => path.split("/").filter(Boolean).join("/");
const long = "x".repeat(5000);

/**
 * slashSetup is setup for a slash tree with links to /y, written without
 * the slash, with the queries below; as its route handler after the fix,
 * the server answers a GET of an address without the final slash with the
 * HTTP redirect to the address with it.
 */
const slashSetup = (t) =>
  setup(t, {
    slash: true,
    reads: (path) => [["posts.list", [nameOf(path)], "[t]", items(nameOf(path))]],
    answer: (path, request) => (path === "/" || path.endsWith("/") ? undefined : [308, "", "", `${origin}${path}/${new URL(String(request.url)).search}`]),
    extra: () => ({ layout: [h("a", { href: "/y?q=a\\b", id: "backslash" }), h("a", { href: `/y?q=${long}`, id: "long" }), h("a", { href: "/y?q=a", id: "plain" })] }),
  });

for (const [id, search] of [["backslash", "?q=a\\b"], ["long", `?q=${long}`]]) {
  test(`a link whose redirect the rule refuses (${id}): the server's navigation, loaded as a document`, async (t) => {
    const s = await slashSetup(t);
    s.click(id);
    await settle();
    assert.deepEqual(s.methods(), ["GET /y"]);
    assert.deepEqual(s.window.loads, [["assign", `${origin}/y${search}`]]);
  });
}

test("a link whose redirect the rule accepts: still built in the browser, one page data request", async (t) => {
  const s = await slashSetup(t);
  s.click("plain");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.window.loads], [["POST /y/"], ["browser"], []]);
});
