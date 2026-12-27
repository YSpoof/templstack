// Redirect answers and go under both drivers: the History driver against
// navigateHistoryFake.mjs, the Navigation API driver against
// navigateApiFake.mjs. A page that redirected answers a fetch for
// navigation in place with 204 and the destination in X-Templstack-Redirect.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { maxRedirects } from "../navigateFetch.js";
import { hover, origin, paths, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const quiet = (t) => {
  const errors = [];
  const originals = { error: console.error, warn: console.warn };
  // The fake pages announce no token, which the runtime reports on every
  // swap; that is not what these tests count.
  console.error = (...args) => String(args[0]).includes("did not find its own script element") || errors.push(args);
  console.warn = () => {};
  t.after(() => Object.assign(console, originals));
  return errors;
};

// redirecting answers a fetch of a path in redirects with a redirect
// answer, every other path with its page. headers changes the redirect
// answer's headers.
const redirecting = (redirects, headers = {}) => (r) => {
  const path = new URL(r.url).pathname;
  if (Object.hasOwn(redirects, path)) return [204, "", "", "", { "X-Templstack-Redirect": redirects[path], ...headers }];
  return [200, "text/html", path];
};
const urls = (entries) => entries.map((e) => e.url.replace(origin, ""));
const wait = () => sleep(5);

// ---------------------------------------------------------------------------
// History driver

// Scenarios "Link to a page that redirects" and "Link that redirects".
test("history: a link to a page that redirects shows the destination in the pending entry", async (t) => {
  const errors = quiet(t);
  const { click, path, history, window, requests, navigated } = await setupHistory(t, "/a", { answer: redirecting({ "/b": "/c?x=1#top" }) });
  click("to/b");
  await wait();
  assert.equal(path(), "/c#top");
  assert.deepEqual(urls(history.entries), ["/a", "/c?x=1#top"], "the redirecting URL never appears");
  assert.deepEqual(paths(requests), ["/b", "/c"]);
  assert.ok(requests.every((r) => r.init.headers["X-Templstack-Navigate"] === "1"));
  assert.deepEqual(window.loads, []);
  assert.deepEqual(navigated, ["/c"]);
  history.back();
  await wait();
  assert.equal(path(), "/a");
  assert.deepEqual(window.loads, []);
  assert.deepEqual(errors, []);
});

// Scenarios "Header without the build value" and "Another build".
test("history: a redirect answer without this build's header loads the link as a document", async (t) => {
  quiet(t);
  for (const build of [null, "build2"]) {
    const { click, window, navigated } = await setupHistory(t, "/a", { answer: redirecting({ "/b": "/c" }, { "X-Templstack-Page": build }) });
    click("to/b");
    await wait();
    assert.deepEqual(window.loads, [["assign", `${origin}/b`]], String(build));
    assert.deepEqual(navigated, []);
  }
});

// Scenario "Not HTML, no header": a 204 is a redirect answer only with the
// header.
test("history: a 204 without the redirect header loads the link as a document", async (t) => {
  quiet(t);
  const { click, window } = await setupHistory(t, "/a", { answer: (r) => (new URL(r.url).pathname === "/b" ? [204, "", ""] : null) });
  click("to/b");
  await wait();
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
});

// Scenarios "Destination is not a page", "Other head digest" and "External
// URL".
test("history: a destination not shown in place loads as a document", async (t) => {
  quiet(t);
  for (const [to, load] of [
    ["/files/report/2024.pdf", `${origin}/files/report/2024.pdf`], // three segments: no page
    ["/bare/x", `${origin}/bare/x`], // another head digest
    ["https://pay.example/checkout?id=1", "https://pay.example/checkout?id=1"],
  ]) {
    const { click, window, history } = await setupHistory(t, "/a", { answer: redirecting({ "/b": to }) });
    click("to/b");
    await wait();
    assert.deepEqual(window.loads, [["assign", load]], to);
    assert.equal(history.entries.length, 1, to);
  }
});

// Scenario "Forged header". No correct server sends such a destination:
// every writer of X-Templstack-Redirect (ui/redirect.go, formserve.go,
// middleware.go, slash.go) answers a refused one with a 500 or a 414, or
// with a plain HTTP redirect, and cx.Redirect, ui.Redirect and a middleware's
// redirect are checked there. This is the runtime's defence against a forged
// header or a broken server.
test("history: a refused destination is reported once and the page stays", async (t) => {
  for (const to of ["//evil.example", "javascript:alert(1)", "/\\evil.example", "login", "https://pay.example:99999/", "https://[:::]/"]) {
    const errors = quiet(t);
    const { click, window, history, path } = await setupHistory(t, "/a", { answer: redirecting({ "/b": to }) });
    click("to/b");
    await wait();
    assert.equal(errors.length, 1, to);
    assert.match(String(errors[0][0]), /refused/);
    assert.deepEqual(window.loads, [], to);
    assert.equal(history.entries.length, 1);
    assert.equal(path(), "/a");
  }
});

// A port above 65535 or a host the browser does not parse: refused, and go
// resolves instead of throwing.
test("history: go refuses a destination the browser cannot parse and never rejects", async (t) => {
  const errors = quiet(t);
  const { window, history } = await setupHistory(t, "/a");
  for (const to of ["https://pay.example:99999/", "https://[:::]/"]) await $.follow(to, { replace: false, external: true });
  assert.equal(errors.length, 2);
  assert.ok(errors.every((e) => String(e[0]).includes("refused")));
  assert.deepEqual(window.loads, []);
  assert.equal(history.entries.length, 1);
});

// A dot segment that collapses toward "//" is a path of this origin: the URL
// keeps this host, whatever the path looks like.
test("history: a dot segment that collapses toward // stays on this origin", async (t) => {
  quiet(t);
  const { click, window } = await setupHistory(t, "/a", { answer: redirecting({ "/b": "/.//evil.example" }) });
  click("to/b");
  await wait();
  assert.deepEqual(window.loads, [["assign", `${origin}//evil.example`]]);
  assert.equal(new URL(window.loads[0][1]).origin, origin);
});

// Scenario "Loop of redirects".
test("history: a chain of redirects is followed at most ten times", async (t) => {
  quiet(t);
  const { click, window, requests, history } = await setupHistory(t, "/a", { answer: redirecting({ "/b": "/c", "/c": "/b" }) });
  click("to/b");
  await sleep(20);
  assert.equal(requests.length, maxRedirects + 1);
  assert.deepEqual(window.loads, [["assign", `${origin}/c`]]);
  assert.equal(history.entries.length, 1);
});

// Scenarios "Hover, then click", "Destination not prefetched" and "Used
// once".
test("history: a prefetched redirect is kept for one click and its destination is not fetched ahead", async (t) => {
  quiet(t);
  const { doc, click, requests, path, window } = await setupHistory(t, "/a", { answer: redirecting({ "/b": "/c" }) });
  doc.body.setAttribute("data-templstack-preload", "hover");
  await hover(doc, "to/b");
  assert.deepEqual(paths(requests), ["/b"], "the destination is not requested before the click");
  click("to/b");
  await wait();
  assert.equal(path(), "/c");
  assert.deepEqual(paths(requests), ["/b", "/c"], "the link once");
  click("to/b");
  await wait();
  assert.deepEqual(paths(requests), ["/b", "/c", "/b", "/c"], "used once: asked again");
  assert.deepEqual(window.loads, []);
});

// Scenario "Redirect on back".
test("history: a redirect met on back shows the destination and that entry holds it", async (t) => {
  quiet(t);
  const redirects = {};
  const { click, history, path, window } = await setupHistory(t, "/a", { answer: redirecting(redirects) });
  click("to/b");
  await wait();
  redirects["/a"] = "/c";
  history.back();
  await wait();
  assert.equal(path(), "/c");
  assert.deepEqual(urls(history.entries), ["/c", "/b"]);
  assert.equal(history.index, 0);
  assert.deepEqual(window.loads, []);
});

// Scenarios "Replace from a handler", "Back", "External URL", "Script
// scheme" and "Dynamic external value".
test("history: go pushes or replaces, loads what is not a page and refuses bad destinations", async (t) => {
  const errors = quiet(t);
  const { history, path, window } = await setupHistory(t, "/a");
  await $.follow("/b", { replace: false });
  assert.deepEqual(urls(history.entries), ["/a", "/b"]);
  await $.follow("/c", { replace: true });
  assert.deepEqual(urls(history.entries), ["/a", "/c"]);
  assert.equal(path(), "/c");
  await $.follow("/x/y/z", { replace: false }); // not a page
  await $.follow("/x/y/z", { replace: true });
  await $.follow("https://pay.example/", { replace: false, external: true });
  assert.deepEqual(window.loads, [
    ["assign", `${origin}/x/y/z`],
    ["replace", `${origin}/x/y/z`],
    ["assign", "https://pay.example/"],
  ]);
  for (const to of ["javascript:alert(1)", "https://evil.example", "//evil.example"]) await $.follow(to, { replace: false });
  assert.equal(errors.length, 3, "each refusal reported once");
  assert.equal(window.loads.length, 3);
  $.back();
  await wait();
  assert.equal(path(), "/a");
});

// Scenario "Pending until the page changes": go ends once the destination
// is shown.
test("history: go resolves once the destination is shown", async (t) => {
  quiet(t);
  const { requests, path } = await setupHistory(t, "/a", { answer: () => null });
  let done = false;
  $.follow("/b", { replace: false }).then(() => (done = true));
  await wait();
  assert.equal(done, false);
  requests[0].respond(200, "text/html", "/b", "", { "X-Templstack-Page": "build1" });
  await wait();
  assert.equal(done, true);
  assert.equal(path(), "/b");
});

// ---------------------------------------------------------------------------
// Navigation API driver

test("api: a link to a page that redirects shows the destination in the pending entry", async (t) => {
  for (const precommit of [true, false]) {
    const errors = quiet(t);
    const { window, doc, path, requests } = await setupApi(t, { precommit, answer: redirecting({ "/b": "/c" }) });
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    await settle();
    assert.equal(path(), "/c", `precommit ${precommit}`);
    assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/a", "/c"], `precommit ${precommit}`);
    assert.equal(doc.body.getAttribute("class"), "/c");
    assert.deepEqual(requests.map((r) => new URL(r.url).pathname), ["/b", "/c"]);
    assert.deepEqual(window.loads, []);
    assert.deepEqual(errors, []);
  }
});

// As the history driver's test above: only a forged header or a broken
// server sends a refused destination.
test("api: a refused destination is reported once and the page stays", async (t) => {
  for (const [precommit, to] of [[true, "//evil.example"], [false, "//evil.example"], [true, "https://pay.example:99999/"], [false, "https://[:::]/"]]) {
    const errors = quiet(t);
    const { window, doc, path } = await setupApi(t, { precommit, answer: redirecting({ "/b": to }) });
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    await settle();
    assert.equal(errors.length, 1, `${to}, precommit ${precommit}`);
    assert.deepEqual(window.loads, []);
    assert.equal(path(), "/a");
    assert.equal(doc.body.getAttribute("class"), "/a");
    // The visitor stays on the entry they were on, as with the History
    // driver. Without a precommit handler the push was committed and
    // cannot be removed: it stays forward, with the same address.
    const forward = precommit ? [] : ["/a"];
    assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/a", ...forward], `${to}, precommit ${precommit}`);
    assert.equal(window.navigation.currentEntry, window.entries[0]);
  }
});

test("api: a destination not shown in place loads as a document", async (t) => {
  quiet(t);
  for (const precommit of [true, false]) {
    for (const [to, load] of [
      ["/files/report/2024.pdf", "https://site.test/files/report/2024.pdf"],
      ["https://pay.example/checkout", "https://pay.example/checkout"],
    ]) {
      const { window, doc } = await setupApi(t, { precommit, answer: redirecting({ "/b": to }) });
      await window.go({ url: "/b", sourceElement: link(doc, "toB") });
      assert.deepEqual(window.loads, [["assign", load]], `${to}, precommit ${precommit}`);
    }
  }
});

test("api: a redirect met on back shows the destination and that entry holds it", async (t) => {
  quiet(t);
  const redirects = {};
  const { window, doc, path } = await setupApi(t, { answer: redirecting(redirects) });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  redirects["/a"] = "/c";
  // A traversal cannot be cancelled, so it gets no precommit handler.
  await window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false });
  await settle();
  assert.equal(path(), "/c");
  assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/c", "/b"]);
  assert.equal(doc.body.getAttribute("class"), "/c");
  assert.deepEqual(window.loads, []);
});

