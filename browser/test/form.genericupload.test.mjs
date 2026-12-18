// A shared upload widget generic over its form's input (docs/formfields.md,
// "generic helpers"): its progress, bytes and Cancel follow the direct
// upload of the form it is given, and Cancel stops that form's upload, not
// that of another form on the same page. The functions are the generator's
// own: the table of kit.Upload of the coherence suite's package view
// (internal/coherence/blocks/view/kit/upload.templ), whose one form serves
// every input type.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { bindForm, form } from "../form.js";
import { directLimits } from "../formDirect.js";
import { createOwner, effect } from "../reactive.js";
import { resourceCache } from "../resource.js";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";

const source = readFileSync(new URL("../../internal/coherence/blocks/view/kit/upload_templ.go", import.meta.url), "utf8");
const registered = source.match(/RegisterScript\("\w+", ("(?:[^"\\]|\\.)*")\)/);
const { default: make } = await import(`data:text/javascript,${encodeURIComponent(`export default ($) => (${JSON.parse(registered[1].replace(/\\x([0-9a-f]{2})/g, "\\u00$1"))});`)}`);
const table = make($);

/** widget returns the function of the widget's expression that reads text. */
const widget = (text) => {
  const found = table.filter(([fn]) => String(fn).includes(text));
  assert.equal(found.length, 1, `expressions reading ${text}`);
  return found[0][0];
};

const progress = widget("f.progress()");
const sentKiB = widget("$.div(f.sent(), 1024n)");
const totalKiB = widget("$.div(f.total(), 1024n)");
const cancel = widget("f.cancel()");

const flush = async () => {
  for (let i = 0; i < 20; i++) {
    await settle();
    await sleep(0);
  }
};

const file = (name, size) => new File([new Uint8Array(size)], name, { type: "application/pdf" });

/**
 * page binds two direct forms on one page, post (field Cover) and doc
 * (field Body), each with a file of 4 KiB in parts of 2 KiB, whose PUTs
 * are held until the test answers them; every request is recorded.
 */
const page = (t) => {
  const entries = new Map([
    ["post", [["Cover", file("a.pdf", 4096)]]],
    ["doc", [["Body", file("b.pdf", 4096)]]],
  ]);
  const original = globalThis.FormData;
  globalThis.FormData = class {
    #entries;
    constructor(el) {
      this.#entries = entries.get(JSON.parse(el.getAttribute("data-ts-form"))[0]);
    }
    [Symbol.iterator]() {
      return this.#entries[Symbol.iterator]();
    }
  };
  const saved = { ...directLimits, waits: directLimits.waits };
  directLimits.waits = [0, 0, 0];
  t.after(() => {
    globalThis.FormData = original;
    Object.assign(directLimits, saved);
    $.navigateWith(null);
  });
  $.navigateWith({ go: () => Promise.withResolvers().promise, back: () => {} });
  const markers = { post: '["post",0,"",["Cover"]]', doc: '["doc",0,"",["Body"]]' };
  const els = {
    post: h("form", { method: "post", "data-ts-form": markers.post }, h("input", { name: "Cover", type: "file" })),
    doc: h("form", { method: "post", "data-ts-form": markers.doc }, h("input", { name: "Body", type: "file" })),
  };
  const view = withWindow(makeDocument(h("html", {}, h("body", {}, els.post, els.doc))), "http://localhost/files");
  const requests = [];
  const json = (body) => new Response(JSON.stringify(body), { status: 200, headers: { "Content-Type": "application/json" } });
  const hooks = {
    begin: (b) => json({ token: `begun:${b.name}`, partSize: 2048, parts: 2, urls: [1, 2].map((n) => `https://store.test/${b.name}/${n}`), header: {}, collect: "ETag", signs: false }),
    complete: (b) => json({ stored: `stored:${b.token.slice(6)}`, expires: Math.floor(Date.now() / 1000) + 86400 }),
    abort: () => new Response(null, { status: 204 }),
  };
  const serve = (url, init) => {
    const request = { url, init };
    requests.push(request);
    const word = new URL(url).searchParams.get("_upload");
    if (word !== null) return Promise.resolve(hooks[word](JSON.parse(init.body)));
    if (init.method === "PUT") {
      const { promise, resolve, reject } = Promise.withResolvers();
      init.signal.addEventListener("abort", () => reject(init.signal.reason), { once: true });
      Object.assign(request, { resolve });
      return promise;
    }
    // The submission's answer never comes; a cancel stops it.
    const { promise, reject } = Promise.withResolvers();
    init.signal?.addEventListener("abort", () => reject(init.signal.reason), { once: true });
    return promise;
  };
  const owner = createOwner(new Map());
  const ctx = { forms: new Map(), shards: new Map(), owner, page: owner, resources: resourceCache(owner, null, null), view, fetch: serve, loadFetch: serve };
  for (const name of ["post", "doc"]) bindForm(els[name], markers[name], ctx);
  const send = async (name) => {
    els[name].dispatchEvent(new SubmitEvent());
    await flush();
  };
  const puts = (name) => requests.filter((r) => r.init.method === "PUT" && r.url.includes(name === "post" ? "/a.pdf/" : "/b.pdf/"));
  const handles = { post: form(["post", {}], ctx), doc: form(["doc", {}], ctx) };
  // Nothing left in flight: the parts' stall timers would hold the process.
  t.after(async () => {
    handles.post.cancel();
    handles.doc.cancel();
    await flush();
  });
  return { handles, send, puts, requests };
};

/** shown records what the widget shows for a form whenever it changes. */
const shown = (t, f) => {
  const seen = [];
  const stop = effect(() => {
    seen.push([progress(f), sentKiB(f), totalKiB(f)]);
  });
  t.after(stop);
  return seen;
};

test("the widget's progress and bytes follow the direct upload of the form it is given", async (t) => {
  const p = page(t);
  const post = shown(t, p.handles.post);
  const doc = shown(t, p.handles.doc);
  assert.deepEqual(post.at(-1), [0, "0", "0"], "as the server renders it");
  await p.send("post");
  assert.equal(p.puts("post").length, 2);
  assert.deepEqual(post.at(-1), [0, "0", "4"]);
  p.puts("post")[0].init.onProgress(1024, 2048);
  p.puts("post")[1].init.onProgress(2048, 2048);
  await flush();
  assert.deepEqual(post.at(-1), [0.75, "3", "4"]);
  for (const r of p.puts("post")) r.resolve(new Response(null, { headers: { ETag: "x" } }));
  await flush();
  assert.deepEqual(post.at(-1), [1, "4", "4"], "full while the answer loads");
  assert.deepEqual(doc, [[0, "0", "0"]], "the other form's widget never moved");
});

test("Cancel from the widget's handler stops that form's upload, not the other's", async (t) => {
  const p = page(t);
  const post = shown(t, p.handles.post);
  const doc = shown(t, p.handles.doc);
  await p.send("post");
  await p.send("doc");
  p.puts("doc")[0].init.onProgress(2048, 2048);
  await flush();
  assert.deepEqual(doc.at(-1), [0.5, "2", "4"]);
  cancel(p.handles.post)();
  await flush();
  assert.ok(p.puts("post").every((r) => r.init.signal.aborted), "post's parts stopped");
  assert.ok(p.puts("doc").every((r) => !r.init.signal.aborted), "doc's parts go on");
  assert.deepEqual([p.handles.post.pending(), p.handles.doc.pending()], [false, true]);
  assert.deepEqual(post.at(-1), [0, "0", "0"]);
  assert.deepEqual(doc.at(-1), [0.5, "2", "4"]);
  const aborts = p.requests.filter((r) => r.url.endsWith("_upload=abort")).map((r) => JSON.parse(r.init.body));
  assert.deepEqual(aborts, [{ tokens: ["begun:a.pdf"] }]);
});
