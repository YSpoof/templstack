// X-Templstack-Head on every request of a navigation in place under both
// drivers (browser/navigateFetch.js navigateHeaders): the head digest of the
// page on screen, and no header when that page has none. The entry points: a
// link, a GET form, a traversal that fetches, a refresh of the page in place.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { headMarker } from "../navigateSwap.js";
import { comment, h } from "./fakeDom.mjs";
import { pageRequest, settle as settleViews, setup as setupViews, viewRegion } from "./navigateViewFake.mjs";
import { settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, link, page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";

// The fake pages announce no token of their own: the runtime says so.
const reported = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || reported(...args);

const headName = "X-Templstack-Head";

// FormData stands for the browser's: the name and value attributes of the
// form's inputs.
class FormData {
  constructor(form) {
    this.entries = form.querySelectorAll("input[name]").map((input) => [input.getAttribute("name"), input.getAttribute("value") ?? ""]);
  }
  [Symbol.iterator]() {
    return this.entries[Symbol.iterator]();
  }
}

// withoutDigest builds the api fake's page without the head digest.
const withoutDigest = (path) => {
  const doc = apiPage(path);
  doc.querySelector("script").removeAttribute("data-templstack-head");
  return doc;
};

// arrange sets up driver on /a, with or without a head digest on its pages,
// and returns what each entry point does: go(path) follows a link, submit()
// a GET form, back() a traversal, refresh() a refresh of the page in place.
const arrange = async (t, driver, { digest = true } = {}) => {
  const warn = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = warn));
  const s = driver === "history" ? await setupHistory(t, "/a", { ...(digest ? {} : { head: null }) }) : await setupApi(t, { ...(digest ? {} : { pageOf: withoutDigest }) });
  s.window.FormData = FormData;
  const form = h("form", { action: "/search" }, h("input", { name: "q", value: "a b" }));
  s.doc.body.appendChild(form);
  const go = async (path) => {
    if (driver === "history") s.click(`to${path}`);
    else await s.window.go({ url: path, sourceElement: link(s.doc, "toB") }); // any link: the fake window decides by the url
    await settle();
  };
  const submit = async () => {
    const event = { type: "submit", target: form, submitter: null, isTrusted: true, defaultPrevented: false, preventDefault: () => (event.defaultPrevented = true) };
    form.dispatchEvent(event);
    s.doc.dispatchEvent(event);
    s.window.fire?.("submit", event);
    await settle();
  };
  const goBack = async () => {
    if (driver === "history") s.history.back();
    else back(s.window);
    await settle();
  };
  const refresh = async () => {
    $.refreshPage();
    await settle();
  };
  // heads lists the head header of every request so far, undefined for none.
  const heads = () => s.requests.map((r) => r.init.headers[headName]);
  return { ...s, go, submit, goBack, refresh, heads };
};

for (const driver of ["history", "api"]) {
  test(`${driver}: no X-Templstack-Head when the page on screen has no head digest`, async (t) => {
    const s = await arrange(t, driver, { digest: false });
    await s.go("/b");
    assert.equal(s.requests.length, 1);
    assert.equal(s.requests[0].init.headers["X-Templstack-Navigate"], "1");
    assert.equal(Object.hasOwn(s.requests[0].init.headers, headName), false, JSON.stringify(s.requests[0].init.headers));
  });

  test(`${driver}: a link, a GET form, a traversal and a refresh name the head on screen`, async (t) => {
    const s = await arrange(t, driver);
    await s.go("/b");
    await s.go("/c");
    assert.deepEqual(s.heads(), ["head1", "head1"], "links");
    await s.submit();
    assert.equal(s.requests.length, 3, "the GET form fetched");
    assert.equal(new URL(s.requests[2].url).pathname, "/search");
    assert.equal(s.requests[2].init.headers[headName], "head1", "GET form");
    const before = s.requests.length;
    await s.goBack();
    assert.ok(s.requests.length > before, "the traversal fetched");
    assert.equal(s.requests.at(-1).init.headers[headName], "head1", "traversal");
    const refreshed = s.requests.length;
    await s.refresh();
    assert.ok(s.requests.length > refreshed, "the refresh fetched");
    assert.equal(s.requests.at(-1).init.headers[headName], "head1", "refresh");
  });
}

// The development check after a view navigation (navigateCheck.js) fetches
// the URL with the headers of a prefetch and no X-Templstack-Head: it
// compares the server's render with the browser's, so it asks for the page
// itself, which a prefetch is always answered with (ui/render.go otherHead).
test("the development check's fetch is marked a prefetch and names no head", async (t) => {
  const quiet = console.error;
  console.error = () => {};
  t.after(() => (console.error = quiet));
  const s = await setupViews(t, { module: viewRegion, loaded: false, dev: true });
  const idles = [];
  s.window.requestIdleCallback = (run) => idles.push(run);
  const tokenOf = (doc) => doc.head.querySelector("script").getAttribute("data-templstack-token");
  const withRegion = (doc, nodes) => {
    for (const node of [comment(`${headMarker} ${tokenOf(doc)}`), ...nodes, comment(`/${headMarker} ${tokenOf(doc)}`)]) doc.head.appendChild(node);
    return doc;
  };
  withRegion(s.doc, [h("title", {}, "A")]);
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new DOMParser().parseFromString(text);
      return withRegion(doc, text.startsWith("view ") ? [comment(`${headMarker} ${tokenOf(doc)} page`)] : [h("title", {}, "A")]);
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
  s.click("to/b");
  await settleViews();
  s.click("to/a");
  await settleViews();
  for (const run of idles.splice(0)) run();
  await settleViews();
  assert.deepEqual(s.methods(), ["GET /b", "POST /a", "GET /a"]);
  const headers = pageRequest(s).init.headers;
  assert.deepEqual([headers["X-Templstack-Navigate"], headers["X-Templstack-Prefetch"], Object.hasOwn(headers, headName)], ["1", "1", false], JSON.stringify(headers));
  // The view navigation's own POST names the head on screen, as a GET does.
  assert.equal(s.requests.find((r) => r.init.method === "POST" && !String(r.url).includes("/_templstack/"))?.init.headers[headName], "head1");
});
