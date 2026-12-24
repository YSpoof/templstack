// The code of the sections behind middleware (guard-translated-code): the
// loader, the table member m, and every path that binds server HTML waiting
// for the modules an answer names.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./taskEnd.mjs";
import { installCode, loadAnswerCode, loadCode, refusedCode } from "../code.js";
import { codeNames, parseTable } from "../signalTable.js";
import { boot } from "../runtime.js";
import { runtimeUrl } from "../ownScript.js";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { link, setup, tokens } from "./navigateApiFake.mjs";

const moduleA = `code-${"a".repeat(24)}.js`;
const moduleB = `code-${"b".repeat(24)}.js`;

const settled = async () => {
  for (let i = 0; i < 10; i++) await settle();
};

/**
 * importer returns importModule for installCode: each import waits until
 * the test settles it with resolve(name, module) or reject(name, error);
 * imports lists the names asked for.
 */
const importer = () => {
  const imports = [];
  const pending = new Map();
  const importModule = (name) => {
    imports.push(name);
    const wait = Promise.withResolvers();
    pending.set(name, wait);
    return wait.promise;
  };
  return {
    imports,
    importModule,
    resolve: (name, module) => pending.get(name).resolve(module),
    reject: (name, error) => pending.get(name).reject(error),
  };
};

test("a table names its code modules; another name makes it malformed", () => {
  assert.deepEqual(parseTable(`{"m":["${moduleA}","${moduleB}"]}`).code, [moduleA, moduleB]);
  assert.deepEqual(parseTable(`{"s":[]}`).code, []);
  for (const bad of ["../exprs.js", "code-AAAAAAAAAAAAAAAAAAAAAAAA.js", "https://evil.test/code-aaaaaaaaaaaaaaaaaaaaaaaa.js", 1, "code-aaaa.js"]) {
    assert.throws(() => parseTable(JSON.stringify({ m: [bad] })), /malformed code module/, String(bad));
  }
  const nodes = [withToken(h("body", {}, comment(`ts= {"m":["${moduleA}"]}`)))];
  assert.deepEqual(codeNames(nodes, testToken), [moduleA]);
  assert.deepEqual(codeNames(nodes, "OTHEROTHEROTHEROTHEROTHERO"), [], "another render's table");
  assert.deepEqual(codeNames(nodes, null), []);
  assert.equal(nodes[0].childNodes.length, 1, "the table stays for takeTable");
  assert.deepEqual(codeNames([withToken(h("body", {}, comment(`ts= {"m":["../x.js"]}`)))], testToken), [], "a malformed table names none");
});

test("each module is imported once per document and merged into the shared table; a failure stays", async () => {
  const doc = makeDocument(h("body", {}));
  const table = { e: [] };
  const fake = importer();
  installCode(doc, table, fake.importModule);
  assert.equal(loadCode(doc, []), null, "nothing to load: nothing to wait for");
  const first = loadCode(doc, [moduleA]);
  const second = loadCode(doc, [moduleA, moduleB]);
  await settle();
  assert.deepEqual(fake.imports, [moduleA, moduleB]);
  fake.resolve(moduleA, { default: { aaaa: ["A"] } });
  await first;
  assert.deepEqual(table, { e: [], aaaa: ["A"] });
  fake.reject(moduleB, new Error("refused"));
  await assert.rejects(second, /refused/);
  await assert.rejects(loadCode(doc, [moduleB]), /refused/, "remembered as failed");
  assert.deepEqual(fake.imports, [moduleA, moduleB], "nothing imported again");
  await assert.rejects(loadCode(doc, ["../exprs.js"]), /names no code module/);
  await assert.rejects(loadCode(makeDocument(h("body", {})), [moduleA]), /no runtime/);
});

// page is a document whose table names moduleA, with a reactive text of
// the module's key; view counts its reloads.
const page = () => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })),
        h("body", {}, ...reactive("aaaa.0", [], "x"), comment(`ts= {"m":["${moduleA}"]}`)),
      ),
    ),
  );
  const view = { reloads: 0, sessionStorage: new Map(), location: { href: "https://site.test/" } };
  view.sessionStorage.getItem = (key) => view.sessionStorage.get(key) ?? null;
  view.sessionStorage.setItem = (key, value) => view.sessionStorage.set(key, String(value));
  view.location.reload = () => view.reloads++;
  doc.defaultView = view;
  return doc;
};

