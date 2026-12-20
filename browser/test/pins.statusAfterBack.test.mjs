// templstack:navigate's detail.status after a back or forward within URL
// state, and after a navigation that failed or was aborted
// (navigatePage.js shownStatus): the status is the one of the page on screen,
// which only a page shown puts anew.
//
// | sequence (on /missing, a 404 page)                 | next event reports        |
// |----------------------------------------------------|---------------------------|
// | ?page=2, back to ?page=1 (state only), ?page=3     | none, 404                 |
// | ?page=2, back, then /b                             | body, 200 (its own)       |
// | /b fails (network), then ?page=2                   | none, 404                 |
// | /broken is aborted by /b, then ?page=2             | /b body 200, none 200     |
// | /broken is aborted by ?page=2                      | none, 404                 |
import { test } from "node:test";
import assert from "node:assert/strict";
import { bound, h } from "./fakeDom.mjs";
import { follow } from "../expr.js";
import { start } from "./testStart.mjs";
import { quiet, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, setup as setupApi } from "./navigateApiFake.mjs";

// The answers: /missing a 404 page, /broken and /offline never answer
// until the test says, any other path a 200 page.
const answer = (request) => {
  const path = new URL(request.url).pathname;
  if (path === "/broken" || path === "/offline") return null;
  return [{ "/missing": 404 }[path] ?? 200, "text/html", path];
};

const declare = (doc) => start(doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]]))), { a: [[(page) => String(page.get()), "s"]] });

const statuses = (doc) => {
  const heard = [];
  doc.addEventListener("templstack:navigate", (event) => heard.push([new URL(event.detail.url).pathname + new URL(event.detail.url).search, event.detail.swap, event.detail.status]));
  return heard;
};

for (const [driver, setup] of [
  ["history", (t) => setupHistory(t, "/a", { answer })],
  ["api", (t) => setupApi(t, { answer })],
]) {
  const goBack = (s) => (driver === "history" ? s.history.back() : back(s.window));

  // missing shows /missing with URL state on screen.
  const missing = async (t) => {
    const s = await setup(t);
    await follow("/missing", {});
    await settle();
    declare(s.doc);
    return s;
  };

  test(`${driver}: after a back within URL state the next event reports the status of the page`, async (t) => {
    quiet(t);
    const s = await missing(t);
    const heard = statuses(s.doc);
    await follow("/missing?page=2", {});
    await settle();
    goBack(s);
    await settle();
    await follow("/missing?page=3", {});
    await settle();
    // The back dispatches no event: a traversal within URL state is no navigation shown.
    assert.deepEqual(heard, [
      ["/missing?page=2", "none", 404],
      ["/missing?page=3", "none", 404],
    ]);
  });

  test(`${driver}: a page shown after a back within URL state reports its own status`, async (t) => {
    quiet(t);
    const s = await missing(t);
    const heard = statuses(s.doc);
    await follow("/missing?page=2", {});
    await settle();
    goBack(s);
    await settle();
    await follow("/b", {});
    await settle();
    assert.deepEqual(heard.slice(-1), [["/b", "body", 200]]);
  });

  test(`${driver}: a navigation that failed leaves the status of the page on screen`, async (t) => {
    quiet(t);
    const s = await missing(t);
    const heard = statuses(s.doc);
    const failing = follow("/offline", {});
    await settle();
    s.requests.find((r) => new URL(r.url).pathname === "/offline").fail(new TypeError("fetch failed"));
    await failing;
    await settle();
    await follow("/missing?page=2", {});
    await settle();
    assert.deepEqual(s.window.loads, [["assign", "https://site.test/offline"]], "the failed navigation loads the page");
    assert.deepEqual(heard, [["/missing?page=2", "none", 404]]);
  });

  test(`${driver}: a navigation aborted by a newer one leaves the status; the newer reports its own`, async (t) => {
    quiet(t);
    const s = await missing(t);
    const heard = statuses(s.doc);
    const aborted = follow("/broken", {});
    await settle();
    await follow("/b", {});
    await settle();
    await aborted;
    declare(s.doc);
    await follow("/b?page=2", {});
    await settle();
    assert.deepEqual(heard, [
      ["/b", "body", 200],
      ["/b?page=2", "none", 200],
    ]);
  });

  test(`${driver}: a navigation aborted by a change of URL state alone leaves the status of the page on screen`, async (t) => {
    quiet(t);
    const s = await missing(t);
    const heard = statuses(s.doc);
    const aborted = follow("/broken", {});
    await settle();
    await follow("/missing?page=2", {});
    await settle();
    await aborted;
    assert.deepEqual(heard, [["/missing?page=2", "none", 404]]);
  });
}
