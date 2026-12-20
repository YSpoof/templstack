// A traversal from a flashed page is fetched (navigate.flashed.test.mjs),
// so it can be stopped before its page is shown, also one to another entry
// of the same page (the flashed page's address holds no URL state, the
// entry's does): then the address shows that entry while the screen still
// shows the flashed page, so the entry is loaded as a document, which shows
// what its address names. Navigation API driver: the browser commits
// the traversal before the fetch. (The History driver has no Stop to see:
// its fetch goes on and shows the entry, or fails and loads it.)
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { open, settle } from "./navigate.waitingWriteFake.mjs";

test("api: back from a flashed page to another state entry of its page, stopped before it is shown, loads that entry", async (t) => {
  let next = "flash";
  // The redirect's answer has the flash; the back's request is held.
  const pages = (path) => (next === "flash" ? ((next = "hold"), [200, "text/html", `flash ${path}`]) : false);
  const d = await open(t, "api", { pages });
  await d.link("toAn");
  await follow("/a", { redirect: true });
  assert.notEqual(d.s.doc.getElementById("flash"), null, "the flashed page");
  assert.deepEqual(d.urls(), ["/a", "/a?q=an&page=2", "/a"]);
  const controller = new AbortController();
  const entry = d.s.window.entries[1];
  const back = d.s.window.go({ url: entry.url, navigationType: "traverse", key: entry.key, cancelable: false }, controller);
  await settle();
  assert.deepEqual([d.address(), d.s.doc.getElementById("flash") !== null], ["/a?q=an&page=2", true], "committed, not shown");
  d.s.window.stop(controller);
  await back;
  await d.wait(10);
  assert.deepEqual(d.s.window.loads, [["reload", "https://site.test/a?q=an&page=2"]]);
});