const loaderOf = (code) => async (name) => {
  if (name === "exprs.js") return { default: {} };
  if (name === "pages.js") return { default: [] };
  if (name === "navigate.js") return { install: () => {} };
  return code(name);
};

test("start-up binds nothing before the page's code modules loaded", async (t) => {
  const errors = captureErrors(t);
  const doc = page();
  const runs = [];
  const code = Promise.withResolvers();
  const asked = [];
  boot(
    doc,
    loaderOf((name) => (asked.push(name), code.promise)),
  );
  await settled();
  assert.deepEqual(asked, [moduleA]);
  assert.deepEqual(runs, [], "not bound yet");
  assert.equal(doc.documentElement.getAttribute("data-templstack"), null);
  code.resolve({ default: { aaaa: [[() => (runs.push("ran"), "x"), []]] } });
  await settled();
  assert.deepEqual(runs, ["ran"]);
  assert.deepEqual(errors, []);
});

test("a code module that fails at start-up reloads the page", async (t) => {
  captureErrors(t);
  const doc = page();
  boot(
    doc,
    loaderOf(() => Promise.reject(new Error("refused"))),
  );
  await settled();
  assert.equal(doc.defaultView.reloads, 1);
});

// The destination /b of a navigation names moduleA in its table.
const withTable = (t) => {
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const next = new DOMParser().parseFromString(text);
      if (text === "/b") next.body.appendChild(comment(`ts= ${tokens["/b"]} {"m":["${moduleA}"]}`));
      return next;
    }
  };
  t.after(() => (globalThis.DOMParser = DOMParser));
};

test("a navigation in place loads the destination's code before the swap", async (t) => {
  const { window, doc, started, path } = await setup(t);
  withTable(t);
  const table = {};
  const fake = importer();
  installCode(doc, table, fake.importModule);
  const going = window.go({ url: "/b", sourceElement: link(doc, "toB") });
  await settled();
  assert.deepEqual(fake.imports, [moduleA]);
  assert.equal(started.length, 0, "not swapped yet");
  fake.resolve(moduleA, { default: { aaaa: ["A"] } });
  await going;
  assert.equal(path(), "/b");
  assert.equal(started.length, 1);
  assert.deepEqual(table, { aaaa: ["A"] });
});

test("a code module that fails during a navigation loads the destination as a document", async (t) => {
  const { window, doc, started } = await setup(t);
  withTable(t);
  const fake = importer();
  installCode(doc, {}, fake.importModule);
  const going = window.go({ url: "/b", sourceElement: link(doc, "toB") });
  await settled();
  fake.reject(moduleA, new Error("refused"));
  await going;
  assert.equal(started.length, 0);
  assert.deepEqual(window.loads, [["assign", "https://site.test/b"]]);
});

// A deferred shard whose answer names moduleA and holds a reactive text of
// its key.
const shardPage = (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(comment("ts# panel 1 defer []"), "loading", comment("/ts#"));
  const answer = `<p>new</p><!--ts= {"m":["${moduleA}"]}-->`;
  doc.fragments.set(answer, () => [h("p", {}, ...reactive("aaaa.0", [], "new")), comment(`ts= {"m":["${moduleA}"]}`)]);
  const table = {};
  const fake = importer();
  installCode(doc, table, fake.importModule);
  const owner = start(doc, table, { fetch });
  return { doc, owner, requests, answer, fake, errors };
};

test("a shard answer that names a module loads it before the content is replaced", async (t) => {
  const { doc, requests, answer, fake, errors } = shardPage(t);
  await settle();
  const runs = [];
  requests[0].respond(200, "text/html", answer);
  await settled();
  assert.deepEqual(fake.imports, [moduleA]);
  assert.equal(doc.textContent, "loading", "not replaced yet");
  fake.resolve(moduleA, { default: { aaaa: [[() => (runs.push("ran"), "new"), []]] } });
  await settled();
  assert.equal(doc.textContent, "new");
  assert.deepEqual(runs, ["ran"]);
  assert.deepEqual(errors, []);
});

