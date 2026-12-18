// Kept elements and the visitor (add-keep-navigation): a kept element is
// the visitor's. A page rendered for another visitor (a sign-out or a
// sign-in shown in place) replaces the body, as docs/layouts.md says of the
// layouts' state, and shows its own element: the node the page left
// rendered for the visitor before (a cart, a panel of messages) is not
// carried into it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import "./fakeDomExtra.mjs";
import { h, testToken, withToken } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { page, setup } from "./navigateHistoryFake.mjs";

const flush = async () => {
  for (let i = 0; i < 8; i++) await settle();
};

const visitors = { "/b": "alice", "/c": "alice", "/out": "" };

test("a kept element stays with its visitor: a page of another visitor shows its own", async (t) => {
  t.mock.method(console, "error", () => {});
  const panel = (owner) => h("aside", { id: "panel", "data-templstack-keep": "" }, `the cart of ${owner}`);
  const s = await setup(t, "/a", { start: (body) => start(body, {}, {}) });
  globalThis.DOMParser = class {
    parseFromString(path) {
      const doc = page(path);
      doc.body.appendChild(panel(visitors[path] || "nobody"));
      withToken(doc);
      const script = doc.querySelector("script");
      script.setAttribute("data-templstack-token", testToken);
      script.setAttribute("data-templstack-visitor", visitors[path]);
      return doc;
    }
  };
  const go = async (path) => {
    await $.follow(path, { replace: false });
    await flush();
  };
  await go("/b");
  const alices = s.doc.getElementById("panel");
  assert.equal(alices.textContent, "the cart of alice");
  await go("/c");
  assert.equal(s.doc.getElementById("panel"), alices, "the same visitor: the same node");
  await go("/out");
  assert.equal(s.doc.getElementById("panel").textContent, "the cart of nobody", "another visitor: the destination's own element");
});
