// templstack:navigate's detail.status: the HTTP status of the answer the page
// on screen came from. A fetched page reports its answer's status (an error
// page shown in place too), a followed redirect its final answer's, a page
// its view rendered in the browser 200, and a change of URL state alone the
// status of the page it changes.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";

// The answers: /missing a 404 page, /broken a 500 page, /moved the
// framework's redirect to /missing; any other path a 200 page.
const answer = (request) => {
  const path = new URL(request.url).pathname;
  if (path === "/moved") return [204, "", "", "", { "X-Templstack-Redirect": "/missing" }];
  return [{ "/missing": 404, "/broken": 500 }[path] ?? 200, "text/html", path];
};

// declare binds page as URL state (an int, 1 at first) on the page on
// screen, so a link to ?page=N changes URL state alone.
const declare = (doc) => start(doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]]))), { a: [[(page) => String(page.get()), "s"]] });

const statuses = (doc) => {
  const heard = [];
  doc.addEventListener("templstack:navigate", (event) => heard.push([new URL(event.detail.url).pathname + new URL(event.detail.url).search, event.detail.swap, event.detail.status]));
  return heard;
};

for (const [driver, setup] of [
  ["history", (t, before) => setupHistory(t, "/a", { answer, before })],
  ["api", (t) => setupApi(t, { answer })],
]) {
  test(`${driver}: a page shown in place reports the status of its answer, a redirect its final one's`, async (t) => {
    const s = await setup(t);
    const heard = statuses(s.doc);
    for (const to of ["/missing", "/broken", "/b", "/moved"]) {
      await follow(to, {});
      await settle();
    }
    assert.deepEqual(heard, [
      ["/missing", "body", 404],
      ["/broken", "body", 500],
      ["/b", "body", 200],
      ["/missing", "body", 404],
    ]);
  });

  // A back or forward fetches the entry's page again: its answer's status.
  test(`${driver}: back to an error page reports the status of its answer again`, async (t) => {
    const s = await setup(t);
    await follow("/missing", {});
    await settle();
    await follow("/b", {});
    await settle();
    const heard = statuses(s.doc);
    if (driver === "history") s.history.back();
    else await s.window.go({ url: "/missing", navigationType: "traverse", key: "k1" });
    await settle();
    assert.deepEqual(heard, [["/missing", "body", 404]]);
  });

  test(`${driver}: a change of URL state alone keeps the status of the page it changes`, async (t) => {
    const s = await setup(t);
    const heard = statuses(s.doc);
    const first = declare(s.doc);
    await follow("/a?page=2", {});
    await settle();
    await follow("/missing", {});
    await settle();
    first.dispose(); // the page left, as the runtime's boot releases it
    declare(s.doc);
    await follow("/missing?page=3", {});
    await settle();
    assert.deepEqual(heard, [
      ["/a?page=2", "none", 200],
      ["/missing", "body", 404],
      ["/missing?page=3", "none", 404],
    ]);
  });
}

// The loaded page's status is its document's (Navigation Timing's
// responseStatus), where the browser reports it.
test("history: a change of URL state alone on a loaded error page reports the document's status", async (t) => {
  const s = await setupHistory(t, "/a", { answer, before: (window) => (window.performance = { getEntriesByType: (type) => (type === "navigation" ? [{ responseStatus: 404 }] : []) }) });
  const heard = statuses(s.doc);
  declare(s.doc);
  await follow("/a?page=2", {});
  await settle();
  assert.deepEqual(heard, [["/a?page=2", "none", 404]]);
});

test("a page its view rendered in the browser reports 200; an error page the server answered its status", async (t) => {
  const s = await setupView(t, { post: (path) => (path === "/c" ? [404, "text/html", path] : undefined) });
  const heard = [];
  s.doc.addEventListener("templstack:navigate", (event) => heard.push([event.detail.render, event.detail.status]));
  s.click("to/a");
  await settle();
  s.click("to/c");
  await settle();
  assert.deepEqual(heard, [
    ["browser", 200],
    ["server", 404],
  ]);
});
