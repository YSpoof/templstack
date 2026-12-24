// The boot of an ssr=false page in runtime.js: a document whose page list
// names csr pages and whose page region is empty loads bootView.js, which
// renders the page, and the page is ready only once that settled; any other
// document never loads it. Without the module, the server navigation of the
// same URL renders the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../ownScript.js";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

const exprs = { default: {} };

/** page is a document of / whose page region holds content, or nothing. */
const page = (content = []) => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })),
        h("body", {}, h("main", {}, comment("ts& page"), ...content, comment("/ts&"))),
      ),
    ),
  );
  const loads = [];
  const hide = new Set(); // pagehide's listeners: a document load releases the page in a later task
  const load = (url) => {
    loads.push(String(url));
    setTimeout(() => hide.forEach((listener) => listener({ persisted: false })));
  };
  const addEventListener = (type, listener) => type === "pagehide" && hide.add(listener);
  const removeEventListener = (type, listener) => hide.delete(listener);
  doc.defaultView = { location: { href: "https://site.test/", origin: "https://site.test", pathname: "/", search: "", assign: load, replace: load }, addEventListener, removeEventListener };
  return { doc, loads };
};

const pages = { default: ["/"], views: { "/": "view-0123456789abcdef01234567.js" }, csr: ["/"] };

const loader = (list, boot) => async (name) => {
  switch (name) {
    case "exprs.js":
      return exprs;
    case "pages.js":
      return list;
    case "navigate.js":
      return { install: () => {} };
    case "bootView.js":
      return boot();
  }
  throw new Error(`cannot load ${name}`);
};

test("an empty region of a csr page list: bootView renders it before the page is ready", async () => {
  const { doc } = page();
  const held = Promise.withResolvers();
  const calls = [];
  const started = boot(doc, loader(pages, () => ({ bootView: (...args) => (calls.push(args), held.promise) })));
  for (let i = 0; i < 10; i++) await settle();
  assert.equal(calls.length, 1);
  assert.equal(calls[0][0], doc);
  assert.equal(await calls[0][1], pages);
  assert.equal(doc.documentElement.getAttribute("data-templstack"), null);
  held.resolve();
  await started;
  assert.equal(doc.documentElement.getAttribute("data-templstack"), "ready");
});

test("a region with content, or a page list without csr, never loads bootView", async () => {
  for (const [content, list] of [
    [[h("p", {}, "server")], pages],
    [[], { default: ["/"], views: pages.views }],
  ]) {
    const { doc } = page(content);
    const loaded = [];
    await boot(doc, loader(list, () => (loaded.push("bootView.js"), { bootView: async () => {} })));
    assert.deepEqual(loaded, []);
    assert.equal(doc.documentElement.getAttribute("data-templstack"), "ready");
  }
});

test("bootView.js failing to load: the server navigation of the same URL", async (t) => {
  const errors = [];
  t.mock.method(console, "error", (...args) => errors.push(args));
  const { doc, loads } = page();
  await boot(doc, loader(pages, () => Promise.reject(new Error("gone"))));
  assert.deepEqual(errors, []);
  assert.deepEqual(loads, ["https://site.test/"]); // the document navigation: no navigation is installed here
});

test("that server navigation is of the page's own address: a backslash in its query refuses nothing", async (t) => {
  t.mock.method(console, "error", () => {});
  const { doc, loads } = page();
  Object.assign(doc.defaultView.location, { href: "https://site.test/?q=a\\b#top", search: "?q=a\\b" });
  await boot(doc, loader(pages, () => Promise.reject(new Error("gone"))));
  assert.deepEqual(loads, ["https://site.test/?q=a\\b"]);
});
