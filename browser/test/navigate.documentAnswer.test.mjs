// The server's answer that a destination loads as a document
// (ui/render.go answerDocument): 204 with this build and no redirect, for
// a page marked csr=false or one of another head digest, so the flash its
// render would read waits for the document load. The runtime loads that
// address as a document, as it loads a page of another head, under both
// drivers: a link's address, the destination a link's redirect met, a
// procedure's redirect. Every navigation's fetch names the head digest on
// screen in X-Templstack-Head.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { h, on } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const wait = () => sleep(5);

// Each driver's page of another head digest, in its fake.
const otherHead = { history: "/bare/x", api: "/other/x" };

// answer: /x answers that it loads as a document; /r redirects to /x, /o
// to the driver's page of another head; every other path is its page.
const answer = (driver) => (r) => {
  const path = new URL(r.url).pathname;
  if (path === "/x") return [204, "", ""];
  if (path === "/nobuild") return [204, "", "", "", { "X-Templstack-Page": null }];
  if (path === "/otherbuild") return [204, "", "", "", { "X-Templstack-Page": "build2" }];
  if (path === "/r") return [204, "", "", "", { "X-Templstack-Redirect": "/x" }];
  if (path === "/o") return [204, "", "", "", { "X-Templstack-Redirect": otherHead[driver] }];
  return [200, "text/html", path];
};

// arrange shows /a under driver with links to /x, /r, /o and the page of
// another head, and a button whose procedure redirects to the address
// to(): follow(path) clicks the link to path, call() the button.
const arrange = async (t, driver) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  let owner = null;
  const options = { answer: answer(driver), start: () => owner?.dispose() };
  const s = driver === "history" ? await setupHistory(t, "/a", options) : await setupApi(t, { path: "/a", ...options });
  for (const path of ["/x", "/r", "/o", "/nobuild", "/otherbuild", otherHead[driver]]) s.doc.body.appendChild(h("a", { href: path, id: `link${path}` }));
  const redirect = { to: "/x" };
  const button = h("button", { ...on("click", "c.0", ["app.save"]) });
  s.doc.body.appendChild(button);
  const table = { c: [[(save) => async () => { await save.call(); }, "p"]] };
  const fetch = async () => {
    const headers = { "x-templstack-redirect": redirect.to };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  owner = start(s.doc.body, table, { fetch });
  const follow = async (path) => {
    if (driver === "history") s.click(`link${path}`);
    else await s.window.go({ url: path, sourceElement: link(s.doc, `link${path}`) });
    await wait();
  };
  const call = async (to) => {
    redirect.to = to;
    button.dispatch("click");
    await wait();
  };
  return { ...s, follow, call };
};

for (const driver of ["history", "api"]) {
  test(`${driver}: a link whose page loads as a document loads it, as a page of another head; the fetch names the head on screen`, async (t) => {
    const short = await arrange(t, driver);
    await short.follow("/x");
    const other = await arrange(t, driver);
    await other.follow(otherHead[driver]);
    assert.deepEqual(short.window.loads, [["assign", `${origin}/x`]]);
    assert.deepEqual(other.window.loads, [["assign", `${origin}${otherHead[driver]}`]]);
    assert.equal(short.requests[0].init.headers["X-Templstack-Head"], "head1");
  });

  test(`${driver}: a 204 without the build, or of another build, to a click loads the address as a document, as before`, async (t) => {
    for (const path of ["/nobuild", "/otherbuild"]) {
      const s = await arrange(t, driver);
      await s.follow(path);
      assert.deepEqual([s.window.loads, s.requests.length], [[["assign", `${origin}${path}`]], 1], path);
    }
  });

  test(`${driver}: a link whose redirect meets a page that loads as a document loads that page, not the link`, async (t) => {
    const short = await arrange(t, driver);
    await short.follow("/r");
    const other = await arrange(t, driver);
    await other.follow("/o");
    assert.deepEqual(short.window.loads, [["assign", `${origin}/x`]]);
    assert.deepEqual(other.window.loads, [["assign", `${origin}${otherHead[driver]}`]]);
    assert.deepEqual(short.requests.map((r) => new URL(r.url).pathname), ["/r", "/x"]);
  });

  test(`${driver}: a procedure's redirect to a page that loads as a document loads it, as one to a page of another head`, async (t) => {
    const short = await arrange(t, driver);
    await short.call("/x");
    const other = await arrange(t, driver);
    await other.call(otherHead[driver]);
    assert.equal(short.window.loads.length, 1);
    assert.deepEqual(short.window.loads, other.window.loads.map(([how, url]) => [how, url.replace(otherHead[driver], "/x")]));
  });
}
