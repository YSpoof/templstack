// A form of a page of another build (add-build-check): the runtime's
// submission carries the page's build through the page's fetch; a 412
// naming another build reloads the page; a page the visitor kept at a leave
// guard's question shows Failed() as a stale page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../ownScript.js";
import { staleFetch, staleText } from "../stale.js";
import { start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { EmptyFormData, SubmitEvent } from "./formFake.mjs";

const storage = () => {
  const items = new Map();
  return { getItem: (k) => items.get(k) ?? null, setItem: (k, v) => items.set(k, String(v)), removeItem: (k) => items.delete(k) };
};

const stale = () => new Response("412 precondition failed", { status: 412, headers: { "X-Templstack-Page": "b2" } });

test("a submission carries the page's build, and a 412 of another build reloads the page", async (t) => {
  const sent = [];
  const originals = { fetch: globalThis.fetch, FormData: globalThis.FormData };
  globalThis.fetch = async (url, init) => {
    sent.push(init.headers["X-Templstack-Page"]);
    return stale();
  };
  globalThis.FormData = EmptyFormData;
  t.after(() => Object.assign(globalThis, originals));
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const doc = withToken(
    makeDocument(h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1" })), h("body", {}, form))),
  );
  let reloads = 0;
  doc.defaultView = { location: { href: "https://site.test/signup", reload: () => reloads++ }, sessionStorage: storage() };
  // Without navigation the runtime reloads through location.reload.
  const quiet = console.error;
  console.error = () => {};
  t.after(() => (console.error = quiet));
  const page = await boot(doc, async (name) => {
    if (name === "exprs.js") return { default: {} };
    if (name === "pages.js") return { default: null };
    // Navigation that installs nothing: a module that failed to load would
    // reload the page (reloadForGone).
    if (name === "navigate.js") return { install: () => {} };
    throw new Error(`no ${name} in this test`);
  });
  t.after(() => page?.dispose()); // the submission the reload left ends with its page
  form.dispatchEvent(new SubmitEvent());
  await settle();
  await settle();
  assert.deepEqual([sent, reloads], [["b1"], 1]);
});

test("a stale page the visitor kept shows its form's failure as a stale page", async () => {
  const view = { location: { href: "https://site.test/signup" }, sessionStorage: storage() };
  const fetch = staleFetch(async () => stale(), "b1", view, async () => false);
  const originalFormData = globalThis.FormData;
  globalThis.FormData = EmptyFormData;
  try {
    const form = h("form", { method: "post", "data-ts-form": '["signup"]' }, h("p", {}, comment('ts$ a.0 [["signup",{}]]'), "", comment("/ts$")));
    const doc = makeDocument(h("html", {}, h("body", {}, form)));
    doc.defaultView = view;
    start(doc, { a: [[(signup) => signup.failed(), ["F"]]] }, { fetch });
    form.dispatchEvent(new SubmitEvent());
    await settle();
    await settle();
    assert.equal(form.textContent, staleText);
  } finally {
    globalThis.FormData = originalFormData;
  }
});