test("a shard answer whose module fails stays out, as an update that failed", async (t) => {
  const { doc, requests, answer, fake, errors } = shardPage(t);
  await settle();
  requests[0].respond(200, "text/html", answer);
  await settled();
  fake.reject(moduleA, new Error("refused"));
  await settled();
  assert.equal(doc.textContent, "loading");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /shard panel failed/);
  assert.equal(errors[0][1].short, "update failed");
});

test("a shard answer superseded while its module loads changes nothing", async (t) => {
  const { doc, owner, requests, answer, fake, errors } = shardPage(t);
  await settle();
  requests[0].respond(200, "text/html", answer);
  await settled();
  owner.dispose();
  fake.resolve(moduleA, { default: { aaaa: [[() => "new", []]] } });
  await settled();
  assert.equal(doc.textContent, "loading");
  assert.deepEqual(errors, []);
});

// A shard answer holding a block of moduleA's table: the module loads before
// the block binds, and the block renders again in the browser from then on.
// A mutation's inline answer lands through the same send (shardSend.js ride).
test("a shard answer holding a block loads the block's module before binding it", async (t) => {
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(h("div", {}, comment("ts# panel 1 defer []"), "loading", comment("/ts#")));
  const answer = `<!--ts% aaaa.0 [["1:0","b",false]]--><!--/ts%--><!--ts= {"m":["${moduleA}"]}-->`;
  doc.fragments.set(answer, () => [comment('ts% aaaa.0 [["1:0","b",false]]'), comment("/ts%"), comment(`ts= {"m":["${moduleA}"]}`)]);
  doc.fragments.set("<p>open</p>", () => [h("p", {}, "open")]);
  const table = {};
  const fake = importer();
  installCode(doc, table, fake.importModule);
  const owner = start(doc, table, { fetch });
  await settle();
  requests[0].respond(200, "text/html", answer);
  await settled();
  assert.deepEqual(fake.imports, [moduleA]);
  assert.equal(doc.textContent, "loading", "not bound before the module");
  fake.resolve(moduleA, { default: { aaaa: [[(open) => (b) => (open.get() ? "<p>open</p>" : ""), ["sb"]]] } });
  await settled();
  assert.equal(doc.textContent, "");
  owner.signals.get('"1:0"').set(true);
  await settled();
  assert.equal(doc.textContent, "open", "the block rendered again");
  assert.deepEqual(errors, []);
});

test("an answer without member m is not parsed for code", () => {
  let parsed = 0;
  const doc = { createElement: () => ({ set innerHTML(_) { parsed++; }, content: { childNodes: [] } }) };
  assert.equal(loadAnswerCode(doc, "<p>x</p><!--ts= T {\"s\":[]}-->", "T"), null);
  assert.equal(parsed, 0);
});

// refusedCode against the server's answers (ui/notfoundbuild_test.go): the
// reserved probe name alone answers 404 with the build; a module its guard
// refuses with ErrorPage(404) answers as an unknown name, the build left
// out, and is decided by its status. A probe answered without the build (a
// page of another runtime directory) may be a deploy: a reload may help.
const plain404 = (headers = {}) =>
  new Response("404 page not found\n", {
    status: 404,
    headers: { "Cache-Control": "no-store", "Content-Type": "text/plain; charset=utf-8", "X-Content-Type-Options": "nosniff", ...headers },
  });
for (const c of [
  { why: "the probe names the page's build, the guard refuses", probe: { "X-Templstack-Page": "b1" }, refused: true },
  { why: "the probe names no build", probe: {}, refused: false },
]) {
  test(`refusedCode: ${c.why}`, async (t) => {
    const asked = [];
    t.mock.method(globalThis, "fetch", async (url) => {
      const name = String(url).split("/").pop();
      asked.push(name);
      return name === "code-000000000000000000000000.js" ? plain404(c.probe) : plain404();
    });
    const failure = await refusedCode(moduleA, "b1", new Error("cannot load"));
    assert.equal(failure !== null, c.refused);
    assert.deepEqual(asked, c.refused ? ["code-000000000000000000000000.js", moduleA] : ["code-000000000000000000000000.js"]);
  });
}