test("api: go pushes or replaces through an intercepted navigation", async (t) => {
  quiet(t);
  const { window, path, doc } = await setupApi(t);
  await $.follow("/b", { replace: false });
  assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/a", "/b"]);
  await $.follow("/c", { replace: true });
  assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/a", "/c"]);
  assert.equal(path(), "/c");
  assert.equal(doc.body.getAttribute("class"), "/c");
  await $.follow("/x/y/z", { replace: false });
  assert.deepEqual(window.loads, [["assign", "https://site.test/x/y/z"]]);
});

// A destination of the list that cannot be shown in place (another head,
// a page without the runtime) aborts the navigation go started, whose
// committed and finished promises reject: neither is left unhandled.
test("api: go to a page that loads as a document leaves no promise unhandled", async (t) => {
  const errors = quiet(t);
  const unhandled = [];
  const record = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", record);
  t.after(() => process.off("unhandledRejection", record));
  for (const precommit of [true, false]) {
    const { window } = await setupApi(t, { precommit });
    await $.follow("/other/x", { replace: false, external: true, redirect: true });
    await sleep(10);
    assert.deepEqual(window.loads, [["assign", "https://site.test/other/x"]], `precommit ${precommit}`);
  }
  assert.deepEqual(unhandled.map(String), []);
  assert.deepEqual(errors, [], "the aborts are no failures");
});

