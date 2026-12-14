// A link to a page that failed with a status the application chose
// (ui.Fail) under both drivers, answered as browser/testdata/protocol.json
// gives the answers of a page fetched for navigation in place: the error
// page, which carries the page header, is shown in place; a plain answer
// loads as a document.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";
import { testBuild } from "./fakeDom.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";

const { failures } = JSON.parse(readFileSync(new URL("../testdata/protocol.json", import.meta.url), "utf8"));
const navigate = (errorPage) => failures.find((r) => r.request === "navigate" && (r.errorPage ?? false) === errorPage);

// failing answers a fetch of /b with the row: an error page is the page
// "/forbidden" of the test build, a plain answer its body. Every other path
// is its page.
const failing = (row) => (r) => {
  if (new URL(r.url).pathname !== "/b") return [200, "text/html", new URL(r.url).pathname];
  const headers = Object.fromEntries(Object.entries(row.headers).map(([name, value]) => [name, value === "BUILD" ? testBuild : value]));
  return [row.status, row.type, row.errorPage ? "/forbidden" : row.body, "", headers];
};

const quiet = (t) => {
  const originals = { error: console.error, warn: console.warn };
  // The fake pages announce no token, which the runtime reports on every
  // swap.
  console.error = () => {};
  console.warn = () => {};
  t.after(() => Object.assign(console, originals));
};
const wait = () => sleep(5);

// Scenario "Forbidden page with an error page".
test("history: a 403 error page with the page header is shown in place", async (t) => {
  quiet(t);
  const { click, path, history, window, doc } = await setupHistory(t, "/a", { answer: failing(navigate(true)) });
  click("to/b");
  await wait();
  assert.equal(path(), "/b");
  assert.equal(doc.body.getAttribute("class"), "/forbidden");
  assert.deepEqual(history.entries.map((e) => e.url.replace(origin, "")), ["/a", "/b"]);
  assert.deepEqual(window.loads, []);
});

// Scenario "Forbidden page without an error page".
test("history: a plain 403 loads the link as a document", async (t) => {
  quiet(t);
  const { click, window, doc } = await setupHistory(t, "/a", { answer: failing(navigate(false)) });
  click("to/b");
  await wait();
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.equal(doc.body.getAttribute("class"), "/a");
});

test("api: a 403 error page with the page header is shown in place", async (t) => {
  quiet(t);
  const { window, doc, path } = await setupApi(t, { answer: failing(navigate(true)) });
  const result = await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.equal(result.intercepted, true);
  assert.equal(path(), "/b");
  assert.equal(doc.body.getAttribute("class"), "/forbidden");
  assert.deepEqual(window.entries.map((e) => new URL(e.url).pathname), ["/a", "/b"]);
  assert.deepEqual(window.loads, []);
});

test("api: a plain 403 loads the link as a document", async (t) => {
  quiet(t);
  const { window, doc } = await setupApi(t, { answer: failing(navigate(false)) });
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
  assert.equal(doc.body.getAttribute("class"), "/a");
});
