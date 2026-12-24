// exprs.js and pages.js by their content names (content-named-code-files):
// the page announces them on the runtime's script element; the runtime
// imports a name of the exact form through importCode, and anything else
// under the plain literal import.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot, loader } from "../runtime.js";
import { readContentName, runtimeUrl } from "../ownScript.js";
import { h, makeDocument, testToken, withToken } from "./fakeDom.mjs";

const exprsName = "exprs-0123456789abcdef01234567.js";
const pagesName = "pages-89abcdef0123456789abcdef.js";

// page is a document whose runtime script element carries attributes, with
// a window that counts its reloads.
const page = (attributes = {}, extra = null) => {
  const scripts = [h("script", { src: runtimeUrl, "data-templstack-token": testToken, ...attributes })];
  if (extra !== null) scripts.push(h("script", { src: runtimeUrl, ...extra }));
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, ...scripts), h("body", {}, "x"))));
  const storage = new Map();
  const sessionStorage = { getItem: (key) => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, String(value)) };
  const view = { reloads: 0, sessionStorage, location: { href: "https://site.test/" } };
  view.location.reload = () => view.reloads++;
  doc.defaultView = view;
  return doc;
};

const named = { "data-templstack-exprs": exprsName, "data-templstack-pages": pagesName };

test("the announced content names are read; any other name is not", () => {
  const doc = page(named);
  assert.equal(readContentName(doc, "exprs.js"), exprsName);
  assert.equal(readContentName(doc, "pages.js"), pagesName);
  for (const name of ["navigate.js", "code-0123456789abcdef01234567.js", "toString", "__proto__", exprsName]) {
    assert.equal(readContentName(doc, name), null, name);
  }
  assert.equal(readContentName(page(), "exprs.js"), null);
  // Two own script elements that disagree make none count; agreeing ones do.
  assert.equal(readContentName(page(named, { "data-templstack-exprs": "exprs-ffffffffffffffffffffffff.js" }), "exprs.js"), null);
  assert.equal(readContentName(page(named, { "data-templstack-exprs": exprsName }), "exprs.js"), exprsName);
});

// values are announcements of exprs.js that are not of the content form.
const values = [
  "",
  "exprs.js",
  "exprs-0123456789abcdef0123456.js", // 23 digits
  "exprs-0123456789abcdef012345678.js", // 25 digits
  "exprs-0123456789ABCDEF01234567.js",
  "exprs-0123456789abcdef0123456g.js",
  pagesName,
  "../exprs-0123456789abcdef01234567.js",
  "x/exprs-0123456789abcdef01234567.js",
  "/_templstack/exprs-0123456789abcdef01234567.js",
  "exprs-0123456789abcdef01234567.js/..",
  "..",
  "exprs-0123456789abcdef01234567.js?x=1",
  "exprs-0123456789abcdef01234567.js#x",
  "exprs-0123456789abcdef01234567.js\n",
  " exprs-0123456789abcdef01234567.js",
  "https://evil.test/exprs-0123456789abcdef01234567.js",
  "//evil.test/exprs-0123456789abcdef01234567.js",
  "data:text/javascript,exprs-0123456789abcdef01234567.js",
  "exprs-0123456789abcdef01234567%2ejs",
];

test("a value of another form is not read", () => {
  for (const value of values) assert.equal(readContentName(page({ "data-templstack-exprs": value }), "exprs.js"), null, JSON.stringify(value));
});

test("the loader imports the content names through the code import", async () => {
  const asked = [];
  const load = loader(page(named), async (name) => {
    asked.push(name);
    return { default: name };
  });
  assert.deepEqual(await load("exprs.js"), { default: exprsName });
  assert.deepEqual(await load("pages.js"), { default: pagesName });
  await load("code-0123456789abcdef01234567.js");
  assert.deepEqual(asked, [exprsName, pagesName, "code-0123456789abcdef01234567.js"]);
});

test("without a valid content name the loader takes the plain literal import", async () => {
  // The announcement of pages.js of the same wrong form (exprs.js's name
  // where pages.js's goes).
  const forPages = (value) => (value === pagesName ? exprsName : value.replaceAll("exprs", "pages"));
  for (const attributes of [{}, ...values.map((value) => ({ "data-templstack-exprs": value, "data-templstack-pages": forPages(value) }))]) {
    const asked = [];
    const load = loader(page(attributes), async (name) => asked.push(name));
    for (const name of ["exprs.js", "pages.js"]) {
      // Node has no exprs.js beside the runtime: the literal import fails
      // there, naming the plain file.
      await assert.rejects(load(name), (error) => String(error.message).includes(`/browser/${name}`), JSON.stringify(attributes));
    }
    assert.deepEqual(asked, [], JSON.stringify(attributes));
  }
});

test("a content name the server no longer serves reloads the page once", async () => {
  const doc = page(named);
  const asked = [];
  boot(
    doc,
    loader(doc, async (name) => {
      asked.push(name);
      throw new TypeError(`Failed to fetch dynamically imported module: ${name}`);
    }),
  );
  for (let i = 0; i < 5; i++) await settle();
  assert.deepEqual(asked.sort(), [exprsName, pagesName]);
  assert.equal(doc.defaultView.reloads, 1);
});

// appScripts are the script elements an application's ui.Script(src) writes
// (type module, src, no attribute of the framework's), with srcs near the
// runtime's: a path of the site, the runtime's directory, another file named
// runtime.js, and the runtime's name in a query or a fragment.
const appScripts = () =>
  [
    "/static/app.js",
    new URL("app.js", runtimeUrl).href,
    new URL("exprs-0123456789abcdef01234567.js", runtimeUrl).href,
    new URL("../other/runtime.js", runtimeUrl).href,
    `/static/app.js?src=${encodeURIComponent(runtimeUrl)}`,
    "/static/app.js#runtime.js",
  ].map((src) => h("script", { type: "module", src }));

test("an application's ui.Script element is never taken for the runtime's", async () => {
  for (const first of [false, true]) {
    const runtime = h("script", { src: runtimeUrl, "data-templstack-token": testToken, ...named });
    const scripts = first ? [...appScripts(), runtime] : [runtime, ...appScripts()];
    const doc = withToken(makeDocument(h("html", {}, h("head", {}, ...scripts), h("body", {}, "x"))));
    // One of them taken would make the announcements disagree (its null
    // against the runtime's values): no name, the plain files.
    assert.equal(readContentName(doc, "exprs.js"), exprsName, `application scripts first: ${first}`);
    assert.equal(readContentName(doc, "pages.js"), pagesName, `application scripts first: ${first}`);
    const asked = [];
    const load = loader(doc, async (name) => asked.push(name));
    await load("exprs.js");
    await load("pages.js");
    assert.deepEqual(asked, [exprsName, pagesName], `application scripts first: ${first}`);
  }
});