test("api: a failure after the destination was prepared is reported", async (t) => {
  const errors = quiet(t);
  await setupApi(t, {
    start: () => {
      throw new Error("the page did not start");
    },
  });
  await $.follow("/b", { replace: false });
  assert.deepEqual(errors.map(([message, error]) => [message, error?.message]), [["templstack: navigation failed", "the page did not start"]]);
});

// A destination that loads as a document leaves the page on screen until
// the destination answers: follow settles only once the page is left, so
// the request that redirected stays pending (forms, "Redirect after an
// enhanced submission").
test("both drivers: a follow that loads a document settles once the page is left", async (t) => {
  quiet(t);
  for (const setup of [(t) => setupHistory(t, "/a"), (t) => setupApi(t)]) {
    const { window } = await setup(t);
    window.holdUnload = true;
    let settled = false;
    const going = $.follow("/x/y/z", { replace: false, external: true, redirect: true }).then(() => (settled = true));
    await wait();
    assert.deepEqual([window.loads, settled], [[["assign", "https://site.test/x/y/z"]], false]);
    window.fire("pagehide", { persisted: false });
    await going;
  }
});

// Scenario "Loop of redirects".
test("api: a chain of redirects is followed at most ten times", async (t) => {
  quiet(t);
  for (const precommit of [true, false]) {
    const { window, doc, requests } = await setupApi(t, { precommit, answer: redirecting({ "/b": "/c", "/c": "/b" }) });
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    await settle();
    assert.equal(requests.length, maxRedirects + 1, `precommit ${precommit}`);
    assert.deepEqual(window.loads, [["assign", "https://site.test/c"]], `precommit ${precommit}`);
  }
});

// Scenarios "Hover, then click", "Destination not prefetched" and "Used
// once".
test("api: a prefetched redirect is kept for one click and its destination is not fetched ahead", async (t) => {
  quiet(t);
  for (const precommit of [true, false]) {
    const { window, doc, requests, path } = await setupApi(t, { precommit, answer: redirecting({ "/b": "/c" }) });
    doc.body.setAttribute("data-templstack-preload", "hover");
    await hover(doc, "toB");
    assert.deepEqual(paths(requests), ["/b"], "the destination is not requested before the click");
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    await settle();
    assert.equal(path(), "/c", `precommit ${precommit}`);
    assert.deepEqual(paths(requests), ["/b", "/c"], "the link once");
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    await settle();
    assert.deepEqual(paths(requests), ["/b", "/c", "/b", "/c"], "used once: asked again");
    assert.deepEqual(window.loads, []);
  }
});
