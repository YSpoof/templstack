// A back or forward to an entry whose page now answers with a redirect (a
// page that needs a sign-in, say): both drivers show the destination in
// place, and the entry holds it, as a redirect met on a new navigation.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { testBuild } from "./fakeDom.mjs";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { link, setup as setupApi } from "./navigateApiFake.mjs";
import { follow } from "../expr.js";

const settle = async () => {
  for (let i = 0; i < 5; i++) await setImmediate();
};

// answers gives /b as a page until signedOut, then a redirect to /c.
const answers = () => {
  const state = { signedOut: false };
  const answer = (r) => {
    const path = new URL(r.url).pathname;
    if (path === "/b" && state.signedOut) return [204, "", "", "", { "X-Templstack-Redirect": "/c", "X-Templstack-Page": testBuild }];
    return [200, "text/html", path];
  };
  return { state, answer };
};

test("history: back to an entry that now redirects shows the destination there", async (t) => {
  const { state, answer } = answers();
  const s = await setupHistory(t, "/a", { answer });
  s.click("to/b");
  await settle();
  s.click("to/docs/b");
  await settle();
  state.signedOut = true;
  s.history.back();
  await settle();
  assert.deepEqual([s.path(), s.doc.body.getAttribute("class"), s.history.entries.length, s.window.loads], ["/c", "/c", 3, []]);
});

for (const [precommit, cancelable] of [[true, true], [true, false], [false, true]]) {
  test(`api: back to an entry that now redirects shows the destination there (precommit ${precommit}, cancelable ${cancelable})`, async (t) => {
    const { state, answer } = answers();
    const s = await setupApi(t, { precommit, answer });
    await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
    await s.window.go({ url: "/a", sourceElement: link(s.doc, "toB") });
    state.signedOut = true;
    const back = await s.window.go({ url: "/b", navigationType: "traverse", key: "k1", cancelable });
    await settle();
    assert.equal(back.failed ?? back.cancelled, undefined, String(back.failed ?? back.cancelled));
    assert.deepEqual([s.path(), s.doc.body.getAttribute("class"), s.window.loads], ["/c", "/c", []]);
  });
}

// The forms case: a navigation in place to A, then a form's redirect answer
// to B, followed as a redirect and pushed as an entry; A now redirects to B
// (signed out), and Back to A shows B in place under both drivers.
test("history: back to a page that now redirects, after a form's redirect pushed its destination", async (t) => {
  const { state, answer } = answers();
  const s = await setupHistory(t, "/a", { answer });
  s.click("to/b"); // A
  await settle();
  await follow("/c", { replace: false, external: true, redirect: true }); // B, from the form's answer
  await settle();
  state.signedOut = true;
  s.history.back();
  await settle();
  assert.deepEqual([s.path(), s.doc.body.getAttribute("class"), s.history.entries.length, s.window.loads], ["/c", "/c", 3, []]);
});

for (const [precommit, cancelable] of [[true, true], [true, false], [false, true]]) {
  test(`api: back to a page that now redirects, after a form's redirect pushed its destination (precommit ${precommit}, cancelable ${cancelable})`, async (t) => {
    const { state, answer } = answers();
    const s = await setupApi(t, { precommit, answer });
    await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") }); // A, entry k1
    await follow("/c", { replace: false, external: true, redirect: true }); // B, entry k2
    await settle();
    state.signedOut = true;
    const back = await s.window.go({ url: "/b", navigationType: "traverse", key: "k1", cancelable });
    await settle();
    assert.equal(back.failed ?? back.cancelled, undefined, String(back.failed ?? back.cancelled));
    assert.deepEqual([s.path(), s.doc.body.getAttribute("class"), s.window.loads], ["/c", "/c", []]);
  });
}
